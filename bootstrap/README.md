# bootstrap/ — 历史引导产物（一.2.1 #2，2026-12-15）

`serica-seed` 是由归档版 `seed/`（Go，约 47k 行）构建的**一次性冻结引导二进制**。

用途：
- 仅用于编译 `compiler/`（Serica 写的编译器）首版一次。
- 之后 `make build` 不再调用；CI 环境不安装 Go。

定位：
- **历史引导产物，非构建依赖**（D-0009 / 一.2.1 #2）。
- `seed/` 将打 `legacy-seed-1.0.0` 归档 tag 并移 `archive/seed/`（一.2.1 #1），
  本二进制即归档版最后一次构建的产物，冻结于此。

本文件为占位交接：bootstrap 流程与归档 tag 的实际执行记录在 `spec/决策/D-0010.md`。
