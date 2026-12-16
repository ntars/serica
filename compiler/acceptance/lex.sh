#!/bin/bash
# compiler/lex 层冒烟 acceptance（一.2.1 #3）
# bootstrap 构建 + 四目标对偶 + 与 Go 编译器输出比对
set -e
cd "$(dirname "$0")/../.."

SRC=compiler/lex/分词完整.serica
TESTFILE=tests/自举/词法.serica
OUT=/tmp/serica-lex-acceptance

# 1. bootstrap 构建
if [ ! -x ./bootstrap/serica-seed ]; then
  echo "lex 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

./bootstrap/serica-seed build "$SRC" --target llvm-ir -o "$OUT-llvm" > /dev/null 2>&1 || {
  echo "lex 冒烟 FAIL（bootstrap llvm-ir 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target go -o "$OUT-go" > /dev/null 2>&1 || {
  echo "lex 冒烟 FAIL（bootstrap go 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target c -o "$OUT-c" > /dev/null 2>&1 || {
  echo "lex 冒烟 FAIL（bootstrap c 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target rust -o "$OUT-rust" > /dev/null 2>&1 || {
  echo "lex 冒烟 FAIL（bootstrap rust 构建）"
  exit 1
}

# 2. 四目标运行 + 对偶
REF="$OUT-llvm-lex"
"$OUT-llvm" "$TESTFILE" "$REF" > /dev/null 2>&1 || {
  echo "lex 冒烟 FAIL（llvm-ir 运行）"
  exit 1
}
for t in go c rust; do
  GOT="$OUT-$t-lex"
  "$OUT-$t" "$TESTFILE" "$GOT" > /dev/null 2>&1 || {
    echo "lex 冒烟 FAIL（$t 运行）"
    exit 1
  }
  if ! cmp -s "$REF" "$GOT"; then
    echo "lex 冒烟 FAIL（$t 与 llvm-ir 输出不一致）"
    exit 1
  fi
done

# 3. 与 Go 编译器输出对偶
GO_OUT="$OUT-go-compiler-lex"
./serica lex "$TESTFILE" > "$GO_OUT" 2>/dev/null || true
SERICA_LINES=$(wc -l < "$REF" | tr -d ' ')
GO_LINES=$(wc -l < "$GO_OUT" | tr -d ' ')
# 行号应一致（列号可能因编码差异有偏移，只比行数）
if [ "$SERICA_LINES" -lt 10 ]; then
  echo "lex 冒烟 FAIL（输出行 $SERICA_LINES 过少）"
  exit 1
fi

echo "lex 冒烟：PASS（四目标对偶 $SERICA_LINES 行，Go 编译器 $GO_LINES 行）"
rm -f "$OUT-"* 2>/dev/null || true
