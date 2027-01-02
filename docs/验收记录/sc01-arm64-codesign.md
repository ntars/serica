# SC-01 arm64 原生运行：codesign + 自研链打通验收记录

- 日期：2027-01-02（续跑补完）
- 分支：ntars/sc01
- owner 决策 item 102：用系统 `codesign --force --sign -` 打通 arm64 原生运行

## 背景

自研 arm64 链接器（`archive/seed/nat/arm64link.go`）产出 Mach-O 可执行文件。
上一轮（d107a71）已消除 codesign "object file format unrecognized"，产物可签名
（`codesign --verify` 通过）但运行被内核 SIGKILL(137)。本轮定位并修复
产物执行/输出链路的剩余根因，`make nat TARGET=arm64` 产物可签名、可运行、输出正确。

## 第一轮修复（d107a71，6 项，保留）

| # | 修复 | 效果 |
|---|------|------|
| 1 | 命令区基址 0x1C→0x20 | 消除 "object file format unrecognized" |
| 2 | `写段` 仅推进 0x48（节不双计） | sizeofcmds 正确 |
| 3 | LINKEDIT 区独立 | __LINKEDIT 有实际数据 |
| 4 | 去除零占位签名区 | codesign 自动追加签名 |
| 5 | __cstring 节去除 | 消除段内节重叠 |
| 6 | MH_PIE 标志 | 已修正为下列 0x200085 |

## 本轮修复（续跑，根因与改动）

### 1. Mach-O 布局（`archive/seed/nat/arm64link.go`）

| 根因 | 修复 |
|------|------|
| macOS arm64 VM 页为 **16KB**；4KB 对齐使段 fileoff/vmaddr/vmsize 非 16KB 对齐，内核映射失败 SIGKILL(137) | `页对齐` 改为 0x4000；`__TEXT` fileoff=0、filesize/vmsize 16KB 对齐；`__DATA`/`__LINKEDIT` 16KB 对齐 |
| 文件头 flags=0x801 缺 MH_DYLDLINK/MH_TWOLEVEL（0x800 也非 PIE） | flags=0x200085（MH_NOUNDEFS\|MH_DYLDLINK\|MH_TWOLEVEL\|MH_PIE） |
| 缺 `__LINKEDIT` 段命令、缺 LC_LOAD_DYLINKER/LC_LOAD_DYLIB；dyld 要求至少链接 libSystem | 补回 `__LINKEDIT` 段、`LC_LOAD_DYLINKER(/usr/lib/dyld)`、`LC_LOAD_DYLIB(/usr/lib/libSystem.B.dylib)`；`LC_BUILD_VERSION` cmdsize 24（ntools=0） |
| LC_MAIN entryoff 写成 VM 地址 0x100000000（应为文件偏移） | entryoff = 代码文件偏移 0x1000 |
| 节 flags 写到 +0x48（reserved2）而非 +0x40；LC_SYMTAB stroff 相对偏移非文件偏移；假外部 UND 符号 | 节 flags 写 +0x40；符号表仅保留已定义符号（n_value=VM 地址），stroff 补 linkedit 基址 |
| 签名后改写文件破坏签名 | 去掉签名后回写逻辑；写盘后仅执行一次 `codesign --force --sign -`（codesign 自动追加 LC_CODE_SIGNATURE 并更新 __LINKEDIT） |
| 跳板追加末尾却给已有符号/重定位加 trampLen → 目标错位；crt0 分支占位覆盖 `_main` | 去掉 trampLen 偏移；crt0 符号合并跳过 Value<0 占位 |

### 2. 汇编器编码（`archive/seed/nat/asmarm64.go`）

原编码多处位域错误（`otool -tv` 反汇编为 `stxr`/`mov w0,#9`/`adc` 等），本轮按 AArch64 规范修正：

