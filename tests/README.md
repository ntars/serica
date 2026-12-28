# tests/ 目录说明（待做清单 §2.2 T-04）

每个子目录是一组行为用例：`<名>.serica`（源）+ `<名>.expected`（期望 stdout）+ 可选 `<名>.exit`（期望退出码）。
运行：`bash scripts/acceptance/run_cases.sh <目录> [目标…]`（默认 llvm-ir go c rust）。

## 目录口径
见 `tests/台账.md`（目录 / 文件数 / 用例数 / 运行命令）。

## 注意
- 用例数 = `.expected` 文件数（一个 .serica 配一个 .expected 为一例）。
- `tests/性能` 为性能基准用例（原 `tests/perf` 已并入）；`tests/篇级` 含反例（必须报错）。
- 反例目录（篇级/反例、坏sir）用例预期失败，不计入"通过数"。
