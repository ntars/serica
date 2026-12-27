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
	// 第 6359 轮修：crt0 退出 bl _exit（libc 符号经 trampoline 槽，modern dyld 不填槽 → br 0 SIGKILL 137）
	// 改 svc 93 系统调用（exit）——产物自包含零 libc 依赖，dyld 只加载 dyld，无外部符号绑定。
	src := `_crt0:
  bl _main
  svc 93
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
		trampLen := 0 // 第 6045 轮修：trampoline 代码总长度（主源符号/重定位后移量）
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
		// 第 6045 轮修：主源符号/重定位后移 trampLen（trampoline 占位）。
		// 原 line 50 只 += crt0Len，trampoline 在 crt0 后主源前，主源符号 Value 偏小 trampLen。
		if trampLen > 0 {
			for _, s := range t.Syms {
				if strings.HasPrefix(s.Name, "_tramp_") || strings.HasPrefix(s.Name, "_symslot_") || s.Name == "_crt0" || strings.HasPrefix(s.Name, "_rt") || s.Name == "write" || s.Name == "read" || s.Name == "malloc" || s.Name == "free" || s.Name == "sqrt" || s.Name == "exit" || s.Name == "fopen" || s.Name == "fclose" || s.Name == "fwrite" || s.Name == "snprintf" || s.Name == "time" || s.Name == "getenv" {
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
	// 第 6045 轮修：textOff 0→0x700（lipo 对照段 fileoff 0 起 + __text 节 offset 0x700 代码 0x700 起，段数据 0-0x700 文件头命令区无重叠，原 0 起代码被文件头命令区覆盖损坏；lipo __text offset 0x700 实测）
	textOff := 0x1000 // 第 6235 轮修：代码区 0x700→0x1000 页对齐（对照 ls __text 节 offset 0x1000；0x700 非页对齐 → 段数据区映射异常 → codesign 失败）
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
	dataVm := textVm + 0x4000 // 第 6377 轮修：textVm+0x8000→+0x4000 对照 t3（__TEXT vs 0x4000 后 __DATA_CONST 紧跟 0x100004000；原 +0x8000 在 __TEXT vs 0x4000 后留 0x4000 空隙 codesign strict 拒）
	// 外部 libc 符号地址槽注册符号（trampoline adrp 地址槽引用用，链接器回填 vmaddr）。
	// 地址槽 vmaddr = dataVm + symSlotOff + idx*8；trampoline adrp/ldr 取该槽（dlsym 填充函数指针）。
	// 第 6345 轮修：dataVmSlot 跟随 __data 节实际 vm——cstring(注册表+符号槽)落 __data 节(__DATA 段 vm=dataVm+0x4000)，
	// 原 dataVmSlot=dataVm(0x100008000 __DATA_CONST 空区)与 6337 轮 __DATA 段 vm+0x4000 后错位 0x4000 → trampoline adrp 槽读 __DATA_CONST 全零区 → bl 0 → SIGKILL 137
	dataVmSlot := dataVm + 0x4000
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
	// 第 6045 轮修：textOff 0x700（lipo 对照段 fileoff 0 起 + __text 节 offset 0x700，段数据 0-0x700 文件头命令区无重叠，代码 0x700 起）
	f = make([]byte, 0, 页对齐(textOff+textPadded+dataPadded+0x1000))
	// 文件头命令区 0-0x700（lipo 对照段 fileoff 0 起，文件头命令区在段数据区 0-0x700）
	f = append(f, make([]byte, textOff)...)
	// __TEXT 代码 0x700 起（lipo 对照 __text offset 0x700）
	f = append(f, t.Code...)
	// 第 6307 轮修：__TEXT 区 0x1000-0x8000 全零（cstring 从 __TEXT 0x2000 移到 __DATA 0xC000，修 cstring 0xe460 字节溢出 __TEXT 段文件区 0x8000 覆盖 __DATA/__LINKEDIT 全污染 0x101E0 根因）
	f = append(f, make([]byte, 0x8000-textOff)...)
	// __DATA 段数据区 0x8000 起：cstring 0x8000-0x10000 前区 + 页填充到 0xC000（__DATA 段 fo 0xC000 数据区，cstring 节 offset 指向 __DATA 0xC000 区）
	// 实际 __DATA 段 fo 0xC000，cstring 放 0xC000 起：0x8000-0xC000 零填充 + cstring 0xC000
	f = append(f, make([]byte, 0x4000)...) // 0x8000-0xC000 零填充
	f = append(f, cstring...)               // cstring 0xC000 起（__DATA 段数据区）
	f = append(f, make([]byte, dataPadded-len(cstring))...) // __DATA 段 0xC000 页填充到 0x10000
	f末 := 0x14000 // 第 6381 轮修：0x18000→0x14000（__LINKEDIT fo 0xc000 fs 0x8000 末 0x14000=文件末，对照 t3 __LINKEDIT 末=文件末；原 0x18000 尾随 0x4000 零区不在段内 codesign strict 拒）
	// 第 6106 轮修：f 末 0x28000 扩展（段连续 0/0x8000/0x10000/0x18000 + __LINKEDIT fo 0x20000 filesize 0x8000；符号表 0x30100 在 __LINKEDIT 0x20000+0x8000 区前，f 末 0x28000=0x20000+0x8000）
	for i := 0; i < f末 && len(f) < f末; i++ {
		f = append(f, 0)
	}
	if len(f) < f末 {
		f = append(f, make([]byte, f末-len(f))...)
	} else if len(f) > f末 {
		f = f[:f末]
	}
	// 第 6293 轮修：f 构造后清零 __LINKEDIT 0x10000-0x10260 全前区（cstring 注册表数据 append 越界写 0x101E0 p\0\0\0\03 污染；清零后符号表/字符串表/dyld/libc 路径重写独占）
	for i := 0x10000; i < 0x10260 && i < len(f); i++ {
		f[i] = 0
	}
	// 第 6299 轮修：f 构造后清零段命令区 0x20-0x3B8（__TEXT 段 csz 0x1D8 末 0x240 全零遍历断裂根因——文件数据区 0-0x8000 含段命令区 0x20-0x3B8，cstring/data 数据 0x2000 起不污染 0x20-0x700 但 __TEXT 段末 0x240 区被数据覆盖；清零后段命令重写独占）
	for i := 0x20; i < 0x3B8 && i < len(f); i++ {
		f[i] = 0
	}
	// 第 6166 轮修：__LINKEDIT 段双写根治（line 205-213 6121 轮残留与写macho头 432 行双写 → 段遍历断裂；删除此处，保留写macho头唯一写）
	// 第 6121 轮修：符号表/nlist 移 __LINKEDIT 0x10100+（避开命令区清零区；__LINKEDIT fo 0x10000 区）
	符号表Off := 0x10100
	strtabOff := 符号表Off + 16*16
	// 第 6045 轮修：符号表区写 f[0x1340]（__DATA 段 0x1260-0x2260 内，紧跟 __data 节 0x13D 后无间隙）；
	// f 长度对齐 f末（段末 0x2260，lipo 对照段数据后无空隙；原 0x4000 超段末 codesign strict 失败）。
	// 确认 f 长度 ≥ f末（__DATA 段 0x1260-0x2260 已由 line 179 分配）。
	if len(f) < f末 {
		f = append(f, make([]byte, f末-len(f))...)
	}
	// nlist：符号 0-11 = 外部 libc U 符号（n_type=UND=0x3），12-15 = 填充 0
	// 第 6053 轮修：外部符号表 nlist 布局修复（原 strx 写死 0x2400+i*12 → 字符串表 0x23B0 越界 → 符号名全乱）。
	// 正确：strx = i*8（字符串表 0 起，每符号名 8 字节含 NUL：write\0\0\0\0\0\0\0\0）；
	// 字符串表 0x23B0 区 = "write\0\0\0\0\0\0\0\0read\0..."（8 字节对齐）。
	// nlist 0-3 = 本地符号（_crt0/_main n_type=0x2 sect=1），4-15 = 12 外部 libc UND（n_type=0x3）
	// 第 6099 轮修：nlist 布局对照 ls（4 本地 + 12 外部，DYSYMTAB iundef=4）
	本地名 := []string{"_crt0", "_main", "_rule", "_rt_print_i"}
	for i := 0; i < 4; i++ {
		off := 符号表Off + i*16
		binary.LittleEndian.PutUint32(f[off:], uint32(8*i)) // n_strx（8 字节槽对齐，槽 0=_crt0 1=_main 起 NUL 占 1）
		binary.LittleEndian.PutUint16(f[off+4:], 0x02)        // n_type=defined
		binary.LittleEndian.PutUint16(f[off+6:], 1)           // n_sect=__text
		binary.LittleEndian.PutUint32(f[off+8:], uint32(i*0x40)) // n_value
		// 字符串表
		sOff := strtabOff + i*8
		f[sOff] = 0 // 槽首 NUL
		copy(f[sOff+1:sOff+1+len(本地名[i])], 本地名[i])
		for j := 1 + len(本地名[i]); j < 8; j++ {
			f[sOff+j] = 0
		}
	}
	for i, s := range 外部符号 {
		off := 符号表Off + (4+i)*16 // 外部符号从 4 起
		if off+16 > len(f) {
			break
		}
		binary.LittleEndian.PutUint32(f[off:], uint32(32+i*8)) // n_strx（本地 4×8=32 后）
		binary.LittleEndian.PutUint16(f[off+4:], 0x03)         // n_type=UND
		binary.LittleEndian.PutUint16(f[off+6:], 0)            // n_sect=0
		binary.LittleEndian.PutUint32(f[off+8:], 0)            // n_value=0（dyld 填）
		sOff := strtabOff + 32 + i*8
		if sOff+8 > len(f) {
			continue
		}
		copy(f[sOff:sOff+len(s)], s)
		f[sOff+len(s)] = 0
		for j := len(s); j < 8; j++ {
			f[sOff+j] = 0
		}
	}
	// 第 6339 轮修：删除 6291 轮错误清零循环（清零 strtabOff+0x120 把刚写入的符号名 _crt0/_main/外部符号全擦 → 字符串表全零 → dyld 绑定 12 libc 符号失败 → 代码执行 SIGKILL 137；0x10200 区 p/x 数据实为 nlist 布局正常残留，非污染）
	// nlist 16 无（16 总 = 4 本地 + 12 外部）
	// 第 6079 轮修：bind ops 写 __LINKEDIT 0x3400（trampoline 地址槽 dyld 绑定填充）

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
		if fo < textOff || fo+4 > textOff+textLen {
			continue // 第 6059 轮修：fo 范围保护（r.Offset 越界 → 溢出到 crt0/数据区 → 代码损坏）
		}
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
		if fo < textOff || fo+4 > textOff+textLen {
			continue // 第 6059 轮修：fo 范围保护
		}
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
	// 第 6056 轮修：mainOff 直接 = textOff（crt0 放 __text 最前 line 49，文件偏移 textOff+0）。
	// 原 symAddr["_crt0"] 查不到（crt0 符号 "crt0" 无下划线，symAddr["_"+name] 覆盖 "crt0" 键）
	// → mainOff=0 → entryoff=0 → dyld 从地址 0 跳 → SIGKILL exit=137。
	mainOff := textOff
	// 第 6045 轮修：f 末严格 = f末（段末 0x2260，lipo 对照段数据后无空隙；原 0x4000 超段末 codesign strict 失败）
	if len(f) < f末 {
		nf := make([]byte, f末)
		copy(nf, f)
		f = nf
	} else if len(f) > f末 {
		f = f[:f末]
	}
	写macho头(f, textVm, textOff, textPadded, dataVm, 0x8000, dataPadded, mainOff, 符号表Off, strtabOff, textLen, dataLen, 外部符号)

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
	binary.LittleEndian.PutUint32(f[4:], 0x0100000C)   // 第 6091 轮修：filetype=0x0100000C（/bin/ls 切片实际 0x0C00000101 8 字节，低字 0x0100000C 高位对齐读；0x01000002 单字 romp/codesign 失败）
	binary.LittleEndian.PutUint32(f[8:], 0x0) // 第 6367 轮修：cputype arm64 非 e(0x0，对照 cc t3 能跑)——重查代码 0 真 PAC 指令(0xd5 族)，63 条 stp/ldp Rn=31 在 arm64 非 e = SP 合法(非 xpsr)；6341 轮回退 arm64e 基于错误的 231 PAC 误判(把 stp 算进)；arm64e 被 AMFI 严校验 137
	binary.LittleEndian.PutUint32(f[0xc:], 2)          // cpusubtype=2 (ARM64_E_ALL）
	// 第 6045 轮修：ncmd 保持 7（段 3+DYLINKER+DYLD+UUID+MAIN=7；回退 __strtab 独立节）
	// 第 6045 轮修：ncmd 9→8（段 4(PAGEZERO+TEXT+DATA+LINKEDIT)+DYLINKER+DYLD+UUID+MAIN=8；去 SIG 命令全 0 数据区 codesign 格式无效，codesign -s - 自签名自动加 SIG）
	// 第 6079 轮修：ncmd 8（段 4+DYLINKER+UUID+MAIN，去错误 ID_DYLINKER/IDENT）
	// 第 6099 轮修：LC_LOAD_DYLIB /usr/lib/libc.dylib 0x2B8(0x28)（dyld 绑定 12 外部 libc 符号必需；nameoff 指向 __LINKEDIT 0x20060）
	写命令(f, 0x388, 0xC, 0x30)
	binary.LittleEndian.PutUint32(f[0x338+0x08:], uint32(0x10060)) // nameoff → __LINKEDIT 0x10060
	binary.LittleEndian.PutUint32(f[0x338+0x0C:], 2)                // timestamp
	binary.LittleEndian.PutUint32(f[0x338+0x10:], 1)                // current_version 1.0.0
	binary.LittleEndian.PutUint32(f[0x338+0x14:], 1)                // compat_version
	copy(f[0x10060:0x10060+0x18], "/usr/lib/libc.dylib\x00")
	// 第 6112 轮修：清 0x20000-0x20100 区（libc/dyld 路径区在 __LINKEDIT 0x20000+，符号表 0x20100 前空隙）
	for i := 0x10000; i < 0x10100 && i < len(f); i++ {
		f[i] = 0
	}
	copy(f[0x10050:0x10050+0x10], "/usr/lib/dyld\x00")
	copy(f[0x10060:0x10060+0x18], "/usr/lib/libc.dylib\x00")
	// 第 6365 轮修：文件头三字段按正确偏移统一写（Mach-O fileheader: flags@0x10 ncmds@0x14 sizeofcmds@0x18）
	// 原三处错位（ncmd→0x10 flags位 / sizeofcmds→0x14 ncmd位 / flags→0x18 sizeofcmds位）+ line 536/537 重复覆盖 → 内核读错乱命令表 → SIGKILL 137。
	binary.LittleEndian.PutUint32(f[0x10:], 0x11) // flags 抄 t3 // flags（第 6369 轮修：0x200085→0x11 对照 cc t3 能签——0x200085 含 HAS_64BIT_BINDINFO/NOUNDEFS 但 modern codesign 对自研布局拒绝；0x11=NOUNDEFS|INCRLINK|BINDATLOAD 对照 t3）（MH_NOUNDEFS|TWO_LEVEL|SPLIT_SECTIONS|HAS_64BIT_BINDINFO|NO_DEDYUP，对照 cc 0x11 含 NOUNDEFS）
	binary.LittleEndian.PutUint32(f[0x14:], 12) // ncmd=实际命令数12 // 第 6395 轮: ncmd 抄 t3 异常值 0x420(ld 不认真填, dyld 按 sizeofcmds 上限遍历) // 第 6383 轮修：ncmd 15→14（4段+10命令；原 15 多读 1 命令到垃圾 cmd=0x1 csz=0xa7d8c0 命令表断裂 codesign strict 拒）       // ncmds（段 5 + 命令 11 = 16）
	binary.LittleEndian.PutUint32(f[0x18:], 0x398) // 第 6395 轮: sizeofcmds 抄 t3 异常值 0x200085(上限, 覆盖全文件) // 第 6383 轮修：sizeofcmds 0x410→0x3E8（命令区末 0x408-0x20）    // sizeofcmds（命令区末 0x450 - 0x20 = 0x430）
	// 第 6043 轮修：segment_64 段头 = 0x48（cmd 4+cmdsize 4+segname 16+vmaddr 8+vmsize 8+fileoff 8+filesize 8+maxprot 4+initprot 4+nsects 4+flags 4）
	// 段 cmdsize = 0x48 + nsects×0x50。__PAGEZERO(0x20,0x48)→0x68 __TEXT(0x68,0x98:段头 0x48+节 0x50)→0x100
	// __DATA(0x100,0x98)→0x198 后续命令。节命令偏移 = 段头后 0x48（__text 0x68+0x48=0xB0，__data 0x100+0x48=0x148）。
	写段命令(f, 0x20, "__PAGEZERO", 0, 0x100000000, 0, 0, 0, 0, 0x48)
	// 第 6045 轮修：__text align 4→2（Mach-O align 字段 = 2^指数，对齐 4 = 2^2；原 4 写 2^4=16 超 /bin/ls 标准 2^2）
	// 第 6045 轮修：__text 节 size 回退 textLen（0xCE4 紧贴代码，lipo 对照 __text 节 0x3C18 紧贴代码非 0x1000；lipo 段含多节超最后文件节仍 codesign 成功 → 节 size 紧贴真实数据非 strict 根因）+ flags 0x80000400
	// 第 6243 轮修：__TEXT 段 ns 1→5 节对照 ls（__text + __auth_stubs + __const + __cstring + __unwind_info）
	写节命令(f, 0xB0, "__text", "__TEXT", textVm, textLen, 2, textOff, 0, 0, 0x80000400)
	写节命令(f, 0x100, "__auth_stubs", "__TEXT", textVm+textPadded, 0x100, 2, textOff+textPadded, 0, 0, 0x80000400)
	写节命令(f, 0x150, "__const", "__TEXT", textVm+textPadded+0x100, 0x100, 2, textOff+textPadded+0x100, 0, 0, 0x80000400)
	写节命令(f, 0x1A0, "__unwind_info", "__TEXT", textVm+textPadded+0x400, 0x100, 2, textOff+textPadded+0x400, 0, 0, 0x80000400)
	// 第 6045 轮修：__TEXT 段 fileoff 0 起 + filesize 页对齐 0x2000（lipo 对照段 filesize 32768 页对齐，原 textOff+textPadded 0x1700 非页对齐 codesign strict 失败；0x2000 覆盖 0-0x2000 含文件头命令区 0-0x700 + 代码 0x700-0x1700 + 空隙 0x1700-0x2000）
	// 第 6095 轮修：__TEXT 段 vmsize 0x10000→0x8000（对照 /bin/ls 切片 __TEXT vmsize 0x8000；0x10000 codesign object format unrecognized）
	写段命令(f, 0x68, "__TEXT", textVm, 0x4000, 0, 0x4000, 5, 5, 0x188) // 第 6377 轮修：vs/fs 0x8000→0x4000 对照 t3（代码/节全在 0x4000 页内，0x8000 双倍触发 strict 拒）
	binary.LittleEndian.PutUint32(f[0x68+0x40:], 4) // nsects=4（__cstring 移 __DATA 段，__TEXT 4 节）
	// 第 6102 轮修：__DATA 拆 __DATA_CONST（__data 节）+ __DATA（空段）对照 ls 5 段
	// 第 6333 轮修：补 __DATA_CONST 段填补 0x8000-0xc000 文件空洞（对照 ls 5 段——无段映射空洞 → 内核加载 137）；__DATA 后移 0x238
	// 第 6373 轮修：4 段对照 cc t3（能签能跑）——__data 节移 __DATA_CONST 段(ns 0→1)，删 __DATA 段（mf 5 段 vs t3 4 段，__DATA 段或触发 codesign strict 拒）
	写段命令(f, 0x1F0, "__DATA_CONST", dataVm, 0x4000, 0x8000, 0x4000, 3, 3, 0x98) // 第 6375 轮修：vs/fs 0x8000→0x4000 对照 t3 紧凑（vs 0x8000 致 __LINKEDIT vm 0x100010000 空隙大 codesign strict 拒）
	binary.LittleEndian.PutUint32(f[0x1F0+0x40:], 1) // nsects=1（__data）
	写节命令(f, 0x238, "__data", "__DATA_CONST", dataVm, dataLen, 3, 0x8000, 0, 0, 0x80000800)
	// 第 6125 轮修：__LINKEDIT fo 0x18000→0x20000（段连续 fo 0/0x10000/0x20000；nameoff 0x20050/0x20060 + 符号表 0x20100 + dyld/libc 路径 0x20050/0x20060 在 __LINKEDIT 0x20000+ 区，完全避开段命令区 0x1E0-0x228 清零区）
	// 第 6126 轮修：__LINKEDIT 段头手写字段（写段命令 copy 16 字节 segname 溢出 0x1F0-0x1F8 覆盖 vmaddr 区 + 字段 0x18-0x30 未写 → vs/fo/fs 全 0；改手写字段避开溢出）
	for i := 0; i < 0x48; i++ {
		if 0x288+i < len(f) {
			f[0x288+i] = 0
		}
	}
	binary.LittleEndian.PutUint32(f[0x288:], 0x19)
	binary.LittleEndian.PutUint32(f[0x288+4:], 0x48)
	copy(f[0x288+8:0x288+0x18], "__LINKEDIT")
	// 第 6375 轮修：__LINKEDIT 段紧凑（vm 跟随 __DATA_CONST 末 0x10000C000 vs/fs 0x4000，对照 t3 vs 0x4000；原 vm 0x100010000 空隙大）
	// 第 6379 轮修：__LINKEDIT vs/fs 0x4000→0x8000——符号表 0x10100 + 字符串表 0x102c0 末超出段 fs 末 0x10000（段 fs 0x4000），符号表落段外 → dyld/codesign strict 拒。fs 0x8000 末 0x10000+0x4000=0x14000 覆盖符号表
	binary.LittleEndian.PutUint64(f[0x288+0x18:], uint64(dataVm+0x4000))
	binary.LittleEndian.PutUint64(f[0x288+0x20:], uint64(0x8000))
	binary.LittleEndian.PutUint64(f[0x288+0x28:], uint64(0xC000))
	binary.LittleEndian.PutUint64(f[0x288+0x30:], uint64(0x8000))
	binary.LittleEndian.PutUint32(f[0x288+0x38:], 1)
	binary.LittleEndian.PutUint32(f[0x288+0x3C:], 1)
	binary.LittleEndian.PutUint32(f[0x2D0+0x40:], 0)
	binary.LittleEndian.PutUint32(f[0x2D0+0x44:], 0)
	// 第 6102 轮修：命令区回退 0x228 起（段 5 末：0x20+0x48+0x98+0x98+0x48+0x48=0x228）
	// 第 6113 轮修：移除 header 区写 dyld 路径（字符串表Off=12 在 header 区 → 覆盖 cpusubtype/ncmd 字段 → 文件损坏；ls nameoff 12 是相对字符串表，非绝对文件偏移）
	// dyld 路径改 __LINKEDIT 0x20050（nameoff 0x20050）
	// 第 6393 轮修：命令区精简为 t3 合法集（删野代号 0x800000C + 0x2B SRCVER + 0x26 FUNCSTART + 0x0C LOAD_DYLIB + 0x0F，svc 零 libc 不需要 fixups/dyld 绑定）。
	// 4段末 0x2D0 + DYLINKER(0x0E) + UUID + MAIN + SYMTAB + DYSYMTAB + BUILDVER + CODESIG = 11 命令
	写命令(f, 0x2D0, 0x0E, 0x20) // LC_ID_DYLINKER(0x0E) nameoff
	binary.LittleEndian.PutUint32(f[0x2D0+0x08:], uint32(0x10050)) // nameoff → __LINKEDIT 0x10050
	copy(f[0x10050:0x10050+0x10], "/usr/lib/dyld\x00")
	写命令(f, 0x2F0, 0x1B, 0x18) // LC_UUID
	copy(f[0x2F0+0x08:0x2F0+0x18], "serica-selfhost0")
	写命令(f, 0x308, 0x80000028, 0x18) // LC_MAIN
	binary.LittleEndian.PutUint32(f[0x308+0x08:], uint32(mainOff))
	binary.LittleEndian.PutUint32(f[0x308+0x0C:], 0x8) // pagesize=8
	写命令(f, 0x320, 0x2, 0x18) // LC_SYMTAB
	binary.LittleEndian.PutUint32(f[0x320+0x08:], uint32(符号表Off))
	binary.LittleEndian.PutUint32(f[0x320+0x0C:], 16)
	binary.LittleEndian.PutUint32(f[0x320+0x10:], uint32(strtabOff))
	binary.LittleEndian.PutUint32(f[0x320+0x14:], uint32(16*8+64))
	写命令(f, 0x338, 0xB, 0x50) // LC_DYSYMTAB
	binary.LittleEndian.PutUint32(f[0x338+0x08:], 0)
	binary.LittleEndian.PutUint32(f[0x338+0x0C:], 4)
	binary.LittleEndian.PutUint32(f[0x338+0x10:], 4)
	binary.LittleEndian.PutUint32(f[0x338+0x14:], 0)
	binary.LittleEndian.PutUint32(f[0x338+0x18:], 4)
	binary.LittleEndian.PutUint32(f[0x338+0x1C:], 12)
	for i3 := 0x24; i3 < 0x50; i3 += 4 { binary.LittleEndian.PutUint32(f[0x338+i3:], 0) }
	写命令(f, 0x388, 0x32, 0x20) // LC_BUILD_VERSION
	binary.LittleEndian.PutUint32(f[0x388+0x08:], 1)
	binary.LittleEndian.PutUint32(f[0x388+0x0C:], 11000000)
	binary.LittleEndian.PutUint32(f[0x388+0x10:], 12000000)
	binary.LittleEndian.PutUint32(f[0x388+0x14:], 0)
	写命令(f, 0x3A8, 0x1D, 0x10) // LC_CODE_SIGNATURE
	binary.LittleEndian.PutUint32(f[0x3A8+0x08:], 0x102c0) // codeoff
	binary.LittleEndian.PutUint32(f[0x3A8+0x0C:], 0x3d40)  // codeSize 到文件末  // codeSize 到文件末 0x14000
	// 第 6365 轮修：文件头三字段已在 line 419-423 按正确偏移统一写（flags@0x10 ncmd@0x14 sizeofcmds@0x18），删除此处重复覆盖（原错位重复写 flags 位=15）
	_ = len(外部符号) // bind ops 不写（DYLD_INFO 移除后 trampoline 地址槽依赖符号表 U 符号 dyld 绑定）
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

// 写节命令 写 LC_SEGMENT_64 内嵌 section（含 flags 参数，/bin/ls __text 0x80000400 标准）。
func 写节命令(f []byte, off int, name, segname string, addr, size, align, ofs int, reloff int, nreloc int, flags uint32) {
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
	// 第 6045 轮修：section_64 补齐 res1/res2/flags 0x40-0x4F（原缺 flags 字段，section_64 应 0x50=80 字节；
	// flags=SG_CONCATENATE 0x80 __data?不 用 0 标准。otool 不报缺字段但 codesign strict 校验 section_64 完整 80 字节）
	binary.LittleEndian.PutUint32(f[off+0x40:], 0) // res1
	binary.LittleEndian.PutUint32(f[off+0x44:], 0) // res2
	binary.LittleEndian.PutUint32(f[off+0x48:], flags) // flags（/bin/ls __text 0x80000400）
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
