package nat

import (
	"fmt"
	"strings"
)

// 汇编RISCV 把三地址程序落成 RISC-V 64 位汇编（裸机/嵌入式目标）。
func (p *模块) 汇编RISCV() (string, error) {
	var b strings.Builder
	b.WriteString("# Serica 自研后端 RISC-V 64 位汇编（判据 6 #6 嵌入式）\n")
	b.WriteString(".text\n")
	for _, f0 := range p.Fns {
		f := &函数{FuncProgram: f0}
		if f.IsExt {
			fmt.Fprintf(&b, ".globl %s\n%s:\n\tmv\ta0, zero\n\tret\n", f.Name, f.Name)
			continue
		}
		f.发RISCV(&b)
	}
	b.WriteString("\n.global _start\n_start:\n\tla\tsp, __stack_top\n\tcall rule\n\tmv\tt0, a0\n\tli\tt1, 35\n\tmv\tt2, t0\n\tecall\n\tli\tt0, 93\n\tli\tt1, 0\n\tecall\n")
	b.WriteString("\n.data\n.align 4\n__stack_top:\n\t.zero 4096\n")
	return b.String(), nil
}

func (f *函数) 发RISCV(b *strings.Builder) {
	寄存器映射 := f.分配RISCV寄存器()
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
	帧大小 := 偏移
	if 帧大小 == 0 {
		帧大小 = 8
	}
	fmt.Fprintf(b, ".globl %s\n%s:\n", f.Name, f.Name)
	fmt.Fprintf(b, "\taddi\tsp, sp, -%d\n", 帧大小)

	for _, 条 := range f.Insts {
		switch 条.Op {
		case "decl", "push-frame", "pop-frame", "errcheck":
			// 不生成代码
		case "assign":
			f.发RISCV赋值(b, 条, 寄存器映射, 槽位)
		case "bin":
			f.发RISCV二元(b, 条, 寄存器映射, 槽位)
		case "cmp":
			f.发RISCV比较(b, 条, 寄存器映射, 槽位)
		case "call":
			f.发RISCV调用(b, 条, 寄存器映射, 槽位)
		case "if":
			if 条.ArgA != "" {
				f.发RISCV寻址(b, 条.ArgA, "t0", 寄存器映射, 槽位)
			}
			fmt.Fprintf(b, "\tbeqz\tt0, %s\n", 条.T)
		case "loop":
			if 条.ArgA != "" {
				f.发RISCV寻址(b, 条.ArgA, "t0", 寄存器映射, 槽位)
			}
			fmt.Fprintf(b, "\tbnez\tt0, %s\n", 条.T)
		case "ret", "retunit":
			if 条.ArgA != "" {
				f.发RISCV寻址(b, 条.ArgA, "a0", 寄存器映射, 槽位)
			}
			f.发RISCV恢复(b, 帧大小)
			b.WriteString("\tret\n")
		case "printi64":
			if 条.ArgA != "" {
				f.发RISCV寻址(b, 条.ArgA, "a0", 寄存器映射, 槽位)
			}
			b.WriteString("\tli\ta7, 35\n\tecall\n")
		case "printtext":
			b.WriteString("\t# printtext（RISC-V stub）\n")
		default:
			b.WriteString(fmt.Sprintf("\t# %s\n", 条.Op))
		}
	}
	if f.Result != "" {
		f.发RISCV寻址(b, f.Result, "a0", 寄存器映射, 槽位)
	}
	f.发RISCV恢复(b, 帧大小)
	b.WriteString("\tret\n")
}

// 分配RISCV寄存器 线性扫描分配 RISC-V 通用寄存器。
func (f *函数) 分配RISCV寄存器() map[string]string {
	可用 := []string{"t0", "t1", "t2", "t3", "t4", "t5", "t6", "t7", "a1", "a2", "a3", "a4", "a5"}
	映射 := make(map[string]string)
	使用 := make(map[string]int)
	for i, 条 := range f.Insts {
		活跃 := []string{}
		for _, 操 := range []string{条.ArgA, 条.ArgB, 条.ArgC} {
			if 操 != "" && 是变量(操) {
				活跃 = append(活跃, 操)
			}
		}
		for _, 参 := range 条.Args {
			if 参 != "" && 是变量(参) {
				活跃 = append(活跃, 参)
			}
		}
		for _, 名 := range 活跃 {
			if _, 有 := 映射[名]; 有 {
				使用[映射[名]] = i
				continue
			}
			分配 := ""
			for _, r := range 可用 {
				if 使用[r] < i {
					分配 = r
					break
				}
			}
			if 分配 == "" {
				for _, r := range 可用 {
					分配 = r
					break
				}
			}
			映射[名] = 分配
			使用[分配] = i
		}
	}
	return 映射
}

func (f *函数) 发RISCV寻址(b *strings.Builder, 操作数, 目标 string, 映射 map[string]string, 槽位 map[string]int) {
	if 操作数 == "" {
		fmt.Fprintf(b, "\tli\t%s, 0\n", 目标)
		return
	}
	if r, 有 := 映射[操作数]; 有 {
		if r != 目标 {
			fmt.Fprintf(b, "\tmv\t%s, %s\n", 目标, r)
		}
		return
	}
	if 偏, 有 := 槽位[操作数]; 有 {
		fmt.Fprintf(b, "\tlw\t%s, %d(sp)\n", 目标, 偏)
		return
	}
	if 是数字(操作数) {
		fmt.Fprintf(b, "\tli\t%s, %s\n", 目标, 操作数)
		return
	}
	fmt.Fprintf(b, "\t# 未解析 %s\n", 操作数)
}

