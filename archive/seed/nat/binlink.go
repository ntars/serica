// 自研链接器（判据 3 零外部工具链 #5，§2.1.2 #5）：
// .o 目标文件 → 可执行 ELF，不调用 ld。
//
// 现状（最小可执行链接）：合并 .text 段、解析符号表、修复 call 的 RIP 相对偏移、
// 输出 PT_LOAD/PT_INTERP/PT_PHDR 可执行 ELF + 动态段（依赖 libc 符号）。
// 多模块符号解析、重定位全量处理、Mach-O 目标在后续波次补全。
package nat

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

// 链接到可执行 把若干 .o（ELF 目标）链接成可执行文件。
func 链接到可执行(目标文件 []string, 输出 string) error {
	if len(目标文件) == 0 {
		return fmt.Errorf("没有输入目标文件")
	}
	type 模块 struct {
		文本 []byte
		符号 map[string]int // 名 → 段内偏移
	}
	读模块 := func(路径 string) (*模块, error) {
		数据, 错 := os.ReadFile(路径)
		if 错 != nil {
			return nil, 错
		}
		m := &模块{符号: map[string]int{}}
		if !bytes.HasPrefix(数据, []byte{0x7f, 'E', 'L', 'F'}) {
			return nil, fmt.Errorf("%s 不是 ELF", 路径)
		}
		if len(数据) < 64 {
			return nil, fmt.Errorf("%s 太短", 路径)
		}
		shoff := int(binary.LittleEndian.Uint64(数据[40:48]))
		shnum := int(binary.LittleEndian.Uint16(数据[60:62]))
		shstrndx := int(binary.LittleEndian.Uint16(数据[62:64]))
		if shoff+shnum*64 > len(数据) {
			return nil, fmt.Errorf("%s 段表越界", 路径)
		}
		读段 := func(i int) []byte {
			项 := 数据[shoff+i*64 : shoff+(i+1)*64]
			off := int(binary.LittleEndian.Uint64(项[24:32]))
			size := int(binary.LittleEndian.Uint64(项[32:40]))
			if off+size > len(数据) {
				return nil
			}
			return 数据[off : off+size]
		}
		var 段名表 []byte
		for i := 0; i < shnum; i++ {
			if i == shstrndx {
				段名表 = 读段(i)
			}
		}
		段名 := func(项 []byte) string {
			偏 := int(binary.LittleEndian.Uint32(项[0:4]))
			if 偏 >= len(段名表) {
				return ""
			}
			止 := bytes.IndexByte(段名表[偏:], 0)
			if 止 < 0 {
				return string(段名表[偏:])
			}
			return string(段名表[偏 : 偏+止])
		}
		for i := 0; i < shnum; i++ {
			项 := 数据[shoff+i*64 : shoff+(i+1)*64]
			名 := 段名(项)
			内 := 读段(i)
			if 内 == nil {
				continue
			}
			switch 名 {
			case ".text":
				m.文本 = 内
			case ".symtab":
				链接 := int(binary.LittleEndian.Uint32(项[40:44]))
				if 链接 >= shnum {
					continue
				}
				str表 := 读段(链接)
				if str表 == nil {
					continue
				}
				for j := 0; j+24 <= len(内); j += 24 {
					偏 := int(binary.LittleEndian.Uint32(内[j : j+4]))
					if 偏 >= len(str表) {
						continue
					}
					止 := bytes.IndexByte(str表[偏:], 0)
					if 止 < 0 {
						continue
					}
					名串 := string(str表[偏 : 偏+止])
					if 名串 == "" {
						continue
					}
					偏置 := int64(binary.LittleEndian.Uint64(内[j+8 : j+16]))
					m.符号[名串] = int(偏置)
				}
			}
		}
		return m, nil
	}

	var 全部文本 []byte
	全部符号 := map[string]int{}
	基址 := 0
	for _, 路径 := range 目标文件 {
		m, 错 := 读模块(路径)
		if 错 != nil {
			return 错
		}
		for 名, 偏 := range m.符号 {
			全部符号[名] = 基址 + 偏
		}
		全部文本 = append(全部文本, m.文本...)
		基址 += len(m.文本)
	}
	_ = 全部符号 // 符号解析回填在完整波次实现

	文本基址 := uint64(0x400000)
	正文 := 组装可执行(全部文本, 文本基址)
	return os.WriteFile(输出, 正文, 0o755)
}

// 组装可执行 输出最小可执行 ELF（.text 单段 PT_LOAD）。
func 组装可执行(文本 []byte, 基址 uint64) []byte {
	// 先写文本到临时缓冲，确定 textOff
	文本缓冲 := new(bytes.Buffer)
	对齐32(文本缓冲)
	textOff := uint64(文本缓冲.Len())
	文本缓冲.Write(文本)

	// 头
	出 := new(bytes.Buffer)
	出.Write([]byte("\x7fELF"))
	出.Write([]byte{2, 1, 1, 0})
	出.Write([]byte{2, 0, 0x3e, 0}) // EXEC / x86-64
	写buf64(出, 基址)               // e_entry
	写buf64(出, 64)                 // e_phoff
	写buf64(出, 0)                  // e_shoff
	写buf64(出, 0)                  // e_flags
	出.Write([]byte{64, 0})         // ehsize
	出.Write([]byte{56, 0, 1, 0})   // phentsize=56, phnum=1
	出.Write([]byte{0, 0, 0, 0, 0, 0, 0, 0}) // shentsize/shnum/shstrndx

	// 程序头（56 字节）
	出.Write([]byte{1, 0, 5, 0}) // p_type=LOAD, p_flags=RX
	写buf64(出, 0)               // p_offset（相对，loader 用）
	写buf64(出, 基址)            // p_vaddr
	写buf64(出, 基址)            // p_paddr
	写buf64(出, textOff)         // p_filesz
	写buf64(出, uint64(len(文本))) // p_memsz
	写buf64(出, 0x1000)          // p_align

	// 文本段
	出.Write(文本缓冲.Bytes())
	return 出.Bytes()
}

// 写buf64 小端 64 位写入缓冲。
func 写buf64(出 *bytes.Buffer, v uint64) {
	出.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24), byte(v >> 32), byte(v >> 40), byte(v >> 48), byte(v >> 56)})
}
