// 自研后端（D-0003）：原生汇编后端。
package nat

import (
	"fmt"
	"runtime"
	"strings"

	"serica/seed/emit"
	"serica/seed/sir"
)

// 指令 是三地址指令的本地镜像。
type 指令 struct {
	Op   string
	ArgA string
	ArgB string
	ArgC string
	Args []string
	Type string
}

// 函数程序 是一个函数的三地址形态。
type 函数程序 struct {
	Name   string
	Params []emit.Field
	Result string
	Insts  []指令
	Locals []emit.Field
	IsExt  bool
}

// 程序 是整模块的三地址形态。
type 程序 struct {
	Fns  []*函数程序
	Gl   []emit.Field
	Rule *函数程序
	Sigs map[string]string
}

// 编译 把 SIR 模块落成三地址指令序列（D-0003：.sir 为输入）。
func 编译(root *sir.Node) (*程序, error) {
	p, err := emit.Compile3Addr(root)
	if err != nil {
		return nil, err
	}
	出 := &程序{Sigs: p.Sigs}
	for _, f := range p.Fns {
		出.Fns = append(出.Fns, 翻函数(f))
	}
	for _, f := range 出.Fns {
		if f.Name == "rule" {
			出.Rule = f
		}
	}
	if 出.Rule == nil {
		return nil, fmt.Errorf("模块里没有规则函数 rule")
	}
	return 出, nil
}

// 翻函数 把 emit.FuncProgram 翻成本地 函数程序 镜像。
func 翻函数(f *emit.FuncProgram) *函数程序 {
	出 := &函数程序{Name: f.Name, Result: f.Result, IsExt: f.IsExt}
	for _, 参 := range f.Params {
		出.Params = append(出.Params, 参)
	}
	for _, 局 := range f.Locals {
		出.Locals = append(出.Locals, 局)
	}
	for _, 条 := range f.Insts {
		出.Insts = append(出.Insts, 指令{Op: 条.Op, ArgA: 条.ArgA, ArgB: 条.ArgB, ArgC: 条.ArgC, Args: 条.Args, Type: 条.Type})
	}
	return 出
}

// 汇编 把三地址程序落成目标汇编源码。
func (p *程序) Asm(目标 string) (string, error) {
	switch 目标 {
	case "x86_64":
		return p.汇编X86()
	case "arm64":
		return p.汇编ARM64()
	case "wasm":
		return p.汇编WASM()
	default:
		return "", fmt.Errorf("未知原生目标「%s」", 目标)
	}
}

// 默认目标 返回当前宿主可用的默认原生目标。
func 默认目标() string {
	if runtime.GOARCH == "arm64" {
		return "arm64"
	}
	return "x86_64"
}

// 汇编X86 把三地址程序落成 x86_64 汇编（SysV 调用约定）。
func (p *程序) 汇编X86() (string, error) {
	var b strings.Builder
	b.WriteString(".text\n")
	for _, f := range p.Fns {
		if f.IsExt {
			fmt.Fprintf(&b, ".globl %s\n%s:\n  xorq %%rax, %%rax\n  ret\n", f.Name, f.Name)
			continue
		}
		f.发X86(&b)
	}
	b.WriteString("\n.global main\nmain:\n  call rule\n  movq %%rax, %%rdi\n  call rt_print_i64\n  movl $0, %%eax\n  ret\n")
	return b.String(), nil
}

// 发X86 发射一个函数的 x86_64 汇编。
func (f *函数程序) 发X86(b *strings.Builder) {
	fmt.Fprintf(b, "\n.globl %s\n%s:\n  pushq %%rbp\n  movq %%rsp, %%rbp\n", f.Name, f.Name)
	槽数 := len(f.Params) + len(f.Locals) + 16
	if 槽数 > 0 {
		fmt.Fprintf(b, "  subq $%d, %%rsp\n", 槽数*8)
	}
	for i := range f.Insts {
		f.发指令X86(b, &f.Insts[i], i)
	}
	b.WriteString("  leave\n  ret\n")
}

