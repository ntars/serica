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
	"strings"
)

// 运行时C 是链接进产物的 C 运行时源码（错误标志/打印/帧栈/ARC 对齐）。
// 用 //go:embed 内嵌进二进制（运行时不依赖文件位置）。
//go:embed runtime_txt
var 运行时C内嵌 []byte

// 运行时C 返回内嵌的运行时源码。
func 运行时C() ([]byte, error) { return 运行时C内嵌, nil }

// 生成文本注册表 把文本文表渲染成 C：静态字符串数组 + rt_text_lit(索引) 返回指针。
// 判据3 文本堆：Mach-O 拒绝 ADRP 到数据段，文本字面量改运行时表（rt_text_lit 按索引
// 返回 C 静态字符串指针，无需 malloc 堆、无 ADRP 依赖）。
func 生成文本注册表(表 []string) string {
	// C 二维字符数组最内层维度不能省略，用固定列宽（最大长度+1）。
	最大 := 1
	for _, t := range 表 {
		if len(t) >= 最大 {
			最大 = len(t)
		}
	}
	最大++ // 含结尾 NUL
	var b strings.Builder
	b.WriteString("\n/* 文本字面量注册表（判据3 文本堆 ABI）。 */\n")
	b.WriteString(fmt.Sprintf("static const char rt_txt_表[%d][%d] = {\n", len(表), 最大))
	for _, t := range 表 {
		b.WriteString(fmt.Sprintf("\t%s,\n", C字符串(t)))
	}
	b.WriteString("};\n")
	b.WriteString(fmt.Sprintf("static char rt_lit_empty[1] = {0};\nconst char *rt_text_lit(int i) { if (i < 0 || i >= %d) return rt_lit_empty; return rt_txt_表[i]; }\n", len(表)))
	return b.String()
}

// C字符串 把 Go 字符串渲染成 C 字符串字面量（逐字节：ASCII 打印符直接，其余 \x转义）。
func C字符串(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		by := s[i]
		switch {
		case by == '"':
			b.WriteString(`\"`)
		case by == '\\':
			b.WriteString(`\\`)
		case by == '\n':
			b.WriteString(`\n`)
		case by == '\t':
			b.WriteString(`\t`)
		case by == '\r':
			b.WriteString(`\r`)
		case by < 0x20 || by > 0x7e:
			b.WriteString(fmt.Sprintf(`\x%02x`, by))
		default:
			b.WriteByte(by)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// 链接产物 把汇编 源码 与 C 运行时链接成可执行文件。
// 目标 x86_64/arm64 在本机链接；链接失败返回错（调用方报环境边界）。
// 文本文表 是文本字面量表（判据3 文本堆：运行时注册表 rt_text_lit 按索引返回指针）。
func LinkBinary(源码, 输出, 目标 string, 文本文表 []string) error {
	运行时, err := 运行时C()
	if err != nil {
		return err
	}
	// 追加文本注册表（rt_text_lit 按索引返回指针 + 文本数组）。
	if len(文本文表) > 0 {
		运行时 = append(运行时, []byte(生成文本注册表(文本文表))...)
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
	if err := os.WriteFile(汇编路径, []byte(源码), 0o644); err != nil {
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
	编C := exec.Command(cc, "-O0", "-x", "c", "-c", 运行时路径, "-o", 运行时O)
	编C.Stderr = os.Stderr
	if err := 编C.Run(); err != nil {
		return fmt.Errorf("编运行时失败：%v", err)
	}
	// 链接。
	链 := exec.Command(cc, 汇编O, 运行时O, "-o", 输出)
	链.Stderr = os.Stderr
	if err := 链.Run(); err != nil {
		return fmt.Errorf("链接失败：%v", err)
	}
	return nil
}
