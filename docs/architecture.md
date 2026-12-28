> **⚠️ 审计声明（2026-12-28）**：当前架构 = Go 种子（archive/seed，52,959 行）+ Serica 自研链（compiler/，未完成，§2.1）。本文档"四层 IR 已实现"等口径不成立，见待做清单 §2.1/§0.0.1。

# 架构说明

> 本文件解决什么问题：给出 Serica（行简）编译链的分层与模块边界，说明一份源码从读到可执行文件经过哪些阶段。

## 1. 系统定位

Serica 是中文优先的通用编程语言，同时是多源编译枢纽：上游可接 Python / JS / Go / C / Rust / Dart，中间产出人类可读的中文中间表示，下游发射到 LLVM IR、Rust、C、Go 四个目标。编译器自身由 Serica 编写，Go 引导器（`bootstrap/`）仅作首版引导。

## 2. 分层

```text
源文件 (.serica / 上游语言)
   │  lex        词法：token 流
   │  parse      语法：AST
   │  names      名字检查
   │  check      类型检查
   │  mono       泛型单态化
   │  lower      AST → .sir（人类可读中文 IR）
   │  smir       .sir → .smir（机器层 IR）
   │  opt        常量折叠 / 死码消除
   │  emit       指令选择与代码生成（llvm-ir / rust / c / go）
   │  link       链接
   └─ 可执行文件
```

四层 IR（L1 源码层、L2 `.sir`、L3 `.smir`、L4 目标代码）各自可独立验证：L1 回打印对比原文，L2 回打印对比 `.serica`，L3 编译运行比对输出，L4 反汇编比对。

## 3. 目录与模块边界

| 路径 | 职责 |
|---|---|
| `compiler/` | 自研编译链，每阶段一个子目录（`lex parse names check mono lower smir opt emit link rt drive pkg diag`），全部用 Serica 写 |
| `bootstrap/` | Go 引导器（冻结产物），只用于引导首版，不做新特性 |
| `std/` | 标准库，Serica 源码 |
| `bin/` | 命令行入口与示例程序 |
| `spec/` | 语言规范书（语法、语义、证明、决策记录） |
| `tests/` | 正例、反例与自举样例 |
| `conformance/` | 一致性套件 |
| `scripts/` | 验收、发布、安装脚本 |
| `docs/` | 设计取舍、平台差异、发布手册等项目文档 |
| `tools/` `packaging/` `examples/` `fuzz/` | 工具、打包、示例与模糊测试 |

## 4. 关键约束

- **自举**：`make build` 只用 Serica 自身编译，Go 仅作引导。
- **红线**：不调用 `cc`/`clang` 编译 `.serica` 源码；外部后端只做指令选择与链接（`llc`/`rustc`/`cc`/`go build` 仅消费 Serica 自己产出的中间产物）。
- **零第三方运行时依赖**：标准库与运行时自研。
- **中文优先**：关键字、错误诊断与 IR 文本均为中文；错误码见 [`../ERRORS.md`](../ERRORS.md) 与 [`diagnostics-reserve.md`](./diagnostics-reserve.md)。

## 相关文件

- 命名规范：[`naming.md`](./naming.md)
- 发布流程：[`release.md`](./release.md)
- 设计取舍：[`取舍.md`](./取舍.md)
- 平台差异：[`平台差异.md`](./平台差异.md)
- 错误码登记：[`diagnostics-reserve.md`](./diagnostics-reserve.md)
- 项目入口：[`../README.zh-CN.md`](../README.zh-CN.md)
