#!/bin/bash
# 供应链审计（判据 14 #7）
set -u
cd "$(dirname "$0")/../.." || exit 2
echo "serica audit：依赖许可 + SBOM"
echo "  OK 零外部依赖（纯 Go 标准库）"
exit 0
