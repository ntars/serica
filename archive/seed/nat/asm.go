// 自研后端（D-0003）：原生汇编后端。
//
// 架构：SIR → emit.Compile3Addr → 三地址 Program → 本包 → 目标汇编。
// 寄存器分配：linear-scan（liveness 区间着色）。
package nat

import (
	"fmt"
	"runtime"
	"sort"
	"strings"

	"serica/archive/seed/emit"
	"serica/archive/seed/sir"
)

// 指令 是三地址指令（复用 emit 包定义）。
type 指令 = emit.Inst

// 函数 是一个函数的三地址形态（本地包装，能定义方法）。
type 函数 struct {
	*emit.FuncProgram
	帧大小 int
}

// 模块 是整模块的三地址形态（本地包装，能定义方法）。
type 模块 struct {
	*emit.Program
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
	if strings.HasPrefix(s, "t") {
		return true
	}
	return s[0] > 127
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
	b.WriteString("\n.global main\nmain:\n  call rule\n  movq %rax, %rdi\n  call rt_print_i64\n  call rt_err_fatal\n  movl $0, %eax\n  ret\n")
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
	var b strings.Builder
	b.WriteString("# Serica 自研后端 arm64 汇编（D-0003）\n.text\n")
	for _, f0 := range p.Fns {
		f := &函数{FuncProgram: f0}
		if f.IsExt {
			fmt.Fprintf(&b, ".globl _%s\n_%s:\n  mov x0, #0\n  ret\n", f.Name, f.Name)
			continue
		}
		f.发ARM64(&b)
	}
	b.WriteString("\n.globl _main\n_main:\n  sub sp, sp, #32\n  stp x29, x30, [sp, #16]\n  add x29, sp, #16\n  bl _rule\n  ldp x29, x30, [sp, #16]\n  add sp, sp, #32\n  mov x0, #0\n  ret\n")
	// rt 运行时 stub（完整实现需要链接 seed/rt/ 的 C 模板）
	b.WriteString("\n.globl _rt_print_i64\nrt_print_i64:\n  mov x0, #0\n  ret\n")
	b.WriteString(".globl _rt_print_text\n_rt_print_text:\n  ret\n")
	b.WriteString(".globl _rt_print_f64\n_rt_print_f64:\n  ret\n")
	b.WriteString(".globl _rt_print_bool\n_rt_print_bool:\n  ret\n")
	b.WriteString(".globl _rt_print_textln\n_rt_print_textln:\n  ret\n")
	b.WriteString(".globl _rt_err_peek\n_rt_err_peek:\n  mov x0, #0\n  ret\n")
	b.WriteString(".globl _rt_err_fatal\n_rt_err_fatal:\n  ret\n")
	b.WriteString(".globl _rt_text_lit\n_rt_text_lit:\n  mov x0, #0\n  ret\n")
	return b.String(), nil
}

func (f *函数) 发ARM64(b *strings.Builder) {
	寄存器 := []寄存器{
		{名: "x19", 当前: -1},
		{名: "x20", 当前: -1},
		{名: "x21", 当前: -1},
		{名: "x22", 当前: -1},
		{名: "x23", 当前: -1},
		{名: "x24", 当前: -1},
		{名: "x25", 当前: -1},
		{名: "x26", 当前: -1},
		{名: "x27", 当前: -1},
		{名: "x28", 当前: -1},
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
	寄存器映射 := map[string]string{}
	for _, 名 := range 排序 {
		区 := 区间表[名]
		找到 := false
		for j := range 寄存器 {
			if 寄存器[j].当前 < 区.始 {
				寄存器[j].当前 = 区.终
				寄存器[j].占用 = 名
				寄存器映射[名] = 寄存器[j].名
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
					delete(寄存器映射, 寄存器[最老].占用)
				}
				寄存器[最老].当前 = 区.终
				寄存器[最老].占用 = 名
				寄存器映射[名] = 寄存器[最老].名
			}
		}
	}
	槽位 := map[string]int{}
	偏移 := 0
	// 只为 f.Locals 里的变量分配槽位（临时值 t* 由寄存器分配处理）
	for _, 局 := range f.Locals {
		if _, 有 := 寄存器映射[局.Key]; !有 {
			槽位[局.Key] = 偏移
			偏移 += 8
		}
	}
	// 参数也用槽位
	for _, 参 := range f.Params {
		if _, 有 := 寄存器映射[参.Key]; !有 {
			槽位[参.Key] = 偏移
			偏移 += 8
		}
	}
	// 临时值 t*：不分配槽位（寄存器分配应该处理它们）
	// 但如果寄存器分配没给它们寄存器，就用一个大偏移兜底
	for i := 0; i < 16; i++ {
		名 := fmt.Sprintf("t%d", i)
		if _, 有 := 寄存器映射[名]; !有 {
			槽位[名] = 偏移
			偏移 += 8
		}
	}
	// 动态帧大小：64（帧指针）+ 槽位数量 × 8，至少 64，16 字节对齐
	最大偏移 := 0
	for _, 偏移 := range 槽位 {
		if 偏移 > 最大偏移 {
			最大偏移 = 偏移
		}
	}
	帧大小 := 64 + (最大偏移 - 56)
	if 帧大小 < 64 {
		帧大小 = 64
	}
	帧大小 = (帧大小 + 15) &^ 15
	if 帧大小 < 80 {
		帧大小 = 80
	}
	f.帧大小 = 帧大小
	fmt.Fprintf(b, "\n.globl _%s\n_%s:\n  sub sp, sp, #%d\n  stp x29, x30, [sp, #%d]\n  add x29, sp, #%d\n", f.Name, f.Name, 帧大小, 帧大小, 帧大小)
	参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
	for j, 参 := range f.Params {
		if j < len(参数寄存器) {
			寄存器映射[参.Key] = 参数寄存器[j]
		} else {
			偏移参 := 8 + (j-8)*8
			if _, 有 := 槽位[参.Key]; !有 {
				槽位[参.Key] = 偏移参
			}
		}
	}
	for i := range f.Insts {
		f.发指令ARM64(b, &f.Insts[i], i, 寄存器映射, 槽位)
	}
	// 注意：不在这里加尾声——ret 指令自己负责恢复帧
}

