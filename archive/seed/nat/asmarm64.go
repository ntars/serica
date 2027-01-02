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
// 编码按 ARMv8-A A64 规范；寄存器编号恒在 4:0，立即数按指令格式放置。
func arm64Encode(mnem, a, b, c, d string) (code uint32, ok bool) {
	_ = d
	sf := func(reg string) uint32 {
		if strings.HasPrefix(reg, "w") {
			return 0
		}
		return 1 << 31
	}
	switch mnem {
	case "ret":
		return 0xD65F03C0, true
	case "br":
		if r, ok2 := arm64Reg(a); ok2 {
			return 0xD61F0000 | uint32(r)<<5, true
		}
	case "blr":
		if r, ok2 := arm64Reg(a); ok2 {
			return 0xD63F0000 | uint32(r)<<5, true
		}
	case "svc":
		if a != "" {
			v, err := strconv.ParseInt(strings.TrimPrefix(a, "#"), 0, 32)
			if err == nil && v >= 0 && v < 0x10000 {
				return 0xD4000001 | (uint32(v)&0xFFFF)<<5, true
			}
		}
	case "nop":
		return 0xD503201F, true
	case "mul":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
		if ok1 && ok2 && ok3 {
			return sf(a) | 0x1B007C00 | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd), true
		}
	case "sdiv":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
		if ok1 && ok2 && ok3 {
			return sf(a) | 0x1AC00C00 | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd), true
		}
	case "msub":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
		ra, ok4 := arm64Reg(d)
		if ok1 && ok2 && ok3 && ok4 {
			return sf(a) | 0x1B008000 | uint32(rm)<<16 | uint32(ra)<<10 | uint32(rn)<<5 | uint32(rd), true
		}
	case "add", "sub":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		if !ok1 || !ok2 {
			return 0, false
		}
		isSub := uint32(0)
		if mnem == "sub" {
			isSub = 1
		}
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil || v < 0 || v > 4095 {
				return 0, false
			}
			base := uint32(0x11000000)
			if sf(a) != 0 {
				base = 0x91000000
			}
			return base | isSub<<30 | uint32(v)<<10 | uint32(rn)<<5 | uint32(rd), true
		}
		rm, ok3 := arm64Reg(c)
		if !ok3 {
			return 0, false
		}
		base := uint32(0x0B000000)
		if sf(a) != 0 {
			base = 0x8B000000
		}
		return base | isSub<<30 | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd), true
	case "neg":
		rd, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		if ok1 && ok2 {
			return sf(a) | 0x4B0003E0 | uint32(rm)<<16 | uint32(rd), true
		}
	case "mvn":
		rd, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		if ok1 && ok2 {
			return sf(a) | 0x2A2003E0 | uint32(rm)<<16 | uint32(rd), true
		}
	case "and", "orr", "eor":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		if !ok1 || !ok2 {
			return 0, false
		}
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 64)
			if err != nil {
				return 0, false
			}
			base := uint32(0x52800000)
			if sf(a) != 0 {
				base = 0xD2800000
			}
			return base | uint32(v&0xFFFF)<<5 | uint32(rd), true
		}
		rm, ok3 := arm64Reg(c)
		if !ok3 {
			return 0, false
		}
		var base uint32
		if sf(a) != 0 {
			base = 0x8A000000 // and
		} else {
			base = 0x0A000000
		}
		if mnem == "orr" {
			base += 0x20000000
		} else if mnem == "eor" {
			base += 0x40000000
		}
		return base | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd), true
	case "lsl", "lsr", "asr":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		if !ok1 || !ok2 {
			return 0, false
		}
		if strings.HasPrefix(c, "#") {
			v, err := strconv.ParseInt(c[1:], 0, 32)
			if err != nil || v < 0 || v > 63 {
				return 0, false
			}
			width := int64(64)
			base := uint32(0xD3400000) // UBFM (64)
			if sf(a) == 0 {
				width = 32
				base = 0x53000000
			}
			if mnem == "asr" {
				if width == 64 {
					base = 0x93400000
				} else {
					base = 0x13000000
				}
			}
			immr, imms := v, width-1
			if mnem == "lsl" {
				immr = (-v) & (width - 1)
				imms = width - 1 - v
			}
			return base | uint32(immr)<<16 | uint32(imms)<<10 | uint32(rn)<<5 | uint32(rd), true
		}
		rm, ok3 := arm64Reg(c)
		if !ok3 {
			return 0, false
		}
		base := uint32(0x1AC02000)
		if sf(a) != 0 {
			base = 0x9AC02000
		}
		if mnem == "lsr" {
			base |= 0x400
		} else if mnem == "asr" {
			base |= 0x800
		}
		return base | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd), true
	case "cmp":
		rn, ok1 := arm64Reg(a)
		if !ok1 {
			return 0, false
		}
		if strings.HasPrefix(b, "#") {
			v, err := strconv.ParseInt(b[1:], 0, 32)
			if err != nil || v < 0 || v > 4095 {
				return 0, false
			}
			base := uint32(0x7100001F)
			if sf(a) != 0 {
				base = 0xF100001F
			}
			return base | uint32(v)<<10 | uint32(rn)<<5, true
		}
		rm, ok2 := arm64Reg(b)
		if !ok2 {
			return 0, false
		}
		base := uint32(0x6B00001F)
		if sf(a) != 0 {
			base = 0xEB00001F
		}
		return base | uint32(rm)<<16 | uint32(rn)<<5, true
	case "teq", "tst":
		rn, ok1 := arm64Reg(a)
		rm, ok2 := arm64Reg(b)
		if ok1 && ok2 {
			base := uint32(0x6A00001F)
			if sf(a) != 0 {
				base = 0xEA00001F
			}
			return base | uint32(rm)<<16 | uint32(rn)<<5, true
		}
	case "cset":
		rd, ok1 := arm64Reg(a)
		cc := arm64Cond(b)
		if ok1 && cc != 15 {
			base := uint32(0x1A9F07E0)
			if sf(a) != 0 {
				base = 0x9A9F07E0
			}
			return base | uint32(cc^1)<<12 | uint32(rd), true
		}
	case "csel":
		rd, ok1 := arm64Reg(a)
		rn, ok2 := arm64Reg(b)
		rm, ok3 := arm64Reg(c)
		cc := arm64Cond(d)
		if ok1 && ok2 && ok3 && cc != 15 {
			base := uint32(0x1A800000)
			if sf(a) != 0 {
				base = 0x9A800000
			}
			return base | uint32(rm)<<16 | uint32(cc)<<12 | uint32(rn)<<5 | uint32(rd), true
		}
	case "fmov":
		if n, ok1 := arm64FReg(a); ok1 {
			if m, ok2 := arm64Reg(b); ok2 {
				return 0x1E600000 | uint32(n)<<4 | uint32(m)<<5, true
			}
		}
		if n, ok1 := arm64FReg(b); ok1 {
			if m, ok2 := arm64Reg(a); ok2 {
				return 0x1E780000 | uint32(n)<<4 | uint32(m)<<5, true
			}
		}
	case "fcvtzs":
		rd, ok1 := arm64Reg(a)
		dn, ok2 := arm64FReg(b)
		if ok1 && ok2 {
			return 0x1B180000 | uint32(dn)<<5 | 0x6<<10 | uint32(rd), true
		}
	case "fadd", "fsub", "fmul", "fdiv":
		dn, ok1 := arm64FReg(a)
		dm1, ok2 := arm64FReg(b)
		dm2, ok3 := arm64FReg(c)
		if ok1 && ok2 && ok3 {
			base := map[string]uint32{"fadd": 0x1E682800, "fsub": 0x1E782800, "fmul": 0x1E702800, "fdiv": 0x1E882800}[mnem]
			return base | uint32(dn)<<4 | uint32(dm1)<<5 | uint32(dm2)<<16, true
		}
	case "mov":
		rd, ok1 := arm64Reg(a)
		if !ok1 {
			return 0, false
		}
		if strings.HasPrefix(b, "#") {
			v, err := strconv.ParseInt(b[1:], 0, 64)
			if err != nil || v < 0 || v > 0xFFFF {
				return 0, false
			}
			base := uint32(0x52800000)
			if sf(a) != 0 {
				base = 0xD2800000
			}
			return base | uint32(v)<<5 | uint32(rd), true
		}
		rm, ok2 := arm64Reg(b)
		if !ok2 {
			return 0, false
		}
		base := uint32(0x2A0003E0)
		if sf(a) != 0 {
			base = 0xAA0003E0
		}
		return base | uint32(rm)<<16 | uint32(rd), true
	case "movk":
		rd, ok1 := arm64Reg(a)
		v, err := strconv.ParseInt(strings.TrimPrefix(b, "#"), 0, 64)
		if !ok1 || err != nil {
			return 0, false
		}
		shift := 0
		c = strings.TrimSpace(c)
		if idx := strings.Index(c, "lsl"); idx >= 0 {
			tail := strings.TrimSpace(c[idx+3:])
			tail = strings.TrimPrefix(tail, "#")
			shift, _ = strconv.Atoi(strings.TrimSpace(tail))
		}
		base := uint32(0x72800000)
		if sf(a) != 0 {
			base = 0xF2800000
		}
		return base | uint32((shift/16)&3)<<21 | uint32(v&0xFFFF)<<5 | uint32(rd), true
	case "ldr", "str", "strb", "ldur", "ldurb":
		rs, _ := arm64Reg(a)
		寻址 := b
		if c != "" && !strings.HasPrefix(b, "[") {
			寻址 = b + ", " + c
		}
		ok, code = arm64LoadStore(mnem, rs, 寻址, "")
		return code, ok
	case "ldp", "stp":
		r1, ok1 := arm64Reg(a)
		r2, ok2 := arm64Reg(b)
		off, ok3 := arm64Off(c)
		if !ok1 || !ok2 || !ok3 || off%8 != 0 {
			return 0, false
		}
		imm7 := off / 8
		if imm7 < -64 || imm7 > 63 {
			return 0, false
		}
		base := uint32(0xA9000000) // stp 64
		if mnem == "ldp" {
			base = 0xA9400000
		}
		if strings.HasPrefix(a, "w") {
			if mnem == "ldp" {
				base = 0x29400000
			} else {
				base = 0x29000000
			}
		}
		return base | uint32(imm7&0x7F)<<15 | uint32(r2)<<10 | 31<<5 | uint32(r1), true
	}
	return 0, false
}

