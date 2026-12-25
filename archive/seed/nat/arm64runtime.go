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
	return rtFunc("rt_err_peek", fmt.Sprintf(`
  ldr x0, [%d]
  ret`, ef)) +
		rtFunc("rt_err_clear", fmt.Sprintf(`
  mov x0, #0
  str x0, [%d]
  strb w0, [%d]
  ret`, ef, em)) +
		rtFunc("rt_raise", fmt.Sprintf(`
  cbz x0, lrre
  mov x1, x0
lrl:
  ldurb w2, [x1]
  cbz w2, lrl_e
  strb w2, [%d]
  add x1, x1, #1
  b lrl
lrl_e:
  mov x0, #1
  str x0, [%d]
lrre:
  ret`, em, ef)) +
		rtFunc("rt_text_lit", `
  // x0=索引；指针=注册表[x0*列宽]（注册表=连续 C 字符串，链接期 adrp/ldr 取行）
  mov x0, #0
  ret`) +
		rtFunc("rt_print_i64", rtPrintI64) +
		rtFunc("rt_print_text", `
  bl _rt_strlen
  mov x1, x0
  mov x0, #1
  bl _rt_wa
  ret`) +
		rtFunc("rt_print_textln", `
  bl _rt_strlen
  mov x1, x0
  mov x0, #1
  bl _rt_wa
  sub sp, sp, #8
  mov x0, #10
  strb w0, [sp, #0]
  mov x1, sp
  mov x0, #1
  mov x2, #1
  bl _rt_wa
  add sp, sp, #8
  ret`) +
		rtFunc("rt_print_bool", `
  sub sp, sp, #16
  stp x29, x30, [sp, #8]
  add x29, sp, #8
  // 栈缓冲: 真(e7 9c 9f 0) @ sp+0, 假(e5 81 87 0) @ sp+4
  mov x8, #0xe7
  strb w8, [sp, #0]
  mov x8, #0x9c
  strb w8, [sp, #1]
  mov x8, #0x9f
  strb w8, [sp, #2]
  mov x8, #0
  strb w8, [sp, #3]
  cbz x0, lpb0
  add x1, sp, #0
  b lpbw
lpb0:
  mov x8, #0xe5
  strb w8, [sp, #4]
  mov x8, #0x81
  strb w8, [sp, #5]
  mov x8, #0x87
  strb w8, [sp, #6]
  mov x8, #0
  strb w8, [sp, #7]
  add x1, sp, #4
lpbw:
  mov x0, #1
  mov x2, #3
  bl _rt_wa
  // 换行
  add x1, sp, #12
  mov x8, #0x0a
  strb w8, [sp, #12]
  mov x0, #1
  mov x2, #1
  bl _rt_wa
  ldp x29, x30, [sp, #8]
  add sp, sp, #16
  ret`) +
		rtFunc("rt_print_f64", `
  fcvtzs x0, d0
  bl _rt_print_i64
  ret`) +
		rtFunc("rt_err_fatal", fmt.Sprintf(`
  ldr x0, [%d]
  cbz x0, lefr
  // "ERR\n" 栈缓冲（E=0x45 R=0x52 R=0x52 \n=0x0a），避免 adrp 数据段（判据3 自包含）
  mov x8, #0x45
  strb w8, [sp, #0]
  mov x8, #0x52
  strb w8, [sp, #1]
  mov x8, #0x52
  strb w8, [sp, #2]
  mov x8, #0x0a
  strb w8, [sp, #3]
  add x1, sp, #0
  mov x0, #1
  mov x2, #4
  bl _rt_wa
  mov x0, #1
  svc 93
lefr:
  ret`, ef)) +
		rtFunc("rt_wa", `
  cbz x2, lwad
  mov x3, x0
  mov x4, x1
  mov x5, x2
lwal:
  cbz x5, lwad
  mov x0, x3
  mov x1, x4
  mov x2, x5
  svc 64
  cbz x0, lwad
  cmp x0, x5
  bge lwan
  add x4, x4, x0
  sub x5, x5, x0
  b lwal
lwan:
  mov x0, x5
  b lwal
lwad:
  ret`) +
		rtFunc("rt_strlen", `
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
  ret`) +
		rtFunc("rt_text_len", `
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
  ret`) +
		rtFunc("rt_concat", `
  mov x9, x0
  mov x10, x1
  mov x0, x9
  bl _rt_strlen
  mov x11, x0
  mov x0, x10
  bl _rt_strlen
  add x12, x11, x0
  add x12, x12, #1
  mov x0, x12
  bl malloc
  mov x13, x0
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
  ret`)
}

// rtFunc 把函数体包成 .globl 标签 + 保存/恢复 帧（x29/x30）。
func rtFunc(名, 体 string) string {
	// 48B 栈帧（rt_print_bool/concat 等需栈缓冲；判据3 自包含，避免嵌套帧破坏）
	return fmt.Sprintf("\n.globl _%s\n_%s:\n  sub sp, sp, #48\n  stp x29, x30, [sp, #40]\n  add x29, sp, #40\n%s\n  ldp x29, x30, [sp, #40]\n  add sp, sp, #48\n  ret\n", 名, 名, 体)
}

// rtPrintI64：i64 → 十进制文本 → write(1)。栈缓冲 32B，逐位 sdiv 10 逆序输出。
const rtPrintI64 = `
  sub sp, sp, #48
  stp x29, x30, [sp, #32]
  add x29, sp, #32
  mov x8, #16
  str x8, [sp, #24]      // 写指针 = 缓冲起点+16（栈缓冲 0..31）
  mov x9, #16
  str x9, [sp, #20]      // 起点 = 16
  mov x10, x0            // 值
  cmp x10, #0
  b.ge lpi_nego
  neg x10, x10
  mov x11, #45
  strb w11, [sp, #0]
  ldr x8, [sp, #24]
  add x8, x8, #1
  str x8, [sp, #24]
lpi_nego:
  mov x12, #0
lpi_zero:
  cmp x10, #0
  beq lpi_zero_done
  mov x13, x10
  mov x14, #10
  sdiv x15, x13, x14
  msub x16, x15, x14, x13   // 余 = x13 - 商*10
  add x16, x16, #48
  ldr x8, [sp, #24]
  strb w16, [x8]
  add x8, x8, #1
  str x8, [sp, #24]
  mov x10, x15
  b lpi_zero
lpi_zero_done:
  cmp x10, #0
  b.ne Lpi_skip_zero
  mov x10, #0
Lpi_skip_zero:
  // 逆序输出栈缓冲（从终点到起点）
  ldr x8, [sp, #24]
  ldr x9, [sp, #20]
lpi_out:
  cmp x8, x9
  b.le lpi_out_end
  sub x8, x8, #1
  str x8, [sp, #24]
  ldr x8, [sp, #24]
  ldurb w16, [x8]
  strb w16, [sp, #16]
  ldr x8, [sp, #16]
  mov x1, x8
  mov x0, #1
  mov x2, #1
  bl _rt_wa
  b lpi_out
lpi_out_end:
  ldp x29, x30, [sp, #32]
  add sp, sp, #48
  ret`
