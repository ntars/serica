# SC-01 arm64 原生运行：codesign 打通验收记录

- 日期：2027-01-02
- 分支：ntars/sc01
- owner 决策 item 102：用系统 `codesign --force --sign -` 打通 arm64 原生运行

## 背景

自研 arm64 链接器（`archive/seed/nat/arm64link.go`）产出 Mach-O 可执行文件。
此前 codesign 拒绝产物（"object file format unrecognized"），产物未签名，
运行时被 AMFI SIGKILL(137)。

## 修复内容（6 项）

| # | 修复 | 效果 |
|---|------|------|
| 1 | 命令区基址 0x1C→0x20（与 ld 一致，marm 参照） | 消除 "object file format unrecognized" |
| 2 | `写段` 仅推进 0x48（节不双计） | sizeofcmds 正确 |
| 3 | LINKEDIT 区独立（符号表写在区起始，非数据区尾部） | __LINKEDIT 有实际数据 |
| 4 | 去除零占位签名区（codesign 追加签名） | 消除 "invalid or unsupported format for signature" |
| 5 | __cstring 节去除（与 __text 地址/偏移重叠） | 消除段内节重叠 |
| 6 | MH_PIE 标志（0x801） | PIE 可执行 |

## 验收结果

| 步骤 | 判据 | 结果 |
|------|------|------|
| 1 | `make build` 验证 arm64link.go 语法 | ✅ 通过（smoke 1/7/6） |
| 2 | 产出 Mach-O | ✅ 20480 字节 arm64 可执行 |
| 3 | `codesign --force --sign -` rc=0 | ✅ 通过 |
| 4 | `otool -l` 含 LC_UUID/LC_MAIN | ✅ 通过 |
| 5 | 产物运行输出 1/7/6 | ❌ SIGKILL(137) |
| 6 | run 子命令回退 | ❌ rc=255（自研链失败无 clang 回退） |
| 7 | metrics + verify | ✅ 已更新 |
| 8 | 验收记录 + 提交 | ✅ 本文档 |

## 步骤 5 失败根因（未解）

产物 codesign --verify 通过（valid on disk + satisfies DR），但运行时被内核 SIGKILL。
对照实验：cc/ld 产出 + 同代码 = 可跑（rc=0）；自研产物 = SIGKILL。

已排除：flags、entryoff、LINKEDIT vmsize≠filesize（big 同样 vs>fs 可跑）、
段保护位、节重叠。根因尚待深究（疑似段映射细节触发 AMFI 拒绝）。

## 残留外部工具链依赖

codesign（owner 决策 item 102 明确允许）；零外部工具链仍待 SC-06。
