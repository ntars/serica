#!/bin/bash
# compiler/mono 层冒烟 acceptance（一.2.1 #3）
# 泛型单态化层：bootstrap 对 tests/一致性/正例/特性/30_泛型* 全量 check 通过
# + 端到端 泛型* 四目标运行对偶
set -e
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "mono 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

# 1. 泛型一致性正例 check
ok=0; fail=0; total=0
for f in tests/一致性/正例/特性/30_泛型*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  if ./bootstrap/serica-seed check "$f" > /dev/null 2>&1; then
    ok=$((ok+1))
  else
    fail=$((fail+1))
    echo "  FAIL: $f"
  fi
done
[ "$fail" -gt 0 ] && { echo "mono 冒烟 FAIL（$fail/$total 泛型 check 不通过）"; exit 1; }

# 2. 泛型端到端四目标对偶
OUT=/tmp/serica-mono-acceptance
for f in tests/端到端/泛型*.serica; do
  [ -f "$f" ] || continue
  BASE=$(basename "$f" .serica)
  for t in llvm-ir go c rust; do
    ./bootstrap/serica-seed build "$f" --target "$t" -o "$OUT-${BASE}-${t}" > /dev/null 2>&1 || {
      echo "mono 冒烟 FAIL（${BASE} $t 构建）"
      exit 1
    }
  done
  REF=$("$OUT-${BASE}-llvm-ir" 2>/dev/null)
  for t in go c rust; do
    GOT=$("$OUT-${BASE}-${t}" 2>/dev/null)
    if [ "$REF" != "$GOT" ]; then
      echo "mono 冒烟 FAIL（${BASE} $t 与 llvm-ir 输出不一致）"
      exit 1
    fi
  done
done

rm -f "$OUT-"* 2>/dev/null || true
echo "mono 冒烟：PASS（$ok/$total 泛型 check + 端到端四目标对偶）"