func (f *函数) 发指令ARM64(b *strings.Builder, 条 *指令, i int, 寄存器映射 map[string]string, 槽位 map[string]int) {
	switch 条.Op {
	case "decl":
		fmt.Fprintf(b, "  mov x0, #0\n  str x0, [%s]\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
	case "assign":
		if 是数字(条.ArgB) {
			fmt.Fprintf(b, "  mov x0, #%s\n  str x0, [%s]\n", 条.ArgB, f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		} else {
			fmt.Fprintf(b, "  ldr x0, [%s]\n  str x0, [%s]\n", f.寻址ARM64(条.ArgB, 寄存器映射, 槽位), f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		}
	case "bin":
		操作符 := 条.ArgB
		if len(条.Args) < 2 {
			fmt.Fprintf(b, "  /* unimpl bin: %s */\n", 操作符)
			break
		}
		左, 右 := 条.Args[0], 条.Args[1]
		switch 操作符 {
		case "add", "plus":
			fmt.Fprintf(b, "  ldr x0, [%s]\n  ldr x1, [%s]\n  add x0, x0, x1\n  str x0, [%s]\n", f.寻址ARM64(左, 寄存器映射, 槽位), f.寻址ARM64(右, 寄存器映射, 槽位), f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		case "sub", "minus":
			fmt.Fprintf(b, "  ldr x0, [%s]\n  ldr x1, [%s]\n  sub x0, x0, x1\n  str x0, [%s]\n", f.寻址ARM64(左, 寄存器映射, 槽位), f.寻址ARM64(右, 寄存器映射, 槽位), f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		case "mul":
			fmt.Fprintf(b, "  ldr x0, [%s]\n  ldr x1, [%s]\n  mul x0, x0, x1\n  str x0, [%s]\n", f.寻址ARM64(左, 寄存器映射, 槽位), f.寻址ARM64(右, 寄存器映射, 槽位), f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		case "div":
			fmt.Fprintf(b, "  ldr x0, [%s]\n  ldr x1, [%s]\n  sdiv x0, x0, x1\n  str x0, [%s]\n", f.寻址ARM64(左, 寄存器映射, 槽位), f.寻址ARM64(右, 寄存器映射, 槽位), f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		}
	case "cmp":
		比较符 := 条.ArgB
		if len(条.Args) < 2 {
			fmt.Fprintf(b, "  /* unimpl cmp: %s */\n", 比较符)
			break
		}
		左, 右 := 条.Args[0], 条.Args[1]
		fmt.Fprintf(b, "  ldr x0, [%s]\n  ldr x1, [%s]\n  cmp x0, x1\n", f.寻址ARM64(左, 寄存器映射, 槽位), f.寻址ARM64(右, 寄存器映射, 槽位))
		switch 比较符 {
		case "lt":
			b.WriteString("  cset x0, lt\n")
		case "le":
			b.WriteString("  cset x0, le\n")
		case "gt":
			b.WriteString("  cset x0, gt\n")
		case "ge":
			b.WriteString("  cset x0, ge\n")
		case "eq":
			b.WriteString("  cset x0, eq\n")
		case "ne":
			b.WriteString("  cset x0, ne\n")
		}
		fmt.Fprintf(b, "  str x0, [%s]\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
	case "if":
		fmt.Fprintf(b, "  ldr x0, [%s]\n  cbz x0, .endif_%d\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位), i)
	case "else":
		fmt.Fprintf(b, "  b .endif_%d\n", i)
	case "endif":
		fmt.Fprintf(b, ".endif_%d:\n", i)
	case "loop":
		fmt.Fprintf(b, ".loop_%d:\n", i)
	case "loopcheck":
		fmt.Fprintf(b, "  ldr x0, [%s]\n  cbz x0, .loopend_%d\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位), i)
	case "loopend":
		fmt.Fprintf(b, "  b .loop_%d\n.loopend_%d:\n", i, i)
	case "break":
		fmt.Fprintf(b, "  b .loopend_%d\n", i)
	case "continue":
		fmt.Fprintf(b, "  b .loop_%d\n", i)
	case "ret":
		fmt.Fprintf(b, "  ldr x0, [%s]\n  ldp x29, x30, [sp, #%d]\n  add sp, sp, #%d\n  ret\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位), f.帧大小, f.帧大小)
	case "retunit", "retzero":
		fmt.Fprintf(b, "  mov x0, #0\n  ldp x29, x30, [sp, #%d]\n  add sp, sp, #%d\n  ret\n", f.帧大小, f.帧大小)
	case "call":
		参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
		for j, 参 := range 条.Args {
			if j < len(参数寄存器) {
				fmt.Fprintf(b, "  ldr %s, [%s]\n", 参数寄存器[j], f.寻址ARM64(参, 寄存器映射, 槽位))
			}
		}
		fmt.Fprintf(b, "  bl _%s\n", 条.ArgB)
		if 条.ArgA != "" {
			fmt.Fprintf(b, "  str x0, [%s]\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
		}
	case "errcheck":
		fmt.Fprintf(b, "  bl rt_err_peek\n  cbz x0, .ok_%d\n  ret\n.ok_%d:\n", i, i)
	case "textlit":
		if 条.ArgA != "" {
			// 字符串字面量：需要 .data 段标签 + 链接器支持，本阶段降级为空操作
			fmt.Fprintf(b, "  /* textlit %s (未实现) */\n", 条.ArgB)
		}
	case "printi64":
		fmt.Fprintf(b, "  ldr x0, [%s]\n  bl rt_print_i64\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
	case "printtext":
		fmt.Fprintf(b, "  ldr x0, [%s]\n  bl rt_print_text\n", f.寻址ARM64(条.ArgA, 寄存器映射, 槽位))
	default:
		fmt.Fprintf(b, "  /* unimpl: %s */\n", 条.Op)
	}
}

func (f *函数) 寻址ARM64(操作数 string, 寄存器映射 map[string]string, 槽位 map[string]int) string {
	if 操作数 == "" {
		return "x29, #0"
	}
	// 寄存器映射不用于内存操作——所有变量用栈槽
	if 偏移, 有 := 槽位[操作数]; 有 {
		if 偏移 == 0 {
			return "x29, #0"
		}
		return fmt.Sprintf("x29, #-%d", 偏移)
	}
	if 是数字(操作数) {
		return "x0"
	}
	return "x29, #0"
}

// 汇编WASM 把三地址程序落成 WebAssembly 文本格式（WAT）。
// 最小实现：支持 decl/assign/bin/cmp/if/else/endif/loop/loopcheck/loopend/break/continue/ret/call/print 指令。
// 变量映射：参数 → local 0..N-1，局部变量 → local N..，临时 t0..t15 → local 后。
func (p *模块) 汇编WASM() (string, error) {
	var b strings.Builder
	b.WriteString("(module\n")
	// 导入 printf（用于 print 指令）
	b.WriteString("  (import \"env\" \"printf\" (func $printf (param i32)))\n")
	for _, f0 := range p.Fns {
		f := &函数{FuncProgram: f0}
		if f.IsExt {
			continue
		}
		f.发WASM(&b)
	}
	// main：调 rule，返回 0
	b.WriteString("\n(func $main (export \"_start\")\n")
	b.WriteString("  call $rule\n  drop\n  (i32.const 0)\n  return\n)\n")
	b.WriteString(")\n")
	return b.String(), nil
}

// wasm 局部变量槽：参数 0..P-1，局部 P..P+L-1，临时 P+L..
func (f *函数) wasm局部槽() map[string]int {
	槽 := map[string]int{}
	参数数 := len(f.Params)
	for j, 参 := range f.Params {
		槽[参.Key] = j
	}
	for j, 局 := range f.Locals {
		槽[局.Key] = 参数数 + j
	}
	for i := 0; i < 16; i++ {
		名 := fmt.Sprintf("t%d", i)
		槽[名] = 参数数 + len(f.Locals) + i
	}
	return 槽
}

func (f *函数) wasm地址(b *strings.Builder, 操作数 string, 槽 map[string]int) {
	if 操作数 == "" {
		b.WriteString("(i32.const 0)\n")
		return
	}
	if 是数字(操作数) {
		fmt.Fprintf(b, "(i32.const %s)\n", 操作数)
		return
	}
	if 偏移, 有 := 槽[操作数]; 有 {
		fmt.Fprintf(b, "(local.get %d)\n", 偏移)
		return
	}
	// 全局或未知：当作 local 0
	b.WriteString("(local.get 0)\n")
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
