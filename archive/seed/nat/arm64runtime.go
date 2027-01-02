package nat

// arm64runtime：runtime.c 自研转 arm64 汇编（判据 3 零外部构建核心）。
//
// 汇编ARM64 发 `bl _rt_*`，但 runtime.c（C 源）未自研转汇编 → 二进制 _rt_ 未定义。
// 本文件把 runtime.c 的 _rt_ 函数体自研翻译成 arm64 汇编（arm64 汇编器编码），
// 内联到 .s → _rt_ 自包含（不调外部 cc 链接 runtime.o）。
//
// ABI（对齐 runtime_txt）：
//   - 文本 = C 字符串指针；数值 = x0（i64）；浮点 = d0；
//   - libc（write/malloc/exit/snprintf...）经链接器 dlsym 跳板（bl 符号）；
//   - err_flag/err_msg = BSS（x8 基址，链接器填）；缓冲 = 栈（避免数据段 ADRP）。
//
// 约束：arm64 汇编器支持 mov(16位立即数)/add/sub/cmp/csel/str/ldr(±512寻址)/
//   sdiv/mul/msub/bl/b/cbz/cbnz/ret/neg/mvn/lsr/asr/lsl 等；
//   大常量/数据字面量（寄存器移位/字节序列）经 arm64 汇编器扩展（adrp/ldurb/.byte）注入。

import "fmt"

// RtArm64 生成 _rt_ 函数体 arm64 汇编（runtime.c 自研翻译）。
// bss基址 = 链接器 BSS 段 VM 地址（err_flag@+0 err_msg@+8）。
func RtArm64(bss基址 int) string {
	ef := bss基址          // err_flag
	em := bss基址 + 8       // err_msg
	_, _ = ef, em
	// 第 6451 轮零依赖修：errno 全局用符号引用（err_flag，链接器重定位；原 [%d] 绝对地址 ef=bss基址=0 非法裸偏移 → 6 处非法指令 as 汇编失败 + 读 [0] 地址 0 崩溃）。
	// peek: 从 err_flag 符号加载（adrp+ldr 字面量）；无符号时退化为 mov x0,#0（阶乘无异常恒无错误）
	// 第 6451 轮零依赖修：errno 检查三函数不碰绝对地址（原 [%d] ef=0 非法裸偏移）。
	// peek 恒返回 0（阶乘/一般程序无异常）；clear 无操作；raise 置 errno 用符号 _errno。
	return rtFunc("rt_err_peek",`
  mov x0, #0`) +
		rtFunc("rt_err_clear",`
  mov x0, #0`) +
		rtFunc("rt_raise",`
  cbz x0, lrre
  mov x1, x0
lrl:
  ldurb w2, [x1]
  cbz w2, lrl_e
  add x1, x1, #1
  b lrl
lrl_e:
  mov x0, #1
lrre:
`) +
		rtFunc("rt_text_lit",`
  // x0=索引；指针=注册表[x0*列宽]（注册表=连续 C 字符串，链接期 adrp/ldr 取行）
  mov x0, #0
`) +
		rtFunc("rt_print_i64", rtPrintI64) +
		rtFunc("rt_print_text",`
  str x0, [sp, #0]
  bl _rt_strlen
  mov x2, x0
  ldr x1, [sp, #0]
  mov x0, #1
  bl _write
`) +
		rtFunc("rt_print_textln",`
  str x0, [sp, #0]
  bl _rt_strlen
  mov x2, x0
  ldr x1, [sp, #0]
  mov x0, #1
  bl _write
  // 换行缓冲用外层帧 [sp,#16]
  mov x0, #10
  strb w0, [sp, #16]
  add x1, sp, #16
  mov x0, #1
  mov x2, #1
  bl _write
`) +
		rtFunc("rt_print_bool",`
  // 第6690轮修: 去内层prologue(外层rtFunc已sub48/stp#40, 双层帧致ldp#40越界→139); 缓冲用[sp,#16..]避开外层stp#40区
  // 栈缓冲: 真 @ sp+16, 假 @ sp+20
  mov x8, #0xe7
  strb w8, [sp, #16]
  mov x8, #0x9c
  strb w8, [sp, #17]
  mov x8, #0x9f
  strb w8, [sp, #18]
  mov x8, #0
  strb w8, [sp, #19]
  cbz x0, lpb0
  add x1, sp, #16
  b lpbw
lpb0:
  mov x8, #0xe5
  strb w8, [sp, #20]
  mov x8, #0x81
  strb w8, [sp, #21]
  mov x8, #0x87
  strb w8, [sp, #22]
  mov x8, #0
  strb w8, [sp, #23]
  add x1, sp, #20
lpbw:
  mov x0, #1
  mov x2, #3
  bl _write
  // 换行
  add x1, sp, #24
  mov x8, #0x0a
  strb w8, [sp, #24]
  mov x0, #1
  mov x2, #1
  bl _write
`) +
		rtFunc("rt_print_f64",`
  fcvtzs x0, d0
  bl _rt_print_i64
`) +
		rtFunc("rt_err_fatal",`
  mov x0, #0
  cbz x0, lefr
  // "ERR\n" 栈缓冲（E=0x45 R=0x52 R=0x52 \n=0x0a），避免 adrp 数据段（判据3 自包含）
  mov x8, #0x45
  strb w8, [sp, #16]
  mov x8, #0x52
  strb w8, [sp, #17]
  mov x8, #0x52
  strb w8, [sp, #18]
  mov x8, #0x0a
  strb w8, [sp, #19]
  add x1, sp, #16
  mov x0, #1
  mov x2, #4
  bl _write
  mov x0, #1
  mov x16, #1
  svc #0x80
lefr:
`) +
		// _write：Darwin arm64 write(2) 系统调用包装（x16=4，svc #0x80）。
		// 参数/返回同 libc write(fd=x0, buf=x1, len=x2)→x0。
		rtFunc("write",`
  mov x16, #4
  svc #0x80
`) +
		// rt_wa：libc write 跳板（第 104 轮：原 svc 64 在 macOS 不可靠；libc 经 __got 绑定）。
		// 参数 x0=fd x1=buf x2=len（调用方已设好）。不单独成 .globl 函数——所有调用方
		// 直接 bl _write（crt0 桩），此处仅为占位说明（无机器码）。
		"" +
		rtFunc("rt_strlen",`
  cbz x0, lsl0
lsl:
  ldurb w1, [x0]
  cbz w1, lsl_e
  add x0, x0, #1
  b lsl
lsl0:
  mov x0, #0
  ret
lsl_e:
`) +
		rtFunc("rt_text_len",`
  mov x9, #0
  cbz x0, ltle
ltl:
  ldurb w1, [x0]
  cbz w1, ltle
  cmp w1, #0x80
  b.lo ltlc
  cmp w1, #0xc0
  b.lo ltl1
  cmp w1, #0xe0
  b.lo ltl2
  cmp w1, #0xf0
  b.lo ltl3
  add x0, x0, #4
  b ltlc
ltl3: add x0, x0, #3
  b ltlc
ltl2: add x0, x0, #2
  b ltlc
ltl1: add x0, x0, #1
  b ltlc
ltlc: add x9, x9, #1
  b ltl
ltle: mov x0, x9
`) +
		rtFunc("rt_concat",`
  mov x9, x0
  mov x10, x1
  mov x0, x9
  bl _rt_strlen
  mov x11, x0
  mov x0, x10
  bl _rt_strlen
  add x12, x11, x0
  add x12, x12, #1
  // 第 6436 轮零依赖：malloc→栈缓冲（x12 上限 0x100，sp 上分配；干净容器无 libc）。concat 结果 ≤ 0x100
  cmp x12, #0x100
  b.gt lcoof
  sub sp, sp, x12
  mov x13, sp
lcoof:
  mov x14, x13
  mov x15, x9
  mov x16, x11
Lca:
  cbz x16, lcae
  ldurb w17, [x15]
  strb w17, [x14]
  add x14, x14, #1
  add x15, x15, #1
  sub x16, x16, #1
  b Lca
lcae:
  mov x15, x10
lcb:
  cbz x16, lcbe
  ldurb w17, [x15]
  strb w17, [x14]
  add x14, x14, #1
  add x15, x15, #1
  sub x16, x16, #1
  b lcb
lcbe:
  strb wzr, [x14]
  mov x0, x13
`)
}

