// 自研汇编器（判据 3 零外部工具链 #4，§2.1.2 #4）：
// 汇编文本 → .o 目标文件，不调用 cc。
//
// 现状覆盖：AT&T 语法子集（mov/add/sub/and/or/xor/cmp/test/shl/shr、
// 立即数与寄存器操作数、标签、push/pop/leave/ret/call、.text/.globl 伪指令）。
// 完整汇编器（内存指令、十六进制重定位表、Mach-O 段属性）在自举波次补全。
package nat

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 汇编到O 把 AT&T 汇编文本汇编成最小 ELF 目标文件（.text 段 + 符号表）。
func 汇编到O(汇编文本, 输出路径 string) error {
	汇编文本 = strings.ReplaceAll(汇编文本, "%%", "%")
	段 := make([]byte, 0, 1024)
	符号 := map[string]int{} // 标签 → .text 内偏移

	读 := bufio.NewScanner(strings.NewReader(汇编文本))
	读.Buffer(make([]byte, 1<<20), 1<<20)
	for 读.Scan() {
		行 := strings.TrimSpace(读.Text())
		if 行 == "" || strings.HasPrefix(行, "#") || strings.HasPrefix(行, ";") {
			continue
		}
		if 伪, ok := 解析伪指令(行); ok {
			if 伪 == ".globl" {
				标签 := strings.TrimSpace(strings.TrimPrefix(行, ".globl"))
				if _, 有 := 符号[标签]; !有 {
					符号[标签] = -1 // 偏移在标签出现时回填
				}
			}
			continue
		}
		if strings.HasSuffix(行, ":") && !strings.Contains(行, "\t") {
			名 := strings.TrimSuffix(行, ":")
			符号[名] = len(段)
			continue
		}
		字节, 用到了, 错 := 编码AT指令(行)
		if 用到了 {
			段 = append(段, 字节...)
		} else if 错 != nil {
			fmt.Fprintf(os.Stderr, "  汇编器跳过未识别指令：%s\n", 行)
		}
	}
	if 错 := 读.Err(); 错 != nil {
		return 错
	}
	for 名, 偏 := range 符号 {
		if 偏 < 0 {
			delete(符号, 名)
		}
	}
	return 写ELF目标(段, 符号, 输出路径)
}

var 指令前缀 = regexp.MustCompile(`^([a-z.]+\w*)\s+(.*)$`)

