#!/bin/bash
# 差分测试（§2.15 W-02 判据14）：后端两两对偶 + 优化开关对偶
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

SRC="tests/端到端/尝试捕获错误.serica"
[ -f "$SRC" ] || { echo "缺样本 $SRC"; exit 1; }

echo "=== 差分测试：后端两两对偶 ==="
declare -a OUTS
declare -a NAMES=(go c rust llvm-ir)
for t in go c rust llvm-ir; do
  OUT=$(.​/serica run "$SRC" --target "$t" 2>&1 | tail -1)
  OUTS+=("$OUT")
done
# 逐对比较
FAIL=0
for i in 0 1 2; do
  for j in $((i+1)) 2 3; do
    if [ "${OUTS[$i]}" != "${OUTS[$j]}" ]; then
      FAIL=1
      echo "  ${NAMES[$i]} vs ${NAMES[$j]}: 不一致"
    fi
  done
done
if [ "$FAIL" -eq 0 ]; then
  echo "  四后端两两一致 ✓"
fi

echo ""
echo "=== 差分测试：优化开关对偶（-O0 vs -O2）==="
O0=$(.​/serica run "$SRC" --target llvm-ir -O0 2>&1 | tail -1)
O2=$(.​/serica run "$SRC" --target llvm-ir -O2 2>&1 | tail -1)
if [ "$O0" = "$O2" ]; then
  echo "  -O0 vs -O2 一致 ✓"
else
  echo "  -O0 vs -O2 不一致 ✗"
  FAIL=1
fi

echo ""
if [ "$FAIL" -eq 0 ]; then
  echo "diff：全绿，PASS"
  exit 0
else
  echo "diff：有差异，FAIL"
  exit 1
fi
