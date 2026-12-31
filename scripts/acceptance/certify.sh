#!/bin/bash
# 认证判题（§2.18 J-03②）：考纲样题编译运行+输出比对
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica"; exit 2; }
PASS=0
FAIL=0
TOTAL=0
for src in $(find docs/教学/认证 -name "*.serica" | sort); do
  TOTAL=$((TOTAL+1))
  base="${src%.serica}"
  EXP=$(cat "${base}.expected" 2>/dev/null)
  out=$(timeout 10 ./serica run "$src" 2>&1 | tail -1)
  if [ "$out" = "$EXP" ]; then
    PASS=$((PASS+1))
    echo "  $(basename "$src"): PASS"
  else
    FAIL=$((FAIL+1))
    echo "  $(basename "$src"): FAIL (exp=$EXP got=$out)"
  fi
done
echo "certify：$PASS/$TOTAL 通过，$FAIL 失败"
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
