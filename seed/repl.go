package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"serica/seed/emit"
	"serica/seed/lex"
	"serica/seed/lower"
	"serica/seed/parse"
)

// cmdREPL 交互式求值：读一行 Serica 表达式，编译并执行，打印结果。
//
// 用法：serica repl
//
// 支持的输入形态：
//   - 单条表达式：甲加上1、文本化【42】、最大值【3、7】
//   - 带设定的完整篇（多行，以空行结束）
//   - 退出：输入「退出」或 Ctrl-D
//
// 限制：REPL 用 Go 后端（最快的编译路径），不支持四目标对比。
func cmdREPL(args []string) {
	fmt.Println("Serica REPL（输入「退出」或 Ctrl-D 结束）")
	fmt.Println("直接输入表达式，如：文本化【42】、最大值【3、7】、甲加上1")
	fmt.Println()

	扫描 := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("serica> ")
		if !扫描.Scan() {
			break // EOF (Ctrl-D)
		}
		输入 := strings.TrimSpace(扫描.Text())
		if 输入 == "" {
			continue
		}
		if 输入 == "退出" || 输入 == "exit" || 输入 == "quit" {
			break
		}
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
