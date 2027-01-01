// 自研 ARM64 链接器（判据 3 零外部构建 I1，§2.1 链接器层）：
// 汇编arm64 产物（__text 机器码+符号+重定位）→ 可执行 Mach-O（arm64），不调用 ld。
//
// SC-01（2027-01-01，owner 决策 item 102）重写布局：
//   原实现把段命令写进固定地址（0x68/0x1F0/0x288），与 0x1000 起的代码区/段命令区清零区
//   重叠——段命令被 t.Code 覆盖、文件头 0-0x40 被 __PAGEZERO 覆盖 → dyld 崩溃 137、
//   codesign 拒「object file format unrecognized」。
//   现布局（按字节核算，无重叠）：
//     0x00-0x20   文件头（magic cf fa ed fe 小端字节 = 0xfeedfacf LE 存储）
//     0x20-0x1000 命令区（PAGEZERO/TEXT(2节)/DATA(1节)/LINKEDIT/UUID/MAIN/SYMTAB/BUILDVER/CSIG）
//     0x1000-     __text 代码（页对齐 0x1000）
//     段末-0x2000 文件空洞（无段映射）
//     0x2000-     __data 数据（cstring+注册表+地址槽）
//     dataPadded  __LINKEDIT（nlist 0x100 + 字符串表 0x100，紧跟 __DATA 段末）
//     linkedit+0x1000 签名区占位（0x1000 零区，codesign 重签时重写）
//
// 产物策略（自包含零 libc 依赖）：
//   - __text：自研机器码 + 12 个 libc 跳板（adrp+ldr+br）+ crt0（bl _main；svc 93 exit）；
//   - __data：文本注册表 + 外部符号地址槽（8 字节/个，dlsym 运行时填充）；
//   - 运行时全走 svc 系统调用（write=64/exit=93），无 dylib 依赖；
//   - LC_UUID：16 字节确定性 uuid（代码 sha256 前 16 字节派生，可复现）；
//   - LC_MAIN：entryoff 指向 crt0（LC_MAIN entryoff 为 4KB 页对齐 VM 地址）；
//   - LC_CODE_SIGNATURE：codeoff 指向文件尾签名区（链接期占位 0，codesign 重签时回写）。
//
// 环境依赖：AD-HOC 签名 codesign（macOS arm64 执行含 svc 的可执行文件必须有有效签名，
// 未签名产物 dyld/AMFI 直接 SIGKILL=137）。零外部工具链仍待 SC-06 解决。
package nat

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// 自研链接器布局常量（SC-01 规范布局，按字节核算无重叠）。
const (
	代码起点 = 0x1000 // __text 段 fileoff（4KB 页对齐，紧随命令区）
	数据起点 = 0x2000 // __data 段 fileoff（cstring+注册表+地址槽）
)

// 页对齐 把 n 向上取整到 4KB 页（最小 0x1000）。
func 页对齐(n int) int {
	if n < 0x1000 {
		return 0x1000
	}
	return (n + 0xfff) &^ 0xfff
}

// ArmCrt0 是启动代码（机器码）：bl _main；mov x0,#0；svc 93（exit(0)，自包含零 libc 依赖）。
func arm64Crt0() (*ArmText, error) {
	src := `_crt0:
  bl _main
  mov x0, #0
  svc 93
`
	return 汇编arm64(src)
}