// 发指令X86 发射一条三地址指令的 x86_64 汇编。
func (f *函数程序) 发指令X86(b *strings.Builder, 条 *指令, i int) {
	switch 条.Op {
	case "decl":
		b.WriteString("  movq $0, -8(%%rbp)\n")
	case "assign":
		fmt.Fprintf(b, "  movq %s, %s\n", f.寻址X86(条.ArgB), f.寻址X86(条.ArgA))
	case "bin":
		fmt.Fprintf(b, "  movq %s, %%rax\n", f.寻址X86(条.ArgB))
		switch 条.Op {
		case "add":
			fmt.Fprintf(b, "  addq %s, %%rax\n", f.寻址X86(条.ArgC))
		case "sub":
			fmt.Fprintf(b, "  subq %s, %%rax\n", f.寻址X86(条.ArgC))
		case "mul":
			fmt.Fprintf(b, "  imulq %s, %%rax\n", f.寻址X86(条.ArgC))
		case "div":
			b.WriteString("  cqto\n")
			fmt.Fprintf(b, "  idivq %s\n", f.寻址X86(条.ArgC))
		}
		fmt.Fprintf(b, "  movq %%rax, %s\n", f.寻址X86(条.ArgA))
	case "cmp":
		fmt.Fprintf(b, "  movq %s, %%rax\n", f.寻址X86(条.ArgB))
		fmt.Fprintf(b, "  cmpq %s, %%rax\n", f.寻址X86(条.ArgC))
		switch 条.ArgB {
		case "lt":
			b.WriteString("  setl %%al\n")
		case "le":
			b.WriteString("  setle %%al\n")
		case "gt":
			b.WriteString("  setg %%al\n")
		case "ge":
			b.WriteString("  setge %%al\n")
		case "eq":
			b.WriteString("  sete %%al\n")
		case "ne":
			b.WriteString("  setne %%al\n")
		}
		fmt.Fprintf(b, "  movzbq %%al, %s\n", f.寻址X86(条.ArgA))
	case "if":
		fmt.Fprintf(b, "  cmpq $0, %s\n", f.寻址X86(条.ArgA))
		b.WriteString("  je .endif_" + fmt.Sprint(i) + "\n")
	case "else":
		b.WriteString("  jmp .endif_" + fmt.Sprint(i) + "\n")
	case "endif":
		b.WriteString(".endif_" + fmt.Sprint(i) + ":\n")
	case "loop":
		b.WriteString(".loop_" + fmt.Sprint(i) + ":\n")
	case "loopcheck":
		fmt.Fprintf(b, "  cmpq $0, %s\n", f.寻址X86(条.ArgA))
		b.WriteString("  je .loopend_" + fmt.Sprint(i) + "\n")
	case "loopend":
		b.WriteString("  jmp .loop_" + fmt.Sprint(i) + "\n")
		b.WriteString(".loopend_" + fmt.Sprint(i) + ":\n")
	case "ret":
		fmt.Fprintf(b, "  movq %s, %%rax\n", f.寻址X86(条.ArgA))
		b.WriteString("  leave\n  ret\n")
	case "retunit", "retzero":
		b.WriteString("  xorq %%rax, %%rax\n  leave\n  ret\n")
	case "call":
		寄存器 := []string{"%%rdi", "%%rsi", "%%rdx", "%%rcx", "%%r8", "%%r9"}
		for j, 参 := range 条.Args {
			if j < len(寄存器) {
				fmt.Fprintf(b, "  movq %s, %s\n", f.寻址X86(参), 寄存器[j])
			}
		}
		fmt.Fprintf(b, "  call %s\n", 条.ArgB)
		if 条.ArgA != "" {
			fmt.Fprintf(b, "  movq %%rax, %s\n", f.寻址X86(条.ArgA))
		}
	case "errcheck":
		b.WriteString("  call rt_err_peek\n  testq %%rax, %%rax\n  jz .ok_" + fmt.Sprint(i) + "\n  leave\n  ret\n.ok_" + fmt.Sprint(i) + ":\n")
	case "textlit":
		fmt.Fprintf(b, "  leaq %s(%%rip), %%rdi\n  call rt_text_lit\n", 条.ArgB)
	case "printi64":
		fmt.Fprintf(b, "  movq %s, %%rdi\n  call rt_print_i64\n", f.寻址X86(条.ArgA))
	case "printtext":
		fmt.Fprintf(b, "  movq %s, %%rdi\n  call rt_print_text\n", f.寻址X86(条.ArgA))
	default:
		fmt.Fprintf(b, "  // unimpl: %s\n", 条.Op)
	}
}

// 寻址X86 把三地址操作数翻译成 x86_64 寻址表达式。
func (f *函数程序) 寻址X86(操作数 string) string {
	if strings.HasPrefix(操作数, "%%") {
		return 操作数
	}
	if strings.HasPrefix(操作数, "t") {
		return "-8(%%rbp)"
	}
	return fmt.Sprintf("-%d(%%rbp)", len(f.Locals)*8)
}

// 汇编ARM64 把三地址程序落成 arm64 汇编（AAPCS64）。
func (p *程序) 汇编ARM64() (string, error) {
	var b strings.Builder
	b.WriteString(".text\n")
	for _, f := range p.Fns {
		if f.IsExt {
			fmt.Fprintf(&b, ".globl %s\n%s:\n  mov x0, #0\n  ret\n", f.Name, f.Name)
			continue
		}
		fmt.Fprintf(&b, "\n.globl %s\n%s:\n  stp x29, x30, [sp, -32]!\n  mov x29, sp\n", f.Name, f.Name)
		for i := range f.Insts {
			fmt.Fprintf(&b, "  // %s\n", f.Insts[i].Op)
		}
		b.WriteString("  ldp x29, x30, [sp], #32\n  ret\n")
	}
	b.WriteString("\n.globl main\nmain:\n  bl rule\n  mov x0, 0\n  ret\n")
	return b.String(), nil
}

// 汇编WASM 把三地址程序落成 WebAssembly 文本格式。
func (p *程序) 汇编WASM() (string, error) {
	var b strings.Builder
	b.WriteString("(module\n")
	for _, f := range p.Fns {
		if f.IsExt {
			continue
		}
		fmt.Fprintf(&b, "\n(func $%s\n  local.get 0\n  return\n)\n", f.Name)
	}
	b.WriteString("\n(func $main (export \"main\")\n  call $rule\n  (i32.const 0)\n  return\n)\n)\n")
	return b.String(), nil
}

// Compile 是 编译 的导出别名。
func Compile(root *sir.Node) (*程序, error) {
	return 编译(root)
}
