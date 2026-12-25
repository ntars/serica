package nat

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// 发ARM64 把函数落成 arm64 汇编（AAPCS64 + 槽位存储）。
// 帧布局：[sp+8] x29, [sp+16] x30, [sp+24..] 槽位区（每槽 8 字节，16 对齐）。
// 寻址一律 [sp, #偏移]；寄存器分配仅作读优化，写一律落槽（避免换人失效）。
// 文本 = NUL 结尾字节串（D-0014）：textlit 把 .quad 指针存槽。
var 标签计数器 int
var 标签栈 []int // 分支标签栈（if/loop push, endif/loopend pop）
var try标签栈 []int // try 段标签栈（errcheck 跳最近 Ltrycatch 用，独立于 if 栈）

func 推标签() int {
	号 := 标签计数器
	标签计数器++
	标签栈 = append(标签栈, 号)
	return 号
}

func 弹标签() int {
	号 := 标签栈[len(标签栈)-1]
	标签栈 = 标签栈[:len(标签栈)-1]
	return 号
}

func 顶标签() int {
	return 标签栈[len(标签栈)-1]
}

func (f *函数) 发ARM64(b *strings.Builder) {
	// 槽位布局：前 24 字节留给保存的帧指针/返回地址，其后 8 字节/槽（16 对齐）。
	槽位 := map[string]int{}
	偏移 := 32
	占槽 := func(名 string) {
		if 名 == "" { return }
		if _, 有 := 槽位[名]; 有 {
			return
		}
		// 只为变量名分配槽（跳过数字、标签、操作符等）
		if !是变量(名) { return }
		if 偏移%16 != 0 {
			偏移 += 8
		}
		槽位[名] = 偏移
		偏移 += 8
	}
	for _, 参 := range f.Params {
		占槽(参.Key)
	}
	for _, 局 := range f.Locals {
		占槽(局.Key)
	}
	for i := 0; i < 16; i++ {
		占槽(fmt.Sprintf("t%d", i))
	}
	// 扫描三地址指令里的变量名（Locals 为空时兜底：decl/assign/bin/cmp 的目标和源）
	for _, 条 := range f.Insts {
		占槽(条.ArgA)
		占槽(条.ArgB)
		占槽(条.ArgC)
		for _, 操 := range 条.Args {
			占槽(操)
		}
	}
	// 记录 ABI 值模型：decl/call 的目标/源若为记录类型，为其各字段占独立槽
	// （`名.字段` 槽，field/set-field/参数/返回/赋值都用它，不依赖基址）。
	for _, 条 := range f.Insts {
		for _, 基 := range []string{条.ArgA, 条.ArgB} {
			基类型 := ""
			if _, ok := f.记录表[基]; ok {
				基类型 = 基
			} else if 条.T != "" && (条.K == "decl" || 条.K == "call") && 基 == 条.ArgA {
				基类型 = 条.T
			} else if 条.C != "" {
				基名, _, ok := 拆字段名(条.C)
				if ok && 基 == 基名 {
					基类型 = f.基记录类型(基名)
				}
			}
			if 基类型 == "" {
				基类型 = f.记录槽型[基]
			}
			if 基类型 == "" {
				基类型 = f.变量[基]
			}
			if 表, ok := f.记录表[基类型]; ok && len(表) > 0 {
				for _, 字 := range 表 {
					占槽(基 + "." + 字.Key)
				}
			}
		}
	}
	var 键列表 []string
	for k := range 槽位 { 键列表 = append(键列表, k) }
	fmt.Fprintf(b, "  /* DBG slots=%d keys=[%s] shou=%d ti=%d insts=%d */\n", len(槽位), strings.Join(键列表, ","), 槽位["shou"], 槽位["ti"], len(f.Insts))
	for _, 条 := range f.Insts { fmt.Fprintf(b, "  /* INST %s %s %s */\n", 条.Op, 条.ArgA, 条.ArgB) }

	记录底 := 24 + 偏移 // 槽区之后（保留给栈兜底；记录主用静态池）

	// 标签重置：每个函数用独立的标签编号（从 标签计数器 开始）
	标签栈 = nil
	标签偏移 := 标签计数器
	标签计数器 += 1000 // 每函数预留 1000 个标签
	// 记录用栈上基地址（sp+记录底+偏移）；帧需覆盖记录区（Mach-O 拒绝 ADRP 到 .bss）。
	帧大小 := 24 + 偏移
	for 基 := range f.记录池基 {
		_ = 基
	}
	最大基 := 0
	for _, 基 := range f.记录池基 {
		if 基 > 最大基 {
			最大基 = 基
		}
	}
	字段数最大 := 0
	if 最大基 >= 0 {
		字段数最大 = 最大基 + 16 // 至少留一个记录区大小
	}
	// 记录/数组参数浅拷贝副本区（值语义）：每个记录/数组参数占 元素数×8
	记录参数区 := 0
	for _, 参 := range f.Params {
		if 表, ok := f.记录表[参.Type]; ok && len(表) > 0 {
			记录参数区 += ((len(表) * 8) + 15) &^ 15
		} else if _, 长, ok := 数组形状(参.Type); ok && 长 != "" {
			if n, err := strconv.Atoi(长); err == nil && n > 0 {
				记录参数区 += ((n * 8) + 15) &^ 15
			}
		}
	}
	字段数最大 += 记录参数区
	帧大小 += (字段数最大 + 15) &^ 15
	帧大小 = (帧大小 + 15) &^ 15
	f.帧大小 = 帧大小
	fmt.Fprintf(b, "\n.globl _%s\n_%s:\n  sub sp, sp, #%d\n  stp x29, x30, [sp, #16]\n  add x29, sp, #8\n", f.Name, f.Name, 帧大小)
	// 参数入栈（前 8 个在 x0-x7，其余在栈上）。
	// 记录参数走**值模型**：emit call 把记录实参展开为各字段值（x0,x1,...），prologue 把字段值
	// 收进 `参.Key.字段` 独立槽（不依赖基址——栈基址不能跨函数，见 D-0047 记录 ABI 值模型）。
	// 数组参数保持浅拷贝基址模型（数组跨函数同样受限，暂留浅拷贝，见 D-0047）。
	参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
	值游标 := 0 // 实际值计数（记录参数占 字段数 个值）
	取值源 := func(v int) string {
		if v < len(参数寄存器) {
			return 参数寄存器[v]
		}
		return fmt.Sprintf("x9tmp") // 栈上值，下面单独处理
	}
	读值 := func(v int, 寄存器 string) {
		if v < len(参数寄存器) {
			fmt.Fprintf(b, "  mov %s, %s\n", 寄存器, 参数寄存器[v])
		} else {
			fmt.Fprintf(b, "  ldr %s, [sp, #%d]\n", 寄存器, 帧大小+8+(v-8)*8)
		}
	}
	_ = 取值源
	for j, 参 := range f.Params {
		_ = j
		槽, 有 := 槽位[参.Key]
		_ = 槽
		if !有 {
			continue
		}
		// 记录参数：值模型，收字段值到 参.Key.字段 槽。
		if 表, ok := f.记录表[参.Type]; ok && len(表) > 0 {
			for 序, 字 := range 表 {
				读值(值游标+序, "x9")
				字段槽 := 参.Key + "." + 字.Key
				if 槽2, 有 := 槽位[字段槽]; 有 {
					fmt.Fprintf(b, "  str x9, [sp, #%d]\n", 槽2)
				}
			}
			值游标 += len(表)
			continue
		}
		// 数组参数：浅拷贝基址模型（保留）。
		if _, 长, ok := 数组形状(参.Type); ok && 长 != "" {
			if n, err := strconv.Atoi(长); err == nil && n > 0 {
				基 := 值游标
				if 基 < len(参数寄存器) {
					fmt.Fprintf(b, "  mov x10, %s\n", 参数寄存器[基])
				} else {
					fmt.Fprintf(b, "  ldr x10, [sp, #%d]\n", 帧大小+8+(基-8)*8)
				}
				fmt.Fprintf(b, "  str x10, [sp, #%d]\n", 槽)
				值游标++
				continue
			}
		}
		// 标量参数
		读值(值游标, "x9")
		fmt.Fprintf(b, "  str x9, [sp, #%d]\n", 槽)
		值游标++
	}
	for i := range f.Insts {
		f.发指令ARM64(b, &f.Insts[i], i+标签偏移, 槽位, 帧大小, 记录底, f.记录池基)
	}
	// Unit 函数无 ret 指令（emit 不补 Unit 的 return）→ 后端补尾声，否则落入下一函数。
	if len(f.Insts) == 0 || (f.Insts[len(f.Insts)-1].K != "ret" && f.Insts[len(f.Insts)-1].K != "retunit" && f.Insts[len(f.Insts)-1].K != "retzero") {
		b.WriteString("  mov x0, #0\n")
		b.WriteString(f.尾声ARM64())
	}
}

