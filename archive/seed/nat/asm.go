// 自研后端（D-0003）：原生汇编后端。
//
// 架构：SIR → emit.Compile3Addr → 三地址 Program → 本包 → 目标汇编。
// 寄存器分配：linear-scan（liveness 区间着色）。
package nat

import (
	"fmt"
	"runtime"
	"strconv"
	"sort"
	"strings"
	"unicode/utf8"

	"serica/archive/seed/emit"
	"serica/archive/seed/sir"
)

// 指令 是三地址指令（复用 emit 包定义）。
type 指令 = emit.Inst

// 函数 是一个函数的三地址形态（本地包装，能定义方法）。
type 函数 struct {
	*emit.FuncProgram
	帧大小   int
	记录表   map[string][]emit.Field // 模块记录表引用（记录内存 ABI 字段序查询用）
	记录池基 map[string]int          // 记录槽 → 静态池模块偏移（跨函数共享）
	记录槽型 map[string]string       // 记录槽名 → 记录类型（字段序查询用；decl record 时登记）
	变量     map[string]string       // 变量/临时名 → 类型（记录赋值字段同步用）
	文本比较号 int                  // 文本比较 teq/tne 标签独立计数器（不占 if/loop 标签栈）
}

// 模块 是整模块的三地址形态（本地包装，能定义方法）。
type 模块 struct {
	*emit.Program
	记录池偏移 int // 静态记录池分配偏移（跨函数共享，arm64 记录内存 ABI）
}

// Compile 把 SIR 模块落成三地址指令序列（D-0003：.sir 为输入）。
func Compile(root *sir.Node) (*模块, error) {
	p, err := emit.Compile3Addr(root)
	if err != nil {
		return nil, err
	}
	if p.Rule == nil {
		return nil, fmt.Errorf("模块里没有规则函数 rule")
	}
	return &模块{Program: p}, nil
}



// Asm 把三地址程序落成目标汇编源码。
func (p *模块) Asm(目标 string) (string, error) {
	switch 目标 {
	case "x86_64":
		return p.汇编X86()
	case "arm64":
		return p.汇编ARM64()
	case "wasm":
		return p.汇编WASM()
	case "riscv64":
		return p.汇编RISCV()
	default:
		return "", fmt.Errorf("未知原生目标「%s」：x86_64 / arm64 / wasm / riscv64", 目标)
	}
}

// 默认目标 返回当前宿主可用的默认原生目标。
func 默认目标() string {
	if runtime.GOARCH == "arm64" || runtime.GOARCH == "arm64be" {
		return "arm64"
	}
	return "x86_64"
}

// 编译 是 Compile 的中文别名。
func 编译(root *sir.Node) (*模块, error) {
	return Compile(root)
}

// ── Linear-scan 寄存器分配 ──

type 区间 struct {
	名 string
	始 int
	终 int
}

type 寄存器 struct {
	名   string
	当前 int
	占用 string
}