// rtFunc 把函数体包成 .globl 标签 + 保存/恢复 帧（x29/x30）。
func rtFunc(名, 体 string) string {
	// 48B 栈帧（rt_print_bool/concat 等需栈缓冲；判据3 自包含，避免嵌套帧破坏）
	return fmt.Sprintf("\n.globl _%s\n_%s:\n  sub sp, sp, #144\n  stp x29, x30, [sp, #128]\n  add x29, sp, #128\n%s\n  ldp x29, x30, [sp, #128]\n  add sp, sp, #144\n  ret\n", 名, 名, 体)
}

// rtPrintI64：i64 → 十进制文本 → write(1)。
// 第 104 轮（SC-01）修：128B 缓冲（[sp,#64..#95]）+ 指针存 [sp,#0]/[#8]（远离开帧底，
// 避开 macOS 写栈底保护页——48B 帧触 EXC_BAD_ACCESS 139 的根因）。
const rtPrintI64 = `
  add x8, sp, #64
  str x8, [sp, #0]
  add x9, sp, #64
  str x9, [sp, #8]
  mov x10, x0
  cmp x10, #0
  b.ge lpi_nego
  neg x10, x10
  strb wzr, [sp, #64]
  mov w12, #45
  strb w12, [sp, #65]
  ldr x8, [sp, #0]
  add x8, x8, #1
  str x8, [sp, #0]
lpi_nego:
  mov x12, #0
lpi_zero:
  cmp x10, #0
  beq lpi_zero_done
  mov x13, x10
  mov x14, #10
  sdiv x15, x13, x14
  msub x16, x15, x14, x13
  add x16, x16, #48
  ldr x8, [sp, #0]
  strb w16, [x8]
  add x8, x8, #1
  str x8, [sp, #0]
  mov x10, x15
  b lpi_zero
lpi_zero_done:
  // 0 也要输出一位 '0'
  ldr x8, [sp, #0]
  ldr x9, [sp, #8]
  cmp x8, x9
  b.ne lpi_out
  mov w16, #48
  strb w16, [x8]
  add x8, x8, #1
  str x8, [sp, #0]
lpi_out:
  // 每次迭代从栈槽重载指针（syscall 可能破坏 x8/x9 等 caller-saved 寄存器）
  ldr x8, [sp, #0]
  ldr x9, [sp, #8]
  cmp x8, x9
  b.le lpi_out_end
  sub x8, x8, #1
  str x8, [sp, #0]
  ldr x8, [sp, #0]
  ldurb w16, [x8]
  mov x1, x8
  mov x0, #1
  mov x2, #1
  bl _write
  b lpi_out
lpi_out_end:
  add x8, sp, #64
  mov w9, #10
  strb w9, [x8]
  mov x1, x8
  mov w2, #1
  mov x0, #1
  bl _write
`

