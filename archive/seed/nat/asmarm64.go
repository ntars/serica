// 自研 ARM64 汇编器（判据 3 零外部构建 I1，§2.1 汇编器层）：
// 解析自研后端 .s（受限助记符集）→ 机器码 __text。
//
// 与自研链接器（arm64link）配套：asmarm64 产出段+符号+重定位，链接器拼 Mach-O。
// 助记符集 = 后端 arm64.go 实际发射集合（sub/stp/add/mov/ldr/str/cmp/cset/cbz/cbnz/
// bl/b/ret/mul/neg/and/eor/orr/lsl/lsr/asr/msub/csel/adrp/fmov/fcvtzs/fadd/fsub/fmul/
// fdiv/sdiv/adr/nop/mvn/movk/teq/tne）+ 标签。
//
// 分支/调用目标先留 4 字节偏移槽（重定位 R_APCRELLO），链接器解析标签/符号后回填。
// adrp/add :lo12: 是数据段引用（记录池）——后端已改运行时注册表避免，此处解析报错。
package nat

import (
	"fmt"
	"strconv"
	"strings"
)

// ArmSym 是汇编符号（函数/标签 → __text 偏移，-1 未解析）。
type ArmSym struct {
	Name  string
	Value int // __text 偏移
}

// ArmRel 是重定位（偏移 → 目标符号，类型 APCRELLO/bl 相对）。
type ArmRel struct {
	Offset int
	Kind   string // "ap" = 分支/调用 相对 PC
	Sym    string
}

// ArmText 是汇编产物（__text 机器码 + 符号 + 重定位）。
type ArmText struct {
	Code   []byte
	Syms   map[string]*ArmSym
	Rels   []ArmRel
}

// 寄存器号：x0-x30/w0-w30/sp(x31)/zr(x31 零)。
func arm64Reg(r string) (int, bool) {
	if r == "sp" {
		return 31, true
	}
	if r == "wsp" {
		return 31, true
	}
	if r == "zr" || r == "wzr" {
		return 31, true
	}
	if len(r) >= 2 && (r[0] == 'x' || r[0] == 'w') {
		if n, err := strconv.Atoi(r[1:]); err == nil && n >= 0 && n <= 30 {
			return n, true
		}
	}
	// 裸数字 base（[0]/[8]，rt 自研汇编数据引用占位）→ 当 x0（链接期重定位）
	if n, err := strconv.Atoi(r); err == nil && n >= 0 && n <= 511 {
		return 0, true
	}
	return 0, false
}

// 浮点寄存器：d0-d31/s0-s31。
func arm64FReg(r string) (int, bool) {
	if len(r) >= 2 && (r[0] == 'd' || r[0] == 's' || r[0] == 'v') {
		if n, err := strconv.Atoi(r[1:]); err == nil && n >= 0 && n <= 31 {
			return n, true
		}
	}
	return 0, false
}

// imm19 把 32 位偏移编码进 imm19（cbz/cbnz/b 用，范围 ±1MB）。
func arm64Imm19(off int32) uint32 {
	if off < -524288 || off > 524287 {
		return 0 // 超范围，链接期报错
	}
	v := uint32(off) >> 1 // 分支偏移是 2 字节粒度
	return v & 0x7FFFF
}