// 分配寄存器 对函数做 linear-scan 寄存器分配。
func 分配寄存器(f *函数) map[string]string {
	寄存器 := []寄存器{
		{名: "%rax", 当前: -1},
		{名: "%rbx", 当前: -1},
		{名: "%rcx", 当前: -1},
		{名: "%rdx", 当前: -1},
		{名: "%rsi", 当前: -1},
		{名: "%rdi", 当前: -1},
		{名: "%r8", 当前: -1},
		{名: "%r9", 当前: -1},
		{名: "%r10", 当前: -1},
		{名: "%r11", 当前: -1},
		{名: "%r12", 当前: -1},
		{名: "%r13", 当前: -1},
		{名: "%r14", 当前: -1},
		{名: "%r15", 当前: -1},
	}
	区间表 := map[string]*区间{}
	for i, 条 := range f.Insts {
		if 条.ArgA != "" && 是变量(条.ArgA) {
			如果 := 区间表[条.ArgA]
			if 如果 == nil {
				区间表[条.ArgA] = &区间{名: 条.ArgA, 始: i, 终: i}
			} else {
				如果.终 = i
			}
		}
		for _, 操 := range []string{条.ArgB, 条.ArgC} {
			if 操 != "" && 是变量(操) {
				如果 := 区间表[操]
				if 如果 == nil {
					区间表[操] = &区间{名: 操, 始: i, 终: i}
				} else if 如果.终 < i {
					如果.终 = i
				}
			}
		}
		for _, 操 := range 条.Args {
			if 操 != "" && 是变量(操) {
				如果 := 区间表[操]
				if 如果 == nil {
					区间表[操] = &区间{名: 操, 始: i, 终: i}
				} else if 如果.终 < i {
					如果.终 = i
				}
			}
		}
	}
	var 排序 []string
	for 名 := range 区间表 {
		排序 = append(排序, 名)
	}
	sort.Slice(排序, func(i, j int) bool {
		return 区间表[排序[i]].始 < 区间表[排序[j]].始
	})
	结果 := map[string]string{}
	for _, 名 := range 排序 {
		区 := 区间表[名]
		找到 := false
		for j := range 寄存器 {
			if 寄存器[j].当前 < 区.始 {
				寄存器[j].当前 = 区.终
				寄存器[j].占用 = 名
				结果[名] = 寄存器[j].名
				找到 = true
				break
			}
		}
		if !找到 {
			最老 := -1
			最老终 := -1
			for j := range 寄存器 {
				if 最老 < 0 || 寄存器[j].当前 < 最老终 {
					最老 = j
					最老终 = 寄存器[j].当前
				}
			}
			if 最老 >= 0 && 最老终 < 区.始 {
				if 寄存器[最老].占用 != "" {
					delete(结果, 寄存器[最老].占用)
				}
				寄存器[最老].当前 = 区.终
				寄存器[最老].占用 = 名
				结果[名] = 寄存器[最老].名
			}
		}
	}
	return 结果
}

func 是变量(s string) bool {
	if s == "" || strings.HasPrefix(s, "%") || strings.HasPrefix(s, "-") {
		return false
	}
	if 是数字(s) || strings.HasPrefix(s, ".L") {
		return false
	}
	if strings.HasPrefix(s, "t") {
		return true
	}
	// ASCII 字母开头（拼音表：jia/yi/bing...）
	if c := rune(s[0]); c >= 'a' && c <= 'z' {
		return true
	}
	// 中文：首 rune > 127
	r, _ := utf8.DecodeRuneInString(s)
	return r > 127
}

