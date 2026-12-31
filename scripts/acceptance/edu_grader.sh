#!/bin/bash
# 习题判题（§2.18 J-03）：编译运行+输出比对+时限
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica"; exit 2; }
PASS=0
FAIL=0
TOTAL=0
for src in $(find docs/教学/习题 -name "*.serica" | sort); do
  TOTAL=$((TOTAL+1))
  base="${src%.serica}"
  exp="${base}.expected"
  out=$(timeout 10 ./serica run "$src" 2>&1 | tail -1)
  EXP=$(cat "$exp" 2>/dev/null)
  if [ "$out" = "$EXP" ]; then
    PASS=$((PASS+1))
    echo "  ${base##*/}: PASS"
  else
    FAIL=$((FAIL+1))
    echo "  ${base##*/}: FAIL (exp=$EXP got=$out)"
  fi
done
echo "edu_grader：$PASS/$TOTAL 通过，$FAIL 失败"
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