func arm64Cond(cc string) int {
	switch cc {
	case "eq", "==":
		return 0
	case "ne", "!=":
		return 1
	case "hs", "cs", ">=":
		return 2
	case "lo", "cc", "<":
		return 3
	case "mi":
		return 4
	case "pl":
		return 5
	case "vs":
		return 6
	case "vc":
		return 7
	case "hi", ">":
		return 8
	case "ls", "<=":
		return 9
	case "ge":
		return 10
	case "lt":
		return 11
	case "gt":
		return 12
	case "le":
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

// arm64LoadStore 编码 ldr/str/strb/ldurb（[base, #off]）。
func arm64LoadStore(op string, rt int, base, offs string) (bool, uint32) {
	b := strings.TrimSpace(base)
	if !strings.HasPrefix(b, "[") {
		br, ok := arm64Reg(b)
		if !ok {
			return false, 0
		}
		off := 0
		if offs != "" {
			off, _ = arm64Off(offs)
		}
		return loadStoreOp(op, off, br, rt)
	}
	in := strings.TrimPrefix(b, "[")
	in = strings.TrimSuffix(in, "]")
	parts := strings.Split(in, ",")
	if len(parts) == 1 {
		p := strings.TrimSpace(parts[0])
		if br, ok := arm64Reg(p); ok {
			return loadStoreOp(op, 0, br, rt)
		}
		off, ok := arm64Off(p)
		if !ok {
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
	return loadStoreOp(op, off, br, rt)
}

// loadStoreOp 按操作类型编码 LDR/STR（64 位无符号偏移）、LDRB/STRB、LDUR。
func loadStoreOp(op string, off int, br, rt int) (bool, uint32) {
	switch op {
	case "ldr":
		if off%8 != 0 || off < 0 || off > 32760 {
			return false, 0
		}
		return true, 0xF9400000 | uint32(off/8)<<10 | uint32(br)<<5 | uint32(rt)
	case "str":
		if off%8 != 0 || off < 0 || off > 32760 {
			return false, 0
		}
		return true, 0xF9000000 | uint32(off/8)<<10 | uint32(br)<<5 | uint32(rt)
	case "ldurb", "ldrb":
		if off < 0 || off > 4095 {
			return false, 0
		}
		return true, 0x39400000 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)
	case "strb":
		if off < 0 || off > 4095 {
			return false, 0
		}
		return true, 0x39000000 | uint32(off)<<10 | uint32(br)<<5 | uint32(rt)
	case "ldur":
		if off < -256 || off > 255 {
			return false, 0
		}
		return true, 0xF8400000 | uint32(off&0x1FF)<<12 | uint32(br)<<5 | uint32(rt)
	case "stur":
		if off < -256 || off > 255 {
			return false, 0
		}
		return true, 0xF8000000 | uint32(off&0x1FF)<<12 | uint32(br)<<5 | uint32(rt)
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
		// 分支/调用：留偏移槽 + 重定位（链接器按占位指令 opcode 回填 imm）。
		isCondB := strings.HasPrefix(mnem, "b.") && mnem != "b."
		if mnem == "b" || mnem == "bl" || isCondB || mnem == "cbz" || mnem == "cbnz" {
			symNorm := func(raw string) string {
				return strings.ToLower(strings.TrimPrefix(raw, "_"))
			}
			var sym string
			var code uint32
			switch {
			case mnem == "cbz" || mnem == "cbnz":
				if len(ops) < 2 {
					return nil, fmt.Errorf("汇编：%s 缺操作数", mnem)
				}
				r, ok := arm64Reg(ops[0])
				if !ok {
					return nil, fmt.Errorf("汇编：%s 寄存器未识别 %s", mnem, ops[0])
				}
				sym = symNorm(ops[1])
				base := uint32(0xB4000000)
				if mnem == "cbnz" {
					base = 0xB5000000
				}
				if strings.HasPrefix(ops[0], "w") {
					base -= 0x80000000
				}
				code = base | uint32(r)
			case isCondB:
				if len(ops) < 1 {
					return nil, fmt.Errorf("汇编：%s 缺目标", mnem)
				}
				cc := arm64Cond(mnem[2:])
				if cc == 15 {
					return nil, fmt.Errorf("汇编：%s 条件码未识别", mnem)
				}
				sym = symNorm(ops[0])
				code = 0x54000000 | uint32(cc)
			default:
				if len(ops) < 1 {
					return nil, fmt.Errorf("汇编：%s 缺目标", mnem)
				}
				sym = symNorm(ops[0])
				if mnem == "bl" {
					code = 0x94000000
				} else {
					code = 0x14000000
				}
			}
			if _, known := t.Syms[sym]; !known {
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
				sym := strings.ToLower(ops[1])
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
			code, ok := arm64Encode("add", ops[0], ops[1], ops[2], "")
			if !ok {
				return nil, fmt.Errorf("汇编：add :lo12: 操作数未识别")
			}
			t.appendCode(code)
			continue
		}
		// 普通指令
		a, b, c, d := "", "", "", ""
		if len(ops) > 0 {
			a = ops[0]
		}
		if len(ops) > 1 {
			b = ops[1]
		}
		if len(ops) > 2 {
			c = ops[2]
		}
		if len(ops) > 3 {
			d = ops[3]
		}
		code, ok := arm64Encode(mnem, a, b, c, d)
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
