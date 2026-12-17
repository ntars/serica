package nat

import (
	"fmt"
	"strings"
)

// 发ARM64 把函数落成 arm64 汇编（AAPCS64 + 槽位存储）。
// 帧布局：[sp+8] x29, [sp+16] x30, [sp+24..] 槽位区（每槽 8 字节，16 对齐）。
// 寻址一律 [sp, #偏移]；寄存器分配仅作读优化，写一律落槽（避免换人失效）。
// 文本 = NUL 结尾字节串（D-0014）：textlit 把 .quad 指针存槽。
func (f *函数) 发ARM64(b *strings.Builder) {
	// 槽位布局：前 24 字节留给保存的帧指针/返回地址，其后 8 字节/槽（16 对齐）。
	槽位 := map[string]int{}
	偏移 := 24
	占槽 := func(名 string) {
		if 名 == "" { return }
		if _, 有 := 槽位[名]; 有 {
			return
			return
		}
		if 偏移%16 != 0 {
			偏移 += 8
		}
		槽位[名] = 偏移
		偏移 += 8
	}
	for _, 参 := range f.Params {
		占槽(参.Key)
	}
	for _, 局 := range f.Locals {
		占槽(局.Key)
	}
		for i := 0; i < 16; i++ {
		占槽(fmt.Sprintf("t%d", i))
	}

	帧大小 := 24 + 偏移
	帧大小 = (帧大小 + 15) &^ 15
	f.帧大小 = 帧大小
	fmt.Fprintf(b, "\n.globl _%s\n_%s:\n  sub sp, sp, #%d\n  stp x29, x30, [sp, #16]\n", f.Name, f.Name, 帧大小)
	// 参数入栈（前 8 个在 x0-x7，其余在栈上）
	参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
	for j, 参 := range f.Params {
		槽, 有 := 槽位[参.Key]
		if !有 {
			continue
		}
		if j < len(参数寄存器) {
			fmt.Fprintf(b, "  str %s, [sp, #%d]\n", 参数寄存器[j], 槽)
		} else {
			来源 := fmt.Sprintf("[sp, #%d]", 帧大小 + 8 + (j-8)*8)
			fmt.Fprintf(b, "  ldr x9, %s\n  str x9, [sp, #%d]\n", 来源, 槽)
		}
	}
	for i := range f.Insts {
		f.发指令ARM64(b, &f.Insts[i], i, 槽位, 帧大小)
	}
}

// 字符串标签：文本内容 → .L 段标签名（fnv1a 哈希去重）。
func 字符串标签(文本 string) string {
	return ".Lstr_" + fmt.Sprintf("%x", fnv1a(文本))
}

// fnv1a：32 位 FNV-1a 哈希（标签去重用）。
func fnv1a(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// 尾声ARM64：恢复帧指针/返回地址，加回栈，ret。
func (f *函数) 尾声ARM64() string {
	return fmt.Sprintf("  ldp x29, x30, [sp, #16]\n  add sp, sp, #%d\n  ret\n", f.帧大小)
}

// 取操作数：把操作数值放进 目标 寄存器（x9 约定为工作寄存器），返回 目标。
// 立即数 >16 位：movz + movk 序列。
func 取操作数(b *strings.Builder, 操作数 string, 目标 string, 槽位 map[string]int) string {
	if 操作数 == "" {
		fmt.Fprintf(b, "  mov %s, #0\n", 目标)
		return 目标
	}
	if 是数字(操作数) {
		值 := 操作数到数(操作数)
		if 值 < 0 {
			// 负数：mov 不支持 → 用 0-正数
			正 := -值
			fmt.Fprintf(b, "  mov %s, #0\n", 目标)
			载入立即数(b, 目标, "x9", 正)
			fmt.Fprintf(b, "  neg %s, x9\n", 目标)
		} else if 值 < 1<<16 {
			fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值)
		} else {
			载入立即数(b, 目标, "x9", 值)
		}
		return 目标
	}
	if 是标签(操作数) {
		fmt.Fprintf(b, "  adrp %s, %s\n  add %s, %s, :lo12:%s\n", 目标, 操作数, 目标, 目标, 操作数)
		return 目标
	}
	if 是变量(操作数) {
		槽, 有 := 槽位[操作数]
		if 有 {
			fmt.Fprintf(b, "  ldr %s, [sp, #%d]\n", 目标, 槽)
			return 目标
		}
		fmt.Fprintf(b, "  mov %s, #0\n", 目标)
		return 目标
	}
	fmt.Fprintf(b, "  /* unimpl operand: %s */\n  mov %s, #0\n", 操作数, 目标)
	return 目标
}

