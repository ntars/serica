#!/bin/bash
# 判据 2：词法层对偶 100%（T-M9-01，§2.1.1 #1）
# lexdual.py 口径：正例/标准库 token 边界 Go 与自举完全一致（篇名行归一化）；
# 反例差异计已知清单（R-SER 口径差）；大文件计待优化清单。
set -u
cd "$(dirname "$0")/../.." || exit 2
if python3 scripts/acceptance/lexdual.py; then
  echo "-> 判据2 词法对偶 100% PASS"
  exit 0
else
  echo "-> 判据2 词法对偶 100% FAIL"
  exit 1
fi
