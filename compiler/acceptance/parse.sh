#!/bin/bash
# compiler/parse 层冒烟 acceptance（一.2.1 #3）
# bootstrap 构建 + 四目标对偶
set -e
cd "$(dirname "$0")/../.."

OUT=/tmp/serica-parse-acceptance
TESTFILE=tests/自举/词法.serica

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "parse 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

count=0
for f in compiler/parse/*.serica; do
  BASE=$(basename "$f" .serica)
  count=$((count+1))
  for t in llvm-ir go c rust; do
    ./bootstrap/serica-seed build "$f" --target "$t" -o "$OUT-${BASE}-${t}" > /dev/null 2>&1 || {
      echo "parse 冒烟 FAIL（${BASE} $t 构建）"
      exit 1
    }
  done
  # 四目标运行 stdout 对偶
  REF=$("$OUT-${BASE}-llvm-ir" "$TESTFILE" 2>/dev/null)
  RC_REF=$?
  for t in go c rust; do
    GOT=$("$OUT-${BASE}-${t}" "$TESTFILE" 2>/dev/null)
    RC_GOT=$?
    if [ "$REF" != "$GOT" ] || [ "$RC_REF" != "$RC_GOT" ]; then
      echo "parse 冒烟 FAIL（${BASE} $t 与 llvm-ir 输出不一致）"
      exit 1
    fi
  done
done

echo "parse 冒烟：PASS（$count 个文件 四目标构建 + 对偶）"
rm -f "$OUT-"* 2>/dev/null || true
