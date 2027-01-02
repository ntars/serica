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
//     文件尾      ad-hoc 签名区（SC-06a：符号表后 16 字节补齐 + CS_SuperBlob）
//
// 产物策略（自包含零 libc 依赖）：
//   - __text：自研机器码 + 12 个 libc 跳板（adrp+ldr+br）+ crt0（bl _main；svc 93 exit）；
//   - __data：文本注册表 + 外部符号地址槽（8 字节/个，dlsym 运行时填充）；
//   - 运行时全走 svc 系统调用（write=64/exit=93），无 dylib 依赖；
//   - LC_UUID：16 字节确定性 uuid（代码 sha256 前 16 字节派生，可复现）；
//   - LC_MAIN：entryoff 指向 crt0（LC_MAIN entryoff 为 4KB 页对齐 VM 地址）；
//   - LC_CODE_SIGNATURE：dataoff/datasize 指向文件尾自研 ad-hoc 签名 blob。
//
// 签名（SC-06a 自研写入，去除外部 codesign 依赖）：
//   - macOS arm64 执行 Mach-O 必须有有效签名，否则 dyld/AMFI SIGKILL(137)；
//   - 链接期直接生成 CS_SuperBlob：CodeDirectory（CS_ADHOC，SHA-256，16KB 页）+
//     Requirements（空）+ 空签名槽，字段逐条对照 codesign 参考产物实测；
//   - 开关 SERICA_SELF_CODESIGN=0 禁用自研签名（红探针：未签名产物运行被杀）。
package nat

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
)

// 自研链接器布局常量（SC-01 规范布局，按字节核算无重叠）。
const (
	代码起点 = 0x1000 // __text 段 fileoff（4KB 页对齐，紧随命令区）
	数据起点 = 0x2000 // __data 段 fileoff（cstring+注册表+地址槽）
)

// 页对齐 把 n 向上取整到 16KB 页（最小 0x4000）。
func 页对齐(n int) int {
	const 页 = 0x4000
	if n < 页 {
		return 页
	}
	return (n + 页 - 1) &^ (页 - 1)
}

