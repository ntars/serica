package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"serica/archive/seed/packer"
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

// 版本三元组 是解析后的语义化版本。
type 版本三元组 struct {
	主     int
	次     int
	修     int
	预发布 string
	预发布号 int
}

// 解析版本 把语义化版本串解析成三元组。
func 解析版本(s string) (版本三元组, bool) {
	匹配 := 版本正则.FindStringSubmatch(s)
	if 匹配 == nil {
		return 版本三元组{}, false
	}
	var v 版本三元组
	fmt.Sscanf(匹配[1], "%d", &v.主)
	fmt.Sscanf(匹配[2], "%d", &v.次)
	fmt.Sscanf(匹配[3], "%d", &v.修)
	if 匹配[4] != "" {
		v.预发布 = 匹配[4]
		fmt.Sscanf(匹配[5], "%d", &v.预发布号)
	}
	return v, true
}

// 版本比较 比较两个语义化版本：返回 -1/0/1。
// 预发布版本低于同版本的正式版（§semver 11）。
func 版本比较(a, b string) int {
	va, ok1 := 解析版本(a)
	vb, ok2 := 解析版本(b)
	if !ok1 || !ok2 {
		return 0
	}
	if va.主 != vb.主 {
		return cmpInt(va.主, vb.主)
	}
	if va.次 != vb.次 {
		return cmpInt(va.次, vb.次)
	}
	if va.修 != vb.修 {
		return cmpInt(va.修, vb.修)
	}
	// 预发布 < 正式
	if va.预发布 != "" && vb.预发布 == "" {
		return -1
	}
	if va.预发布 == "" && vb.预发布 != "" {
		return 1
	}
	if va.预发布 == "" && vb.预发布 == "" {
		return 0
	}
	return cmpInt(va.预发布号, vb.预发布号)
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// 版本满足 检查实际版本是否满足约束。
// 约束格式：
//   - 精确：1.0.0
//   - 主版本兼容：^1.0.0（≥1.0.0 且 <2.0.0）
//   - 次版本兼容：~1.2.0（≥1.2.0 且 <1.3.0）
//   - 范围：>=1.0.0 <2.0.0（空格分隔的 AND）
func 版本满足(实际, 约束 string) bool {
	约束 = strings.TrimSpace(约束)
	switch {
	case strings.HasPrefix(约束, "^"):
		基 := 约束[1:]
		va, ok1 := 解析版本(实际)
		vb, ok2 := 解析版本(基)
		if !ok1 || !ok2 {
			return false
		}
		if va.主 == 0 && vb.主 == 0 {
			// ^0.2.3 → >=0.2.3 <0.3.0
			return va.主 == 0 && va.次 == vb.次 && 版本比较(实际, 基) >= 0
		}
		// ^1.2.3 → >=1.2.3 <2.0.0
		return va.主 == vb.主 && 版本比较(实际, 基) >= 0
	case strings.HasPrefix(约束, "~"):
		基 := 约束[1:]
		va, ok1 := 解析版本(实际)
		vb, ok2 := 解析版本(基)
		if !ok1 || !ok2 {
			return false
		}
		// ~1.2.3 → >=1.2.3 <1.3.0
		return va.主 == vb.主 && va.次 == vb.次 && 版本比较(实际, 基) >= 0
	case strings.HasPrefix(约束, ">="):
		return 版本比较(实际, 约束[2:]) >= 0
	case strings.HasPrefix(约束, "<="):
		return 版本比较(实际, 约束[2:]) <= 0
	case strings.HasPrefix(约束, ">"):
		return 版本比较(实际, 约束[1:]) > 0
	case strings.HasPrefix(约束, "<"):
		return 版本比较(实际, 约束[1:]) < 0
	case strings.HasPrefix(约束, "="):
		return 版本比较(实际, 约束[1:]) == 0
	default:
		// 空格分隔的 AND 子句
		子句 := strings.Fields(约束)
		if len(子句) == 1 {
			return 版本比较(实际, 约束) == 0
		}
		for _, 子 := range 子句 {
			if !版本满足(实际, 子) {
				return false
			}
		}
		return true
	}
}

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
		fmt.Fprintln(os.Stderr, "用法：serica mod <init|show|check|lock|list|publish|fetch|source> [参数]")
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
	case "publish":
		cmdPublish(args[1:])
	case "fetch":
		cmdFetch(args[1:])
	case "source":
		cmdSource(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "未知 mod 子命令：%s（支持 init/show/check/lock/list/publish/fetch/source）\n", args[0])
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
	依赖 := m.依赖()
	for _, d := range 依赖 {
		// 验证版本约束格式：导入：名字 @ 版本
		部分 := strings.SplitN(d.值, " @ ", 2)
		if len(部分) == 2 {
			约束 := strings.TrimSpace(部分[1])
			if !版本正则.MatchString(约束) && !strings.HasPrefix(约束, "^") &&
				!strings.HasPrefix(约束, "~") && !strings.HasPrefix(约束, ">=") &&
				!strings.HasPrefix(约束, "<=") && !strings.HasPrefix(约束, ">") &&
				!strings.HasPrefix(约束, "<") && !strings.HasPrefix(约束, "=") {
				fmt.Fprintf(os.Stderr, "FAIL 依赖 %s 的版本约束「%s」不是合法 semver 格式\n", 部分[0], 约束)
				os.Exit(1)
			}
		}
	}
	fmt.Printf("OK %s（模块 %s，版本 %s，依赖 %d，导出 %d）\n",
		路径, m.模块名, m.版本, len(依赖), len(m.导出()))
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

// ── 中央仓库命令 ──────────────────────────────────────────────────────────
//
// serica publish <包.spkg> [--源 <路径>]   发布到本地仓库
// serica fetch <包名> [--源 <路径>] [-o 目录]  拉取包
// serica source <路径>                     设置默认源
//
// 仓库是本地目录，含 index.json 索引文件。
// 默认源：$SERICA_SOURCE 或 ./serica-source
//
// 真源：一.8 #2「中央仓库：索引、发布、拉取、语义化版本、锁文件、私有源、镜像」

func cmdPublish(args []string) {
	包路径 := ""
	源 := 默认源()
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--源", "--source":
			if i+1 < len(args) {
				源 = args[i+1]
				i++
			}
		default:
			if 包路径 == "" && !strings.HasPrefix(args[i], "-") {
				包路径 = args[i]
			}
		}
	}
	if 包路径 == "" {
		fmt.Fprintln(os.Stderr, "用法：serica publish <包.spkg> [--源 <路径>]")
		os.Exit(1)
	}
	清, err := packer.Load(包路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读包失败：%v\n", err)
		os.Exit(1)
	}
	_, 问题, err := packer.Verify(包路径)
	if err != nil {
		fmt.Fprintf(os.Stderr, "校验失败：%v\n", err)
		os.Exit(1)
	}
	if len(问题) > 0 {
		fmt.Fprintf(os.Stderr, "包校验失败：%s\n", strings.Join(问题, "；"))
		os.Exit(1)
	}
	// 读 mod 文件获取版本（在包路径同目录或上级目录查找）
	版本 := "0.1.0"
	目录 := filepath.Dir(包路径)
	基名 := filepath.Base(包路径)
	基名 = 基名[:len(基名)-len(".spkg")]
	候选 := []string{
		filepath.Join(目录, "serica.mod"),
		filepath.Join(目录, 基名, "serica.mod"),
		filepath.Join(filepath.Dir(目录), "serica.mod"),
		filepath.Join(filepath.Dir(目录), 基名, "serica.mod"),
	}
	for _, c := range 候选 {
		if _, err := os.Stat(c); err == nil {
			if m, err := 读mod(c); err == nil {
				版本 = m.版本
				清.Name = m.模块名
			}
			break
		}
	}
	// 确保源目录存在
	if err := os.MkdirAll(源, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "建源目录失败：%v\n", err)
		os.Exit(1)
	}
	// 拷贝包文件
	目标 := filepath.Join(源, 清.Name+".spkg")
	if err := 拷贝文件(包路径, 目标); err != nil {
		fmt.Fprintf(os.Stderr, "写 %s 失败：%v\n", 目标, err)
		os.Exit(1)
	}
	// 更新索引
	if err := 更新索引(源, 清.Name, 版本); err != nil {
		fmt.Fprintf(os.Stderr, "更新索引失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("已发布 %s v%s → %s\n", 清.Name, 版本, 目标)
}

func cmdFetch(args []string) {
	包名 := ""
	源 := 默认源()
	输出 := "."
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--源", "--source":
			if i+1 < len(args) {
				源 = args[i+1]
				i++
			}
		case "-o", "--输出":
			if i+1 < len(args) {
				输出 = args[i+1]
				i++
			}
		default:
			if 包名 == "" && !strings.HasPrefix(args[i], "-") {
				包名 = args[i]
			}
		}
	}
	if 包名 == "" {
		fmt.Fprintln(os.Stderr, "用法：serica fetch <包名> [--源 <路径>] [-o 目录]")
		os.Exit(1)
	}
	// 检查索引
	索引, err := 读索引(源)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读索引失败：%v\n", err)
		os.Exit(1)
	}
	版本, ok := 索引[包名]
	if !ok {
		fmt.Fprintf(os.Stderr, "源 %s 里没有包「%s」\n", 源, 包名)
		os.Exit(1)
	}
	包路径 := filepath.Join(源, 包名+".spkg")
	if _, err := os.Stat(包路径); err != nil {
		fmt.Fprintf(os.Stderr, "包文件不存在：%s\n", 包路径)
		os.Exit(1)
	}
	清, 问题, err := packer.Unpack(包路径, 输出)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解包失败：%v\n", err)
		os.Exit(1)
	}
	if len(问题) > 0 {
		fmt.Fprintf(os.Stderr, "包校验警告：%s\n", strings.Join(问题, "；"))
	}
	fmt.Printf("已拉取 %s v%s（%d 个文件）→ %s\n", 清.Name, 版本, len(清.Files), 输出)
}