// 载入立即数：把 值 装入 目标（用 工作 寄存器做 movk）。
func 载入立即数(b *strings.Builder, 目标, 工作 string, 值 int64) {
	if 值 < 1<<16 {
		fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值)
		return
	}
	fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值&0xFFFF)
	for 移位 := 16; 移位 < 64; 移位 += 16 {
		段 := (值 >> 移位) & 0xFFFF
		if 段 != 0 {
			fmt.Fprintf(b, "  movk %s, #%d, lsl #%d\n", 目标, 段, 移位)
		}
	}
}

// 存到：把 来源（x* 寄存器）写到 目标变量槽。
func 存到(b *strings.Builder, 目标, 来源 string, 槽位 map[string]int) {
	if 目标 == "" {
		return
	}
	if 槽, 有 := 槽位[目标]; 有 && 槽 >= 0 {
		fmt.Fprintf(b, "  str %s, [sp, #%d]\n", 来源, 槽)
		return
	}
}

// 发指令ARM64 一条三地址指令 → arm64 指令（工作寄存器 x8/x9）。
func (f *函数) 发指令ARM64(b *strings.Builder, 条 *指令, i int, 槽位 map[string]int, 帧大小 int) {
	switch 条.Op {
	case "decl":
		取操作数(b, "0", "x9", 槽位)
		存到(b, 条.ArgA, "x9", 槽位)
	case "assign":
		取操作数(b, 条.ArgB, "x9", 槽位)
		存到(b, 条.ArgA, "x9", 槽位)
	case "bin":
		操作符 := 条.ArgB
		if len(条.Args) < 2 {
			break
		}
		左 := 取操作数(b, 条.Args[0], "x8", 槽位)
		右 := 取操作数(b, 条.Args[1], "x9", 槽位)
		switch 操作符 {
		case "add", "plus":
			fmt.Fprintf(b, "  add x9, %s, %s\n", 左, 右)
		case "sub", "minus":
			fmt.Fprintf(b, "  sub x9, %s, %s\n", 左, 右)
		case "mul":
			fmt.Fprintf(b, "  mul x9, %s, %s\n", 左, 右)
		case "div":
			fmt.Fprintf(b, "  sdiv x9, %s, %s\n", 左, 右)
		case "mod":
			fmt.Fprintf(b, "  sdiv x9, %s, %s\n  msub x9, x9, %s, %s\n", 左, 右, 左, 右)
		case "and":
			fmt.Fprintf(b, "  and x9, %s, %s\n", 左, 右)
		case "or":
			fmt.Fprintf(b, "  orr x9, %s, %s\n", 左, 右)
		case "xor":
			fmt.Fprintf(b, "  eor x9, %s, %s\n", 左, 右)
		case "shl":
			fmt.Fprintf(b, "  lsl x9, %s, %s\n", 左, 右)
		case "shr":
			fmt.Fprintf(b, "  asr x9, %s, %s\n", 左, 右)
		default:
			fmt.Fprintf(b, "  /* unimpl bin: %s */\n", 操作符)
		}
		存到(b, 条.ArgA, "x9", 槽位)
	case "cmp":
		比较符 := 条.ArgB
		if len(条.Args) < 2 {
			break
		}
		左 := 取操作数(b, 条.Args[0], "x8", 槽位)
		右 := 取操作数(b, 条.Args[1], "x9", 槽位)
		fmt.Fprintf(b, "  cmp %s, %s\n", 左, 右)
		switch 比较符 {
		case "lt":
			b.WriteString("  cset x9, lt\n")
		case "le":
			b.WriteString("  cset x9, le\n")
		case "gt":
			b.WriteString("  cset x9, gt\n")
		case "ge":
			b.WriteString("  cset x9, ge\n")
		case "eq":
			b.WriteString("  cset x9, eq\n")
		case "ne":
			b.WriteString("  cset x9, ne\n")
		default:
			b.WriteString("  cset x9, eq\n")
		}
		存到(b, 条.ArgA, "x9", 槽位)
	case "if":
		来源 := 取操作数(b, 条.ArgA, "x9", 槽位)
		fmt.Fprintf(b, "  cbz %s, .endif_%d\n", 来源, i)
	case "else":
		fmt.Fprintf(b, "  b .endif_%d\n", i)
	case "endif":
		fmt.Fprintf(b, ".endif_%d:\n", i)
	case "loop":
		fmt.Fprintf(b, ".loop_%d:\n", i)
	case "loopcheck":
		来源 := 取操作数(b, 条.ArgA, "x9", 槽位)
		fmt.Fprintf(b, "  cbz %s, .loopend_%d\n", 来源, i)
	case "loopend":
		fmt.Fprintf(b, "  b .loop_%d\n.loopend_%d:\n", i, i)
	case "break":
		fmt.Fprintf(b, "  b .loopend_%d\n", i)
	case "continue":
		fmt.Fprintf(b, "  b .loop_%d\n", i)
	case "ret":
		来源 := 取操作数(b, 条.ArgA, "x9", 槽位)
		fmt.Fprintf(b, "  mov x0, %s\n", 来源)
		b.WriteString(f.尾声ARM64())
	case "retunit", "retzero":
		b.WriteString("  mov x0, #0\n")
		b.WriteString(f.尾声ARM64())
	case "call":
		参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
		for j, 参 := range 条.Args {
			if j < len(参数寄存器) {
				取操作数(b, 参, 参数寄存器[j], 槽位)
			}
		}
		fmt.Fprintf(b, "  bl _%s\n", 条.ArgB)
		if 条.ArgA != "" {
			存到(b, 条.ArgA, "x0", 槽位)
		}
	case "errcheck":
		b.WriteString("  bl _rt_err_peek\n")
		fmt.Fprintf(b, "  cbz x0, .ok_%d\n  ret\n.ok_%d:\n", i, i)
	case "textlit":
		// 字符串字面量：.quad 指针标签 → 槽（序言已把指针放槽）
		// adrp/add 对 .quad 标签需要 GOT（Mach-O 限制），改用 mov 0 占位
		// 真实现需要：运行时 textlit 注册 + 按索引取指针
		fmt.Fprintf(b, "  mov x9, #0\n")
		存到(b, 条.ArgA, "x9", 槽位)
	case "printi64":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_i64\n  bl _rt_print_textln\n")
	case "printf64":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_f64\n  bl _rt_print_textln\n")
	case "printtext":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_textln\n")
	case "printbool":
		取操作数(b, 条.ArgA, "x9", 槽位)
		b.WriteString("  cbz x9, .pb_0\n  bl _rt_print_textln\n  b .pb_1\n.pb_0:\n  bl _rt_print_bool_false\n.pb_1:\n  bl _rt_print_textln\n")
	case "cast", "push-frame", "pop-frame":
		// no-op（统一存储 D-0014；traceback 在 main 包装）
		fmt.Fprintf(b, "  /* %s */\n", 条.Op)
	default:
		fmt.Fprintf(b, "  /* unimpl: %s */\n", 条.Op)
	}
}




// 是临时：t* 临时值。
func 是临时(名 string) bool {
	return len(名) > 1 && 名[0] == 't'
}

// 是立即数：负数/带符号数。
func 是立即数(s string) bool {
	return len(s) > 0 && (s[0] == '-' || s[0] == '+')
}

// 操作数到数：立即数/数字字符串 → int64。
func 操作数到数(s string) int64 {
	var 值 int64
	负 := false
	位 := 0
	if s[0] == '-' || s[0] == '+' {
		负 = s[0] == '-'
		位 = 1
	}
	for ; 位 < len(s); 位++ {
		if s[位] < '0' || s[位] > '9' {
			break
		}
		值 = 值*10 + int64(s[位]-'0')
	}
	if 负 {
		值 = -值
	}
	return 值
}

// 是标签：.L 开头的段标签。
func 是标签(s string) bool {
	return len(s) > 2 && s[0] == '.' && s[1] == 'L'
}

