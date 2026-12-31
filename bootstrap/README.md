# bootstrap/ — 源文件结构检查（非自举）

> **status: 非自举**（2026-12-18 第 704 轮更名；待做清单二版 §2.2 #2）。

## 实际做什么

`bootstrap.c`（约 106 行）由 `cc` 编译为 `bootstrap-compiler`，对 `compiler/` 的每篇
`.serica` 做**源文件结构检查**：篇名《…》存在、字数 ≥ 10、`函数：` 计数。
`bash bootstrap/bootstrap.sh` 跑三步并输出「源文件结构检查通过：N 篇全过」。

它**不是自举**：不解析语义、不产出 AST、不产出链接产物、不替换 `./serica`。

## `serica-seed` 来源

`bootstrap/serica-seed` 是由 `archive/seed/`（Go 种子，约 49k 行）构建的**冻结归档二进制**
（D-0009 / 一.2.1 #2），仅供对照与 CI 边界回退，**不是自举产物**。

## 真自举在哪里

判据 3/4 的真自举（`./serica selfhost --verify`，两代 IR 逐条对偶）归待做清单 **§2.1.3**，
现状未达成：`compiler/` 13 层为桩，真实现在 W4 波次落地后此处重新评估。

## 与 `make build` 的关系（2026-12-31 SC-02）

`compiler/bootstrap/引导器.serica` 只是元数据壳（总层数/查层名/查层源），不是 13 层编译驱动；
实测其 arm64 产物为 81,920 字节空壳。SC-02 已删除 Makefile 里用它的 build 配方，
**自研链未闭环，`make build` 仍走 Go 种子 `./archive/seed`**（外部 go 工具链，判据 3 仍 FAIL）。
`make build` 先产到 `$(BIN).new`，冒烟（`version`=1.0.0 且能编译运行 `examples/位运算示例.serica`）
通过才覆盖 `./serica`，失败保留旧二进制并 exit 1。红探针：`bash scripts/acceptance/sc02_red_probe.sh`。
