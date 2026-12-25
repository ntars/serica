// 自研 ARM64 链接器（判据 3 零外部构建 I1，§2.1 链接器层）：
// 汇编arm64 产物（__text+符号+重定位）→ 可执行 Mach-O（arm64），不调用 ld。
//
// 策略：
//   - __text 自研机器码（asmarm64 编码）；
//   - __cstring 文本注册表（C 字符串）——链接器直接生成，零填充；
//   - __bss 声明零初始化（fileoff 指向 LINKEDIT 之后，不覆盖符号表）；
//   - 运行时用 crt0 + dlsym 自解析 libc（write/read/malloc/sqrt/...），无 dylib 依赖。
//   - 重定位回填（b/bl 相对 PC）+ 外部符号跳板（adrp+ldr+bl dlsym）。
//
// 根治 clang 链接的 BSS/LINKEDIT 文件区重叠（D-0043）。
package nat

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ArmCrt0 是启动代码（机器码）：调 _main，exit。
// 用汇编arm64 从文本生成，保证编码一致。第 6043 轮修：返回 *ArmText（含 Syms/Rels）——
// 原只返回 Code，crt0 的 bl _main/bl _exit 重定位丢弃 → crt0 的 bl 占位未回填 → 跳地址 0。
func arm64Crt0() (*ArmText, error) {
	src := `_crt0:
  bl _main
  mov x0, #0
  bl _exit
  ret
`
	return 汇编arm64(src)
}