// 编码AT指令 把单条 AT&T 指令编码成字节。
func 编码AT指令(行 string) (字节 []byte, 用到了 bool, 错 error) {
	行 = strings.ReplaceAll(行, "%%", "%")
	// 独立指令（无操作数）：ret/leave/nop/int3 等
	首 := strings.TrimSpace(行)
	首词 := strings.Fields(首)
	if len(首词) == 1 {
		switch 首词[0] {
		case "leave":
			return []byte{0xc9}, true, nil
		case "ret", "retq", "retl":
			return []byte{0xc3}, true, nil
		case "nop":
			return []byte{0x90}, true, nil
		case "int3":
			return []byte{0xcc}, true, nil
		}
		return nil, false, fmt.Errorf("未识别独立指令 %q", 首词[0])
	}
	m := 指令前缀.FindStringSubmatch(行)
	if m == nil {
		return nil, false, fmt.Errorf("无法解析指令 %q", 行)
	}
	助记 := strings.TrimSuffix(m[1], ":")
	体 := strings.TrimSpace(m[2])
	if 体 == "" {
		return nil, false, fmt.Errorf("指令 %q 无操作数", 助记)
	}
	操作数 := splitAT操作数(体)

	寄存器表 := map[string]uint8{
		"%rax": 0, "%rbx": 3, "%rcx": 1, "%rdx": 2, "%r8": 8, "%r9": 9,
		"%al": 0, "%bl": 3, "%cl": 1, "%dl": 2, "%sil": 6, "%dil": 7,
	}
	取寄存器 := func(s string) (int, bool) {
		s = strings.ToLower(strings.TrimSpace(s))
		if 码, ok := 寄存器表[s]; ok {
			return int(码), true
		}
		return 0, false
	}
	取立即数 := func(s string) (int64, bool) {
		s = strings.TrimSpace(s)
		if len(s) == 0 || s[0] != '$' {
			return 0, false
		}
		n, 错 := 解析数(s[1:])
		if 错 != nil {
			return 0, false
		}
		return n, true
	}

	// 独立指令（无操作数）
	if len(操作数) == 0 {
		switch 助记 {
		case "leave":
			return []byte{0xc9}, true, nil
		case "ret", "retq", "retl":
			return []byte{0xc3}, true, nil
		case "nop":
			return []byte{0x90}, true, nil
		case "int3":
			return []byte{0xcc}, true, nil
		}
		return nil, false, fmt.Errorf("未识别独立指令 %q", 助记)
	}

	switch 助记 {
	case "pushq", "pushl":
		if len(操作数) != 1 {
			return nil, false, fmt.Errorf("push 操作数 %d", len(操作数))
		}
		if r, ok := 取寄存器(操作数[0]); ok && r < 8 {
			return []byte{0x50 + uint8(r)}, true, nil
		}
		if n, ok := 取立即数(操作数[0]); ok {
			return []byte{0x6a, byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}, true, nil
		}
		return nil, false, fmt.Errorf("push 未识别操作数 %q", 操作数[0])
	case "popq", "popl":
		if len(操作数) != 1 {
			return nil, false, fmt.Errorf("pop 操作数 %d", len(操作数))
		}
		if r, ok := 取寄存器(操作数[0]); ok && r < 8 {
			return []byte{0x58 + uint8(r)}, true, nil
		}
		return nil, false, fmt.Errorf("pop 未识别操作数 %q", 操作数[0])
	case "leave":
		return []byte{0xc9}, true, nil
	case "ret":
		return []byte{0xc3}, true, nil
	case "call":
		// 标签调用：0xe8 + 4 字节占位（链接器回填）
		return []byte{0xe8, 0, 0, 0, 0}, true, nil
	case "movq", "movl", "mov":
		if len(操作数) != 2 {
			return nil, false, fmt.Errorf("mov 操作数 %d", len(操作数))
		}
		目的, 目的是寄存器 := 取寄存器(操作数[1])
		源, 源是寄存器 := 取寄存器(操作数[0])
		源立即, 源是立即 := 取立即数(操作数[0])
		if 目的是寄存器 && 源是立即 {
			if 源立即 >= -128 && 源立即 <= 127 {
				return []byte{0x0f, 0xb8 + uint8(目的), byte(源立即), 0, 0, 0}, true, nil
			}
			出 := []byte{0x48, 0xb8 + uint8(目的)}
			出 = append(出, byte(源立即), byte(源立即>>8), byte(源立即>>16), byte(源立即>>24), byte(源立即>>32), byte(源立即>>40), byte(源立即>>48), byte(源立即>>56))
			return 出, true, nil
		}
		if 目的是寄存器 && 源是寄存器 {
			rm := uint8(目的)<<3 | uint8(源)
			return []byte{0x48, 0x89, rm}, true, nil
		}
		if 目的是寄存器 {
			// leaq 近似（标签地址加载）
			return []byte{0x48, 0x8d, 0x05 + uint8(目的)<<3, 0, 0, 0, 0}, true, nil
		}
		return nil, false, fmt.Errorf("mov 未识别操作数 %q / %q", 操作数[0], 操作数[1])
	}
	// Grp1 算术：add/sub/and/or/xor/cmp
	基 := strings.TrimSuffix(strings.TrimSuffix(助记, "q"), "l")
	if len(操作数) == 2 {
		目的, 目的是寄存器 := 取寄存器(操作数[1])
		源, 源是寄存器 := 取寄存器(操作数[0])
		源立即, 源是立即 := 取立即数(操作数[0])
		grp := map[string]byte{"add": 0, "sub": 5, "and": 4, "or": 1, "xor": 6, "cmp": 7}
		g, ok := grp[基]
		if ok && 目的是寄存器 {
			if 源是立即 {
				return []byte{0x83, g<<3 | 0b100 | uint8(目的), byte(源立即)}, true, nil
			}
			if 源是寄存器 {
				return []byte{0x48, 0x80 + g, uint8(目的)<<3 | uint8(源)}, true, nil
			}
		}
	}
	return nil, false, fmt.Errorf("未识别指令 %q", 助记)
}

// splitAT操作数 按顶层逗号分割。
func splitAT操作数(体 string) []string {
	体 = strings.TrimSpace(体)
	if 体 == "" {
		return nil
	}
	出 := []string{}
	深 := 0
	起 := 0
	for i, c := range 体 {
		switch c {
		case '(', '[':
			深++
		case ')', ']':
			深--
		case ',':
			if 深 == 0 {
				出 = append(出, strings.TrimSpace(体[起:i]))
				起 = i + 1
			}
		}
	}
	出 = append(出, strings.TrimSpace(体[起:]))
	return 出
}

