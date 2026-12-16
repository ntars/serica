#!/bin/bash
# compiler/check 层冒烟 acceptance（一.2.1 #3）
# 类型检查层：bootstrap 对 tests/一致性/正例 全量 check 通过
# （编译器 check 阶段全绿 = 类型检查正确性）
set -e
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "check 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
for f in tests/一致性/正例/**/*.serica tests/一致性/正例/*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  if ./bootstrap/serica-seed check "$f" > /dev/null 2>&1; then
    ok=$((ok+1))
  else
    fail=$((fail+1))
    echo "  FAIL: $f"
  fi
done

if [ "$fail" -gt 0 ]; then
  echo "check 冒烟 FAIL（$fail/$total 正例 check 不通过）"
  exit 1
fi
echo "check 冒烟：PASS（$ok/$total 正例 bootstrap check 全通）"