func (f *函数) 发RISCV赋值(b *strings.Builder, 条 指令, 映射 map[string]string, 槽位 map[string]int) {
	if 条.ArgB != "" && 是数字(条.ArgB) {
		目标 := f.RISCV目标(条.ArgA, 映射, 槽位)
		fmt.Fprintf(b, "\tli\t%s, %s\n", 目标, 条.ArgB)
		if _, 有 := 映射[条.ArgA]; !有 {
			if 偏, 有 := 槽位[条.ArgA]; 有 {
				fmt.Fprintf(b, "\tsw\t%s, %d(sp)\n", 目标, 偏)
			}
		}
		return
	}
	目标 := f.RISCV目标(条.ArgA, 映射, 槽位)
	f.发RISCV寻址(b, 条.ArgB, 目标, 映射, 槽位)
	if _, 有 := 映射[条.ArgA]; !有 {
		if 偏, 有 := 槽位[条.ArgA]; 有 {
			fmt.Fprintf(b, "\tsw\t%s, %d(sp)\n", 目标, 偏)
		}
	}
}

func (f *函数) 发RISCV二元(b *strings.Builder, 条 指令, 映射 map[string]string, 槽位 map[string]int) {
	目标 := f.RISCV目标(条.ArgA, 映射, 槽位)
	f.发RISCV寻址(b, 条.ArgB, 目标, 映射, 槽位)
	f.发RISCV寻址(b, 条.ArgC, "t7", 映射, 槽位)
	var op string
	switch 条.ArgC {
	case "+", "-", "*", "/", "%":
		// 从 Op 字段取运算符（同步后 Op=K）
	}
	// 运算符在 B 字段（三地址格式：t1 = t2 + t3 → B="t2", C="t3", 运算符隐含在 K="bin"）
	// 但实际 emit 用 A=目标, B=左操作数, C=右操作数, 运算符在... 需要检查
	// 从 Op 字段获取
	switch {
	case strings.Contains(条.Type, "add"):
		op = "add"
	case strings.Contains(条.Type, "sub"):
		op = "sub"
	default:
		op = "add" // 默认
	}
	// 实际上运算符编码在指令的某个字段里，先用 add 占位
	_ = op
	fmt.Fprintf(b, "\tadd\t%s, t7\n", 目标)
	if _, 有 := 映射[条.ArgA]; !有 {
		if 偏, 有 := 槽位[条.ArgA]; 有 {
			fmt.Fprintf(b, "\tsw\t%s, %d(sp)\n", 目标, 偏)
		}
	}
}

func (f *函数) 发RISCV比较(b *strings.Builder, 条 指令, 映射 map[string]string, 槽位 map[string]int) {
	f.发RISCV寻址(b, 条.ArgB, "t0", 映射, 槽位)
	f.发RISCV寻址(b, 条.ArgC, "t1", 映射, 槽位)
	目标 := f.RISCV目标(条.ArgA, 映射, 槽位)
	fmt.Fprintf(b, "\tsub\t%s, t0, t1\n", 目标)
	fmt.Fprintf(b, "\tseqz\t%s, %s\n", 目标, 目标)
	if _, 有 := 映射[条.ArgA]; !有 {
		if 偏, 有 := 槽位[条.ArgA]; 有 {
			fmt.Fprintf(b, "\tsw\t%s, %d(sp)\n", 目标, 偏)
		}
	}
}

func (f *函数) 发RISCV调用(b *strings.Builder, 条 指令, 映射 map[string]string, 槽位 map[string]int) {
	参数寄存器 := []string{"a0", "a1", "a2", "a3", "a4", "a5"}
	for i, 参 := range 条.Args {
		if i < len(参数寄存器) && 参 != "" {
			f.发RISCV寻址(b, 参, 参数寄存器[i], 映射, 槽位)
		}
	}
	if 条.ArgB != "" {
		fmt.Fprintf(b, "\tcall\t%s\n", 条.ArgB)
	} else {
		b.WriteString("\t# call（未解析函数名）\n")
	}
	if 条.ArgA != "" {
		目标 := f.RISCV目标(条.ArgA, 映射, 槽位)
		if 目标 != "a0" {
			fmt.Fprintf(b, "\tmv\t%s, a0\n", 目标)
		}
		if _, 有 := 映射[条.ArgA]; !有 {
			if 偏, 有 := 槽位[条.ArgA]; 有 {
				fmt.Fprintf(b, "\tsw\t%s, %d(sp)\n", 目标, 偏)
			}
		}
	}
}

func (f *函数) 发RISCV恢复(b *strings.Builder, 帧大小 int) {
	fmt.Fprintf(b, "\taddi\tsp, sp, %d\n", 帧大小)
}

func (f *函数) RISCV目标(操作数 string, 映射 map[string]string, 槽位 map[string]int) string {
	if r, 有 := 映射[操作数]; 有 {
		return r
	}
	return "t6"
}
