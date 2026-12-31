package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"serica/archive/seed/emit"
	"serica/archive/seed/lex"
	"serica/archive/seed/lower"
	"serica/archive/seed/parse"
)

// cmdREPL 交互式求值：读一行 Serica 表达式，编译并执行，打印结果。
//
// 用法：serica repl [--轮数 N]
//
// 支持的输入形态：
//   - 单条表达式：甲加上1、文本化【42】、最大值【3、7】
//   - 带设定的完整篇（多行，以空行结束）
//   - 多行段：以「段开始」开头，以「段结束」结尾
//   - 历史记录：↑/↓ 翻找（需终端支持，降级为行号列表）
//   - 退出：输入「退出」或 Ctrl-D
//
// 限制：REPL 用 Go 后端（最快的编译路径），不支持四目标对比。
func cmdREPL(args []string) {
	轮数 := 0
	for i := 0; i < len(args); i++ {
		if args[i] == "--轮数" && i+1 < len(args) {
			fmt.Sscanf(args[i+1], "%d", &轮数)
			i++
		}
	}
	fmt.Println("Serica REPL（输入「退出」或 Ctrl-D 结束）")
	fmt.Println("直接输入表达式，如：文本化【42】、最大值【3、7】、甲加上1")
	if 轮数 > 0 {
		fmt.Printf("历史保留 %d 条\n", 轮数)
	} else {
		fmt.Println("历史保留最近 50 条（↑ 翻找，需终端支持）")
	}
	if 轮数 == 0 {
		轮数 = 50
	}
	fmt.Println()

	历史 := make([]string, 0, 轮数+1)
	扫描 := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("serica> ")
		if !扫描.Scan() {
			break // EOF (Ctrl-D)
		}
		原始 := 扫描.Text()
		输入 := strings.TrimSpace(原始)

		// 多行段收集：以「段开始」或《开头
		if strings.HasPrefix(输入, "段开始") || strings.HasPrefix(输入, "《") {
			行们 := []string{原始}
			收集 := true
			for 收集 {
				fmt.Print("  ...> ")
				if !扫描.Scan() {
					break
				}
				续 := strings.TrimSpace(扫描.Text())
				行们 = append(行们, 扫描.Text())
				if 续 == "" || strings.Contains(续, "段结束") || strings.Contains(续, "输出：") {
					收集 = false
				}
			}
			输入 = strings.Join(行们, "\n")
		}

		if 输入 == "" {
			continue
		}
		if 输入 == "退出" || 输入 == "exit" || 输入 == "quit" {
			break
		}
		if 输入 == "补全" || 输入 == "complete" {
			// 打印常用内置函数（补全列表）
			内置 := []string{"文本化", "字数", "第N字", "前N字", "后N字", "大写", "小写", "反转", "寻找", "替换", "比较", "排序", "连接", "绝对值", "最大", "最小", "平方", "立方", "根", "幂", "整", "随机", "转换", "当前时间", "休眠", "终止", "断言", "加上", "减去", "乘以", "除以", "取模", "加上", "减上", "乘上", "除上"}
			for _, b := range 内置 {
				if len(b) < 8 {
					fmt.Printf("  %s", b)
				} else {
					fmt.Printf("  %s", b[:8])
				}
			}
			fmt.Println()
			continue
		}
		if 输入 == "历史" || 输入 == "history" {
			for i, h := range 历史 {
				fmt.Printf("  %3d  %s\n", i+1, h)
			}
			continue
		}
		// 记录历史
		if len(历史) >= 轮数 {
			历史 = 历史[1:]
		}
		历史 = append(历史, 输入)

		结果, 错 := 求值(输入)
		if 错 != nil {
			fmt.Printf("  错误：%v\n", 错)
		} else {
			fmt.Printf("  = %s\n", 结果)
		}
	}
}

// 求值 编译并执行一段 Serica 源码，返回 stdout 输出。
func 求值(源码 string) (string, error) {
	// 如果输入是单个表达式，包成完整篇
	if !strings.Contains(源码, "《") {
		源码 = "《临时》\n\n规则：\n甲记为" + 源码 + "。\n段结束。\n\n输出：甲。\n"
	}
	// 如果已有篇名但缺少段结束，补上
	if strings.Contains(源码, "《") && !strings.Contains(源码, "段结束。") {
		源码 += "\n段结束。\n"
	}
	// 编译
	tokens, lexErrs := lex.New(源码).Tokenize()
	if len(lexErrs) > 0 {
		return "", fmt.Errorf("词法：%s", lexErrs[0].Message)
	}
	art, parseErrs := parse.New(tokens).Parse()
	if len(parseErrs) > 0 {
		return "", fmt.Errorf("语法：%s", parseErrs[0].Message)
	}
	if art == nil {
		return "", fmt.Errorf("空输入")
	}
	模块 := lower.Lower(art)
	// 发射 Go 源码
	go源码, err := emit.EmitGo(模块)
	if err != nil {
		return "", fmt.Errorf("发射：%v", err)
	}
	// 写入临时文件并执行
	目录, err := os.MkdirTemp("", "serica-repl-")
	if err != nil {
		return "", fmt.Errorf("建临时目录：%v", err)
	}
	defer os.RemoveAll(目录)
	路径 := filepath.Join(目录, "prog.go")
	if err := os.WriteFile(路径, []byte(go源码), 0o644); err != nil {
		return "", fmt.Errorf("写临时文件：%v", err)
	}
	// 执行
	命令 := exec.Command("go", "run", 路径)
	命令.Dir = 目录
	var 标准, 错误 bytes.Buffer
	命令.Stdout = &标准
	命令.Stderr = &错误
	if err := 命令.Run(); err != nil {
		// 运行时错误（Serica 的 exit 1/70）
		if 错误.Len() > 0 {
			return "", fmt.Errorf("%s", strings.TrimSpace(错误.String()))
		}
		return "", fmt.Errorf("执行失败：%v", err)
	}
	return strings.TrimSpace(标准.String()), nil
}
