#!/bin/bash
# compiler/names 层冒烟 acceptance（一.2.1 #3）
# bootstrap 构建 + 四目标对偶
set -e
cd "$(dirname "$0")/../.."

OUT=/tmp/serica-names-acceptance
TESTFILE=tests/自举/词法.serica

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "names 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

# 1. 声明解析 四目标
for f in 声明解析; do
  SRC="compiler/names/${f}.serica"
  [ -f "$SRC" ] || { echo "names 冒烟 FAIL（$SRC 不存在）"; exit 1; }
  for t in llvm-ir go c rust; do
    ./bootstrap/serica-seed build "$SRC" --target "$t" -o "$OUT-${f}-${t}" > /dev/null 2>&1 || {
      echo "names 冒烟 FAIL（${f} $t 构建）"
      exit 1
    }
  done
  REF="$OUT-${f}-llvm-ir-out"
  "$OUT-${f}-llvm-ir" "$TESTFILE" "$REF" > /dev/null 2>&1 || {
    echo "names 冒烟 FAIL（${f} llvm-ir 运行）"
    exit 1
  }
  for t in go c rust; do
    GOT="$OUT-${f}-${t}-out"
    "$OUT-${f}-${t}" "$TESTFILE" "$GOT" > /dev/null 2>&1 || {
      echo "names 冒烟 FAIL（${f} $t 运行）"
      exit 1
    }
    if ! cmp -s "$REF" "$GOT"; then
      echo "names 冒烟 FAIL（${f} $t 与 llvm-ir 输出不一致）"
      exit 1
    fi
  done
done

# 2. 词流 四目标
SRC="compiler/names/词流.serica"
for t in llvm-ir go c rust; do
  ./bootstrap/serica-seed build "$SRC" --target "$t" -o "$OUT-flow-${t}" > /dev/null 2>&1 || {
    echo "names 冒烟 FAIL（词流 $t 构建）"
    exit 1
  }
done
REF="$OUT-flow-llvm-ir-out"
"$OUT-flow-llvm-ir" "$TESTFILE" "$REF" > /dev/null 2>&1 || {
  echo "names 冒烟 FAIL（词流 llvm-ir 运行）"
  exit 1
}
for t in go c rust; do
  GOT="$OUT-flow-${t}-out"
  "$OUT-flow-${t}" "$TESTFILE" "$GOT" > /dev/null 2>&1 || {
    echo "names 冒烟 FAIL（词流 $t 运行）"
    exit 1
  }
  if ! cmp -s "$REF" "$GOT"; then
    echo "names 冒烟 FAIL（词流 $t 与 llvm-ir 输出不一致）"
    exit 1
  fi
done

echo "names 冒烟：PASS（声明解析 + 词流 四目标对偶）"
rm -f "$OUT-"* 2>/dev/null || true
