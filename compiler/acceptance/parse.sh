#!/bin/bash
# compiler/parse 层冒烟 acceptance（一.2.1 #3）
# bootstrap 构建 + 四目标对偶 + 段序列对偶
set -e
cd "$(dirname "$0")/../.."

SRC=compiler/parse/段解析AST2.serica
TESTFILE=tests/自举/词法.serica
OUT=/tmp/serica-parse-acceptance

# 1. bootstrap 构建
if [ ! -x ./bootstrap/serica-seed ]; then
  echo "parse 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

./bootstrap/serica-seed build "$SRC" --target llvm-ir -o "$OUT-llvm" > /dev/null 2>&1 || {
  echo "parse 冒烟 FAIL（bootstrap llvm-ir 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target go -o "$OUT-go" > /dev/null 2>&1 || {
  echo "parse 冒烟 FAIL（bootstrap go 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target c -o "$OUT-c" > /dev/null 2>&1 || {
  echo "parse 冒烟 FAIL（bootstrap c 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target rust -o "$OUT-rust" > /dev/null 2>&1 || {
  echo "parse 冒烟 FAIL（bootstrap rust 构建）"
  exit 1
}

# 2. 四目标运行 + 对偶
REF="$OUT-llvm-parse"
"$OUT-llvm" "$TESTFILE" "$REF" > /dev/null 2>&1 || {
  echo "parse 冒烟 FAIL（llvm-ir 运行）"
  exit 1
}
for t in go c rust; do
  GOT="$OUT-$t-parse"
  "$OUT-$t" "$TESTFILE" "$GOT" > /dev/null 2>&1 || {
    echo "parse 冒烟 FAIL（$t 运行）"
    exit 1
  }
  if ! cmp -s "$REF" "$GOT"; then
    echo "parse 冒烟 FAIL（$t 与 llvm-ir 输出不一致）"
    exit 1
  fi
done

# 3. 结果对偶：bootstrap 运行 stdout 的最后一行数字
SELF_RESULT=$(./bootstrap/serica-seed run "$SRC" "$TESTFILE" 2>/dev/null | tail -1 | grep -o '[0-9]\+' | tail -1)
[ -z "$SELF_RESULT" ] && SELF_RESULT=0
if [ "$SELF_RESULT" -lt 1 ] 2>/dev/null; then
  echo "parse 冒烟 FAIL（结果过少）"
  exit 1
fi

echo "parse 冒烟：PASS（四目标对偶）"
rm -f "$OUT-"* 2>/dev/null || true
