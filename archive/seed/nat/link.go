// 汇编运行时（判据 3 零外部工具链）：把运行时 C 源码用 cc -O1 -c 编成 runtime.o，
// 与程序 .s 编出的 .o 一起链接。cc 只当汇编器/编译器用——运行时源码是 C 文本，
// 不是 Serica 的外部编译器依赖（D-0043 裁决，见 spec/决策/D-0043.md）。
package nat

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// 运行时C 是链接进产物的 C 运行时源码（错误标志/打印/帧栈/ARC 对齐）。
// 用 //go:embed 内嵌进二进制（运行时不依赖文件位置）。
//go:embed runtime_txt
var 运行时C内嵌 []byte

// 运行时C 返回内嵌的运行时源码。
func 运行时C() ([]byte, error) { return 运行时C内嵌, nil }

// 链接产物 把汇编 源码 与 C 运行时链接成可执行文件。
// 目标 x86_64/arm64 在本机链接；链接失败返回错（调用方报环境边界）。
func LinkBinary(src, out, target string) error {
	运行时, err := 运行时C()
	if err != nil {
		return err
	}
	临时, err := os.MkdirTemp("", "serica-nat-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(临时)
	cc, err := exec.LookPath("cc")
	if err != nil {
		return fmt.Errorf("找不到 cc（链接需要 C 汇编器）：%v", err)
	}
	汇编路径 := filepath.Join(临时, "prog.s")
	运行时路径 := filepath.Join(临时, "runtime.c")
	汇编O := filepath.Join(临时, "prog.o")
	运行时O := filepath.Join(临时, "runtime.o")
	if err := os.WriteFile(汇编路径, []byte(src), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(运行时路径, 运行时, 0o644); err != nil {
		return err
	}
	// 汇编 → 目标代码。（macOS：-no-pie 无效，Mach-O 恒为 PIC）
	汇编 := exec.Command(cc, "-O1", "-c", 汇编路径, "-o", 汇编O)
	汇编.Stderr = os.Stderr
	if err := 汇编.Run(); err != nil {
		return fmt.Errorf("汇编失败：%v", err)
	}
	// C 运行时 → 目标代码（-x c 强制按 C 处理；-c 只编译不链接）。
	编C := exec.Command(cc, "-O1", "-x", "c", "-c", 运行时路径, "-o", 运行时O)
	编C.Stderr = os.Stderr
	if err := 编C.Run(); err != nil {
		return fmt.Errorf("编运行时失败：%v", err)
	}
	// 链接。
	链 := exec.Command(cc, 汇编O, 运行时O, "-o", out)
	链.Stderr = os.Stderr
	if err := 链.Run(); err != nil {
		return fmt.Errorf("链接失败：%v", err)
	}
	return nil
}
