package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// cmdSelfhost 自举验证（一.2.1 #4 / 判据 4）：
//   ./serica selfhost --verify
//   用当前编译器构建 compiler/ 全部 Serica 文件。
//   --check 只做词法/语法/名字/类型/语义检查（快，不需要规则段）。
//   --verify 做 llvm-ir 代码生成（需要规则段）。
//
// SC-05 口径（2026-01，判据 3/4 严格化之后）：跳过必须带类别与理由，不再笼统
// 「无规则段」：
//   跳过（数据）     —— 无函数/通用/规则容器段：纯数据/常量/类型声明，无规则段
//                可接受，不计失败（词法/语法/语义已全核对）。
//   跳过（缺规则）   —— 有函数/通用段但没有「规则：」段：函数真实存在却没有
//                规则段断言，计入失败（棘轮 skip_missing_rules 只减不增）。
// 退出码：失败>0 或 跳过（缺规则）>0 → 1（SC-05 目标：跳过缺规则=0 且通过≥550）。
// 注意：无「输出：」段的纯函数定义文件（compiler/ 各层）不产生可运行产物
// （main 无打印语句）→ build llvm-ir 成功但计「跳过（库）」（数据类，不计失败）；
// 有「输出：」段或「规则：」段的文件必须有规则段且 build 成功，否则计失败。

var (
	函数段标记    = regexp.MustCompile(`(?m)^函数[：:〈]`)
	通用段标记    = regexp.MustCompile(`(?m)^通用[：:〈]`)
	规则段标记    = regexp.MustCompile(`(?m)^规则：`)
	输出段标记    = regexp.MustCompile(`(?m)^输出[：:]`)
)

// 含错误码 诊断文本里是否出现 E1–E5 前缀的错误码（兜底：部分层诊断格式不含行列，
// regex 主判据可能漏判——SC-05 红探针发现，2026-01）。
func 含错误码(文本 string) bool {
	return regexp.MustCompile(`E[1-5]\d{3}`).MatchString(文本)
}

// 分类单个 compiler 文件：data=无函数容器段（纯数据/常量/类型声明）；
// func=有 函数：/通用： 段（可能再分 有规则/无规则，在循环里用 规则段标记 细化）。
func 分类文件(文件 string) 分类 {
	内容, 错 := os.ReadFile(文件)
	if 错 != nil {
		return 数据
	}
	if 函数段标记.Match(内容) || 通用段标记.Match(内容) {
		return 函数段
	}
	return 数据
}

type 分类 int

const (
	数据 分类 = iota
	函数段
)

// 检查错误码集：出现即该文件「有问题」（E1xxx 词法/E2xxx 语法/E3xxx 名字/类型/语义）。
var 检查错误码 = regexp.MustCompile(`E[123]\d{3}`)

func cmdSelfhost(args []string) {
	验证 := false
	只检查 := false
	源目录 := "compiler"
	上限 := -1 // -1 = 全量
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--verify":
			验证 = true
		case "--check":
			只检查 = true
		case "--src":
			if i+1 < len(args) {
				源目录 = args[i+1]
				i++
			}
		case "--limit":
			if i+1 < len(args) {
				var 值 int
				fmt.Sscanf(args[i+1], "%d", &值)
				上限 = 值
				i++
			}
		}
	}
	if !验证 && !只检查 {
		fmt.Fprintf(os.Stderr, "用法：serica selfhost --verify | --check [--src <目录>] [--limit N]\n")
		fmt.Fprintln(os.Stderr, "  --verify  当前编译器对 compiler/ 全部文件做代码生成（build llvm-ir）")
		fmt.Fprintln(os.Stderr, "  --check   仅词法/语法/名字/类型/语义检查")
		os.Exit(2)
	}

	文件列表, 错 := filepath.Glob(filepath.Join(源目录, "*", "*.serica"))
	if 错 != nil || len(文件列表) == 0 {
		// 平铺目录（红探针等 --src 临时目录）：文件直接在源目录下
		平铺, 错2 := filepath.Glob(filepath.Join(源目录, "*.serica"))
		if 错 == nil && 错2 == nil && len(平铺) > 0 {
			文件列表 = 平铺
		}
	}
	if len(文件列表) == 0 {
		fmt.Fprintf(os.Stderr, "selfhost: 找不到 %s 下的 .serica 文件\n", 源目录)
		os.Exit(1)
	}
	if 上限 >= 0 && len(文件列表) > 上限 {
		文件列表 = 文件列表[:上限]
	}

	通过 := 0
	跳过数据 := 0
	跳过库 := 0
	跳过缺规则 := 0
	失败 := 0
	for _, 文件 := range 文件列表 {
		内容, _ := os.ReadFile(文件)
		类别 := 分类文件(文件)
		有输出 := 输出段标记.Match(内容)
		命令 := exec.Command(os.Args[0], "check", 文件)
		输出, _ := 命令.CombinedOutput()
		输出文本 := strings.TrimSpace(string(输出))
		if 检查错误码.MatchString(输出文本) || 含错误码(输出文本) {
			失败++
			fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", 文件, 输出文本)
			continue
		}
		// check 全过：
		if 类别 == 数据 {
			// 词法/语法/名字/类型/语义全过，且无函数/通用容器段
			// → 纯数据/常量/类型声明文件：无规则段可接受（SC-05 卡①）。
			跳过数据++
			通过++
			continue
		}
		// 有函数/通用段：--verify 必须能生成代码。
		if 只检查 {
			通过++
			continue
		}
		构建命令 := exec.Command(os.Args[0], "build", 文件, "--target", "llvm-ir", "-o", filepath.Join(os.TempDir(), "selfhost.ll"))
		构建输出, 构建错 := 构建命令.CombinedOutput()
		if 构建错 != nil {
			if strings.Contains(string(构建输出), "没有规则函数") {
				if 有输出 {
					// 有函数也有输出但没有规则段：规则缺失 → 计入失败（SC-05 卡③ 目标 0，棘轮）。
					跳过缺规则++
					失败++
					fmt.Fprintf(os.Stderr, "  ✗ %s: 有函数/输出但无「规则：」段 → 跳过（缺规则），计入失败\n", 文件)
					continue
				}
				// 纯函数定义文件（无输出段）：库式模块，产物不可运行但可接受。
				跳过库++
				通过++
				continue
			}
			失败++
			fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", 文件, strings.TrimSpace(string(构建输出)))
			continue
		}
		// build 成功：
		通过++
	}

	总数 := len(文件列表)
	// SC-05 口径：跳过（数据）/跳过（库）计入通过（check 全过，无规则段可接受）；
	// 跳过（缺规则）独立计数并计失败；通过 = 总数 - 库 - 缺规则 - 真实失败。
	真实失败 := 失败 - 跳过缺规则
	通过 = 总数 - 跳过库 - 跳过缺规则 - 真实失败
	fmt.Printf("selfhost: %d 通过 / 跳过（数据）%d / 跳过（库）%d / 跳过（缺规则）%d / %d 失败，共 %d 个文件\n",
		通过, 跳过数据, 跳过库, 跳过缺规则, 失败, 总数)
	if 失败 > 0 || 跳过缺规则 > 0 {
		os.Exit(1)
	}
	fmt.Println("selfhost: OK")
}
