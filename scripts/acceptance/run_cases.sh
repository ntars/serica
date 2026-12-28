#!/bin/bash
# G-06 行为门禁最小骨架（待做清单 §2.0）：
# 给定目录的 .serica 用例（有 .expected）→ 四目标构建运行 → 逐字节比对 stdout → 退出码比对 .exit
# 用法：bash scripts/acceptance/run_cases.sh <目录> [目标…]
#   默认目标 llvm-ir go c rust；加 arm64 时非 arm64 宿主记 SKIP:环境边界 不计过
# 退出码：全对 0；任一失败 1；无用例 2
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

dir="${1:-tests/标准库}"; shift || true
targets=("$@")
[ ${#targets[@]} -eq 0 ] && targets=(llvm-ir go c rust)

# arm64 环境边界
host_arch=$(uname -m)
[ ${#targets[@]} -ge 1 ] || true

[ -d "$dir" ] || { echo "目录不存在: ${dir}"; exit 2; }
cases=()
while IFS= read -r f; do
  cases+=("$(basename "$f" .serica)")
done < <(ls "$dir"/*.serica 2>/dev/null | sort)
[ ${#cases[@]} -eq 0 ] && { echo "${dir} 下没有用例"; exit 2; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

total=0; bad=0; skip=0
for t in "${cases[@]}"; do
  expfile="$dir/$t.expected"
  [ -f "$expfile" ] || { echo "$t/缺 .expected（跳过，不计过）"; continue; }
  exp=$(cat "$expfile")
  exitfile="$dir/$t.exit"
  want_exit=0
  [ -f "$exitfile" ] && want_exit=$(cat "$exitfile")
  for target in "${targets[@]}"; do
    # arm64 环境边界
    if [ "$target" = "arm64" ] && [ "$host_arch" != "arm64" ]; then
      skip=$((skip+1)); continue
    fi
    total=$((total+1))
    out="$tmp/$t-$target"
    if ! ./serica build "$dir/$t.serica" --target "$target" -o "$out" >"$tmp/log" 2>&1; then
      echo "$t/$target BUILD_FAIL"
      bad=$((bad+1)); continue
    fi
    got=$("$out" 2>"$tmp/$t.err"); got_rc=$?
    if [ "$got" != "$exp" ]; then
      echo "$t/$target MISMATCH"
      bad=$((bad+1)); continue
    fi
    if [ "$got_rc" != "$want_exit" ]; then
      echo "$t/$target EXIT_MISMATCH got=$got_rc want=$want_exit"
      bad=$((bad+1)); continue
    fi
  done
done
echo "run_cases ${dir}：通过 $((total-bad))/${total}（失败 ${bad}，跳过 ${skip}）"
[ $bad -eq 0 ] && { echo "OK"; exit 0; } || { exit 1; }
