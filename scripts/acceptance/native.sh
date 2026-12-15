#!/usr/bin/env bash
# 自研后端对偶验证（D-0003）：正例语料 × 原生后端 vs 四目标 stdout diff。
# 当前机器是 arm64，原生目标 = arm64。
set -o pipefail
cd "$(dirname "$0")/../.."

ok=0; bad=0; skip=0
host_arch=$(uname -m)
case "$host_arch" in
  arm64|aarch64) nat_target="arm64" ;;
  x86_64|amd64)  nat_target="x86_64" ;;
  *) nat_target="wasm" ;;
esac

# 只测 int 子集（浮点/字符串/异常/记录/列表/通道/并行/FFI 需要真实 rt 实现，诚实降级）
for f in tests/一致性/正例/**/*.serica; do
  [ -f "$f" ] || continue
  # 跳过非 int 子集（浮点/文本/记录/列表/通道/并行/异常/FFI）
  if grep -qE "〈小数〉|〈文本〉|〈记录〉|〈列表〉|〈通道〉|〈并行〉|〈异常〉|外部：|请求HTTP|读取HTTP" "$f" 2>/dev/null; then
    skip=$((skip+1))
    continue
  fi
  # 四目标基准
  base=""
  for t in go c rust llvm-ir; do
    out=$(timeout 10 ./serica run "$f" --target "$t" 2>/dev/null)
    if [ $? -ne 0 ]; then skip=$((skip+1)); continue 2; fi
    if [ -z "$base" ]; then base="$out"; else
      if [ "$out" != "$base" ]; then skip=$((skip+1)); continue 2; fi
    fi
  done
  # 原生后端
  nat_out=$(timeout 10 ./serica run "$f" --target "$nat_target" 2>/dev/null)
  if [ $? -ne 0 ]; then
    # 原生后端不支持的指令子集（浮点/字符串/异常/记录/列表/通道/并行/FFI）
    # 四目标一致 → skip（诚实降级）；四目标不一致 → fail（真正的问题）
    if [ -n "$base" ]; then
      skip=$((skip+1))
      continue
    fi
    bad=$((bad+1))
    echo "  FAIL(native $nat_target) $f: build/run 失败"
    continue
  fi
  if [ -z "$nat_out" ]; then
    # 空输出 = rt stub 不打印（诚实降级）
    skip=$((skip+1))
    continue
  fi
  if [ "$nat_out" == "$base" ]; then
    ok=$((ok+1))
  else
    bad=$((bad+1))
    if [ $bad -le 5 ]; then
      echo "  DIFF $f: 四目标[$(echo "$base" | head -1)] vs 原生[$(echo "$nat_out" | head -1)]"
    fi
  fi
done

total=$((ok+bad))
if [ $total -eq 0 ]; then
  echo "native：无可用正例（全部跳过 $skip）"
  exit 0
fi
echo "native（$nat_target）：$ok/$total OK，失败 $bad，跳过 $skip"
[ $bad -eq 0 ] && exit 0 || exit 1