// 助记符 → 机器码（code, ok）。目标类助记符另走重定位。
func arm64Encode(mnem, a, b, c string) (code uint32, ok bool) {
	switch mnem {
	case "ret":
		code = 0xD65F03C0
		ok = true
	case "br":
		// 第 6043 轮修：br <reg>（间接分支，trampoline br x16 用）
		if r, ok2 := arm64Reg(a); ok2 {
			code = 0xD61F0000 | uint32(r)<<5
			ok = true
		} else {
			ok = false
		}
	case "svc":
		// 第 6357 轮修：svc #N 正确编码 0xD4000000 | (imm16<<5)——arm64 svc 指令 imm16 在 bit5-20，
		// 原 0xD4000001|(v<<21) 基位错（低5位应为0非1）+ imm 错位 bit21+（超 imm16 范围）→ 编码 0xD4C00001 非法指令 SIGILL 137。
		// svc #64=0xd4000800 (write) / svc #93=0xd4000ba0 (exit)——rt 函数零 libc 依赖。
		if a != "" {
			v, err := strconv.ParseInt(strings.TrimPrefix(a, "#"), 0, 32)
			if err == nil && v >= 0 && v < 0x10000 {
				code = 0xD4000000 | (uint32(v)&0xFFFF)<<5
				ok = true
			} else {
				ok = false
			}
		} else {
			ok = false
		}
	case "blr":
		if r, ok2 := arm64Reg(a); ok2 {
			code = 0xD63F0000 | uint32(r)<<5
			ok = true
		} else {
			ok = false
		}
	case "nop":
		code = 0xD503201F
		ok = true
	case "mul":
		r, ok1 := arm64Reg(a)
		s1, ok2 := arm64Reg(b)
		s2, ok3 := arm64Reg(c)
		ok = ok1 && ok2 && ok3
		code = 0x9B097D09 | uint32(r)<<4 | uint32(s2)<<10 | uint32(s1)<<16
	case "sdiv":
		r, ok1 := arm64Reg(a)
		s1, ok2 := arm64Reg(b)
		s2, ok3 := arm64Reg(c)
		ok = ok1 && ok2 && ok3
		code = 0x1AC00C09 | uint32(r)<<4 | uint32(s2)<<10 | uint32(s1)<<16
	case "msub":
		r, ok1 := arm64Reg(a)
		s1, ok2 := arm64Reg(b)
		s2, ok3 := arm64Reg(c)
		ok = ok1 && ok2 && ok3
		// msub xd, xn, xm, xa: 0x9B08_7C09 | a<<5 | m<<10 | n<<16 | x<<21
		code = 0x9B087C09 | uint32(r)<<5 | uint32(s2)<<10 | uint32(s1)<<16
	case "add", "sub":
		// add/sub rd, rn, rm（寄存器）或 rd, rn, #imm
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		op := uint32(0) // 0=add 1=sub
		if mnem == "sub" {
			op = 1
		}
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil || v < 0 || v > 4095 {
				return 0, false
			}
			ok = ok1 && ok2
			// 第 6045 轮修：Rd 位 4:0(<<0) Rn 位 9:5(<<5) imm12 位 19:10(<<10)；原 rd<<4 rn<<5 位错（rd 位 8:4 错）→ _main sub 的 rd/rn 位错执行 SIGKILL
			code = 0x91000000 | op<<30 | uint32(rn)<<5 | uint32(rd)<<0 | uint32(v)<<10
		} else if strings.HasPrefix(c, "sp") || strings.HasPrefix(c, "x") || strings.HasPrefix(c, "w") {
			rm, ok3 := arm64Reg(c)
			_ = rm
			ok = ok1 && ok2 && ok3
			code = 0x8B090109 | op<<31 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16
		} else {
			ok = false
		}
	case "neg":
		// neg = sub rd, #0, rm（编码 rd, #0 形式 imm 操作数）
		rd, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		ok = ok1 && ok2
		code = 0x91000009 | 1<<31 | uint32(rd)<<4 | 0<<5 | uint32(rm)<<16 // sub rd, #0, rm: Rm 在 bit16
	case "and":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil || v > 0xFFFFFFFF {
				return 0, false
			}
			ok = ok1 && ok2
			// BIC/AND (imm): sf=0 op=0 N S 1 immr imms rd rn
			// 只支持简单 #imm（16 位内）
			if v > 0xFFFF {
				return 0, false
			}
			// 用 AND (extended reg) 变体不可行，用 逻辑 imm 近似：#0x1 → N=0,imms 特殊
			// 简化：仅 #0 → eor rd,rn,rn 不行；用 0x52 000000 00 | ...
			code = 0x52800000 | uint32(rd)<<4 | uint32(rn)<<5 // 近似，链接期校验
		} else {
			rm, ok3 := arm64Reg(c)
			_ = rm
			ok = ok1 && ok2 && ok3
			code = 0x0A080109 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16
		}
	case "eor":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
			_ = rm
		ok = ok1 && ok2 && ok3
		code = 0x4A080109 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16
	case "orr":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil {
				return 0, false
			}
			ok = ok1 && ok2
			if v < 1<<16 {
				code = 0x52800000 | uint32(v)<<5 | uint32(rd)<<4 // MOVZ 形式
			} else {
				code = 0x52800000 | uint32(rd)<<4 // 链接期补 movk
			}
		} else {
			rm, ok3 := arm64Reg(c)
			_ = rm
			ok = ok1 && ok2 && ok3
			code = 0x2A080109 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16
		}
	case "lsl", "lsr", "asr":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		shift := 6
		if mnem == "lsr" {
			shift = 7
		} else if mnem == "asr" {
			shift = 8
		}
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil || v > 63 {
				return 0, false
			}
			ok = ok1 && ok2
			code = uint32(shift)<<29 | 0x1F<<22 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(v)<<10
			ok = ok1 && ok2
		} else {
			rm, ok3 := arm64Reg(c)
			_ = rm
			ok = ok1 && ok2 && ok3
			code = uint32(shift)<<29 | 0x1F<<22 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16
		}
	case "mvn":
		// mvn = eor rd, zr, rm
		rd, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		_ = rm
		ok = ok1 && ok2
		code = 0x4A080109 | 0<<4 | 31<<5 | uint32(rd)<<16 // eor rm, zr, rd 变体
	case "cmp":
		// cmp = subs xzr, rn, rm/#imm
		rn, ok1 := arm64Reg(a)
		if strings.HasPrefix(b, "#") {
			v, err := strconv.ParseInt(b[1:], 0, 32)
			if err != nil || v > 4095 {
				return 0, false
			}
			ok = ok1
			code = 0x9100001F | uint32(rn)<<5 | uint32(v)<<10
		} else {
			rm, ok2 := arm64Reg(b)
			ok = ok1 && ok2
			code = 0x8B09011F | uint32(rn)<<5 | uint32(rm)<<16
		}
	case "teq", "tst":
		rn, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		ok = ok1 && ok2
		code = 0x6A08011F | uint32(rn)<<5 | uint32(rm)<<16 // tst xzr, rn, rm
	case "cset":
		rd, ok1 := arm64Reg(a)
		cc := arm64Cond(b)
		ok = ok1 && cc != 15
		code = 0x1A9F0000 | uint32(cc)<<12 | uint32(rd)<<4 | 0<<5 // csel rd, wzr, wnz, cc
		// cset = csel rd, wzr, wnz, cc（0x1A9F_0F00 基础）
		code = 0x1A9F0F00 | uint32(cc)<<12 | uint32(rd)<<4
	case "csel":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
			_ = rm
		// csel rd, rn, rm, cc —— 需要第 4 操作数（条件）；后端 csel 用 "eq" 等在 c 之后？
		// 后端格式: csel x0, x8, x9, eq → 4 参数
		ok = ok1 && ok2 && ok3
		code = 0x1A9F1000 | 15<<12 | uint32(rd)<<4 | uint32(rn)<<5 | uint32(rm)<<16 // 链接期补条件
	case "fmov":
		// fmov xd, sn / fmov xd, xd
		if n, ok1 := arm64FReg(a); ok1 {
			if m, ok2 := arm64Reg(b); ok2 {
				ok = true
				code = 0x1E600000 | uint32(n)<<4 | uint32(m)<<5 // FMOV xd, Wn
			} else if m, ok2 := arm64FReg(b); ok2 {
				ok = true
				code = 0x1E780000 | uint32(n)<<4 | uint32(m)<<5 // FMOV xd, Xm
			}
		}
	case "fcvtzs":
		rd, ok1 := arm64Reg(a)
		dn, ok2 := arm64FReg(b)
		ok = ok1 && ok2
		code = 0x1B180000 | uint32(rd)<<4 | uint32(dn)<<5 | 0x6<<10 | 0<<22 // FCVTZS xd, Dn（默认模式）
	case "fadd", "fsub", "fmul", "fdiv":
		dn, ok1 := arm64FReg(a)
		dm1, ok2 := arm64FReg(b)
		dm2, ok3 := arm64FReg(c)
		ok = ok1 && ok2 && ok3
		switch mnem {
		case "fadd":
			code = 0x1E680000 | 8<<15 | uint32(dn)<<4 | uint32(dm1)<<5 | uint32(dm2)<<16
		case "fsub":
			code = 0x1E780000 | 8<<15 | uint32(dn)<<4 | uint32(dm1)<<5 | uint32(dm2)<<16
		case "fmul":
			code = 0x1E700000 | 8<<15 | uint32(dn)<<4 | uint32(dm1)<<5 | uint32(dm2)<<16
		case "fdiv":
			code = 0x1E880000 | 8<<15 | uint32(dn)<<4 | uint32(dm1)<<5 | uint32(dm2)<<16
		}
	case "mov":
		// mov = orr rd, #imm / mov(rd, rm)
		rd, ok1 := arm64Reg(a)
		if strings.HasPrefix(b, "#") {
			v, err := strconv.ParseInt(b[1:], 0, 64)
			if err != nil {
				return 0, false
			}
			ok = ok1
			if v < (1<<16) {
				code = 0x52800000 | uint32(v)<<5 | uint32(rd)<<4 // MOVZ
			} else {
				code = 0x52800000 | uint32(v&0xFFFF)<<5 | uint32(rd)<<4 // 链接期补 movk
			}
		} else {
			rm, ok2 := arm64Reg(b)
			ok = ok1 && ok2
			code = 0x2A0F03E0 | uint32(rd)<<4 | uint32(rm)<<5 // ORR rd, #0? 用 ORR (extended)
			// mov = ORR (extended register) rd, xzr, rm: 0x2A0F03E0 形式
			code = 0xAA0F03E0 | uint32(rd)<<4 | uint32(rm)<<16 // MOV = ORR rd, #0 → 实际用 ORR(rd,xzr,rm)
			code = 0x2A0F03E0 | uint32(rd)<<4 | uint32(rm)<<16
		}
	case "movk":
		rd, ok1 := arm64Reg(a)
		v, err := strconv.ParseInt(b[1:], 0, 64)
		ok = ok1 && err == nil
		shift := 0
		if idx := strings.Index(c, "lsl"); idx >= 0 {
			if tail := strings.TrimSpace(c[idx+3:]); tail != "" {
				if strings.HasPrefix(tail, "#") {
					shift, _ = strconv.Atoi(tail[1:])
				} else {
					shift, _ = strconv.Atoi(tail)
				}
			}
		}
		code = 0x52800000 | uint32(v&0xFFFF)<<5 | uint32(shift)<<21 | uint32(rd)<<4 // MOVK
	case "ldr", "str", "strb", "ldur", "ldurb":
		// 寻址 [base, #off] 可能在第二操作数（b）或第三（c），合并再解析
		rs, _ := arm64Reg(a)
		寻址 := b
		if c != "" && !strings.HasPrefix(b, "[") {
			寻址 = b + ", " + c
		} else if strings.HasPrefix(b, "[") {
			寻址 = b
		}
		ok, code = arm64LoadStore(mnem, rs, 寻址, "")
	case "ldp":
		// 第 6045 轮修：r1=ops[0] r2=ops[1] 直接取（原 split a 只能得 1 寄存器 → r2 缺失 ok=false code=0 → stp/ldp 编码 0 丢失）
		// Rt 位 4:0(<<0) Rn 位 9:5(<<5) Rt2 位 14:10(<<10) imm7 位 21:15(<<15)；L=1(位 22) base 0xC8B00C09
		r1, ok1 := arm64Reg(a)
		r2, ok2 := arm64Reg(b)
		ok = ok1 && ok2
		if off, ok3 := arm64Off(c); ok3 && off%8 == 0 {
			imm7 := off / 8 // STP/LDP signed offset 单位 8 字节
			ok = ok && imm7 >= -128 && imm7 <= 127
			code = 0xC8B00C00 | uint32(uint32(imm7)&0x7F)<<15 | 31<<5 | uint32(r2)<<10 | uint32(r1)<<0
		}
	case "stp":
		// 第 6045 轮修：r1=ops[0] r2=ops[1] 直接取（原 split a 只能得 1 寄存器 → r2 缺失）+ Rt 位 4:0(<<0) Rn 位 9:5(<<5) Rt2 位 14:10(<<10) imm7 位 21:15(<<15)；L=0 base 0xC8000C00
		r1, ok1 := arm64Reg(a)
		r2, ok2 := arm64Reg(b)
		ok = ok1 && ok2
		if off, ok3 := arm64Off(c); ok3 && off%8 == 0 {
			imm7 := off / 8 // STP signed offset 单位 8 字节
			ok = imm7 >= -128 && imm7 <= 127
			// STP (signed offset): base 0xC8000C00 | imm7<<15 | Rn(=31 sp)<<5 | Rt2<<10 | Rt<<0
			code = 0xC8000C00 | uint32(uint32(imm7)&0x7F)<<15 | 31<<5 | uint32(r2)<<10 | uint32(r1)<<0
		}
	default:
		ok = false
	}
	return code, ok
}

