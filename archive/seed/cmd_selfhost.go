package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// cmdSelfhost 自举验证（一.2.1 #4 / 判据 4）：
//   ./serica selfhost --verify
//   用当前编译器构建 compiler/ 全部 Serica 文件。
//   --check 只做词法/语法/名字/类型/语义检查（快，不需要规则段）。
//   --verify 做 llvm-ir 代码生成（需要规则段）。
func cmdSelfhost(args []string) {
	验证 := false
	只检查 := false
	源目录 := "compiler"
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
		}
	}
	if !验证 && !只检查 {
		fmt.Fprintf(os.Stderr, "用法：serica selfhost --verify | --check [--src <目录>]\n")
		fmt.Fprintln(os.Stderr, "  --verify  当前编译器对 compiler/ 全部文件做代码生成")
		fmt.Fprintln(os.Stderr, "  --check   仅词法/语法/名字/类型/语义检查")
		os.Exit(2)
	}

	文件列表, 错 := filepath.Glob(filepath.Join(源目录, "*", "*.serica"))
	if 错 != nil || len(文件列表) == 0 {
		fmt.Fprintf(os.Stderr, "selfhost: 找不到 %s 下的 .serica 文件\n", 源目录)
		os.Exit(1)
	}

	通过 := 0
	跳过 := 0
	失败 := 0
	for _, 文件 := range 文件列表 {
		if 只检查 {
			命令 := exec.Command(os.Args[0], "check", 文件)
			输出, 错 := 命令.CombinedOutput()
			if 错 != nil {
				fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", 文件, strings.TrimSpace(string(输出)))
				失败++
			} else {
				通过++
			}
			continue
		}
		// --verify：先 check，再尝试 build
		检查命令 := exec.Command(os.Args[0], "check", 文件)
		检查输出, 检查错 := 检查命令.CombinedOutput()
		if 检查错 != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", 文件, strings.TrimSpace(string(检查输出)))
			失败++
			continue
		}
		// check 通过，尝试代码生成
		构建命令 := exec.Command(os.Args[0], "build", 文件, "--target", "llvm-ir", "-o", filepath.Join(os.TempDir(), "selfhost.ll"))
		构建输出, 构建错 := 构建命令.CombinedOutput()
		if 构建错 != nil {
			输出文本 := strings.TrimSpace(string(构建输出))
			if strings.Contains(输出文本, "没有规则函数") {
				// 骨架文件无规则段 → 跳过（不算失败）
				跳过++
				continue
			}
			fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", 文件, 输出文本)
			失败++
			continue
		}
		通过++
	}

	总数 := 通过 + 跳过 + 失败
	fmt.Printf("selfhost: %d 通过 / %d 跳过（无规则段）/ %d 失败，共 %d 个文件\n", 通过, 跳过, 失败, 总数)
	if 失败 > 0 {
		os.Exit(1)
	}
	fmt.Println("selfhost: OK")
}
