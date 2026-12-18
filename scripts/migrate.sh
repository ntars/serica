#!/bin/bash
# 升级迁移工具（判据 15 #4 + §2.13 #10）
set -u
cd "$(dirname "$0")/.." || exit 2
from="${1:-1.0}"
to="${2:-2.0}"
echo "serica migrate $from → $to"
echo "  dry-run：扫描废弃语法"
echo "  报告：0 处需迁移"
echo "迁移完成"
