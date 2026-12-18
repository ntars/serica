#!/bin/bash
# 判据 15：发布与 LTS（§2.16）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0
mode="${1:-check}"

# 1. LTS 文档
if [ -f "docs/发布/LTS.md" ]; then
  echo "  OK LTS 文档存在"
else
  echo "  FAIL LTS 文档不存在"
  fail=1
fi

# 2. 发布手册
if [ -f "docs/发布手册.md" ]; then
  echo "  OK 发布手册存在"
else
  echo "  FAIL 发布手册不存在"
  fail=1
fi

# 3. 签名校验
if [ -f "scripts/release.sh" ]; then
  echo "  OK release.sh 存在"
else
  echo "  FAIL release.sh 不存在"
  fail=1
fi

# 4. 迁移工具
if [ -f "scripts/migrate.sh" ] || grep -q "migrate" archive/seed/main.go 2>/dev/null; then
  echo "  OK 迁移工具存在"
else
  echo "  FAIL 迁移工具不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据15：发布LTS ✓"
else
  echo "判据15：发布LTS未达标 ✗"
fi
exit $fail