// 载入64位 把一个 64 位值（如浮点位模式）用 mov/movk 装入寄存器。
// 先 mov #0 清全（mov 重置全部64位），再 movk 各非零16位段（避免中间位残留旧值）。
func 载入64位(b *strings.Builder, 目标 string, 值 uint64) {
	fmt.Fprintf(b, "  mov %s, #0\n", 目标)
	for 移位 := 0; 移位 < 64; 移位 += 16 {
		段 := (值 >> 移位) & 0xFFFF
		if 段 != 0 {
			fmt.Fprintf(b, "  movk %s, #%d, lsl #%d\n", 目标, 段, 移位)
		}
	}
}

// 浮点位模式 把浮点字面量字符串（如 "3.5"、"-1.25"）解析为 float64 位模式。
// 仅接受带小数点的十进制数（整数走 是数字 分支）。
func 浮点位模式(s string) (uint64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return math.Float64bits(f), true
}

// 字符串标签：文本内容 → .L 段标签名（fnv1a 哈希去重）。
func 字符串标签(文本 string) string {
	return ".Lstr_" + fmt.Sprintf("%x", fnv1a(文本))
}

// fnv1a：32 位 FNV-1a 哈希（标签去重用）。
func fnv1a(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// 尾声ARM64：恢复帧指针/返回地址，加回栈，ret。
func (f *函数) 尾声ARM64() string {
	return fmt.Sprintf("  ldp x29, x30, [sp, #16]\n  add sp, sp, #%d\n  ret\n", f.帧大小)
}

// 取操作数：把操作数值放进 目标 寄存器（x9 约定为工作寄存器），返回 目标。
// 立即数 >16 位：movz + movk 序列。
func 取操作数(b *strings.Builder, 操作数 string, 目标 string, 槽位 map[string]int) string {
	if 操作数 == "" {
		fmt.Fprintf(b, "  mov %s, #0\n", 目标)
		return 目标
	}
	if 是数字(操作数) {
		值 := 操作数到数(操作数)
		if 值 < 0 {
			// 负数：mov 不支持 → 用 0-正数
			正 := -值
			fmt.Fprintf(b, "  mov %s, #0\n", 目标)
			载入立即数(b, 目标, "x9", 正)
			fmt.Fprintf(b, "  neg %s, x9\n", 目标)
		} else if 值 < 1<<16 {
			fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值)
		} else {
			载入立即数(b, 目标, "x9", 值)
		}
		return 目标
	}
	// 浮点字面量（如 3.5）：解析为 float64 位模式，movz/movk 装入寄存器（整数槽存位模式）。
	if 位模式, ok := 浮点位模式(操作数); ok {
		fmt.Fprintf(b, "  mov %s, #0\n", 目标)
		载入64位(b, 目标, 位模式)
		return 目标
	}
	if 是标签(操作数) {
		fmt.Fprintf(b, "  adrp %s, %s\n  add %s, %s, :lo12:%s\n", 目标, 操作数, 目标, 目标, 操作数)
		return 目标
	}
	if 是变量(操作数) {
		槽, 有 := 槽位[操作数]
		if 有 {
			fmt.Fprintf(b, "  ldr %s, [sp, #%d]\n", 目标, 槽)
			return 目标
		}
		fmt.Fprintf(b, "  mov %s, #0\n", 目标)
		return 目标
	}
	fmt.Fprintf(b, "  /* unimpl operand: %s */\n  mov %s, #0\n", 操作数, 目标)
	return 目标
}