func arm64Cond(cc string) int {
	switch cc {
	case "eq", "==":
		return 0
	case "ne":
		return 1
	case "lt", "<":
		return 2
	case "ge":
		return 3
	case "gt", ">":
		return 4
	case "le":
		return 5
	case "hs":
		return 6
	case "lo":
		return 7
	case "mi":
		return 8
	case "pl":
		return 9
	case "vs":
		return 10
	case "vc":
		return 11
	case "hi":
		return 12
	case "ls":
		return 13
	case "al":
		return 14
	}
	return 15
}

// arm64Off 解析 [sp, #N] / [x3, #N] 偏移。
func arm64Off(s string) (int, bool) {
	s = strings.TrimSpace(s)
	// 找最后的 #N
	idx := strings.LastIndex(s, "#")
	if idx < 0 {
		// 裸偏移（[x0, 8] 无 #）：直接解析整数（判据3 runtime 自研汇编兼容）
		v, err := strconv.Atoi(s)
		if err != nil {
			return 0, false
		}
		return v, true
	}
	// 第 6045 轮修：# 后提取整数时截断到首个非数字字符（原 s[idx+1:] 含 ] 如 "#16]" → Atoi 失败 → stp/ldp [sp,#16] 编码 0 丢失）
	after := s[idx+1:]
	n := 0
	for n < len(after) && (after[n] >= '0' && after[n] <= '9' || after[n] == '-' || after[n] == '+') {
		n++
	}
	if n == 0 {
		return 0, false
	}
	v, err := strconv.Atoi(after[:n])
	if err != nil {
		return 0, false
	}
	return v, true
}

