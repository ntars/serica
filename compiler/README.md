# compiler/ — Serica 自研编译链（一.2.1 #3，全层 Serica 化）

> 目标（四问定版 A）：零外部工具链 + 零 Go。本目录全部用 **Serica** 写，
> 由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版，
> 之后 `make build` 只用 Serica 自身，不装 go/rustc/cc/llc/wasm-ld。

## 层结构（清单 一.2.1 #3 落点）

| 层 | 职责 | 现状 |
|---|---|---|
| `lex/` | 词法（token 流） | 待实现（M9 自举 lexer 已有最小闭环，见 tests/自举/） |
| `parse/` | 语法（AST 树） | 待实现（段解析 AST 树对偶已通 75/75，见 tests/自举/段解析AST2） |
| `names/` | 名字检查 | 待实现 |
| `check/` | 类型检查 | 待实现 |
| `mono/` | 泛型单态化 | 待实现 |
| `lower/` | AST → .sir 降级 | 待实现 |
| `smir/` | .sir → .smir 机器 IR（SSA、虚拟寄存器、显式调用约定/内存） | 待实现 |
| `opt/` | 常量折叠/死码/内联/循环不变量/尾调用 | 待实现 |
| `emit/` | 指令选择 + 寄存器分配（x86_64/arm64/riscv/wasm/ohos） | 待实现 |
| `link/` | 自研链接器（符号/重定位/死码剥离，.sa/Mach-O/PE/ELF/WASM） | 待实现 |
| `rt/` | 运行时（ARC/协程/异常展开/分配器） | 待实现 |
| `drive/` | 驱动（build/run/selfhost CLI） | 待实现 |
| `pkg/` | 包解析 | 待实现 |
| `diag/` | 诊断（码位列 + 中文建议） | 待实现 |

## 自举闭环判据（一.2.1 #4 / 判据 4）

`./serica selfhost --verify`：一代编译器编译自身 → 二代产物 IR/二进制可核对。

## 归档对照（一.2.1 #1）

归档 Go 实现在 `seed/`（当前；待 `legacy-seed-1.0.0` tag + 移 `archive/seed/`，见 D-0010）。
