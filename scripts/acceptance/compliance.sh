#!/bin/bash
# 判据 16：标准化合规（§2.17）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. 规范书
if [ -d "docs/规范书" ]; then
  echo "  OK 规范书目录存在"
else
  echo "  FAIL 规范书目录不存在"
  fail=1
fi

# 2. 一致性认证套件
if [ -d "conformance" ]; then
  echo "  OK conformance 目录存在"
else
  echo "  FAIL conformance 目录不存在"
  fail=1
fi

# 3. 合规文档
if [ -d "docs/合规" ]; then
  echo "  OK 合规文档存在"
else
  echo "  FAIL 合规文档不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据16：合规 ✓"
else
  echo "判据16：合规未达标 ✗"
fi
exit $fail