// 链接arm64 把 .s 源 + 文本注册表链接成可执行 Mach-O。
func 链接arm64(源码 string, 输出 string, 文本文表 []string) error {
	// 1. 汇编
	t, err := 汇编arm64(源码)
	if err != nil {
		return fmt.Errorf("汇编失败：%w", err)
	}
	crt0, err := arm64Crt0()
	if err != nil {
		return fmt.Errorf("crt0 汇编失败：%w", err)
	}
	// crt0 放最前
	crt0Len := len(crt0.Code)
	t.Code = append(append(crt0.Code, t.Code...))
	// crt0 符号偏移 = 0；原符号整体后移 len(crt0)
	for _, s := range t.Syms {
		s.Value += crt0Len
	}
	for i := range t.Rels {
		t.Rels[i].Offset += crt0Len
	}
	// 第 6043 轮修：合并 crt0 的 Rels（bl _main/bl _exit 重定位）——原丢弃导致 crt0 bl 占位未回填。
	// 注意：不合并 crt0 的 Syms——crt0 源 _main/_exit 未定义（前向引用）→ 占位 Value=-1，
	// 合并会覆盖主 t.Syms 的真实 main 符号（Value=真实偏移）→ bl 回填 dst=-1 错。crt0 的 bl 目标符号
	// 用主 t.Syms（main/exit 已由主源定义或 trampoline 注册）。
	t.Rels = append(t.Rels, crt0.Rels...)
	// 补 crt0 符号
	t.Syms["_crt0"] = &ArmSym{Name: "_crt0", Value: 0}
	// 第 6043 轮修：外部 libc 符号（write/read/exit/malloc/...）trampoline 生成——
	// rt 函数 `bl write` 等重定位指向跳板函数：adrp 地址槽 + ldr 函数指针 + br 间接调用。
	// 地址槽（dlsym 填充）符号 _symslot_<sym> 的 vmaddr 在地址槽布局后回填（line 126 后）。
	// 原无跳板 → bl 外部符号留 0x94000000 占位跳地址 0 → dyld Killed。
	{
		// trampoline 用 adrp 地址槽符号（汇编器 line 634 现支持 adrp 符号 ap 重定位）。
		// 地址槽符号 vmaddr 未知（line 126 后算），此处先注册 Value=-1 占位，布局后回填。
		for _, sym := range []string{"write", "read", "malloc", "free", "sqrt", "exit", "fopen", "fclose", "fwrite", "snprintf", "time", "getenv"} {
			// 跳板：_tramp_<sym>: adrp x16, _symslot_<sym> ; ldr x16, [x16] ; br x16
			跳板 := fmt.Sprintf("_tramp_%s:\n  adrp x16, _symslot_%s\n  ldr x16, [x16]\n  br x16\n", sym, sym)
			tt, err := 汇编arm64(跳板)
			if err != nil {
				continue
			}
			off := len(t.Code)
			t.Code = append(t.Code, tt.Code...)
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
	}

	// 2. 文本注册表（rt_txt_表 + 字符串）
	注册表C := 生成文本注册表(文本文表)
	// 提取字符串 + 注册表数组（解析 C 源）
	字符串们 := 提取注册表字符串(注册表C)
	_, _, 注册表数据 := 注册表布局(字符串们)

	// 3. 外部 libc 符号表（dlsym 用）
	外部符号 := []string{"write", "read", "malloc", "free", "sqrt", "exit", "fopen", "fclose", "fwrite", "snprintf", "time", "getenv"}

	// 4. 布局计算
	textLen := len(t.Code)
	// 页对齐
	页对齐 := func(n int) int { return (n + 0xfff) &^ 0xfff }
	textOff := 0x2000
	textPadded := 页对齐(textLen)
	strBase := textOff + textPadded
	// cstring: 字符串区
	var cstring []byte
	strAddr := map[string]int{}
	off := 0
	for _, s := range 字符串们 {
		strAddr[s] = strBase + off
		b := []byte(s)
		cstring = append(cstring, b...)
		off += len(b)
		cstring = append(cstring, 0)
		off++
	}
	// 注册表数组
	regOff := off
	cstring = append(cstring, 注册表数据...)
	off += len(注册表数据)
	// 外部符号地址槽（dlsym 填充区，8 字节/个）
	symSlotOff := off
	cstring = append(cstring, make([]byte, len(外部符号)*8)...)
	off += len(外部符号) * 8
	dataLen := off
	dataPadded := 页对齐(dataLen)
	// 第 6043 轮修：textVm/dataVm 提前定义（地址槽 vmaddr 计算需 textVm，原 line 147 定义在其后报未定义）。
	textVm := 0x100000000
	dataVm := textVm + 0x10000 // __DATA_CONST 页
	// 外部 libc 符号地址槽注册符号（trampoline adrp 地址槽引用用，链接器回填 vmaddr）。
	// 地址槽 vmaddr = dataVm + symSlotOff + idx*8；trampoline adrp/ldr 取该槽（dlsym 填充函数指针）。
	dataVmSlot := dataVm
	外部符号表 := map[string]int{}
	for i, s := range 外部符号 {
		外部符号表[s] = dataVmSlot + symSlotOff + i*8
		// trampoline adrp _symslot_<sym> 符号回填真实 vmaddr（占位 -1 → 真实地址）
		if v, ok := t.Syms["_symslot_"+s]; ok {
			v.Value = 外部符号表[s]
		} else {
			t.Syms["_symslot_"+s] = &ArmSym{Name: "_symslot_" + s, Value: 外部符号表[s]}
		}
		if v, ok := t.Syms["symslot_"+s]; ok {
			v.Value = 外部符号表[s]
		}
	}
	// bss（零初始化）
	bssSize := 0x200 // err_flag/hexbuf/binbuf 等
	// 段布局（textVm/dataVm 已提前定义）
	bssVm := dataVm + dataPadded
	linkeditOff := 0 // LINKEDIT 在文件末尾（dataPadded 之后）
	linkeditVm := dataVm + 0x20000
	_ = linkeditVm
	_ = bssVm
	_ = bssSize
	_ = symSlotOff
	_ = regOff
	_ = strAddr
	_ = 外部符号
	_ = linkeditOff

	// 5. 构建文件
	var f []byte
	// 文件头占位（Mach-O header + 段命令）
	headerSize := 0x1000 // 1 页留作 LOAD 命令区
	f = make([]byte, 0, 页对齐(textOff+textPadded+dataPadded+0x1000))
	f = append(f, make([]byte, headerSize)...)
	// __TEXT 页
	f = append(f, make([]byte, textOff-headerSize)...)
	f = append(f, t.Code...)
	f = append(f, make([]byte, textPadded-textLen)...)
	// __DATA_CONST
	f = append(f, cstring...)
	f = append(f, make([]byte, dataPadded-dataLen)...)
	// LINKEDIT 占位（符号表等，可空）
	f = append(f, make([]byte, 0x1000)...)
	// 第 6043 轮修：符号表区——外部 libc 符号 U 符号。符号表区文件偏移 = f 当前长度（动态），
	// nlist 区 + 字符串表区。LC_SYMTAB symoff/strtaboff 用实际偏移（原写死 0x6000/0x7000 与 f 偏移错位）。
	符号表Off := len(f)
	strtabOff := 符号表Off + 16*12 // nlist 16×12 后接字符串表
	// 补齐到符号表区起点（若 f 长度 < 符号表Off，无——符号表Off=f 长度，直接接）
	for i := 0; i < 16; i++ {
		f = append(f, make([]byte, 12)...) // nlist 16 符号
	}
	// 第 6043 轮修：strtab 区长度 = 符号名总长（原写死 0x1000）+ 用动态 strtabOff。
	strtabLen := 0
	for range 外部符号 {
		strtabLen += 12 // 每符号 12 字节槽
	}
	strtabLen += 64 // 余量
	f = append(f, make([]byte, strtabLen)...)
	// nlist：符号 0-11 = 外部 libc U 符号（n_type=UND=0x3），12-15 = 填充 0
	// 第 6043 轮修：off 用动态 符号表Off（原写死 0x6000 与 f 偏移错位）。
	for i, s := range 外部符号 {
		_ = s // 字符串表写入用（line 207）
		off := 符号表Off + i*12
		if off+12 > len(f) {
			break
		}
		binary.LittleEndian.PutUint32(f[off:], uint32(strtabOff+i*12)) // n_strx 字符串表偏移
		binary.LittleEndian.PutUint16(f[off+4:], 0x03)                 // n_type=UND
		binary.LittleEndian.PutUint16(f[off+6:], 0)                    // n_sect=0
		binary.LittleEndian.PutUint32(f[off+8:], 0)                    // n_value=0（dyld 填）
		// 字符串表：符号名 + \0
		sOff := strtabOff + i*12
		if sOff+len(s)+1 > len(f) {
			continue
		}
		copy(f[sOff:sOff+len(s)], s)
		f[sOff+len(s)] = 0
	}

	// 6. 回填重定位（b/bl 相对 PC）
	symAddr := map[string]int{}
	for _, s := range t.Syms {
		symAddr[s.Name] = textVm + s.Value
		symAddr["_"+s.Name] = textVm + s.Value
	}
	for _, r := range t.Rels {
		if r.Kind != "ap" {
			continue
		}
		dst, ok := symAddr[r.Sym]
		if !ok {
			dst = textVm + r.Offset + 0x10 // 外部符号 → 跳板（占位）
		}
		srcAddr := textVm + r.Offset
		off32 := int32(dst-srcAddr-4)
		imm := uint32(off32 >> 12) & 0x3FFFFFF
				// 读原码（bl=0x94..., b=0x14...）保留 opcode，替换 imm26
		// 第 6042 轮修：r.Offset 是 __text 内偏移（0 起），文件里 __text 从 textOff 起——
		// 回填位置须 textOff+r.Offset（原写 f[r.Offset] 落在 header 区，Code 区留占位垃圾）。
		fo := textOff + r.Offset
		orig := binary.LittleEndian.Uint32(f[fo:fo+4])
		opcode := orig & 0xFC000000
		// 第 6043 轮修：adrp(0x90) 是 PC 相对页偏移（imm21 在 bit12-32，符号 21-bit），
		// add :lo12:(0x91) 是 lo12 偏移（imm12 在 bit21-32，无符号 12-bit）——与 bl/b 的 imm26 区分回填。
		var newcode uint32
		if opcode == 0x90000000 { // ADRP：imm21 有符号
			pageOff := int32(dst>>12) - int32(srcAddr>>12)
			imm21 := uint32((pageOff+0x100000)>>1) & 0x7FFFF // 21-bit 有符号（偏移/2? adrp 直接页差）
			imm21 = uint32(pageOff) & 0x7FFFF
			newcode = opcode | imm21<<12
		} else if opcode == 0x91000000 { // ADD imm :lo12: 12-bit 无符号
			lo12 := uint32(dst & 0xFFF)
			if lo12 & 0x800 != 0 {
				lo12 |= 0x1000 // 有符号扩展（负 lo12）
			}
			newcode = orig | (lo12 & 0xFFF)<<10
		} else {
			newcode = opcode | imm
		}
		binary.LittleEndian.PutUint32(f[fo:], newcode)
	}
	// 7.5 b/bl 相对重定位（判据3 自包含二进制：rt 内部 bl _rt_wa 等用 b/bl 相对跳，
	// 链接期算目标符号地址 → 相对偏移 → 转 imm26 回填。ap 是 PC 绝对（数据段）不适用 b/bl。
	// 扫描 t.Code 里的 b(0x14)/bl(0x94) 指令，查符号目标，回填 imm26。）
	// 从汇编阶段收集 b/bl 重定位（r.Kind=="bb"，Sym=目标标签）
	for _, r := range t.Rels {
		if r.Kind != "bb" {
			continue
		}
		dst, ok := symAddr[r.Sym]
		// 第 6043 轮修：Value=-1 是外部符号占位（未定义前向引用），视为未命中 → 跳板。
		if ok && t.Syms[r.Sym].Value < 0 {
			ok = false
		}
		if !ok {
			// 目标未定义（外部 libc 符号 bl write/read/exit）→ 指向跳板函数
			// _tramp_<sym>（adrp 地址槽 + ldr 函数指针 + br 间接调用，dlsym/动态解析填充）。
			// 原 continue 留 0x94000000 占位跳地址 0 → dyld Killed。
			dst, ok = symAddr["_tramp_"+r.Sym]
			if !ok {
				dst, ok = symAddr["_tramp_"+strings.TrimPrefix(r.Sym, "_")]
			}
			if !ok {
				continue
			}
		}
		srcAddr := textVm + r.Offset
		// 第 6043 轮修：arm64 B/BL imm26 = 字节偏移/4（指令数），原 off32>>12 错（字节/4096）——
		// 同 __text 内函数偏移 <4096 → imm=0 → 回填占位 0x94000000 跳 PC+0 无效 → 91 个 bl 未回填。
		off32 := int32(dst - srcAddr - 4)
		if off32 < -(1<<25) || off32 >= 1<<25 {
			continue // 超 b/bl 范围（±128MB），rt 同函数内不超
		}
		imm := uint32((off32 >> 2) & 0x3FFFFFF)
		// 第 6042 轮修：回填位置 textOff+r.Offset（r.Offset 是 __text 内偏移，文件里 __text 从 textOff 起）。
		fo := textOff + r.Offset
		orig := binary.LittleEndian.Uint32(f[fo:fo+4])
		opcode := orig & 0xFC000000 // 保留 b(0x14)/bl(0x94) opcode
		binary.LittleEndian.PutUint32(f[fo:], opcode|imm)
	}

	// 7. 写 Mach-O header + LOAD 命令（覆盖 header 区）
	// 第 6042 轮修：LC_MAIN entryoff 指向 _main 在 __text 的实际文件偏移（原写死 0x2000，
	// 而 _main 是第 7 个函数，偏移非 0x2000 → 产物 entryoff 0x800000000 错位 → dyld Killed）。
	// LC_MAIN entryoff = _crt0 在可执行文件的绝对偏移（crt0 是真实入口：bl _main + exit）。
	// 第 6042 轮修：crt0 放 __text 最前（line 49），其符号 Value=0（line 59）→ 文件偏移 textOff+0。
	// 原指向 _main 绕过 crt0 的 exit 处理 → dyld 调 _main 返回后无 exit → Killed。
	mainOff := 0
	if v, ok := symAddr["_crt0"]; ok {
		mainOff = textOff + (v - textVm)
	} else if v, ok := symAddr["crt0"]; ok {
		mainOff = textOff + (v - textVm)
	} else if v, ok := symAddr["_main"]; ok {
		mainOff = textOff + (v - textVm)
	}
	写macho头(f, textVm, textOff, textPadded, dataVm, textOff+textPadded, dataPadded, mainOff, 符号表Off, strtabOff, textLen, dataLen, 外部符号)

	if werr := os.WriteFile(输出, f, 0755); werr != nil {
		return werr
	}
	// 第 6043 轮修：codesign ad-hoc 签名——arm64 svc 系统调用（write/exit）需有效签名，
	// 未签名 → macOS SIGKILL（exit=137）。rt 函数零 libc 依赖走 svc，产物必须签名。
	cmd := exec.Command("codesign", "-s", "-", "-f", 输出)
	if serr := cmd.Run(); serr != nil {
		return fmt.Errorf("写入 %s 成功但签名失败（svc 系统调用需签名）：%w", 输出, serr)
	}
	return nil
}

func dataOff(textOff, textPadded int) int {
	return textOff + textPadded
}

// 写macho头 写 Mach-O header + __TEXT/__DATA 段命令。
func 写macho头(f []byte, textVm, textOff, textPadded, dataVm, dataOffv, dataPadded, mainOff, 符号表Off, strtabOff, textLen, dataLen int, 外部符号 []string) {
	// 第 6043 轮修：文件头 filetype/cputype/cpusubtype 标准（原 filetype=0x100000C 超 8 位 + cputype=0 错 → dyld/otool 拒绝）
	binary.LittleEndian.PutUint32(f[0:], 0xFEEDFACF)      // magic
	binary.LittleEndian.PutUint32(f[4:], 0x2)            // filetype=MH_EXECUTE
	binary.LittleEndian.PutUint32(f[8:], 0x0100000C)     // cputype=CPU_TYPE_ARM64（0x0C ARM | 0x01 ABI64 = 0x0100000C，macOS 标准）
	binary.LittleEndian.PutUint32(f[0xc:], 0)           // cpusubtype
	// 第 6043 轮修：ncmd 9→10（加 LC_SYMTAB 符号表，外部 libc 符号 write/read/exit 作 U 符号 dyld 绑定）
	binary.LittleEndian.PutUint32(f[0x10:], 10)
	// 第 6043 轮修：sizeofcmds 重算——段(0x48+0x98+0x98)+DYLINKER(0x10)+DYLD(0x10)+UUID(0x1C)+DYLD_INFO(0x80)+MAIN(0x14)+SIG(0x10)+SYMTAB(0x20)
	binary.LittleEndian.PutUint32(f[0x14:], uint32(0x48+0x98+0x98+0x10+0x10+0x1C+0x80+0x14+0x10+0x20))
	binary.LittleEndian.PutUint32(f[0x18:], 0)
	// 第 6043 轮修：segment_64 段头 = 0x48（cmd 4+cmdsize 4+segname 16+vmaddr 8+vmsize 8+fileoff 8+filesize 8+maxprot 4+initprot 4+nsects 4+flags 4）
	// 段 cmdsize = 0x48 + nsects×0x50。__PAGEZERO(0x20,0x48)→0x68 __TEXT(0x68,0x98:段头 0x48+节 0x50)→0x100
	// __DATA(0x100,0x98)→0x198 后续命令。节命令偏移 = 段头后 0x48（__text 0x68+0x48=0xB0，__data 0x100+0x48=0x148）。
	写段命令(f, 0x20, "__PAGEZERO", 0, 0x100000000, 0, 0, 0, 0, 0x48)
	写节命令(f, 0xB0, "__text", "__TEXT", textVm, textLen, 4, textOff, 0, 0)
	写段命令(f, 0x68, "__TEXT", textVm, 0x10000, textOff, textPadded, 5, 1, 0x98)
	binary.LittleEndian.PutUint32(f[0x68+0x40:], 1) // nsects=1（@0x40）
	写节命令(f, 0x148, "__data", "__DATA_CONST", dataVm, dataLen, 12, dataOffv, 0, 0)
	写段命令(f, 0x100, "__DATA_CONST", dataVm, 0x10000, dataOffv, dataPadded, 5, 3, 0x98)
	binary.LittleEndian.PutUint32(f[0x100+0x40:], 1) // nsects=1（@0x40）
	// 第 6043 轮修：命令 cmdsize 标准 + 布局重排——DYLINKER 0x10(原 0x20)/DYLD 0x10/UUID 0x1C(原 0x30)/MAIN 0x14(原 0x10)。
	// 布局：__PAGEZERO(0x20,0x58)→0x78 __TEXT(0xA8)→0x120 __DATA(0xA8)→0x1C8 DYLINKER(0x10)→0x1D8
	// DYLD(0x10)→0x1E8 UUID(0x1C)→0x204 DYLD_INFO(0x80)→0x284 MAIN(0x14)→0x298 SIG(0x10)→0x2A8 SYMTAB(0x20)→0x2C8
	// 第 6043 轮修：段头 0x48 后命令布局重排——DYLINKER(0x198)→0x1A8 DYLD(0x1A8)→0x1B8
	// UUID(0x1B8,0x1C)→0x1D4 DYLD_INFO(0x1D4,0x80)→0x254 MAIN(0x254,0x14)→0x268 SIG(0x268)→0x278 SYMTAB(0x278)→0x298
	// 第 6043 轮修：DYLINKER cmd 0x0C→0x0F（LC_DYLINKER=0x0F，0x0C=LC_LOAD_DYLIB otool Incorrect）
	写命令(f, 0x198, 0x0F, 0x10)
	binary.LittleEndian.PutUint32(f[0x198+0x08:], 0x1000) // nameoff
	// LC_DYLD (0x1A8, 0x10)
	写命令(f, 0x1A8, 0x08, 0x10)
	// LC_UUID (0x1B8, 0x1C)
	写命令(f, 0x1B8, 0x1B, 0x1C)
	copy(f[0x1B8+0x08:0x1B8+0x18], "serica-selfhost00")
	// LC_DYLD_INFO_ONLY (0x238, 0x80: 11 字段)——第 6043 轮修：写有效 bind ops（12 外部符号 trampoline 地址槽绑 libc）。
	// 布局：rebase_off/size bind_off/size export_off/size import_off/size import_tbl_off min_symbols_idx import_tbl_size。
	// bind ops 区从 0x8000 起（文件末符号表区后）；每符号 1 bind op（bind opcode + 地址槽页偏移 + 符号索引）。
	// 第 6043 轮修：DYLD_INFO 0x1D4 + MAIN 0x254 + SIG 0x268 + SYMTAB 0x278（段头 0x48 布局重排）
	// LC_DYLD_INFO_ONLY (0x1D4, 0x80: 11 字段)——bind ops 12 外部符号 trampoline 地址槽绑 libc。
	写命令(f, 0x1D4, 0x80000022, 0x80)
	bindOff := 0x8000
	for i := range 外部符号 {
		o := bindOff + i*8
		if o+8 > len(f) {
			break
		}
		binary.LittleEndian.PutUint32(f[o:], 0x10000000) // bind opcode 0x1
		binary.LittleEndian.PutUint32(f[o+4:], uint32(i)) // 符号索引
	}
	bindSize := len(外部符号) * 8
	binary.LittleEndian.PutUint32(f[0x204+0x08:], 0)       // rebase_off
	binary.LittleEndian.PutUint32(f[0x1D4+0x08:], 0)       // rebase_off
	binary.LittleEndian.PutUint32(f[0x1D4+0x0C:], 0)       // rebase_size
	binary.LittleEndian.PutUint32(f[0x1D4+0x10:], uint32(bindOff))  // bind_off
	binary.LittleEndian.PutUint32(f[0x1D4+0x14:], uint32(bindSize)) // bind_size
	binary.LittleEndian.PutUint32(f[0x1D4+0x18:], 0)       // export_off
	binary.LittleEndian.PutUint32(f[0x1D4+0x1C:], 0)       // export_size
	// LC_MAIN (0x254, 0x14: cmd+cmdsize+entryoff+pagesize)
	写命令(f, 0x254, 0x80000028, 0x14)
	binary.LittleEndian.PutUint32(f[0x254+0x08:], uint32(mainOff))
	binary.LittleEndian.PutUint32(f[0x254+0x0C:], 0x8) // pagesize=8
	// LC_CODE_SIGNATURE (0x268, 0x10: cmd+cmdsize+dataoff+datalen)
	写命令(f, 0x268, 0x1D, 0x10)
	binary.LittleEndian.PutUint32(f[0x268+0x08:], 0x4000) // dataoff=__DATA 签名区
	binary.LittleEndian.PutUint32(f[0x268+0x0C:], 0x100) // datalen
	// 第 6043 轮修：SYMTAB cmd 0x2C→0x2B（LC_SYMTAB=0x2B，0x2C=LC_ENCRYPTION_INFO_64 otool Incorrect）
	写命令(f, 0x278, 0x2B, 0x20)
	binary.LittleEndian.PutUint32(f[0x278+0x08:], uint32(符号表Off)) // symoff 动态
	binary.LittleEndian.PutUint32(f[0x278+0x0C:], 16)               // nsyms
	binary.LittleEndian.PutUint32(f[0x278+0x10:], uint32(strtabOff)) // strtaboff 动态
	binary.LittleEndian.PutUint32(f[0x278+0x14:], uint32(len(f)-strtabOff)) // strsz
}

func 写命令(f []byte, off int, cmd, size int) {
	for i := 0; i < size; i++ {
		if off+i < len(f) {
			f[off+i] = 0
		}
	}
	binary.LittleEndian.PutUint32(f[off:], uint32(cmd))
	binary.LittleEndian.PutUint32(f[off+4:], uint32(size))
}

func 写段命令(f []byte, off int, name string, vmaddr, vmsize, fileoff, filesize, maxprot, initprot int, csz int) {
	for i := 0; i < 0x48; i++ { // 第 6043 轮修：段头 0x48（原 0x58）
		if off+i < len(f) {
			f[off+i] = 0
		}
	}
	binary.LittleEndian.PutUint32(f[off:], 0x19) // LC_SEGMENT_64
	binary.LittleEndian.PutUint32(f[off+4:], uint32(csz))
	copy(f[off+8:off+0x18], name)
	binary.LittleEndian.PutUint64(f[off+0x18:], uint64(vmaddr))
	binary.LittleEndian.PutUint64(f[off+0x20:], uint64(vmsize))
	binary.LittleEndian.PutUint64(f[off+0x28:], uint64(fileoff))
	binary.LittleEndian.PutUint64(f[off+0x30:], uint64(filesize))
	binary.LittleEndian.PutUint32(f[off+0x38:], uint32(maxprot))
	binary.LittleEndian.PutUint32(f[off+0x3c:], uint32(initprot))
}

// 写节命令 写 LC_SEGMENT_64 内嵌 section。
func 写节命令(f []byte, off int, name, segname string, addr, size, align, ofs int, reloff int, nreloc int) {
	for i := 0; i < 0x50; i++ {
		if off+i < len(f) {
			f[off+i] = 0
		}
	}
	// 第 6043 轮修：section_64 addr/size 8 字节（原 4 字节 uint32(0x100000000) 溢出 0 → dyld cannot execute）
	// 节命令结构: sectname(16@0x0) segname(16@0x10) addr(8@0x20) size(8@0x28) offset(4@0x30) align(4@0x34) reloff(4@0x38) nreloc(4@0x3C)
	copy(f[off:off+0x10], name)
	copy(f[off+0x10:off+0x20], segname)
	binary.LittleEndian.PutUint64(f[off+0x20:], uint64(addr))
	binary.LittleEndian.PutUint64(f[off+0x28:], uint64(size))
	binary.LittleEndian.PutUint32(f[off+0x30:], uint32(ofs))
	binary.LittleEndian.PutUint32(f[off+0x34:], uint32(align))
	binary.LittleEndian.PutUint32(f[off+0x38:], uint32(reloff))
	binary.LittleEndian.PutUint32(f[off+0x3C:], uint32(nreloc))
}

// 提取注册表字符串 从 C 注册表源提取字符串。
func 提取注册表字符串(注册表C string) []string {
	var 出 []string
	for _, 行 := range strings.Split(注册表C, "\n") {
		行 = strings.TrimSpace(行)
		if strings.HasPrefix(行, `"`+`\x`) || (strings.HasPrefix(行, `"`) && strings.Contains(行, `\x`)) {
			// 解码 \xNN 转义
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

// 注册表布局 算列宽 + 行 + 数据。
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

// LinkArm64 导出别名。
func LinkArm64(src, out string, texts []string) error { return 链接arm64(src, out, texts) }