// ArmCrt0 是启动代码（机器码）：bl _main；mov x0,#0；svc 93（exit(0)，自包含零 libc 依赖）。
func arm64Crt0() (*ArmText, error) {
	// Darwin arm64 系统调用 ABI：x16=调用号，svc #0x80（exit=1）。
	src := `_crt0:
  bl _main
  mov x0, #0
  mov x16, #1
  svc #0x80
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
	for _, s := range crt0.Syms {
		if s.Value < 0 {
			continue // crt0 内分支目标占位（如 main）不覆盖正文符号
		}
		t.Syms[s.Name] = &ArmSym{Name: s.Name, Value: s.Value}
	}
	if _, ok := t.Syms["_crt0"]; !ok {
		t.Syms["_crt0"] = &ArmSym{Name: "_crt0", Value: 0}
	}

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
	// 跳板追加在源代码末尾，不移动已有符号/重定位偏移（原误加 trampLen → 全部目标错位）。
	_ = trampLen

	// ── 3. 文本注册表 ──
	注册表C := 生成文本注册表(文本文表)
	字符串们 := 提取注册表字符串(注册表C)
	_, _, 注册表数据 := 注册表布局(字符串们)
	var cstring []byte
	off := 0
	for _, s := range 字符串们 {
		b := []byte(s)
		cstring = append(cstring, b...)
		off += len(b)
		cstring = append(cstring, 0)
		off++
	}
	cstring = append(cstring, 注册表数据...)
	off += len(注册表数据)
	symSlotOff := off
	cstring = append(cstring, make([]byte, len(外部符号)*8)...)
	off += len(外部符号) * 8
	dataLen := off

	textLen := len(t.Code)
	// macOS arm64 16KB 页对齐布局：
	//   __TEXT   fileoff 0x0,    filesize/vmsize = textSegSize (16KB 对齐)；
	//            __text 节在 fileoff 0x1000，addr = textVm + 0x1000。
	//   __DATA   fileoff = textSegSize (16KB 对齐), size dataPadded (16KB 对齐)。
	//   __LINKEDIT fileoff = dataOff+dataPadded (16KB 对齐), vmsize 0x4000。
	textSegSize := 页对齐(代码起点 + textLen)
	dataOff := textSegSize
	dataPadded := 页对齐(dataLen)
	linkeditOff := dataOff + dataPadded
	textVm := int64(0x100000000)
	dataVm := textVm + int64(dataOff)
	linkeditVm := textVm + int64(linkeditOff)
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

	// ── 4. 构建文件 ──
	// 文件布局（全部段边界 16KB 对齐，文件尾接自研签名区）：
	//   [文件头+命令区 0x20-0x1000][__text 0x1000..][__TEXT 补齐到 textSegSize]
	//   [__data textSegSize..][补齐 dataPadded][__LINKEDIT linkeditOff..符号表+串表]
	//   [符号表后 16 字节补齐到 16 字节边界][CS_SuperBlob（签名区预留 368 字节）]
	// 符号表 + 16 字节补齐 = codeLimit（CodeDirectory.codeLimit 与 LC_CODE_SIGNATURE.dataoff）。
	符号表, 符号数, 串表相对, 串表长 := 写符号表(t, textVm)
	sigPad := (16 - len(符号表)%16) % 16
	f := make([]byte, 0, linkeditOff+len(符号表)+签名区预留)
	f = append(f, make([]byte, 代码起点)...)
	f = append(f, t.Code...)
	f = append(f, make([]byte, textSegSize-代码起点-textLen)...)
	f = append(f, cstring...)
	f = append(f, make([]byte, dataPadded-len(cstring))...)
	if len(f) != linkeditOff {
		return fmt.Errorf("布局错误：LINKEDIT 前文件 %d 字节 ≠ %d", len(f), linkeditOff)
	}
	f = append(f, 符号表...)
	f = append(f, make([]byte, sigPad)...)
	codeLimit := len(f)
	// __LINKEDIT filesize 须覆盖符号表 + 16 补齐 + 签名区（codesign 严格校验口径）。
	linkeditContentSize := codeLimit - linkeditOff + 签名区预留
	符号表起点 := linkeditOff
	串表偏移 := uint32(符号表起点) + 串表相对

	// ── 5. 重定位回填 ──
	symAddr := map[string]int64{}
	for _, s := range t.Syms {
		addr := textVm + int64(s.Value)
		if strings.HasPrefix(s.Name, "_symslot_") || strings.HasPrefix(s.Name, "symslot_") {
			addr = int64(s.Value)
		}
		symAddr[s.Name] = addr
		if _, ok := symAddr["_"+s.Name]; !ok {
			symAddr["_"+s.Name] = addr
		}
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
		// AArch64 分支偏移以当前指令地址为基准（target - PC）。
		off64 := int64(dst) - srcAddr
		fo := 代码起点 + r.Offset
		if fo < 代码起点 || fo+4 > 代码起点+textLen {
			continue
		}
		orig := binary.LittleEndian.Uint32(f[fo:fo+4])
		op := orig & 0xFC000000
		var newcode uint32
		if op == 0x14000000 || op == 0x94000000 { // B / BL (imm26)
			if off64 < -(1<<27) || off64 >= 1<<27 {
				continue
			}
			imm := uint32((off64 >> 2) & 0x3FFFFFF)
			newcode = op | imm
		} else { // B.cond / CBZ / CBNZ (imm19 在 bit5..23)
			if off64 < -(1<<20) || off64 >= 1<<20 {
				continue
			}
			imm19 := uint32((off64 >> 2) & 0x7FFFF)
			newcode = (orig & 0xFF00001F) | imm19<<5
		}
		binary.LittleEndian.PutUint32(f[fo:], newcode)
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
	binary.LittleEndian.PutUint32(f[0x18:], 0x200085) // MH_NOUNDEFS|MH_DYLDLINK|MH_TWOLEVEL|MH_PIE
	machoCmdSize := 写macho命令(f, 0x20, textVm, textSegSize, 代码起点, textLen, dataVm, dataPadded, dataOff, dataLen, linkeditVm, linkeditOff, 0x4000, linkeditContentSize, 符号数, 符号表起点, 串表偏移, 串表长, 代码起点, codeLimit, 签名区预留)
	_ = machoCmdSize

	// ── 7. 落盘 + 自研 ad-hoc 签名（SC-06a，无外部 codesign 依赖）──
	// 文件内容 = [最终未签名文件 codeLimit 字节] + [自研 CS_SuperBlob（签名区预留字节）]。
	// 开关 SERICA_SELF_CODESIGN=0 禁用（红探针：未签名产物运行被 SIGKILL）。
	if os.Getenv("SERICA_SELF_CODESIGN") == "0" {
		if werr := os.WriteFile(输出, f[:codeLimit-sigPad], 0o755); werr != nil {
			return werr
		}
		return nil
	}
	supers := 自研签名区(f)
	if len(supers) != 签名区预留 {
		return fmt.Errorf("签名区大小 %d ≠ 预留 %d", len(supers), 签名区预留)
	}
	return os.WriteFile(输出, append(f, supers...), 0o755)
}

// 签名区预留：SuperBlob(36) + CodeDirectory(197+32*3=293) + Requirements(12) + 空签名槽(8) = 349，
// 16 字节补齐到 368（对照 codesign 参考产物 datasize=0x170）。
const 签名区预留 = 368

// 自研签名区 基于最终未签名文件字节 d 生成文件尾 ad-hoc 签名 blob（SC-06a，全部大端）。
// 结构对照 codesign 参考产物实测：CS_SuperBlob(36) + CodeDirectory(197+32*nCodeSlots)
// + Requirements(12) + 空签名槽(8)，尾部 16 字节补齐；flags=CS_ADHOC，SHA-256，16KB 页。
// 特殊槽 -2 = SHA256(Requirements)，-1 = 0；代码槽 = 每 16KB 页 SHA-256（末页到 codeLimit）。
func 自研签名区(d []byte) []byte {
	codeLimit := len(d)
	nCodeSlots := (codeLimit + 0x3FFF) / 0x4000
	const hashOffset = 197
	const identOffset = 0x58
	cdLen := hashOffset + nCodeSlots*32
	// Requirements（12 字节）：magic 0xfade0c01, length 0x0c, count 0（空）。
	var req [12]byte
	binary.BigEndian.PutUint32(req[0:], 0xfade0c01)
	binary.BigEndian.PutUint32(req[4:], 12)
	cdOff := 36
	reqOff := cdOff + cdLen
	sigOff := reqOff + len(req)
	total := sigOff + 8
	// CodeDirectory（大端，字段序与 codesign 实测一致）
	cd := make([]byte, cdLen)
	binary.BigEndian.PutUint32(cd[0x00:], 0xfade0c02)        // magic
	binary.BigEndian.PutUint32(cd[0x04:], uint32(cdLen))     // length
	binary.BigEndian.PutUint32(cd[0x08:], 0x00020400)        // version
	binary.BigEndian.PutUint32(cd[0x0c:], 0x00000002)        // flags = CS_ADHOC
	binary.BigEndian.PutUint32(cd[0x10:], hashOffset)        // hashOffset（代码槽起点）
	binary.BigEndian.PutUint32(cd[0x14:], identOffset)       // identOffset
	binary.BigEndian.PutUint32(cd[0x18:], 2)                 // nSpecialSlots
	binary.BigEndian.PutUint32(cd[0x1c:], uint32(nCodeSlots)) // nCodeSlots
	binary.BigEndian.PutUint32(cd[0x20:], uint32(codeLimit)) // codeLimit
	cd[0x24] = 32                                            // hashSize（SHA-256）
	cd[0x25] = 2                                             // hashType（SHA-256）
	cd[0x27] = 14                                            // pageSize（16KB）
	copy(cd[identOffset:hashOffset-64], "serica-adhoc")      // ident，special 槽之前
	special := sha256.Sum256(req[:])
	copy(cd[hashOffset-64:hashOffset-32], special[:])        // slot -2 = SHA256(Requirements)
	// slot -1（hashOffset-32..hashOffset）全零：无内嵌签名
	for i := 0; i < nCodeSlots; i++ {
		lo := i * 0x4000
		hi := lo + 0x4000
		if hi > codeLimit {
			hi = codeLimit
		}
		h := sha256.Sum256(d[lo:hi])
		copy(cd[hashOffset+i*32:], h[:])
	}
	// CS_SuperBlob 头（12）+ 3 项索引（3*8 = 24）= 36 字节
	var sb [36]byte
	binary.BigEndian.PutUint32(sb[0x00:], 0xfade0cc0)
	binary.BigEndian.PutUint32(sb[0x04:], uint32(total))
	binary.BigEndian.PutUint32(sb[0x08:], 3)
	binary.BigEndian.PutUint32(sb[0x0c:], 0x00000000)          // type 0 = CodeDirectory
	binary.BigEndian.PutUint32(sb[0x10:], uint32(cdOff))
	binary.BigEndian.PutUint32(sb[0x14:], 0x00000002)          // type 2 = Requirements
	binary.BigEndian.PutUint32(sb[0x18:], uint32(reqOff))
	binary.BigEndian.PutUint32(sb[0x1c:], 0x00010000)          // type 0x10000 = signature slot
	binary.BigEndian.PutUint32(sb[0x20:], uint32(sigOff))
	out := make([]byte, 0, 签名区预留)
	out = append(out, sb[:]...)
	out = append(out, cd...)
	out = append(out, req[:]...)
	out = append(out, 0xfa, 0xde, 0x0b, 0x01, 0, 0, 0, 8)     // 空签名槽 blob
	for len(out) < 签名区预留 {
		out = append(out, 0)
	}
	return out
}
func mainOff64(textVm int64) int {
	_ = textVm
	return 代码起点
}

// 写符号表 生成 nlist 表 + 字符串表（N_SECT|N_EXT，n_value 为 VM 地址）。
func 写符号表(t *ArmText, textVm int64) (data []byte, nsyms int, stroff, strsize uint32) {
	names := make([]string, 0, len(t.Syms))
	for name, s := range t.Syms {
		if strings.HasPrefix(name, "_symslot_") || strings.HasPrefix(name, "symslot_") {
			continue
		}
		if s.Value < 0 {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	strtab := make([]byte, 1, 1024) // 首字节 NUL（strx=0 保留）
	var nlist []byte
	for _, name := range names {
		s := t.Syms[name]
		pos := uint32(len(strtab))
		strtab = append(strtab, name...)
		strtab = append(strtab, 0)
		var nb [16]byte
		binary.LittleEndian.PutUint32(nb[0:], pos)
		nb[4] = 0x0f // N_SECT | N_EXT
		nb[5] = 1    // n_sect = 1 (__text)
		binary.LittleEndian.PutUint64(nb[8:], uint64(textVm)+uint64(s.Value))
		nlist = append(nlist, nb[:]...)
	}
	nsyms = len(names)
	stroff = uint32(len(nlist))
	strsize = uint32(len(strtab))
	return append(nlist, strtab...), nsyms, stroff, strsize
}

// 写macho命令 按序写全部 LOAD 命令（命令区 0x20 起）并回填文件头 ncmd/sizeofcmds。
// 命令集（最小可运行 + 可签名）：
// __PAGEZERO → __TEXT(__text) → __DATA(__data) → __LINKEDIT → LC_LOAD_DYLINKER →
// LC_UUID → LC_BUILD_VERSION → LC_MAIN → LC_SYMTAB → LC_LOAD_DYLIB(libSystem) →
// LC_CODE_SIGNATURE（SC-06a：dataoff/datasize 指向文件尾自研 ad-hoc 签名 blob）。
func 写macho命令(f []byte, 起点 int, textVm int64, textSegSize, textOff, textLen int, dataVm int64, dataPadded, dataOff, dataLen int, linkeditVm int64, linkeditOff, linkeditVmSize, linkeditContentSize, nsyms int, symoff int, stroff, strsize uint32, entryOff, codeLimit, sigBlobSize int) int {
	off := 起点
	ncmds := 0
	// 清零命令区（起点 到代码文件偏移）
	for i := 起点; i < textOff && i < len(f); i++ {
		f[i] = 0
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
		binary.LittleEndian.PutUint32(f[off+0x40:], flags)
		binary.LittleEndian.PutUint32(f[off+0x44:], 0)
		binary.LittleEndian.PutUint32(f[off+0x48:], 0)
		binary.LittleEndian.PutUint32(f[off+0x4c:], 0)
		off += 0x50
	}
	写段("__PAGEZERO", 0, 0x100000000, 0, 0, 0, 0, 0)
	写段("__TEXT", textVm, int64(textSegSize), 0, int64(textSegSize), 5, 5, 1)
	写节("__text", "__TEXT", textVm+int64(textOff), uint64(textLen), textOff, 4, 0x80000400)
	写段("__DATA", dataVm, int64(dataPadded), int64(dataOff), int64(dataPadded), 3, 3, 1)
	写节("__data", "__DATA", dataVm, uint64(dataLen), dataOff, 4, 0)
	写段("__LINKEDIT", linkeditVm, int64(linkeditVmSize), int64(linkeditOff), int64(linkeditContentSize), 1, 1, 0)
	// LC_LOAD_DYLINKER: /usr/lib/dyld
	写头(0x0e, 0x20)
	binary.LittleEndian.PutUint32(f[off+8:], 12)
	copy(f[off+12:off+0x20], "/usr/lib/dyld\x00")
	off += 0x20
	ncmds++
	// LC_UUID
	写头(0x1b, 0x18)
	hash := sha256.Sum256(f[textOff : textOff+textLen])
	copy(f[off+8:off+0x18], hash[:16])
	off += 0x18
	ncmds++
	// LC_BUILD_VERSION (ntools=0 → cmdsize 24)
	写头(0x32, 0x18)
	binary.LittleEndian.PutUint32(f[off+8:], 1)
	binary.LittleEndian.PutUint32(f[off+0xc:], 11<<16)
	binary.LittleEndian.PutUint32(f[off+0x10:], 26<<16)
	binary.LittleEndian.PutUint32(f[off+0x14:], 0)
	off += 0x18
	ncmds++
	// LC_MAIN
	写头(0x80000028, 0x18)
	binary.LittleEndian.PutUint64(f[off+8:], uint64(entryOff))
	binary.LittleEndian.PutUint64(f[off+0x10:], 0)
	off += 0x18
	ncmds++
	// LC_SYMTAB
	写头(0x2, 0x18)
	binary.LittleEndian.PutUint32(f[off+8:], uint32(symoff))
	binary.LittleEndian.PutUint32(f[off+0xc:], uint32(nsyms))
	binary.LittleEndian.PutUint32(f[off+0x10:], stroff)
	binary.LittleEndian.PutUint32(f[off+0x14:], strsize)
	off += 0x18
	ncmds++
	// LC_LOAD_DYLIB: /usr/lib/libSystem.B.dylib（dyld 要求至少链接 libSystem）
	写头(0x0c, 0x38)
	binary.LittleEndian.PutUint32(f[off+8:], 24)
	binary.LittleEndian.PutUint32(f[off+0xc:], 2)
	binary.LittleEndian.PutUint32(f[off+0x10:], 0x054F2803)
	binary.LittleEndian.PutUint32(f[off+0x14:], 0x00010000)
	copy(f[off+24:off+0x38], "/usr/lib/libSystem.B.dylib\x00")
	off += 0x38
	ncmds++
	// LC_CODE_SIGNATURE (cmd 0x1d, cmdsize 16)：dataoff/datasize 指向文件尾签名 blob（SC-06a）。
	写头(0x1d, 0x10)
	binary.LittleEndian.PutUint32(f[off+8:], uint32(codeLimit))
	binary.LittleEndian.PutUint32(f[off+0xc:], uint32(sigBlobSize))
	off += 0x10
	ncmds++
	// 回填 Ncmd(0x10) + Cmdsz(0x14)
	binary.LittleEndian.PutUint32(f[0x10:], uint32(ncmds))
	binary.LittleEndian.PutUint32(f[0x14:], uint32(off-起点))
	return off - 起点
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