// 载入立即数：把 值 装入 目标（用 工作 寄存器做 movk）。
func 载入立即数(b *strings.Builder, 目标, 工作 string, 值 int64) {
	if 值 < 1<<16 {
		fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值)
		return
	}
	fmt.Fprintf(b, "  mov %s, #%d\n", 目标, 值&0xFFFF)
	for 移位 := 16; 移位 < 64; 移位 += 16 {
		段 := (值 >> 移位) & 0xFFFF
		if 段 != 0 {
			fmt.Fprintf(b, "  movk %s, #%d, lsl #%d\n", 目标, 段, 移位)
		}
	}
}

// 存到：把 来源（x* 寄存器）写到 目标变量槽。
func 存到(b *strings.Builder, 目标, 来源 string, 槽位 map[string]int) {
	if 目标 == "" {
		return
	}
	if 槽, 有 := 槽位[目标]; 有 && 槽 >= 0 {
		fmt.Fprintf(b, "  str %s, [sp, #%d]\n", 来源, 槽)
		return
	}
	}

// 字段序 在记录表里查字段的序号（用于字段内存偏移 序×8）。
func (f *函数) 字段序(记录类型, 字段名 string) int {
	表, ok := f.记录表[记录类型]
	if !ok {
		return -1
	}
	for i, 字 := range 表 {
		if 字.Key == 字段名 || 字.Key == 字段名 {
			return i
		}
	}
	return -1
}

