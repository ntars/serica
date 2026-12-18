#!/bin/bash
# 判据 17：教育社区（§2.18）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. 教学目录
if [ -d "docs/教学" ]; then
  echo "  OK 教学目录存在"
else
  echo "  FAIL 教学目录不存在"
  fail=1
fi

# 2. 教程
if [ -d "docs/教学" ]; then
  echo "  OK 教程目录存在"
else
  echo "  FAIL 教程目录不存在"
  fail=1
fi

# 3. 习题平台
if [ -f "scripts/edu.sh" ]; then
  echo "  OK 判题脚本存在"
else
  echo "  FAIL 判题脚本不存在"
  fail=1
fi

# 4. RFC 流程
if [ -f "RFC-TEMPLATE.md" ] || [ -d "rfc" ]; then
  echo "  OK RFC 流程存在"
else
  echo "  FAIL RFC 流程不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据17：教育社区 ✓"
else
  echo "判据17：教育社区未达标 ✗"
fi
exit $fail