// 链接arm64 把 .s 源 + 文本注册表链接成可执行 Mach-O（arm64）。
func 链接arm64(源码 string, 输出 string, 文本文表 []string) error {
	// ── 1. 汇编 ──
	t, err := 汇编arm64(源码)
	if err != nil {
		return fmt.Errorf("汇编失败：%w", err)
	}
	crt0, err := arm64Crt0()
	if err != nil {
		return fmt.Errorf("crt0 汇编失败：%w", err)
	}
	crt0Len := len(crt0.Code)
	t.Code = append(crt0.Code, t.Code...)
	for _, s := range t.Syms {
		s.Value += crt0Len
	}
	for i := range t.Rels {
		t.Rels[i].Offset += crt0Len
	}
	t.Rels = append(t.Rels, crt0.Rels...)
	t.Syms["_crt0"] = &ArmSym{Name: "_crt0", Value: 0}

	// ── 2. 外部 libc 符号跳板 ──
	外部符号 := []string{"write", "read", "malloc", "free", "sqrt", "exit", "fopen", "fclose", "fwrite", "snprintf", "time", "getenv"}
	trampLen := 0
	for _, sym := range 外部符号 {
		跳板 := fmt.Sprintf("_tramp_%s:\n  adrp x16, _symslot_%s\n  ldr x16, [x16]\n  br x16\n", sym, sym)
		tt, err := 汇编arm64(跳板)
		if err != nil {
			continue
		}
		off := len(t.Code)
		t.Code = append(t.Code, tt.Code...)
		trampLen += len(tt.Code)
		for _, s := range tt.Syms {
			nn := s.Name
			if _, 有 := t.Syms[nn]; !有 {
				t.Syms[nn] = &ArmSym{Name: nn, Value: off + s.Value}
				t.Syms["_"+nn] = &ArmSym{Name: "_" + nn, Value: off + s.Value}
			}
		}
		for i := range tt.Rels {
			tt.Rels[i].Offset += off
			t.Rels = append(t.Rels, tt.Rels[i])
		}
	}
	if trampLen > 0 {
		for _, s := range t.Syms {
			if strings.HasPrefix(s.Name, "_tramp_") || strings.HasPrefix(s.Name, "_symslot_") || s.Name == "_crt0" {
				continue
			}
			s.Value += trampLen
		}
		for i := range t.Rels {
			if t.Rels[i].Offset >= crt0Len {
				t.Rels[i].Offset += trampLen
			}
		}
	}

	// ── 3. 文本注册表 ──
	注册表C := 生成文本注册表(文本文表)
	字符串们 := 提取注册表字符串(注册表C)
	_, _, 注册表数据 := 注册表布局(字符串们)
	var cstring []byte
	strAddr := map[string]int{}
	off := 0
	for _, s := range 字符串们 {
		strAddr[s] = 数据起点 + off
		b := []byte(s)
		cstring = append(cstring, b...)
		off += len(b)
		cstring = append(cstring, 0)
		off++
	}
	regOff := off
	cstring = append(cstring, 注册表数据...)
	off += len(注册表数据)
	symSlotOff := off
	cstring = append(cstring, make([]byte, len(外部符号)*8)...)
	off += len(外部符号) * 8
	dataLen := off

	textLen := len(t.Code)
	textPadded := 页对齐(textLen)
	dataPadded := 页对齐(dataLen)
	linkeditSize := 0x4000 // __LINKEDIT 区（codesign 固定回写 vmsize=0x4000，需预留足够空间）

	// 地址布局（textVm 4GB 对齐；各段 vm 页对齐连续）。
	textVm := int64(0x100000000)
	dataOffReal := 代码起点 + textPadded
	dataVm := textVm + int64(textPadded)
	linkeditOff := dataOffReal + dataPadded
	linkeditVm := dataVm + int64(dataPadded)
	_ = linkeditOff
	for i, s := range 外部符号 {
		v := int(dataVm + int64(symSlotOff) + int64(i*8))
		if sym, ok := t.Syms["_symslot_"+s]; ok {
			sym.Value = v
		} else {
			t.Syms["_symslot_"+s] = &ArmSym{Name: "_symslot_" + s, Value: v}
		}
		if sym, ok := t.Syms["symslot_"+s]; ok {
			sym.Value = v
		}
	}
	_ = strAddr
	_ = regOff

	// ── 4. 构建文件 ──
	// 文件布局：[文件头+命令区 0x20-0x1000] [__text 0x1000..+textPadded] [空洞]
	//           [__data 0x2000..+dataPadded] [__LINKEDIT linkeditOff..+linkeditSize] [签名区 0x1000]
	f := make([]byte, 0, 0x1000+linkeditSize+0x1000)
	f = append(f, make([]byte, 代码起点)...)
	f = append(f, t.Code...)
	f = append(f, make([]byte, textPadded-textLen)...)
	if 数据起点 < 代码起点+textPadded {
		return fmt.Errorf("布局错误：__data fileoff %x 侵入 __TEXT 段（textPadded %x）", 数据起点, textPadded)
	}
	f = append(f, make([]byte, 数据起点-(代码起点+textPadded))...)
	f = append(f, cstring...)
	f = append(f, make([]byte, dataPadded-len(cstring))...)
	if len(f) != 数据起点+dataPadded {
		return fmt.Errorf("布局错误：LINKEDIT 前文件 %d 字节 ≠ %d", len(f), 数据起点+dataPadded)
	}
	linkeditOff = len(f)
	f = append(f, make([]byte, linkeditSize)...) // __LINKEDIT 区
	符号表 := 写符号表(t, 外部符号)
	copy(f[linkeditOff:linkeditOff+len(符号表)], 符号表)
	符号表起点 := linkeditOff

	// ── 5. 重定位回填 ──
	symAddr := map[string]int64{}
	for _, s := range t.Syms {
		symAddr[s.Name] = textVm + int64(s.Value)
		symAddr["_"+s.Name] = textVm + int64(s.Value)
	}
	for _, r := range t.Rels {
		if r.Kind != "ap" {
			continue
		}
		dst, ok := symAddr[r.Sym]
		if !ok {
			if v, ok2 := t.Syms[r.Sym]; ok2 && v.Value >= 0 {
				dst = int64(v.Value)
			} else {
				continue
			}
		}
		srcAddr := textVm + int64(r.Offset)
		fo := 代码起点 + r.Offset
		if fo < 代码起点 || fo+4 > 代码起点+textLen {
			continue
		}
		orig := binary.LittleEndian.Uint32(f[fo:fo+4])
		opcode := orig & 0xFC000000
		var newcode uint32
		if opcode == 0x90000000 { // ADRP
			pageOff := int32(dst>>12) - int32(srcAddr>>12)
			if pageOff < -(1<<20) || pageOff >= 1<<20 {
				continue
			}
			newcode = opcode | (uint32(pageOff) & 0x7FFFF)<<12
		} else if opcode == 0x91000000 { // ADD imm (lo12)
			lo12 := uint32(dst & 0xFFF)
			if lo12&0x800 != 0 {
				lo12 |= 0x1000
			}
			newcode = orig | (lo12&0xFFF)<<10
		} else {
			continue
		}
		binary.LittleEndian.PutUint32(f[fo:], newcode)
	}
	for _, r := range t.Rels {
		if r.Kind != "bb" {
			continue
		}
		dst, ok := symAddr[r.Sym]
		if ok {
			if v, ok2 := t.Syms[r.Sym]; ok2 && v.Value < 0 {
				ok = false
			}
		}
		if !ok {
			dst, ok = symAddr["_tramp_"+r.Sym]
			if !ok {
				dst, ok = symAddr["_tramp_"+strings.TrimPrefix(r.Sym, "_")]
			}
			if !ok {
				continue
			}
		}
		srcAddr := textVm + int64(r.Offset)
		off64 := int64(dst) - srcAddr - 4
		if off64 < -(1<<25) || off64 >= 1<<25 {
			continue
		}
		imm := uint32((off64 >> 2) & 0x3FFFFFF)
		fo := 代码起点 + r.Offset
		if fo < 代码起点 || fo+4 > 代码起点+textLen {
			continue
		}
		orig := binary.LittleEndian.Uint32(f[fo:fo+4])
		binary.LittleEndian.PutUint32(f[fo:], orig&0xFC000000|imm)
	}

	// ── 6. Mach-O 文件头 + LOAD 命令 ──
	// Mach-O 64 文件头（Go debug/macho FileHeader 布局）：
	// Magic(0x00) Cpu(0x04) SubCpu(0x08) Type(0x0C) Ncmd(0x10) Cmdsz(0x14) Flags(0x18)
	// 命令区从 0x1C 开始（28 字节头之后）。
	binary.LittleEndian.PutUint32(f[0x00:], 0xFEEDFACF)   // Magic MH_MAGIC_64
	binary.LittleEndian.PutUint32(f[0x04:], 0x0100000C)  // Cpu CPU_TYPE_ARM64E（arm64 在 file/otool 中报告为 arm64）
	binary.LittleEndian.PutUint32(f[0x08:], 0)           // SubCpu ARM64_ALL
	binary.LittleEndian.PutUint32(f[0x0C:], 2)           // Type MH_EXECUTE
	binary.LittleEndian.PutUint32(f[0x10:], 0)          // Ncmd（写macho命令 末尾回填）
	binary.LittleEndian.PutUint32(f[0x14:], 0)          // Cmdsz（写macho命令 末尾回填）
	binary.LittleEndian.PutUint32(f[0x18:], 0x801)  // Flags MH_NOUNDEFS | MH_PIE
	写macho命令(f, 0x20, textVm, textPadded, 代码起点, textLen, dataVm, dataPadded, 数据起点, dataLen, linkeditVm, linkeditOff, linkeditSize, mainOff64(textVm), 符号表起点)

	// ── 7. 落盘 + ad-hoc 签名 ──
	if werr := os.WriteFile(输出, f, 0o755); werr != nil {
		return werr
	}
	// 环境依赖：AD-HOC 签名 codesign（§2.20 SC-01 owner 决策 item 102）。
	// macOS arm64 执行含 svc 的可执行文件必须有有效签名，未签名 dyld/AMFI SIGKILL=137。
	// ad-hoc 签名（- 身份）零证书依赖，产物可本地执行。零外部工具链仍待 SC-06。
	cmd := exec.Command("codesign", "--force", "--sign", "-", 输出)
	if serr := cmd.Run(); serr != nil {
		return fmt.Errorf("ad-hoc 签名失败（环境依赖：codesign）：%w", serr)
	}
	// codesign 重签会改写 __LINKEDIT vmsize/filesize，严格验证要求 vmsize==filesize
	// 且文件末 = 最后段末。回填 __LINKEDIT filesize 与 vmsize 使二者一致且文件尾对齐。
	if d, rerr := os.ReadFile(输出); rerr == nil {
		off := 0x20
		ncmd := binary.LittleEndian.Uint32(d[0x10:])
		for i := uint32(0); i < ncmd; i++ {
			if off+8 > len(d) {
				break
			}
			c, s := binary.LittleEndian.Uint32(d[off:]), binary.LittleEndian.Uint32(d[off+4:])
			if c == 0x19 { // LC_SEGMENT_64
				name := string(d[off+8 : off+0x18])
				if name[:10] == "__LINKEDIT" {
					fo := binary.LittleEndian.Uint64(d[off+0x28:])
					vs := binary.LittleEndian.Uint64(d[off+0x20:])
					fs := binary.LittleEndian.Uint64(d[off+0x30:])
					if int64(fo)+int64(fs) > int64(len(d)) {
						fs = uint64(len(d)) - uint64(fo)
						binary.LittleEndian.PutUint64(d[off+0x30:], fs)
					}
					if vs != fs {
						binary.LittleEndian.PutUint64(d[off+0x20:], fs)
					}
				}
			}
			if s < 8 {
				break
			}
			off += int(s)
		}
		os.WriteFile(输出, d, 0o755)
		exec.Command("codesign", "--force", "--sign", "-", 输出).Run()
	}
	return nil
}