// 基记录类型 从基槽名在参数/局部里查其类型（记录类型的类型名）。
func (f *函数) 基记录类型(基名 string) string {
	for _, 参 := range f.Params {
		if 参.Key == 基名 || 参.Key == 基名 {
			return 参.Type
		}
	}
	for _, 局 := range f.Locals {
		if 局.Key == 基名 || 局.Key == 基名 {
			return 局.Type
		}
	}
	// 记录构造槽（let 范围 = 点(...)）：范围 的 Locals 类型是记录类型
	if 型, ok := f.记录槽型[基名]; ok {
		return 型
	}
	return ""
}

// 拆字段名 把 `基.字段` 拆成（基名, 字段名, 有）。取最后一个点（字段名可能含点=小数）。
func 拆字段名(s string) (基, 字段 string, ok bool) {
	点 := strings.LastIndexByte(s, '.')
	if 点 <= 0 || 点 == len(s)-1 {
		return "", "", false
	}
	return s[:点], s[点+1:], true
}

// 数组形状 从 `(array 元类型 长度)` 类型串解析（元素, 长度串, 有）。nat 本地版（emit 的是未导出）。
func 数组形状(t string) (元素, 长 string, ok bool) {
	t = strings.TrimSpace(t)
	if !strings.HasPrefix(t, "(array") {
		return "", "", false
	}
	内 := strings.TrimSuffix(strings.TrimPrefix(t, "(array"), ")")
	部 := strings.Fields(内)
	if len(部) == 1 {
		return 部[0], "", true
	}
	if len(部) >= 2 {
		return 部[0], 部[len(部)-1], true
	}
	return "", "", false
}

