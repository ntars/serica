# 命名规范

> 本文件解决什么问题：约定 Serica（行简）的仓库名、语言名、文件与目录、版本号与发布 tag 的命名口径，保证 README、GitHub About 与本文件三处一致。

## 1. 项目名称

| 项 | 值 | 说明 |
|---|---|---|
| 英文名 | `Serica` | 仓库 `ntars/serica`，大小写以该写法为准 |
| 中文名 | 行简 | 取「行之于简」，出现在中文 README 与标语中 |
| 可执行文件 | `serica` | 小写，无连字符 |
| 源文件扩展名 | `.serica` | 小写 |
| 中间产物 | `.sir` / `.smir` | L1/L2 文本 IR 与机器层 IR |

## 2. 文件与目录

- 顶层目录名用小写英文：`bin computer compiler conformance docs examples fuzz packaging scripts spec std tests tools`（实际目录以仓库为准）。
- `compiler/` 下按编译阶段分目录：`lex parse names check mono lower smir opt emit link rt drive pkg diag`，目录名小写，不带序号。
- 测试与自举样例允许中文文件名（如 `tests/自举/分词完整.serica`、`分词完整`），因为语言本身以中文为第一语言，样例名即源码语义。
- 中文文档放在 `docs/`，文件名可为中文（如 `docs/发布手册.md`、`docs/取舍.md`）；规范正文放在 `spec/`，保持中文。

## 3. 版本号与 tag

- 版本号唯一来源是仓库根目录的 `VERSION` 文件。
- 版本号格式为纯数字三段号 `MAJOR.MINOR.PATCH`，不使用 `v` 前缀作为 tag 名（release 工作流以 `[0-9]*` 触发）。
- 历史遗留的 `v1.0.0`、`legacy-seed-1.0.0` 两个 tag 仅作存档，不再新增。

## 4. 元数据三处一致

`README.md` 首屏的 Repository Description、GitHub About 的 description 与 topics、本文件，三处必须一致：

- 仓库描述（英文在前、中文在后，每语 ≤120 字符）：
【未达成】  `Chinese-first general-purpose language: four-layer IR to LLVM IR, Rust, C and Go; 118-entry vocabulary; self-hosted. | 行简 Serica：全中文通用编程语言——四层 IR 发射到 LLVM IR、Rust、C、Go 四目标，词表 118 条目，已实现自举。`
- Topics 见 README 首屏行与 GitHub About，英文小写、连字符分隔。

## 相关文件

- 发布流程与版本策略：[`release.md`](./release.md)
- 架构与编译链：[`architecture.md`](./architecture.md)
- 项目入口：[`../README.zh-CN.md`](../README.zh-CN.md) · [`../README.md`](../README.md)
