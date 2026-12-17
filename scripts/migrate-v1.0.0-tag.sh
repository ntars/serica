#!/bin/bash
# 删除远端 v1.0.0 tag（gh release edit 已把 Release 改到 1.0.0，v1.0.0 现在是悬空 tag）
# 在 Serica 仓库根目录执行：
cd "$(dirname "$0")/../.."
git push origin :refs/tags/v1.0.0
echo "---"
git ls-remote --tags origin | grep -c 'refs/tags/v' && echo "仍有 v 前缀 tag" || echo "0 个 v 前缀 tag，迁移完成"