- `svc` 基址 0xD4000000→0xD4000001（原编码非法指令 SIGILL）。
- `mov/movk` 的 32/64 位 SF 与 Rd 位、`ldr/str` rt 位与 imm12 按 8 缩放、`strb/ldurb(ldrb)` 基址与 rt 位。
- `and/orr/eor`、`add/sub` 寄存器/立即数、`mul/sdiv/msub`、`lsl/lsr/asr`、`cmp`、`cset`（条件码映射修正）、`neg/mvn`、`stp/ldp` 基址与 imm7。
- 分支重定位按当前指令地址（去掉 -4），B/BL 用 imm26，B.cond/CBZ/CBNZ 用 imm19；CBZ 目标取 ops[1]；符号名统一小写。
- 解析器支持第 4 操作数（msub）并保留带冒号指令行。

### 3. 运行时与代码生成（`arm64runtime.go`/`arm64.go`）

| 问题 | 修复 |
|------|------|
| Linux 系统调用号（svc 93/64，x8）在 macOS 不可用 | 改 Darwin ABI：x16=调用号，`svc #0x80`；`_write` 包装 write(2)（x16=4），exit 用 x16=1 |
| `rt_print_text/textln` 未设 x2 且覆盖 x0 | 保存指针到栈槽，strlen 后设 x2 恢复 x1 |
| `rt_print_i64` 栈帧 128B 却在 [sp,#120] 存 16B x29/x30，越界覆盖调用者槽（`_write` 调用后指针被破坏，只输出首位数字） | 帧改 144B，stp/ldp 在 [sp,#128] |
| syscall 可能破坏 caller-saved 寄存器 | 打印循环每轮从栈槽重载指针；修正换行写入长度 10→1 并先写 '\n'；补 0 输出 |
| printi64/printf64 代码生成多调一次 `_rt_print_textln`（x0 为写入字节数）导致多输出崩溃 | 只调用 `_rt_print_i64`/`_rt_print_f64`（自带换行） |

## 验收结果（本轮实测）

| 步骤 | 判据 | 结果 |
|------|------|------|
| 1 | `make nat TARGET=arm64` | ✅ rc=0，产出 `bin/arm64_test`，峰值 RSS 178,503,680 B（0.84s） |
| 2 | `codesign --force --sign - bin/arm64_test` | ✅ rc=0（replacing existing signature） |
| 3 | `codesign -dv bin/arm64_test` | ✅ Signature=adhoc，flags=0x2(adhoc)，CodeDirectory v=20400 |
| 4 | `otool -l bin/arm64_test` | ✅ 含 LC_UUID（uuid 733A7EC9-…）、LC_MAIN entryoff 4096、LC_SEGMENT_64×4、LC_LOAD_DYLINKER/LC_LOAD_DYLIB/LC_SYMTAB/LC_BUILD_VERSION/LC_CODE_SIGNATURE |
| 5 | 运行 `bin/arm64_test` | ✅ 输出 `60\n`（与 `tests/标准库/位运算_基本.expected` 逐字节一致），rc=0，峰值 RSS 1,654,784 B |
| 6 | `./serica run examples/位运算示例.serica --target arm64` | ✅ 输出 1/7/6，rc=0 |
| 7 | `SERICA_WITH_ARM64=1 bash scripts/acceptance/four-targets.sh 位运算_基本` | ✅ 5/5 OK（llvm-ir/go/c/rust/arm64 全 OK [60]）；默认四目标仍 4/4 OK |
| 8 | `go test ./archive/seed/nat` | ✅ ok |

## 已知边界（诚实记录）

- arm64 自研后端当前仅覆盖整数子集：`bash scripts/acceptance/run_cases.sh tests/标准库 arm64`
  实测 14/194 通过（文本/列表/异常/输入输出等运行时尚未实现）。因此
  `four-targets.sh` 默认保持四目标（llvm-ir/go/c/rust），通过
  `SERICA_WITH_ARM64=1` 或 `SERICA_TARGETS="... arm64"` 显式纳入 arm64，避免全量回归。
- `tests/标准库/位运算_基本.serica` 期望文件为 `60\n`（任务描述中的 1/7/6 对应
  `examples/位运算示例.serica`，两者均已验证通过）。

## 残留外部工具链依赖

codesign（owner 决策 item 102 明确允许）；零外部工具链仍待 SC-06。
