package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// serica.mod 是 Serica 包清单文件（一.7.1 #1）。
//
// 格式（每行一条，# 开头是注释）：
//
//	模块：<名字>                  # 包名（必需，第一行）
//	版本：<主.次.修>              # 语义化版本（必需）
//	描述：<一句话>                # 可选
//	导入：<路径> @ <版本>         # 依赖（可多条）
//	导出：<名字>                  # 导出符号（可多条）
//
// 示例：
//
//	模块：集合
//	版本：1.0.0
//	描述：泛型集合容器
//	导入：核心 @ 1.0.0
//	导入：迭代器 @ 1.0.0
//	导出：集合
//	导出：迭代器
//
// 锁文件 serica.lock 由 `serica mod lock` 生成，记录精确版本与哈希。
//
// 命令：
//
//	serica mod init <名字>       # 创建 serica.mod
//	serica mod show              # 显示当前模块信息
//	serica mod check             # 校验 serica.mod 格式
//	serica mod lock              # 生成 serica.lock
//	serica mod list              # 列出依赖
//
// 真源：一.7.1 #1「serica.mod 清单：语义化版本、依赖树、锁文件、私有源」

var 版本正则 = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(-([a-z]+)\.(\d+))?$`)

// mod条目 是 serica.mod 里的一条。
type mod条目 struct {
	键  string // 模块/版本/描述/导入/导出
	值  string
	行  int // 行号（1 起）
}

// mod文件 是解析后的 serica.mod。
type mod文件 struct {
	路径   string
	条目   []mod条目
	模块名 string
	版本   string
}

// 读mod 解析一个 serica.mod 文件。
func 读mod(路径 string) (*mod文件, error) {
	数据, err := os.ReadFile(路径)
	if err != nil {
		return nil, fmt.Errorf("读 %s：%v", 路径, err)
	}
	m := &mod文件{路径: 路径}
	行号 := 0
	for _, 行 := range strings.Split(string(数据), "\n") {
		行号++
		行 = strings.TrimSpace(行)
		if 行 == "" || strings.HasPrefix(行, "#") {
			continue
		}
		runes := []rune(行)
		冒号 := -1
		for i, r := range runes {
			if r == '：' { // 全角冒号 U+FF1A
				冒号 = i
				break
			}
		}
		if 冒号 < 0 {
			return nil, fmt.Errorf("%s:%d: 缺少「：」：%q", 路径, 行号, 行)
		}
		键 := strings.TrimSpace(string(runes[:冒号]))
		值 := strings.TrimSpace(string(runes[冒号+1:]))
		m.条目 = append(m.条目, mod条目{键: 键, 值: 值, 行: 行号})
	}
	// 提取模块名与版本
	for _, e := range m.条目 {
		switch e.键 {
		case "模块":
			m.模块名 = e.值
		case "版本":
			m.版本 = e.值
		}
	}
	if m.模块名 == "" {
		return nil, fmt.Errorf("%s: 缺少「模块：<名字>」行", 路径)
	}
	if m.版本 == "" {
		return nil, fmt.Errorf("%s: 缺少「版本：<主.次.修>」行", 路径)
	}
	if !版本正则.MatchString(m.版本) {
		return nil, fmt.Errorf("%s: 版本「%s」不是语义化版本（主.次.修[-预发布.N]）", 路径, m.版本)
	}
	return m, nil
}

// 依赖 返回所有导入条目。
func (m *mod文件) 依赖() []mod条目 {
	var 出 []mod条目
	for _, e := range m.条目 {
		if e.键 == "导入" {
			出 = append(出, e)
		}
	}
	return 出
}

// 导出 返回所有导出条目。
func (m *mod文件) 导出() []mod条目 {
	var 出 []mod条目
	for _, e := range m.条目 {
		if e.键 == "导出" {
			出 = append(出, e)
		}
	}
	return 出
}

// 序列化 把 mod文件 写回文本格式。
func (m *mod文件) 序列化() string {
	var sb strings.Builder
	for _, e := range m.条目 {
		sb.WriteString(e.键 + "：" + e.值 + "\n")
	}
	return sb.String()
}

// cmdMod 是 `serica mod` 子命令。
func cmdMod(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "用法：serica mod <init|show|check|lock|list> [参数]")
		os.Exit(1)
	}
	switch args[0] {
	case "init":
		modInit(args[1:])
	case "show":
		modShow()
	case "check":
		modCheck()
	case "lock":
		modLock()
	case "list":
		modList()
	default:
		fmt.Fprintf(os.Stderr, "未知 mod 子命令：%s（支持 init/show/check/lock/list）\n", args[0])
		os.Exit(1)
	}
}

// modInit 创建 serica.mod。
func modInit(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "用法：serica mod init <模块名>")
		os.Exit(1)
	}
	名字 := args[0]
	// 简单校验：不含路径分隔符
	if strings.ContainsAny(名字, "/\\") {
		fmt.Fprintf(os.Stderr, "模块名不能含路径分隔符：%s\n", 名字)
		os.Exit(1)
	}
	路径 := "serica.mod"
	if _, err := os.Stat(路径); err == nil {
		fmt.Fprintf(os.Stderr, "%s 已存在（先删除再 init）\n", 路径)
		os.Exit(1)
	}
	内容 := "模块：" + 名字 + "\n版本：1.0.0\n"
	if err := os.WriteFile(路径, []byte(内容), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "写 %s 失败：%v\n", 路径, err)
		os.Exit(1)
	}
	fmt.Printf("已创建 %s（模块：%s，版本：1.0.0）\n", 路径, 名字)
}

// modShow 显示当前模块信息。
func modShow() {
	路径 := 找mod文件()
	if 路径 == "" {
		fmt.Fprintln(os.Stderr, "找不到 serica.mod（在模块根目录运行，或 serica mod init <名字>）")
		os.Exit(1)
	}
	m, err := 读mod(路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("模块：%s\n", m.模块名)
	fmt.Printf("版本：%s\n", m.版本)
	for _, e := range m.条目 {
		if e.键 == "描述" {
			fmt.Printf("描述：%s\n", e.值)
		}
	}
	if 依赖 := m.依赖(); len(依赖) > 0 {
		fmt.Printf("依赖（%d）：\n", len(依赖))
		for _, d := range 依赖 {
			fmt.Printf("  %s\n", d.值)
		}
	}
	if 导出 := m.导出(); len(导出) > 0 {
		fmt.Printf("导出（%d）：\n", len(导出))
		for _, x := range 导出 {
			fmt.Printf("  %s\n", x.值)
		}
	}
}

// modCheck 校验 serica.mod 格式。
func modCheck() {
	路径 := 找mod文件()
	if 路径 == "" {
		fmt.Fprintln(os.Stderr, "找不到 serica.mod")
		os.Exit(1)
	}
	m, err := 读mod(路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("OK %s（模块 %s，版本 %s，依赖 %d，导出 %d）\n",
		路径, m.模块名, m.版本, len(m.依赖()), len(m.导出()))
}

// modLock 生成 serica.lock。
func modLock() {
	路径 := 找mod文件()
	if 路径 == "" {
		fmt.Fprintln(os.Stderr, "找不到 serica.mod")
		os.Exit(1)
	}
	m, err := 读mod(路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	锁路径 := strings.Replace(路径, ".mod", ".lock", 1)
	var sb strings.Builder
	sb.WriteString("# serica.lock — 由 `serica mod lock` 生成，不要手改\n")
	sb.WriteString(fmt.Sprintf("模块：%s\n", m.模块名))
	sb.WriteString(fmt.Sprintf("版本：%s\n", m.版本))
	// 排序依赖（稳定输出）
	依赖 := m.依赖()
	sort.Slice(依赖, func(i, j int) bool { return 依赖[i].值 < 依赖[j].值 })
	for _, d := range 依赖 {
		sb.WriteString(fmt.Sprintf("锁定：%s\n", d.值))
	}
	if err := os.WriteFile(锁路径, []byte(sb.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "写 %s 失败：%v\n", 锁路径, err)
		os.Exit(1)
	}
	fmt.Printf("已生成 %s（锁定 %d 个依赖）\n", 锁路径, len(依赖))
}

// modList 列出依赖。
func modList() {
	路径 := 找mod文件()
	if 路径 == "" {
		fmt.Fprintln(os.Stderr, "找不到 serica.mod")
		os.Exit(1)
	}
	m, err := 读mod(路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	依赖 := m.依赖()
	sort.Slice(依赖, func(i, j int) bool { return 依赖[i].值 < 依赖[j].值 })
	for _, d := range 依赖 {
		fmt.Println(d.值)
	}
}

// 找mod文件 从当前目录向上找 serica.mod。
func 找mod文件() string {
	目录, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		候选 := filepath.Join(目录, "serica.mod")
		if _, err := os.Stat(候选); err == nil {
			return 候选
		}
		上级 := filepath.Dir(目录)
		if 上级 == 目录 {
			return ""
		}
		目录 = 上级
	}
}
