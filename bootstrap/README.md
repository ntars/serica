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