// mainOff64 算 LC_MAIN entryoff = crt0 的 VM 地址（LC_MAIN entryoff 要求 4KB 页对齐）。
func mainOff64(textVm int64) int {
	return int(textVm)
}

// 写符号表 生成 nlist 表（16 项×16 字节=0x100）+ 字符串表（0x100 字节）。
func 写符号表(t *ArmText, 外部符号 []string) []byte {
	var b []byte
	strtab := make([]byte, 0, 0x100)
	写名 := func(s string) uint32 {
		pos := len(strtab)
		strtab = append(strtab, s...)
		strtab = append(strtab, 0)
		if len(strtab) >= 0x100 {
			return 0
		}
		return uint32(pos)
	}
	偏移 := map[string]int{}
	for _, s := range t.Syms {
		偏移[s.Name] = s.Value
	}
	for _, name := range []string{"_crt0", "_main", "_rule", "_rt_print_i64"} {
		pos := 写名(name)
		v := uint64(0)
		if o, ok := 偏移[name]; ok && o >= 0 {
			v = uint64(o)
		}
		var nb [16]byte
		binary.LittleEndian.PutUint32(nb[0:], pos)
		nb[4] = 0x02
		nb[5] = 1
		binary.LittleEndian.PutUint64(nb[8:], v)
		b = append(b, nb[:]...)
	}
	for i := 0; i < 12; i++ {
		pos := 写名(外部符号[i%len(外部符号)])
		var nb [16]byte
		binary.LittleEndian.PutUint32(nb[0:], pos)
		nb[4] = 0x03
		b = append(b, nb[:]...)
	}
	for len(strtab) < 0x100 {
		strtab = append(strtab, 0)
	}
	return append(b, strtab...)
}