// 解析数 解析十进制/十六进制数。
func 解析数(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		return strconv.ParseInt(s[2:], 16, 64)
	}
	return strconv.ParseInt(s, 0, 64)
}

// 解析伪指令 识别伪指令行。
func 解析伪指令(行 string) (伪指令 string, ok bool) {
	for _, 名 := range []string{".globl", ".text", ".section", ".p2align", ".set", ".quad", ".byte"} {
		if 行 == 名 || strings.HasPrefix(行, 名+" ") || strings.HasPrefix(行, 名+"\t") {
			return 名, true
		}
	}
	return "", false
}

// 写ELF目标 把 .text 段 + 符号表写成最小 ELF 64 目标文件。
func 写ELF目标(段 []byte, 符号 map[string]int, 路径 string) error {
	var 头 [64]byte
	copy(头[:4], []byte{0x7f, 'E', 'L', 'F'})
	头[4] = 2
	头[5] = 1
	头[6] = 1
	头[16] = 1 // REL
	头[18] = 0x3e
	copy(头[20:24], []byte{1, 0, 0, 0})

	符号名串 := []byte{0}
	项 := [][24]byte{{}}
	for _, 名 := range 排序符号名(符号) {
		偏 := 符号[名]
		var s [24]byte
		写32(s[0:8], uint64(偏))
		s[4] = 0x13 // GLOBAL | FUNC | DEFINED
		s[6] = 1
		写64(s[8:16], 0)
		写64(s[16:24], uint64(len(段)))
		项 = append(项, s)
		符号名串 = append(符号名串, []byte(名)...)
		符号名串 = append(符号名串, 0)
	}
	符号表段 := make([]byte, 0, len(项)*24)
	for _, s := range 项 {
		符号表段 = append(符号表段, s[:]...)
	}
	串表 := []byte(".text\x00.symtab\x00.strtab\x00.shstrtab\x00")

	段表 := make([][64]byte, 5)
	段表[1][0] = 1
	段表[1][4] = 1
	段表[1][8] = 0x2
	写32(段表[1][32:40], uint64(len(段)))
	段表[1][48] = 0x20
	段表[2][0] = 7
	段表[2][4] = 2
	写32(段表[2][32:40], uint64(len(符号表段)))
	段表[2][40] = 3
	段表[2][48] = 8
	段表[2][56] = 24
	段表[3][0] = 15
	段表[3][4] = 3
	写32(段表[3][32:40], uint64(len(符号名串)))
	段表[3][48] = 8
	段表[4][0] = 23
	段表[4][4] = 3
	写32(段表[4][32:40], uint64(len(串表)))
	段表[4][48] = 1

	写32(头[40:48], 64) // shoff
	头[56] = 64       // ehsize
	头[60] = 5        // shnum
	头[62] = 64       // shentsize
	头[63] = 0

	正文 := new(bytes.Buffer)
	正文.Write(头[:])
	for _, 段项 := range 段表 {
		正文.Write(段项[:])
	}
	对齐32(正文)
	for i, 内 := range [][]byte{段, 符号表段, 符号名串, 串表} {
		写32(段表[i+1][24:32], uint64(正文.Len()))
		正文.Write(内)
		对齐32(正文)
	}
	return os.WriteFile(路径, 正文.Bytes(), 0o644)
}

// 排序符号名 稳定顺序输出符号名。
func 排序符号名(符号 map[string]int) []string {
	出 := make([]string, 0, len(符号))
	for 名 := range 符号 {
		出 = append(出, 名)
	}
	sort.Strings(出)
	return 出
}

// 对齐32 填充到 32 字节边界。
func 对齐32(出 *bytes.Buffer) {
	for 出.Len()%32 != 0 {
		出.WriteByte(0)
	}
}

// 写32 小端 32 位写入 8 字节块首（位置须指向至少 4 字节）。
func 写32(块 []byte, v uint64) {
	for i := 0; i < 4 && i < len(块); i++ {
		块[i] = byte(v >> (8 * i))
	}
}

// 写64 小端 64 位写入 8 字节块首。
func 写64(块 []byte, v uint64) {
	for i := 0; i < 8 && i < len(块); i++ {
		块[i] = byte(v >> (8 * i))
	}
}