// 发指令ARM64 一条三地址指令 → arm64 指令（工作寄存器 x8/x9）。
func (f *函数) 发指令ARM64(b *strings.Builder, 条 *指令, i int, 槽位 map[string]int, 帧大小 int, 记录底 int, 记录池基 map[string]int) {
	_ = i
	switch 条.Op {
	case "decl":
		// 登记变量类型（记录赋值字段同步用）。
		if 条.ArgA != "" && 条.T != "" {
			f.变量[条.ArgA] = 条.T
		}
		// 记录构造：分配栈记录区，把基地址（sp+记录底+基址）存入 A 槽。
		// 记录构造：分配记录基地址存入 A 槽。arm64 Mach-O 拒绝 ADRP 到 .bss 数据段，
		// 故用栈上基地址（sp+记录底+偏移）；同函数记录构造+字段访问自洽。跨函数记录
		// 需值语义浅拷贝（函数返回后调用方仍持有副本值，见 D-0047 记录 ABI）。
		if 条.ArgB == "record" {
			if 条.T != "" {
				f.记录槽型[条.ArgA] = 条.T
			}
			if 基, 有 := 记录池基[条.ArgA]; 有 {
				槽, 有槽 := 槽位[条.ArgA]
				if 有槽 {
					fmt.Fprintf(b, "  adr x9, #0\n  add x9, sp, #%d\n  str x9, [sp, #%d]\n", 记录底+基, 槽)
				}
			}
			break
		}
		// 记录字段访问（field）：C = 基.字段。值模型：直接读 `基.字段` 槽（独立槽），
		// 不依赖基址（栈基址不能跨函数，见 D-0047 记录 ABI 值模型重写）。
		if 条.ArgB == "field" {
			if 字段槽, 有 := 槽位[条.ArgC]; 有 {
				fmt.Fprintf(b, "  ldr x9, [sp, #%d]\n", 字段槽)
				存到(b, 条.ArgA, "x9", 槽位)
				break
			}
			基名, 字段名, _ := 拆字段名(条.ArgC)
			基槽, 有基 := 槽位[基名]
			if 有基 {
				序 := f.字段序(f.基记录类型(基名), 字段名)
				if 序 >= 0 {
					fmt.Fprintf(b, "  ldr x8, [sp, #%d]\n  ldr x9, [x8, #%d]\n", 基槽, 序*8)
					存到(b, 条.ArgA, "x9", 槽位)
					break
				}
			}
			取操作数(b, 条.ArgC, "x9", 槽位)
			存到(b, 条.ArgA, "x9", 槽位)
			break
		}
		// 记录赋值（范围 = 临时记录）：值模型把 B 记录的各字段同步到 A 记录的字段槽
		// （不传基址——栈基址不能跨函数，见 D-0047 记录 ABI 值模型）。
		// B 是记录变量（其类型=记录）时，逐字段同步 临时.字段→范围.字段 槽。
		if 条.T != "" && 条.ArgB != "" && 条.ArgB != "record" {
			源类型 := f.记录槽型[条.ArgB]
			if 源类型 == "" {
				源类型 = f.变量[条.ArgB]
			}
			if 表, ok := f.记录表[条.T]; ok && len(表) > 0 && 源类型 != "" {
				if _, ok2 := f.记录表[源类型]; ok2 {
					全成 := true
					for _, 字 := range 表 {
						来源字段 := 条.ArgB + "." + 字.Key
						目标字段 := 条.ArgA + "." + 字.Key
						来槽, 有来 := 槽位[来源字段]
						目槽, 有目 := 槽位[目标字段]
						if !有来 || !有目 {
							全成 = false
							break
						}
						fmt.Fprintf(b, "  ldr x9, [sp, #%d]\n  str x9, [sp, #%d]\n", 来槽, 目槽)
					}
					if 全成 {
						break
					}
				}
			}
		}
		// B 有实际值（call 结果/变量/数字）则初始化该值，否则 0
		// 顶层 `let x (expr)` 走此分支：块内 decl 已被提升为 decl(0)+assign(expr)，
		// 顶层 decl 保留 B 表达式，需发射它（否则递归结果丢失）。
		if 条.ArgB != "" && 条.ArgB != "record" {
			// 浮点字面量按位模式存（`乙〈小数〉记为2` → 2.0 位模式），整数按值存。
			if 条.T == "Float64" && 是数字(条.ArgB) {
				位, _ := 浮点位模式(条.ArgB)
				载入64位(b, "x9", 位)
			} else {
				取操作数(b, 条.ArgB, "x9", 槽位)
			}
			存到(b, 条.ArgA, "x9", 槽位)
		} else {
			取操作数(b, "0", "x9", 槽位)
			存到(b, 条.ArgA, "x9", 槽位)
		}
	case "assign":
		// 记录字段写入（A = 基.字段）：值模型直接写 `基.字段` 槽（独立槽），不依赖基址。
		if _, _, ok := 拆字段名(条.ArgA); ok {
			if 字段槽, 有 := 槽位[条.ArgA]; 有 {
				取操作数(b, 条.ArgB, "x9", 槽位)
				fmt.Fprintf(b, "  str x9, [sp, #%d]\n", 字段槽)
				break
			}
		}
		取操作数(b, 条.ArgB, "x9", 槽位)
		存到(b, 条.ArgA, "x9", 槽位)
	case "arr-lit":
		// 数组构造：分配栈数组区，基地址存 A 槽，逐元素写 [基+序×8]（P=元素值）。
		if 基, 有 := 记录池基[条.ArgA]; 有 {
			槽, 有槽 := 槽位[条.ArgA]
			if 有槽 {
				fmt.Fprintf(b, "  adr x9, #0\n  add x9, sp, #%d\n  str x9, [sp, #%d]\n", 记录底+基, 槽)
				for 序, 元素 := range 条.Args {
					取操作数(b, 元素, "x9", 槽位)
					fmt.Fprintf(b, "  ldr x8, [sp, #%d]\n  str x9, [x8, #%d]\n", 槽, 序*8)
				}
			}
		}
		break
	case "arr-get":
		// 数组读：A=名, B=表(基槽), P[0]=索引(1基)。读 [基+(索引-1)×8] 到 A。
		基槽, 有 := 槽位[条.ArgB]
		if !有 || len(条.Args) < 1 {
			取操作数(b, "0", "x9", 槽位)
			存到(b, 条.ArgA, "x9", 槽位)
			break
		}
		取操作数(b, 条.Args[0], "x11", 槽位) // x11 = 索引(1基)
		// 偏移 = (索引-1)×8；地址 = 基址 + 偏移
		fmt.Fprintf(b, "  ldr x8, [sp, #%d]\n  sub x11, x11, #1\n  lsl x11, x11, #3\n  add x8, x8, x11\n  ldr x9, [x8, #0]\n", 基槽)
		存到(b, 条.ArgA, "x9", 槽位)
	case "arr-set":
		// 数组写：A=表(基槽), P[0]=索引(1基), P[1]=值。写 [基+(索引-1)×8]。
		基槽, 有 := 槽位[条.ArgA]
		if !有 || len(条.Args) < 2 {
			break
		}
		取操作数(b, 条.Args[0], "x11", 槽位) // x11 = 索引
		取操作数(b, 条.Args[1], "x9", 槽位)  // x9 = 值
		fmt.Fprintf(b, "  ldr x8, [sp, #%d]\n  sub x11, x11, #1\n  lsl x11, x11, #3\n  add x8, x8, x11\n  str x9, [x8, #0]\n", 基槽)
	case "bin":
		操作符 := 条.ArgB
		// 单操作数一元运算（取反→bnot、负→neg）：len<2 前先处理
		if 操作符 == "bnot" || 操作符 == "neg" {
			if len(条.Args) < 1 {
				break
			}
			单 := 取操作数(b, 条.Args[0], "x9", 槽位)
			if 操作符 == "bnot" {
				fmt.Fprintf(b, "  mvn x9, %s\n", 单)
			} else {
				fmt.Fprintf(b, "  neg x9, %s\n", 单)
			}
			存到(b, 条.ArgA, "x9", 槽位)
			break
		}
		if len(条.Args) < 2 {
			break
		}
		// 浮点运算：值在整数槽（位模式），fmov 转浮点寄存器运算，再 fmov 回整数槽。
		是浮点 := 条.T == "Float64" || 条.Type == "Float64"
		左 := 取操作数(b, 条.Args[0], "x8", 槽位)
		右 := 取操作数(b, 条.Args[1], "x9", 槽位)
		if 是浮点 {
			fmt.Fprintf(b, "  fmov d0, %s\n  fmov d1, %s\n", 左, 右)
			switch 操作符 {
			case "add", "plus":
				fmt.Fprintf(b, "  fadd d0, d0, d1\n")
			case "sub", "minus":
				fmt.Fprintf(b, "  fsub d0, d0, d1\n")
			case "mul":
				fmt.Fprintf(b, "  fmul d0, d0, d1\n")
			case "div":
				fmt.Fprintf(b, "  fdiv d0, d0, d1\n")
			default:
				fmt.Fprintf(b, "  /* unimpl float op: %s */\n", 操作符)
			}
			fmt.Fprintf(b, "  fmov x9, d0\n")
			存到(b, 条.ArgA, "x9", 槽位)
			break
		}
		switch 操作符 {
		case "add", "plus":
			fmt.Fprintf(b, "  add x9, %s, %s\n", 左, 右)
		case "sub", "minus":
			fmt.Fprintf(b, "  sub x9, %s, %s\n", 左, 右)
		case "mul":
			fmt.Fprintf(b, "  mul x9, %s, %s\n", 左, 右)
		case "div":
			fmt.Fprintf(b, "  sdiv x9, %s, %s\n", 左, 右)
		case "mod":
			// ARM MSUB: msub xd, xn, xm, ya = ya - xn*xm（第三个操作数 ya 是被减数）
			// mod = 左 - (左/右)*右 → msub x9, 右, 商, 左 = 左 - 右*商
			// 商存 x10（避免覆盖左/右）
			fmt.Fprintf(b, "  sdiv x10, %s, %s\n  msub x9, %s, x10, %s\n", 左, 右, 右, 左)
		case "and", "band":
			fmt.Fprintf(b, "  and x9, %s, %s\n", 左, 右)
		case "or", "bor":
			fmt.Fprintf(b, "  orr x9, %s, %s\n", 左, 右)
		case "xor", "bxor":
			fmt.Fprintf(b, "  eor x9, %s, %s\n", 左, 右)
		case "shl":
			fmt.Fprintf(b, "  lsl x9, %s, %s\n", 左, 右)
		case "shr":
			fmt.Fprintf(b, "  asr x9, %s, %s\n", 左, 右)
		default:
			fmt.Fprintf(b, "  /* unimpl bin: %s */\n", 操作符)
		}
		存到(b, 条.ArgA, "x9", 槽位)
	case "cmp":
		比较符 := 条.ArgB
		if len(条.Args) < 2 {
			break
		}
		取操作数(b, 条.Args[0], "x8", 槽位)
		取操作数(b, 条.Args[1], "x9", 槽位)
		if 比较符 == "teq" || 比较符 == "tne" {
			f.文本比较号++
			tn := i*100 + f.文本比较号
			b.WriteString("  mov x0, x8\n  mov x1, x9\n  bl _rt_text_cmp\n")
			if 比较符 == "teq" {
				fmt.Fprintf(b, "  cbz x0, Ltex%d\n  mov x9, #0\n  b Ltexe%d\nLtex%d:\n  mov x9, #1\nLtexe%d:\n", tn, tn, tn, tn)
			} else {
				fmt.Fprintf(b, "  cbnz x0, Ltxe%d\n  mov x9, #0\n  b Ltxee%d\nLtxe%d:\n  mov x9, #1\nLtxee%d:\n", tn, tn, tn, tn)
			}
			存到(b, 条.ArgA, "x9", 槽位)
			break
		}
		fmt.Fprintf(b, "  cmp x8, x9\n")
		switch 比较符 {
		case "lt":
			b.WriteString("  cset x9, lt\n")
		case "le":
			b.WriteString("  cset x9, le\n")
		case "gt":
			b.WriteString("  cset x9, gt\n")
		case "ge":
			b.WriteString("  cset x9, ge\n")
		case "eq":
			b.WriteString("  cset x9, eq\n")
		case "ne":
			b.WriteString("  cset x9, ne\n")
		default:
			b.WriteString("  cset x9, eq\n")
		}
		存到(b, 条.ArgA, "x9", 槽位)
	case "if":
		来源 := "x9"
		if strings.Contains(条.ArgA, "rt_err_peek") {
			// try 捕获判据：err_peek 非零（出错）→ 走 then（捕获段）。
			// 用显式标签 Ltrycend（不占 if 标签栈，与 endif 独立），避免 cbz 跳未定义 Lendif。
			b.WriteString("  bl _rt_err_peek\n  cbz x0, Ltrycend\n")
			break
		}
		来源 = 取操作数(b, 条.ArgA, "x9", 槽位)
		号 := 推标签()
		if 条.ArgC == "yes" {
			// 有 else：A 假跳 else（跳过 then）；A 真执行 then
			fmt.Fprintf(b, "  cbz %s, Lelse%d\n", 来源, 号)
		} else {
			// 无 else：条件假（=0）跳 endif 跳过 then；条件真执行 then。
			// cbz = 为零则跳。cbnz 会反过来（条件真跳过 then），不能用。
			fmt.Fprintf(b, "  cbz %s, Lendif%d\n", 来源, 号)
		}
	case "else":
		号 := 顶标签()
		// then 末尾跳 endif；此处 Lelse 标签开始 else 体
		fmt.Fprintf(b, "  b Lendif%d\nLelse%d:\n", 号, 号)
	case "endif":
		号 := 弹标签()
		fmt.Fprintf(b, "Lendif%d:\n", 号)
	case "loop":
		推标签() // 循环开始标签
		推标签() // 循环结束标签
		号 := 标签栈[len(标签栈)-2]
		fmt.Fprintf(b, "Lloop%d:\n", 号)
	case "loopcheck":
		来源 := 取操作数(b, 条.ArgA, "x9", 槽位)
		号 := 标签栈[len(标签栈)-1] // 循环结束标签
		fmt.Fprintf(b, "  cbnz %s, Lloopend%d\n  cbz %s, Lloopend%d\n", 来源, 号, 来源, 号)
	case "loopend":
		结束号 := 弹标签()
		开始号 := 弹标签()
		fmt.Fprintf(b, "  b Lloop%d\nLloopend%d:\n", 开始号, 结束号)
	case "break":
		号 := 标签栈[len(标签栈)-1] // 循环结束标签
		fmt.Fprintf(b, "  b Lloopend%d\n", 号)
	case "continue":
		号 := 标签栈[len(标签栈)-2] // 循环开始标签
		fmt.Fprintf(b, "  b Lloop%d\n", 号)
	case "ret":
		// 记录返回值模型：P = 各字段值，逐个装 x0,x1,...（多返回值，调用方收字段槽）。
		返寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
		if len(条.Args) > 0 {
			for j, 值 := range 条.Args {
				取操作数(b, 值, 返寄存器[j%8], 槽位)
			}
			b.WriteString(f.尾声ARM64())
			break
		}
		来源 := 取操作数(b, 条.ArgA, "x9", 槽位)
		fmt.Fprintf(b, "  mov x0, %s\n", 来源)
		b.WriteString(f.尾声ARM64())
	case "raise":
		取操作数(b, 条.ArgA, "x0", 槽位)
		号 := 推标签()
		fmt.Fprintf(b, "  bl _rt_raise\n  bl _rt_err_peek\n  cbnz x0, Lr1%d\n", 号)
		b.WriteString(f.尾声ARM64())
		fmt.Fprintf(b, "Lr1%d:\n", 号)
		弹标签()
		break
	case "retunit":
		b.WriteString(f.尾声ARM64())
	case "retzero":
		号 := 推标签()
		fmt.Fprintf(b, "  bl _rt_err_peek\n  cbnz x0, Lr0%d\n  mov x0, #0\nLr0%d:\n", 号, 号)
		弹标签()
		b.WriteString(f.尾声ARM64())
	case "call":
		if 条.ArgA != "" && 条.T != "" {
			f.变量[条.ArgA] = 条.T
		}
		参数寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
		for j, 参 := range 条.Args {
			if j < len(参数寄存器) {
				取操作数(b, 参, 参数寄存器[j], 槽位)
			}
		}
		fmt.Fprintf(b, "  bl _%s\n", 条.ArgB)
		if 条.ArgA != "" {
			// 记录返回值模型：T=记录类型 → 收各字段值（x0,x1,...）到 A.字段 槽。
			if 表, ok := f.记录表[条.T]; ok && len(表) > 0 {
				返寄存器 := []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"}
				for 序, 字 := range 表 {
					字段槽 := 条.ArgA + "." + 字.Key
					if 槽, 有 := 槽位[字段槽]; 有 {
						fmt.Fprintf(b, "  str %s, [sp, #%d]\n", 返寄存器[序%8], 槽)
					}
				}
			} else {
				存到(b, 条.ArgA, "x0", 槽位)
			}
		}
	case "errtry":
		号 := 推标签()
		try标签栈 = append(try标签栈, 号)
		fmt.Fprintf(b, "  Ltrycatch%d:\n", 号)
		break
	case "errtryend":
		号 := 顶标签()
		fmt.Fprintf(b, "  bl _rt_err_peek\n  cbnz x0, Ltryh%d\n  b Ltrye%d\nLtryh%d:\n  bl _rt_err_clear\n", 号, 号, 号)
		break
	case "errcatch":
		号 := try标签栈[len(try标签栈)-1]
		try标签栈 = try标签栈[:len(try标签栈)-1]
		fmt.Fprintf(b, "Ltrycend:\n  b Ltrye%d\nLtrye%d:\n", 号, 号)
		弹标签()
		break
	case "errcatchclear":
		break
	case "errrestore":
		break
	case "errjump":
		号 := try标签栈[len(try标签栈)-1]
		try标签栈 = try标签栈[:len(try标签栈)-1]
		弹标签()
		fmt.Fprintf(b, "  b Ltrycatch%d\n", 号)
		break
	case "errcheck":
		b.WriteString("  bl _rt_err_peek\n")
		号 := 标签计数器; 标签计数器++
		// try 段内（标签栈非空）：出错跳最近 Ltrycatch（接住）；try 外：立即 ret 上抛。
		if len(try标签栈) > 0 {
			上 := try标签栈[len(try标签栈)-1]
			fmt.Fprintf(b, "  cbz x0, Lok%d\n  b Ltrycatch%d\nLok%d:\n", 号, 上, 号)
		} else {
			fmt.Fprintf(b, "  cbz x0, Lok%d\n  ret\nLok%d:\n", 号, 号)
		}
	case "textlit":
		// 文本字面量运行时注册表：rt_text_lit(索引) 返回指针（malloc/静态缓冲）。
		// Mach-O 拒绝 ADRP 到数据段，文本指针改运行时取（判据3 文本堆 ABI）。
		取操作数(b, 条.ArgB, "x0", 槽位)
		b.WriteString("  bl _rt_text_lit\n")
		存到(b, 条.ArgA, "x0", 槽位)
	case "printi64":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_i64\n  bl _rt_print_textln\n")
	case "printf64":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_f64\n  bl _rt_print_textln\n")
	case "printtext":
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_text\n  bl _rt_print_textln\n")
	case "printbool":
		// 用 rt_print_bool（一次打印真/假+换行），无需分支/标签。
		取操作数(b, 条.ArgA, "x0", 槽位)
		b.WriteString("  bl _rt_print_bool\n")
	case "cast":
		// 浮点→整数转换（`转换〈整数〉【乙】`，源是小数乙）：位模式经浮点寄存器转整数。
		// B=源值（读入），A=目标临时（写出）。
		取操作数(b, 条.ArgB, "x9", 槽位)
		b.WriteString("  fmov d0, x9\n  fcvtzs x9, d0\n")
		存到(b, 条.ArgA, "x9", 槽位)
	case "push-frame", "pop-frame":
		// no-op（统一存储 D-0014；traceback 在 main 包装）
		fmt.Fprintf(b, "  /* %s */\n", 条.Op)
	default:
		fmt.Fprintf(b, "  /* unimpl: %s */\n", 条.Op)
	}
}




// 是临时：t* 临时值。
func 是临时(名 string) bool {
	return len(名) > 1 && 名[0] == 't'
}

// 是立即数：负数/带符号数。
func 是立即数(s string) bool {
	return len(s) > 0 && (s[0] == '-' || s[0] == '+')
}

// 操作数到数：立即数/数字字符串 → int64。
func 操作数到数(s string) int64 {
	var 值 int64
	负 := false
	位 := 0
	if s[0] == '-' || s[0] == '+' {
		负 = s[0] == '-'
		位 = 1
	}
	for ; 位 < len(s); 位++ {
		if s[位] < '0' || s[位] > '9' {
			break
		}
		值 = 值*10 + int64(s[位]-'0')
	}
	if 负 {
		值 = -值
	}
	return 值
}

// 是标签：.L 开头的段标签。
func 是标签(s string) bool {
	return len(s) > 2 && s[0] == '.' && s[1] == 'L'
}