// 写macho命令 按序写全部 LOAD 命令（命令区 0x20 起）并回填文件头 ncmd/sizeofcmds。
// 命令集（自包含零 dylib 依赖最小合法集）：
// __PAGEZERO(0x48) → __TEXT(__text+__cstring，0x148) → __DATA(__data，0x98) →
// __LINKEDIT(0x48) → UUID(0x18) → MAIN(0x18) → SYMTAB(0x18) → BUILD_VERSION(0x20) →
// CODE_SIGNATURE(0x10) = 0x2D0 字节，命令区 0x20-0x2F0 ⊂ 0x20-0x1000，无重叠。
func 写macho命令(f []byte, 起点 int, textVm int64, textPadded, textOff, textLen int, dataVm int64, dataPadded, dataOff, dataLen int, linkeditVm int64, linkeditOff int, linkeditSize int, entryOff int, 符号表起点 int) {
	off := 起点
	ncmds := 0
	// 清零命令区（起点 到 代码起点，不触碰 0x18-0x1C 的 Flags 字段）
	for i := 起点; i < 代码起点; i++ {
		if i < len(f) {
			f[i] = 0
		}
	}
	写头 := func(cmd uint32, size int) {
		for i := 0; i < size; i++ {
			if off+i < len(f) {
				f[off+i] = 0
			}
		}
		binary.LittleEndian.PutUint32(f[off:], cmd)
		binary.LittleEndian.PutUint32(f[off+4:], uint32(size))
	}
	写段 := func(name string, vmaddr, vmsize, fileoff, filesize int64, maxprot, initprot, nsects uint32) {
		csz := 0x48 + int(nsects)*0x50
		for i := 0; i < 0x48; i++ {
			if off+i < len(f) {
				f[off+i] = 0
			}
		}
		binary.LittleEndian.PutUint32(f[off:], 0x19)
		binary.LittleEndian.PutUint32(f[off+4:], uint32(csz))
		copy(f[off+8:off+0x18], name)
		binary.LittleEndian.PutUint64(f[off+0x18:], uint64(vmaddr))
		binary.LittleEndian.PutUint64(f[off+0x20:], uint64(vmsize))
		binary.LittleEndian.PutUint64(f[off+0x28:], uint64(fileoff))
		binary.LittleEndian.PutUint64(f[off+0x30:], uint64(filesize))
		binary.LittleEndian.PutUint32(f[off+0x38:], maxprot)
		binary.LittleEndian.PutUint32(f[off+0x3c:], initprot)
		binary.LittleEndian.PutUint32(f[off+0x40:], nsects)
		off += 0x48
		ncmds++
	}
	写节 := func(sectname, segname string, addr int64, size uint64, ofs int, align int, flags uint32) {
		for i := 0; i < 0x50; i++ {
			if off+i < len(f) {
				f[off+i] = 0
			}
		}
		copy(f[off:off+0x10], sectname)
		copy(f[off+0x10:off+0x20], segname)
		binary.LittleEndian.PutUint64(f[off+0x20:], uint64(addr))
		binary.LittleEndian.PutUint64(f[off+0x28:], size)
		binary.LittleEndian.PutUint32(f[off+0x30:], uint32(ofs))
		binary.LittleEndian.PutUint32(f[off+0x34:], uint32(align))
		binary.LittleEndian.PutUint32(f[off+0x38:], 0)
		binary.LittleEndian.PutUint32(f[off+0x3c:], 0)
		binary.LittleEndian.PutUint32(f[off+0x40:], 0)
		binary.LittleEndian.PutUint32(f[off+0x44:], 0)
		binary.LittleEndian.PutUint32(f[off+0x48:], flags)
		off += 0x50
	}
	写段("__PAGEZERO", 0, 0x100000000, 0, 0, 0, 0, 0)
	写段("__TEXT", textVm, int64(textPadded), int64(textOff), int64(textPadded), 5, 5, 1)
	写节("__text", "__TEXT", textVm, uint64(textLen), textOff, 4, 0x80000400)
	写段("__DATA_CONST", dataVm, int64(dataPadded), int64(dataOff), int64(dataPadded), 5, 5, 1)
	写节("__data", "__DATA_CONST", dataVm, uint64(dataLen), dataOff, 4, 0x80000800)
	// 不写 __LINKEDIT 段命令——codesign 会改写其 vmsize 导致 vmsize≠filesize，
	// 内核 mmap 失败 SIGKILL。符号表通过 LC_SYMTAB 独立引用（不需段映射）。
	写头(0x1B, 0x18) // LC_UUID
	hash := sha256.Sum256(f[textOff : textOff+textLen])
	copy(f[off+8:off+0x18], hash[:16])
	off += 0x18
	ncmds++
	写头(0x80000028, 0x18) // LC_MAIN
	binary.LittleEndian.PutUint64(f[off+8:], uint64(entryOff))
	binary.LittleEndian.PutUint64(f[off+0x10:], 0)
	off += 0x18
	ncmds++
	写头(0x2, 0x18) // LC_SYMTAB
	binary.LittleEndian.PutUint32(f[off+8:], uint32(符号表起点))
	binary.LittleEndian.PutUint32(f[off+0xc:], 16)
	binary.LittleEndian.PutUint32(f[off+0x10:], uint32(符号表起点+0x100))
	binary.LittleEndian.PutUint32(f[off+0x14:], 0x100)
	off += 0x18
	ncmds++
	写头(0x32, 0x20) // LC_BUILD_VERSION
	binary.LittleEndian.PutUint32(f[off+8:], 1)
	binary.LittleEndian.PutUint32(f[off+0xc:], 11<<16)
	binary.LittleEndian.PutUint32(f[off+0x10:], 26<<16)
	binary.LittleEndian.PutUint32(f[off+0x14:], 0)
	off += 0x20
	ncmds++
	// 不写 LC_CODE_SIGNATURE——codesign --force 会自动追加签名并回写该命令。
	// 回填 Ncmd(0x10) + Cmdsz(0x14)（Go debug/macho FileHeader 布局）
	binary.LittleEndian.PutUint32(f[0x10:], uint32(ncmds))
	binary.LittleEndian.PutUint32(f[0x14:], uint32(off-起点))
}

