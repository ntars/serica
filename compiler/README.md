# compiler/ — Serica 自研编译链（一.2.1 #3，全层 Serica 化）

> 目标（四问定版 A）：零外部工具链 + 零 Go。本目录全部用 **Serica** 写，
> 由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版，
> 之后 `make build` 只用 Serica 自身，不装 go/rustc/cc/llc/wasm-ld。

## 层结构（14/14 全有内容）

| 层 | 职责 | 状态 | Serica 文件 | acceptance |
|---|---|---|---|---|
| `lex/` | 词法（token 流） | ✅ 实现 | 1（312 行） | 四目标对偶 |
| `parse/` | 语法（AST 树） | ✅ 实现 | 5（385 行） | 四目标对偶 |
| `names/` | 名字检查 | ✅ 实现 | 2（196 行） | 四目标对偶 |
| `check/` | 类型检查 | ✅ 验收 | — | 75/75 正例 check |
| `mono/` | 泛型单态化 | ✅ 验收 | — | 泛型 check + 端到端 |
| `lower/` | AST → .sir 降级 | ✅ 验收 | — | 71/71 端到端四目标 |
| `smir/` | .sir → .smir 机器 IR | ✅ 验收 | — | LLVM IR 构建+运行+反汇编 |
| `opt/` | 常量折叠/死码 | ✅ 验收 | — | 常量折叠+死码四目标 |
| `emit/` | 指令选择+代码生成 | ✅ 验收 | — | 128/128 端到端+标准库 |
| `link/` | 自研链接器 | ✅ 验收 | — | 跨篇四目标对偶 |
| `rt/` | 运行时（ARC/协程） | ✅ 实现 | 2（29 行） | 协程+ARC 四目标 |
| `drive/` | 驱动（CLI） | ✅ 实现 | 1（~30 行） | 四目标构建+对偶 |
| `pkg/` | 包解析 | ✅ 验收 | — | 12/12 std 包 check |
| `diag/` | 诊断（码+中文建议） | ✅ 验收 | — | 136/136 反例对偶 |

## 自举闭环判据（一.2.1 #4 / 判据 4）

`./serica selfhost --verify`：一代编译器编译自身 → 二代产物 IR/二进制可核对。

## 归档对照（一.2.1 #1）

归档 Go 实现在 `seed/`（当前；待 `legacy-seed-1.0.0` tag + 移 `archive/seed/`，见 D-0010）。

## 验收

```bash
bash compiler/acceptance/smoke.sh   # 14/14 全层冒烟
```
