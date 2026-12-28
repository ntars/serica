> **⚠️ 审计声明（2026-12-28）**：发布流程需先满足独立完整判定 I1–I4（当前不成立，§0.0.1）+ §2.16 质量门禁（§2.15 未做）。本文档口径待 §2.16 对齐。

# 发布流程与版本策略

> 本文件解决什么问题：说明 Serica（行简）的版本号来源、发布前门禁、发布步骤与回滚方式。变更记录不写在这里，见 [`CHANGELOG.md`](../CHANGELOG.md)。

## 1. 版本策略

- 版本号唯一来源：仓库根目录 `VERSION`（当前 `1.0.0`）。
- 语义化版本：`MAJOR.MINOR.PATCH`；预发布不进入 `VERSION`，仅在 CHANGELOG 标阶段（当前阶段标记为 M9）。
- tag 与 `VERSION` 同号、纯数字三段号（如 `1.1.0`），不带 `v` 前缀。`v1.0.0` 与 `legacy-seed-1.0.0` 为历史存档 tag，不再新增同类命名。
- 里程碑（M0…M9）是开发阶段编号，不是发布版本号。

## 2. 发布前检查

1. 更新 `VERSION` 与 `CHANGELOG.md`（Keep a Changelog 格式，日期倒序）。
2. `docs/metrics.json` 中的数字与当前实测一致。
3. 全量门禁：`bash scripts/acceptance/all.sh`（期望 `gate: ALL PASS`）。
4. 发布自检：`bash scripts/release.sh --check`，全部 PASS 才可发布。
5. 自举验证：`./serica selfhost --verify` 通过（三张自举卡全部达成）。
6. 仓库不含构建产物与大文件；`ACCEPTANCE.sha256` 随版本封存。

## 3. 发布步骤

1. 提交版本变更（Conventional Commits），推送 `main`。
2. 在 `main` 上打 tag：`git tag 1.1.0 && git push origin 1.1.0`。
3. `.github/workflows/release.yml` 在 tag 推送后自动构建三平台产物并创建 Release：
   - `serica-linux-amd64`
   - `serica-darwin-arm64`
   - `serica-windows-amd64.exe`
   - SBOM 与校验文件随 Release 附上。
4. 核对 Release 产物的 SHA-256 与 `ACCEPTANCE.sha256` 记录。
5. 更新文档站（`docs/站点`）的版本与下载入口。

更细的中文检查单见 [`发布手册.md`](./发布手册.md)。

## 4. 回滚

- 发布后发现阻断缺陷：在 `CHANGELOG.md` 记一条修复项，按 §2–§3 发新 `PATCH` 版本，不回改已发布 tag。
- 必须撤下 Release 时：删除对应 Release 与 tag，在 CHANGELOG 中说明撤回原因与替代版本，并在 Issue 中留痕。

## 相关文件

- 命名规范：[`naming.md`](./naming.md)
- 架构说明：[`architecture.md`](./architecture.md)
- 变更记录：[`../CHANGELOG.md`](../CHANGELOG.md)
- 发布手册（中文检查单）：[`发布手册.md`](./发布手册.md)