func 是数字(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// 汇编X86 把三地址程序落成 x86_64 汇编（SysV + linear-scan）。
// macOS 环境边界（D-0043）：arm64 主机上的 clang 拒绝 x86_64 .s 输入，
// 因此 x86_64 目标只产出 .s 文本（CI ubuntu 上有 x86 链接器时才链接）。
func (p *模块) 汇编X86() (string, error) {
	var b strings.Builder
	b.WriteString("# Serica 自研后端 x86_64 汇编（D-0003）\n.text\n")
	for _, f0 := range p.Fns {
		f := &函数{FuncProgram: f0}
		if f.IsExt {
			fmt.Fprintf(&b, ".globl %s\n%s:\n  xorq %%rax, %%rax\n  leave\n  ret\n", f.Name, f.Name)
			continue
		}
		f.发X86(&b)
	}
	b.WriteString("\n.global main\nmain:\n  call rule\n  movq %rax, %rdi\n  call rt_print_i64\n  call rt_err_fatal\n  xorl %eax, %eax\n  ret\n")
	return b.String(), nil
}

func (f *函数) 发X86(b *strings.Builder) {
	寄存器映射 := 分配寄存器(f)
	槽位 := map[string]int{}
	偏移 := 0
	for _, 参 := range f.Params {
		if _, 有 := 寄存器映射[参.Key]; !有 {
			槽位[参.Key] = 偏移
			偏移 += 8
		}
	}
	for _, 局 := range f.Locals {
		if _, 有 := 寄存器映射[局.Key]; !有 {
			槽位[局.Key] = 偏移
			偏移 += 8
		}
	}
	for i := 0; i < 16; i++ {
		名 := fmt.Sprintf("t%d", i)
		槽位[名] = 偏移
		偏移 += 8
	}
	if 偏移 == 0 {
		偏移 = 16
	}
	偏移 = (偏移 + 15) &^ 15
	fmt.Fprintf(b, "\n.globl %s\n%s:\n  pushq %%rbp\n  movq %%rsp, %%rbp\n  subq $%d, %%rsp\n", f.Name, f.Name, 偏移)
	参数寄存器 := []string{"%rdi", "%rsi", "%rdx", "%rcx", "%r8", "%r9"}
	for j, 参 := range f.Params {
		if j < 6 {
			寄存器映射[参.Key] = 参数寄存器[j]
		} else {
			偏移参 := 8 + (j-6)*8
			if _, 有 := 槽位[参.Key]; !有 {
				槽位[参.Key] = 偏移参
			}
		}
	}
	for i := range f.Insts {
		f.发指令X86(b, &f.Insts[i], i, 寄存器映射, 槽位)
	}
	b.WriteString("  leave\n  ret\n")
}

func (f *函数) 发指令X86(b *strings.Builder, 条 *指令, i int, 寄存器映射 map[string]string, 槽位 map[string]int) {
	switch 条.Op {
	case "decl":
		if 条.Type == "Float64" {
			fmt.Fprintf(b, "  xorpd %%xmm0, %%xmm0\n  movsd %%xmm0, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		} else {
			fmt.Fprintf(b, "  movq $0, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		}
	case "assign":
		if 是数字(条.ArgB) {
			fmt.Fprintf(b, "  movq $%s, %s\n", 条.ArgB, f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		} else {
			fmt.Fprintf(b, "  movq %s, %s\n", f.寻址X86(条.ArgB, 寄存器映射, 槽位), f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		}
	case "bin":
		操作符 := 条.ArgB
		// 单操作数一元运算（取反→bnot、负→neg）
		if 操作符 == "bnot" || 操作符 == "neg" {
			if len(条.Args) < 1 {
				fmt.Fprintf(b, "  /* unimpl bin: %s */\n", 操作符)
				break
			}
			单 := f.寻址X86(条.Args[0], 寄存器映射, 槽位)
			fmt.Fprintf(b, "  movq %s, %%rax\n", 单)
			if 操作符 == "bnot" {
				b.WriteString("  notq %%rax\n")
			} else {
				b.WriteString("  negq %%rax\n")
			}
			fmt.Fprintf(b, "  movq %%rax, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
			break
		}
		if len(条.Args) < 2 {
			fmt.Fprintf(b, "  /* unimpl bin: %s */\n", 操作符)
			break
		}
		左, 右 := 条.Args[0], 条.Args[1]
		switch 条.Type {
		case "Float64":
			fmt.Fprintf(b, "  movsd %s, %%xmm0\n", f.寻址X86(左, 寄存器映射, 槽位))
			switch 操作符 {
			case "add", "plus":
				fmt.Fprintf(b, "  addsd %s, %%xmm0\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "sub", "minus":
				fmt.Fprintf(b, "  subsd %s, %%xmm0\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "mul":
				fmt.Fprintf(b, "  mulsd %s, %%xmm0\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "div":
				fmt.Fprintf(b, "  divsd %s, %%xmm0\n", f.寻址X86(右, 寄存器映射, 槽位))
			}
			fmt.Fprintf(b, "  movsd %%xmm0, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		default:
			fmt.Fprintf(b, "  movq %s, %%rax\n", f.寻址X86(左, 寄存器映射, 槽位))
			switch 操作符 {
			case "add", "plus":
				fmt.Fprintf(b, "  addq %s, %%rax\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "sub", "minus":
				fmt.Fprintf(b, "  subq %s, %%rax\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "mul":
				fmt.Fprintf(b, "  imulq %s, %%rax\n", f.寻址X86(右, 寄存器映射, 槽位))
			case "div":
				b.WriteString("  cqto\n")
				fmt.Fprintf(b, "  idivq %s\n", f.寻址X86(右, 寄存器映射, 槽位))
			}
			fmt.Fprintf(b, "  movq %%rax, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		}
	case "cmp":
		比较符 := 条.ArgB
		if len(条.Args) < 2 {
			fmt.Fprintf(b, "  /* unimpl cmp: %s */\n", 比较符)
			break
		}
		左, 右 := 条.Args[0], 条.Args[1]
		switch 条.Type {
		case "Float64":
			fmt.Fprintf(b, "  movsd %s, %%xmm0\n", f.寻址X86(左, 寄存器映射, 槽位))
			fmt.Fprintf(b, "  comisd %s, %%xmm0\n", f.寻址X86(右, 寄存器映射, 槽位))
			switch 比较符 {
			case "lt":
				b.WriteString("  setb %al\n")
			case "le":
				b.WriteString("  setbe %al\n")
			case "gt":
				b.WriteString("  seta %al\n")
			case "ge":
				b.WriteString("  setae %al\n")
			case "eq":
				b.WriteString("  ucomisd %%xmm0, %%xmm0\n  setnp %al\n")
			case "ne":
				b.WriteString("  setnp %al\n")
			}
		default:
			fmt.Fprintf(b, "  movq %s, %%rax\n", f.寻址X86(左, 寄存器映射, 槽位))
			fmt.Fprintf(b, "  cmpq %s, %%rax\n", f.寻址X86(右, 寄存器映射, 槽位))
			switch 比较符 {
			case "lt":
				b.WriteString("  setl %al\n")
			case "le":
				b.WriteString("  setle %al\n")
			case "gt":
				b.WriteString("  setg %al\n")
			case "ge":
				b.WriteString("  setge %al\n")
			case "eq":
				b.WriteString("  sete %al\n")
			case "ne":
				b.WriteString("  setne %al\n")
			}
		}
		fmt.Fprintf(b, "  movzbq %%al, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "if":
		fmt.Fprintf(b, "  cmpq $0, %s\n  je .endif_%d\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位), i)
	case "else":
		fmt.Fprintf(b, "  jmp .endif_%d\n", i)
	case "endif":
		fmt.Fprintf(b, ".endif_%d:\n", i)
	case "loop":
		fmt.Fprintf(b, ".loop_%d:\n", i)
	case "loopcheck":
		fmt.Fprintf(b, "  cmpq $0, %s\n  je .loopend_%d\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位), i)
	case "loopend":
		fmt.Fprintf(b, "  jmp .loop_%d\n.loopend_%d:\n", i, i)
	case "break":
		fmt.Fprintf(b, "  jmp .loopend_%d\n", i)
	case "continue":
		fmt.Fprintf(b, "  jmp .loop_%d\n", i)
	case "ret":
		fmt.Fprintf(b, "  movq %s, %%rax\n  leave\n  ret\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "retunit", "retzero":
		b.WriteString("  xorq %rax, %rax\n  leave\n  ret\n")
	case "call":
		参数寄存器 := []string{"%rdi", "%rsi", "%rdx", "%rcx", "%r8", "%r9"}
		for j, 参 := range 条.Args {
			if j < len(参数寄存器) {
				fmt.Fprintf(b, "  movq %s, %s\n", f.寻址X86(参, 寄存器映射, 槽位), 参数寄存器[j])
			}
		}
		fmt.Fprintf(b, "  call %s\n", 条.ArgB)
		if 条.ArgA != "" {
			fmt.Fprintf(b, "  movq %%rax, %s\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
		}
	case "errcheck":
		fmt.Fprintf(b, "  call rt_err_peek\n  testq %%rax, %%rax\n  jz .ok_%d\n  leave\n  ret\n.ok_%d:\n", i, i)
	case "textlit":
		if 条.ArgA != "" {
			fmt.Fprintf(b, "  /* textlit %s (未实现) */\n", 条.ArgB)
		}
	case "printi64":
		fmt.Fprintf(b, "  movq %s, %%rdi\n  call rt_print_i64\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "printf64":
		fmt.Fprintf(b, "  movsd %s, %%xmm0\n  call rt_print_f64\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "printtext":
		fmt.Fprintf(b, "  movq %s, %%rdi\n  call rt_print_text\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "printbool":
		fmt.Fprintf(b, "  movq %s, %%rdi\n  call rt_print_bool\n", f.寻址X86(条.ArgA, 寄存器映射, 槽位))
	case "printlit":
		fmt.Fprintf(b, "  leaq %s(%%rip), %%rdi\n  call rt_print_textln\n", 条.ArgB)
	default:
		fmt.Fprintf(b, "  /* unimpl: %s */\n", 条.Op)
	}
}

func (f *函数) 寻址X86(操作数 string, 寄存器映射 map[string]string, 槽位 map[string]int) string {
	if 操作数 == "" {
		return "0"
	}
	if 寄存器, 有 := 寄存器映射[操作数]; 有 && 寄存器 != "" {
		return 寄存器
	}
	if 偏移, 有 := 槽位[操作数]; 有 {
		if 偏移 >= 0 {
			return fmt.Sprintf("-%d(%%rbp)", 偏移)
		}
		return fmt.Sprintf("%d(%%rbp)", 偏移)
	}
	if 是数字(操作数) {
		return fmt.Sprintf("$%s", 操作数)
	}
	if strings.HasPrefix(操作数, "g_") {
		return 操作数 + "(%rip)"
	}
	return "-8(%rbp)"
}

// 汇编ARM64 把三地址程序落成 arm64 汇编（AAPCS64 + linear-scan）。
func (p *模块) 汇编ARM64() (string, error) {
	// 静态记录池：跨函数共享（栈上记录在函数返回后失效，跨函数记录读悬空指针）。
	// 每个 `decl A, record` 分配 字段数×8 字节；池符号 _serica_rec_pool 在 .bss。
	函数们 := make([]*函数, len(p.Fns))
	for i, f0 := range p.Fns {
		函数们[i] = &函数{FuncProgram: f0, 记录表: p.Recs, 记录池基: map[string]int{}, 记录槽型: map[string]string{}, 变量: map[string]string{}}
	}
	for _, f := range 函数们 {
		// 每函数独立分配记录区偏移（栈上模型；模块级 .bss 池被 ADRP 限制放弃）。
		// 先给记录参数副本区留位（浅拷贝），decl record 记录区在其后。
		参数区 := 0
		for _, 参 := range f.Params {
			if 表, ok := f.记录表[参.Type]; ok && len(表) > 0 {
				参数区 += ((len(表) * 8) + 15) &^ 15
			}
		}
		游标 := 参数区
		for _, 条 := range f.Insts {
			if 条.K != "decl" || 条.B != "record" {
				continue
			}
			if _, 有 := f.记录池基[条.A]; 有 {
				continue
			}
			字段数 := 8
			if 表, ok := f.记录表[条.T]; ok && len(表) > 0 {
				字段数 = len(表) * 8
			} else if 表, ok := f.记录表[条.B]; ok && len(表) > 0 {
				字段数 = len(表) * 8
			}
			f.记录池基[条.A] = 游标
			游标 += (字段数 + 15) &^ 15
		}
		// 数组区：arr-lit 构造分配栈数组区（元素数×8），基址存 A 槽。
		for _, 条 := range f.Insts {
			if 条.K != "arr-lit" {
				continue
			}
			if _, 有 := f.记录池基[条.A]; 有 {
				continue
			}
			元素数 := 8
			if _, 长, ok := 数组形状(条.T); ok && 长 != "" {
				if n, err := strconv.Atoi(长); err == nil && n > 0 {
					元素数 = n * 8
				}
			} else if _, 长, ok := 数组形状(条.B); ok && 长 != "" {
				if n, err := strconv.Atoi(长); err == nil && n > 0 {
					元素数 = n * 8
				}
			}
			f.记录池基[条.A] = 游标
			游标 += (元素数 + 15) &^ 15
		}
	}

	var b strings.Builder
	b.WriteString("# Serica 自研后端 arm64 汇编（D-0003）\n.text\n")
	for _, f := range 函数们 {
		if f.IsExt {
			fmt.Fprintf(&b, ".globl _%s\n_%s:\n  mov x0, #0\n  ret\n", f.Name, f.Name)
			continue
		}
		f.发ARM64(&b)
	}
	// main 包装：按 rule 结果类型选打印函数（Float64 用 rt_print_f64，值在 x0 位模式需 fmov 到 d0）。
	打印 := "rt_print_i64"
	浮点结果 := false
	for _, f := range 函数们 {
		if f.Name == "rule" && f.Result == "Float64" {
			打印 = "rt_print_f64"
			浮点结果 = true
		}
		if f.Name == "rule" && f.Result == "Text" {
			打印 = "rt_print_textln"
		}
		if f.Name == "rule" && f.Result == "Bool" {
			打印 = "rt_print_bool"
		}
	}
	if 浮点结果 {
		b.WriteString("\n.globl _main\n_main:\n  sub sp, sp, #32\n  stp x29, x30, [sp, #16]\n  add x29, sp, #16\n  bl _rule\n  fmov d0, x0\n  bl _rt_print_f64\n  ldp x29, x30, [sp, #16]\n  add sp, sp, #32\n  ret\n")
	} else {
		b.WriteString(fmt.Sprintf("\n.globl _main\n_main:\n  sub sp, sp, #32\n  stp x29, x30, [sp, #16]\n  add x29, sp, #16\n  bl _rule\n  bl _%s\n  ldp x29, x30, [sp, #16]\n  add sp, sp, #32\n  ret\n", 打印))
	}
	// 记录/数组用栈上基址（Mach-O 拒绝 ADRP 到 .bss 数据段），无静态池发射。
	// 判据 3 零外部构建：runtime.c 的 _rt_ 函数体自研转 arm64 汇编内联到 .s
	//（此前注释「cc -c 编译 runtime.o 一起链接」——自研链接器不链接 runtime.o，
	// 故 _rt_ 必须自包含；BSS 基址占位 0，链接器期重定位 adrp/ldr 到真 BSS）。
	b.WriteString(RtArm64(0))
	return b.String(), nil
}

func (f *函数) 发WASM(b *strings.Builder) {
	槽 := f.wasm局部槽()
	参数数 := len(f.Params)
	局部数 := len(f.Locals)
	临时数 := 16
	fmt.Fprintf(b, "\n(func $%s (export \"%s\")\n", f.Name, f.Name)
	// 参数声明（WAT：重复 i32 按数量）
	for j := 0; j < 参数数; j++ {
		b.WriteString(" (param i32)")
	}
	// 局部声明（含临时 t0..t15）
	for j := 0; j < 局部数+临时数; j++ {
		b.WriteString(" (local i32)")
	}
	b.WriteString("\n")

	for i := range f.Insts {
		f.发指令WASM(b, &f.Insts[i], i, 槽)
	}
	b.WriteString(")\n")
}

func (f *函数) 发指令WASM(b *strings.Builder, 条 *指令, i int, 槽 map[string]int) {
	switch 条.Op {
	case "decl":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(i32.const 0)\n(local.set ")
		fmt.Fprintf(b, "%d)\n", 槽[条.ArgA])
	case "assign":
		if 是数字(条.ArgB) {
			f.wasm地址(b, 条.ArgA, 槽)
			fmt.Fprintf(b, "(i32.const %s)\n(local.set %d)\n", 条.ArgB, 槽[条.ArgA])
		} else {
			f.wasm地址(b, 条.ArgA, 槽)
			f.wasm地址(b, 条.ArgB, 槽)
			fmt.Fprintf(b, "(local.set %d)\n", 槽[条.ArgA])
		}
	case "bin":
		操作符 := 条.ArgB
		if len(条.Args) < 2 {
			break
		}
		f.wasm地址(b, 条.Args[0], 槽)
		f.wasm地址(b, 条.Args[1], 槽)
		switch 操作符 {
		case "add", "plus":
			b.WriteString("(i32.add)\n")
		case "sub", "minus":
			b.WriteString("(i32.sub)\n")
		case "mul":
			b.WriteString("(i32.mul)\n")
		case "div":
			b.WriteString("(i32.div_s)\n")
		case "mod":
			b.WriteString("(i32.rem_s)\n")
		default:
			b.WriteString("(drop) (drop)\n(i32.const 0)\n")
		}
		fmt.Fprintf(b, "(local.set %d)\n", 槽[条.ArgA])
	case "cmp":
		比较符 := 条.ArgB
		if len(条.Args) < 2 {
			break
		}
		f.wasm地址(b, 条.Args[0], 槽)
		f.wasm地址(b, 条.Args[1], 槽)
		switch 比较符 {
		case "lt":
			b.WriteString("(i32.lt_s)\n")
		case "le":
			b.WriteString("(i32.le_s)\n")
		case "gt":
			b.WriteString("(i32.gt_s)\n")
		case "ge":
			b.WriteString("(i32.ge_s)\n")
		case "eq":
			b.WriteString("(i32.eq)\n")
		case "ne":
			b.WriteString("(i32.ne)\n")
		default:
			b.WriteString("(i32.eq)\n")
		}
		fmt.Fprintf(b, "(local.set %d)\n", 槽[条.ArgA])
	case "if":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(if (then\n")
	case "else":
		b.WriteString(") (else\n")
	case "endif":
		b.WriteString("))\n")
	case "loop":
		b.WriteString("(block $loopend_\n(loop $loop_\n")
	case "loopcheck":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(if (then br $loopend_))\n")
	case "loopend":
		b.WriteString("br $loop_\n))\n")
	case "break":
		b.WriteString("br $loopend_\n")
	case "continue":
		b.WriteString("br $loop_\n")
	case "ret":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("return\n")
	case "retunit", "retzero":
		b.WriteString("(i32.const 0)\nreturn\n")
	case "call":
		for _, 参 := range 条.Args {
			f.wasm地址(b, 参, 槽)
		}
		fmt.Fprintf(b, "(call $%s)\n", 条.ArgB)
		if 条.ArgA != "" {
			fmt.Fprintf(b, "(local.set %d)\n", 槽[条.ArgA])
		}
	case "printi64", "printbool":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(drop)\n") // wasm 无原生 print，需 host 函数
	case "printf64":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(drop)\n")
	case "printtext":
		f.wasm地址(b, 条.ArgA, 槽)
		b.WriteString("(drop)\n")
	case "printlit":
		// 字面量打印：需要 data 段，暂跳过
	case "textlit":
		b.WriteString("(i32.const 0)\n")
	case "errcheck":
		b.WriteString("(i32.const 0)\n")
	default:
	}
}

// wasm局部槽：WASM 函数的局部变量槽位映射（参数→0..n-1，局部→n..，临时 t* 顺延）。
func (f *函数) wasm局部槽() map[string]int {
	槽 := map[string]int{}
	位 := 0
	for _, 参 := range f.Params {
		槽[参.Key] = 位
		位++
	}
	for _, 局 := range f.Locals {
		槽[局.Key] = 位
		位++
	}
	for i := 0; i < 16; i++ {
		槽[fmt.Sprintf("t%d", i)] = 位
		位++
	}
	return 槽
}

// wasm地址：把操作数加载到 WASM 值栈。
func (f *函数) wasm地址(b *strings.Builder, 操作数 string, 槽 map[string]int) {
	if 操作数 == "" {
		b.WriteString("(i32.const 0)\n")
		return
	}
	if 是数字(操作数) {
		fmt.Fprintf(b, "(i32.const %s)\n", 操作数)
		return
	}
	if 是立即数(操作数) {
		值 := 操作数到数(操作数)
		fmt.Fprintf(b, "(i32.const %d)\n", 值)
		return
	}
	if 是变量(操作数) {
		if 位, 有 := 槽[操作数]; 有 {
			fmt.Fprintf(b, "(local.get %d)\n", 位)
			return
		}
	}
	fmt.Fprintf(b, "(i32.const 0)\n")
}

// 汇编WASM 把三地址程序落成 WAT 文本（D-0003）。
func (p *模块) 汇编WASM() (string, error) {
	var b strings.Builder
	b.WriteString("(module\n")
	for _, f0 := range p.Fns {
		f := &函数{FuncProgram: f0}
		if f.IsExt {
			参数数 := len(f.Params)
			fmt.Fprintf(&b, "(func $%s (export \"%s\")", f.Name, f.Name)
			for j := 0; j < 参数数; j++ {
				b.WriteString(" (param i32)")
			}
			fmt.Fprintf(&b, " (result i32)\n(i32.const 0)\nreturn)\n")
			continue
		}
		f.发WASM(&b)
	}
	// main 包装
	b.WriteString("(func $main (export \"_start\")\n  call $rule\n  drop\n)")
	// 运行时 stub（wasm 目标：host 提供，这里只声明 import）
	b.WriteString("\n(import \"env\" \"rt_print_i64\" (func $rt_print_i64 (param i32)))\n")
	b.WriteString("(import \"env\" \"rt_print_text\" (func $rt_print_text (param i32)))\n")
	b.WriteString("(import \"env\" \"rt_print_f64\" (func $rt_print_f64 (param i32)))\n")
	b.WriteString("(import \"env\" \"rt_print_bool\" (func $rt_print_bool (param i32)))\n")
	b.WriteString("(import \"env\" \"rt_print_textln\" (func $rt_print_textln (param i32)))\n")
	b.WriteString("(import \"env\" \"rt_err_peek\" (func $rt_err_peek (result i32)))\n")
	b.WriteString("(import \"env\" \"rt_err_fatal\" (func $rt_err_fatal))\n")
	b.WriteString("\n)")
	return b.String(), nil
}