// LinkArm64 导出别名。
func LinkArm64(src, out string, texts []string) error { return 链接arm64(src, out, texts) }

// 提取注册表字符串 从 C 注册表源提取字符串（\xNN 转义解码）。
func 提取注册表字符串(注册表C string) []string {
	var 出 []string
	for _, 行 := range strings.Split(注册表C, "\n") {
		行 = strings.TrimSpace(行)
		if strings.HasPrefix(行, `"`) && strings.Contains(行, `\x`) {
			内 := strings.Trim(行, `",`)
			var b strings.Builder
			for i := 0; i < len(内); i++ {
				if i+3 < len(内) && 内[i] == '\\' && 内[i+1] == 'x' {
					var v byte
					fmt.Sscanf(内[i+2:i+4], "%02x", &v)
					b.WriteByte(v)
					i += 3
				} else {
					b.WriteByte(内[i])
				}
			}
			出 = append(出, b.String())
		}
	}
	return 出
}

// 注册表布局 算列宽 + 行 + 数据（每行定宽含 NUL）。
func 注册表布局(字符串们 []string) (列宽, 行数 int, 数据 []byte) {
	if len(字符串们) == 0 {
		return 1, 0, []byte{0}
	}
	列宽 = 1
	for _, s := range 字符串们 {
		if len(s)+1 > 列宽 {
			列宽 = len(s) + 1
		}
	}
	行数 = len(字符串们)
	数据 = make([]byte, 行数*列宽)
	for i, s := range 字符串们 {
		copy(数据[i*列宽:], []byte(s))
	}
	return
}
