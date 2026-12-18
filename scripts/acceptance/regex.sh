#!/bin/bash
# 判据 10：中文正则（§2.10）
# 检查 std/正则.serica 非 stub + spec/中文正则.md 存在 + 内置名登记
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. std/正则.serica 非 stub
if grep -q "stub\|恒返\|恒值" std/正则.serica 2>/dev/null; then
  echo "  FAIL std/正则.serica 仍是 stub"
  fail=1
else
  echo "  OK std/正则.serica 非 stub"
fi

# 2. spec/中文正则.md 存在
if [ -f "spec/中文正则.md" ]; then
  echo "  OK spec/中文正则.md 存在"
else
  echo "  FAIL spec/中文正则.md 不存在"
  fail=1
fi

# 3. 内置名登记（在 spec/中文正则.md 中）
if grep -q "正则编\|正则匹配\|正则查找\|正则替换\|正则分割" spec/中文正则.md 2>/dev/null; then
  echo "  OK 正则内置名已登记（spec/中文正则.md）"
else
  echo "  FAIL 正则内置名未登记"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据10：中文正则 ✓"
else
  echo "判据10：中文正则未达标 ✗"
fi
exit $fail
