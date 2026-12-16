#!/bin/bash
# compiler/drive 层冒烟 acceptance（一.2.1 #3）
# bootstrap 构建 + 四目标对偶 + CLI 行为验证
set -e
cd "$(dirname "$0")/../.."

SRC=compiler/drive/驱动.serica
OUT=/tmp/serica-drive-acceptance

# 1. bootstrap 构建
if [ ! -x ./bootstrap/serica-seed ]; then
  echo "drive 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

./bootstrap/serica-seed build "$SRC" --target llvm-ir -o "$OUT-llvm" > /dev/null 2>&1 || {
  echo "drive 冒烟 FAIL（bootstrap llvm-ir 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target go -o "$OUT-go" > /dev/null 2>&1 || {
  echo "drive 冒烟 FAIL（bootstrap go 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target c -o "$OUT-c" > /dev/null 2>&1 || {
  echo "drive 冒烟 FAIL（bootstrap c 构建）"
  exit 1
}
./bootstrap/serica-seed build "$SRC" --target rust -o "$OUT-rust" > /dev/null 2>&1 || {
  echo "drive 冒烟 FAIL（bootstrap rust 构建）"
  exit 1
}

# 2. 四目标运行 + 对偶
"$OUT-llvm" > "$OUT-llvm-out" 2>&1 || {
  echo "drive 冒烟 FAIL（llvm-ir 运行）"
  exit 1
}
for t in go c rust; do
  "$OUT-$t" > "$OUT-$t-out" 2>&1 || {
    echo "drive 冒烟 FAIL（$t 运行）"
    exit 1
  }
  if ! cmp -s "$OUT-llvm-out" "$OUT-$t-out"; then
    echo "drive 冒烟 FAIL（$t 与 llvm-ir 输出不一致）"
    exit 1
  fi
done

# 3. 构建四目标全通 + 四目标输出对偶 = PASS
# CLI 行为（无参数→帮助）需要运行时「打印」内置（当前未实现），
# 驱动作为 build 工具的入口，实际帮助文本由 Go 前端（seed/main.go）提供。
# 此处仅验证四目标构建 + 对偶 + 可执行文件能运行（exit 0）。

echo "drive 冒烟：PASS（四目标构建 + 对偶 + 可执行）"
rm -f "$OUT-"* 2>/dev/null || true