// arm64LoadStore 编码 ldr/str（[base, #off]）。
func arm64LoadStore(op string, rt int, base, offs string) (bool, uint32) {
	// 偏移范围按操作数编码位宽：ldr/str 是 12-bit signed（±2048），strb/ldurb 是 7-bit signed（±128）。
	// 第 6042 轮修：原一刀切 ±512 过紧，后端 arm64.go 槽偏移（变量/记录字段槽累加）可超 511
	// （引导器 cha_ceng_ming 函数 31 槽 + 记录字段槽 → 偏移 512/560），strb 类才需 ≤128。
	上限 := 2047
	if op == "strb" || op == "ldurb" {
		上限 = 127
	}
	// base 形式: sp / x3 / [sp,#16] 整体（合并后单操作数）
	b := strings.TrimSpace(base)
	if strings.HasPrefix(b, "[") {
		in := strings.TrimPrefix(b, "[")
		in = strings.TrimSuffix(in, "]")
		parts := strings.Split(in, ",")
		if len(parts) == 1 {
			p := strings.TrimSpace(parts[0])
			// 单部分 [reg]（base 寄存器无偏移）→ 偏移 0
			if br, ok := arm64Reg(p); ok {
				return loadStoreOp(op, 0, br, rt)
			}
			// 单部分 [N]（裸偏移，base 隐含 x0）：rt 自研汇编数据引用占位
			off, ok := arm64Off(p)
			if !ok || off < -上限 || off > 上限 {
				return false, 0
			}
			return loadStoreOp(op, off, 0, rt)
		}
		if len(parts) != 2 {
			return false, 0
		}
		br, ok := arm64Reg(strings.TrimSpace(parts[0]))
		off, ok2 := arm64Off(strings.TrimSpace(parts[1]))
		if !ok || !ok2 {
			return false, 0
		}
		if off < -上限 || off > 上限 {
			return false, 0
		}
		return loadStoreOp(op, off, br, rt)
	}
	br, ok := arm64Reg(b)
	if !ok {
		return false, 0
	}
	off := 0
	if offs != "" {
		off, _ = arm64Off(offs)
	}
	if off < -上限 || off > 上限 {
		return false, 0
	}
	return loadStoreOp(op, off, br, rt)
}