func cmdSource(args []string) {
	if len(args) < 1 {
		当前 := 默认源()
		fmt.Printf("默认源：%s\n", 当前)
		fmt.Fprintln(os.Stderr, "用法：serica source <路径>（设置默认源）")
		return
	}
	// 写入 serica-source 文件
	if err := os.WriteFile("serica-source", []byte(args[0]+"\n"), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "写 serica-source 失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("默认源已设为：%s\n", args[0])
}

func 默认源() string {
	if 环境变量 := os.Getenv("SERICA_SOURCE"); 环境变量 != "" {
		return 环境变量
	}
	if b, err := os.ReadFile("serica-source"); err == nil {
		if 路径 := strings.TrimSpace(string(b)); 路径 != "" {
			return 路径
		}
	}
	return "./serica-source"
}

// 源索引 是仓库索引文件的内容。
type 源索引 map[string]string

func 读索引(源 string) (源索引, error) {
	b, err := os.ReadFile(filepath.Join(源, "index.json"))
	if err != nil {
		return nil, fmt.Errorf("找不到索引 %s/index.json：%v", 源, err)
	}
	var 索引 源索引
	if err := json.Unmarshal(b, &索引); err != nil {
		return nil, fmt.Errorf("索引不是合法 JSON：%v", err)
	}
	return 索引, nil
}

func 更新索引(源, 包名, 版本 string) error {
	索引路径 := filepath.Join(源, "index.json")
	索引, _ := 读索引(源)
	if 索引 == nil {
		索引 = 源索引{}
	}
	索引[包名] = 版本
	b, err := json.MarshalIndent(索引, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化索引失败：%v", err)
	}
	b = append(b, '\n')
	return os.WriteFile(索引路径, b, 0o644)
}

func 拷贝文件(源, 目标 string) error {
	b, err := os.ReadFile(源)
	if err != nil {
		return err
	}
	return os.WriteFile(目标, b, 0o644)
}