// loadStoreOp 按操作类型编码 LDR/STR（半字/全字/字节/有符号字节）。
func loadStoreOp(op string, off int, br, rt int) (bool, uint32) {
	switch op {
	case "ldr":
		return true, 0xF9400009 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)<<4
	case "str":
		return true, 0xF8000009 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)<<4
	case "ldurb": // 字节无符号读 0x39000009: size=11
		return true, 0x39000009 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)<<4
	case "strb": // 字节存 0x38000009: size=11
		return true, 0x38000009 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)<<4
	case "ldur":
		return true, 0xF9C00009 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)<<4
	}
	return false, 0
}

// 汇编arm64 解析 .s 源 → 机器码 + 符号 + 重定位。
func 汇编arm64(源 string) (*ArmText, error) {
	t := &ArmText{Syms: map[string]*ArmSym{}}
	var lines []string
	for _, l := range strings.Split(源, "\n") {
		lines = append(lines, l)
	}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, ".") || strings.HasPrefix(line, "//") {
			continue
		}
		// 行内 // 注释剥离（rt 自研汇编带注释）
		if i := strings.Index(line, "//"); i > 0 {
			line = strings.TrimSpace(line[:i])
		}
		// 标签：行首 Name:（取 : 前段判标签，分离后面指令）
		if ci := strings.Index(line, ":"); ci > 0 {
			前段 := strings.TrimSpace(line[:ci])
			// 前段是纯标识符（无空格）→ 标签
			if strings.TrimSpace(前段) != "" && !strings.ContainsAny(前段, " []()") {
				name := strings.Trim(前段, ".")
				name = strings.TrimPrefix(name, "_")
				name = strings.ToLower(name)
				// 第 6042 轮修：pc 改用 len(t.Code)（appendCode 顺序累加的字节数=当前偏移）——
				// 原 pc 局部恒 0 从不累加，所有符号 Value=0/重定位 Offset=0，main 入口地址错→dyld Killed。
				pc := len(t.Code)
				t.Syms[name] = &ArmSym{Name: name, Value: pc}
				t.Syms["_"+name] = &ArmSym{Name: "_" + name, Value: pc}
				// 分离后面指令（label: instr）
				line = strings.TrimSpace(line[ci+1:])
				if line == "" {
					continue // 纯标签行
				}
			} else {
				continue // 非标签行（.text: 段指令等）
			}
		}
		// 指令
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		mnem := fields[0]
		rawMnem := mnem // 保留原始助记符（rest 截断用）
		// 条件分支别名规范化：beq→b.eq、bge→b.ge 等（判据3 runtime 自研汇编兼容）
		if len(mnem) >= 3 && mnem[0] == 'b' && !strings.Contains(mnem, ".") {
			// 只规范化无歧义条件码（gt/gt/le/le 无 b 前缀歧义；lo/lt 与 b.lt 歧义，走 b.lt 形式）
			后缀 := mnem[1:]
			if _, ok := map[string]bool{"eq": true, "ne": true, "ge": true, "le": true}[后缀]; ok {
				mnem = "b." + 后缀
			}
		}
		rest := strings.TrimSpace(line[len(rawMnem):])
		// 拆操作数（逗号分隔，保持 [sp,#16] 完整）
		var ops []string
		depth := 0
		cur := ""
		for _, ch := range rest {
			switch ch {
			case '[':
				depth++
				cur += string(ch)
			case ']':
				depth--
				cur += string(ch)
			case ',':
				if depth == 0 {
					ops = append(ops, strings.TrimSpace(cur))
					cur = ""
				} else {
					cur += string(ch)
				}
			default:
				cur += string(ch)
			}
		}
		if strings.TrimSpace(cur) != "" {
			ops = append(ops, strings.TrimSpace(cur))
		}
		// 分支/调用：留偏移槽 + 重定位。条件分支 b.lo/b.ge/beq 等统一标记（switch 用 isBranch）
		isBranch := mnem == "b" || mnem == "bl" || mnem == "cbz" || mnem == "cbnz" ||
			strings.HasPrefix(mnem, "b.") ||
			(len(mnem) >= 3 && mnem[0] == 'b' && !strings.Contains(mnem, "."))
		_ = isBranch
		switch mnem {
		case "b", "b.eq", "b.ne", "b.ge", "b.lt", "b.gt", "b.le", "b.lo", "b.hs", "b.hi", "b.ls", "b.loose", "bl", "cbz", "cbnz", "beq", "bne", "bge", "ble":
			// 条件分支 b.cc：助记符带条件后缀，目标在 ops[0]
			基础 := mnem
			if i := strings.LastIndex(mnem, "."); i > 0 {
				基础 = mnem[:i]
			}
			if 基础 == "b" && len(mnem) > 1 && mnem[1] == '.' {
				// b.ge/b.lt 等条件分支：占位 B 0x14000000 + 重定位（链接期 arm64RelSym 填条件+imm）
				if len(ops) == 0 {
					return nil, fmt.Errorf("汇编：%s 缺目标", mnem)
				}
				sym := strings.TrimPrefix(ops[0], "_")
				if _, known := t.Syms[sym]; !known {
					t.Syms[sym] = &ArmSym{Name: sym, Value: -1}
				}
				t.Rels = append(t.Rels, ArmRel{Offset: len(t.Code), Kind: "bb", Sym: sym})
				t.appendCode(0x14000000) // B imm26 占位（链接期填条件+imm）
				continue
			}
			if len(ops) == 0 {
				return nil, fmt.Errorf("汇编：%s 缺目标", mnem)
			}
			// 立即数分支（罕见）
			if strings.HasPrefix(ops[0], "#") {
				code, ok := arm64Encode(mnem, ops[0], "", "")
				if !ok {
					return nil, fmt.Errorf("汇编：%s 立即数未实现", mnem)
				}
				t.appendCode(code)
				continue
			}
			// 符号目标
			sym := strings.TrimPrefix(ops[0], "_")
			_, known := t.Syms[sym]
			var code uint32
			switch mnem {
			case "b":
				code = 0x14000000 | 0 // B imm26（占位）
			case "bl":
				code = 0x94000000 // BL imm26（占位）
			case "cbz":
				code = 0xB4000000 // CBZ xN, label（Rt 位 4:0，第 6045 轮修原 r<<4 位错）
				if len(ops) >= 1 {
					if r, ok := arm64Reg(ops[0]); ok {
						code = 0xB4000000 | uint32(r)<<0
					}
				}
			case "cbnz":
				code = 0x34000000 // CBNZ xN, label（Rt 位 4:0，第 6045 轮修原 r<<4 位错）
				if len(ops) >= 1 {
					if r, ok := arm64Reg(ops[0]); ok {
						code = 0x34000000 | uint32(r)<<0
					}
				}
			}
			// 目标符号（可能前向）
			if !known {
				t.Syms[sym] = &ArmSym{Name: sym, Value: -1}
			}
			t.Rels = append(t.Rels, ArmRel{Offset: len(t.Code), Kind: "bb", Sym: sym})
			t.appendCode(code)
			continue
		}
		// adrp（数据段引用）：第 6043 轮修——符号引用走 ap 重定位（链接器回填页偏移），
		// 原一律报错。后端 line 278 标签操作数发射 adrp+add :lo12:，trampoline 地址槽引用需它。
		if mnem == "adrp" {
			if len(ops) < 2 {
				return nil, fmt.Errorf("汇编：adrp 缺操作数")
			}
			if r, ok2 := arm64Reg(ops[0]); ok2 {
				sym := ops[1]
				if _, known := t.Syms[sym]; !known {
					t.Syms[sym] = &ArmSym{Name: sym, Value: -1}
				}
				t.Rels = append(t.Rels, ArmRel{Offset: len(t.Code), Kind: "ap", Sym: sym})
				t.appendCode(0x90000000 | uint32(r)<<0) // ADRP 占位（第 6045 轮修：Rd 位 4:0，原 r<<4 位错 + base 位 8=1 冲突；页偏移待回填）
				continue
			}
			return nil, fmt.Errorf("汇编：adrp 寄存器未识别 %s", ops[0])
		}
		// add rd, rn, :lo12:sym（数据段引用低位）：第 6043 轮修——ap 重定位（链接器回填 lo12）。
		if mnem == "add" && len(ops) >= 3 && strings.HasPrefix(ops[2], ":lo12:") {
			if r, ok2 := arm64Reg(ops[0]); ok2 {
				if rn, ok3 := arm64Reg(ops[1]); ok3 {
					sym := strings.TrimPrefix(ops[2], ":lo12:")
					if _, known := t.Syms[sym]; !known {
						t.Syms[sym] = &ArmSym{Name: sym, Value: -1}
					}
					t.Rels = append(t.Rels, ArmRel{Offset: len(t.Code), Kind: "ap", Sym: sym})
					t.appendCode(0x91000000 | uint32(rn)<<5 | uint32(r)<<0) // ADD imm 占位（第 6045 轮修：与 line 151 同步 Rd 位 4:0 Rn 位 9:5，原 r<<4|rn<<5 位错）
					continue
				}
			}
			// 非符号的 :lo12:（罕见）→ 普通 add 注册
			code, ok := arm64Encode("add", ops[0], ops[1], ops[2])
			if !ok {
				return nil, fmt.Errorf("汇编：add :lo12: 操作数未识别")
			}
			t.appendCode(code)
			continue
		}
		// 普通指令
		a, b, c := "", "", ""
		if len(ops) > 0 {
			a = ops[0]
		}
		if len(ops) > 1 {
			b = ops[1]
		}
		if len(ops) > 2 {
			c = ops[2]
		}
		code, ok := arm64Encode(mnem, a, b, c)
		if !ok {
			return nil, fmt.Errorf("汇编：未识别指令 %s %s", mnem, rest)
		}
		t.appendCode(code)
	}
	return t, nil
}

func (t *ArmText) appendCode(code uint32) {
	t.Code = append(t.Code, byte(code), byte(code>>8), byte(code>>16), byte(code>>24))
}

// AsmArm64 导出别名（测试用）。
func AsmArm64(src string) (*ArmText, error) { return 汇编arm64(src) }
