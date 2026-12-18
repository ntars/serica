#!/bin/bash
# 四目标一致性：tests/标准库 每个用例 × {llvm-ir,go,c,rust} 构建 + 运行 + 与 .expected 逐字节比对
# 用法：bash scripts/acceptance/four-targets.sh [用例名…]
#       SERICA_CASES_DIR=tests/端到端 bash scripts/acceptance/four-targets.sh
# 退出码：全对 0；任一 BUILD_FAIL / MISMATCH / EXIT_MISMATCH 1；无用例 2
# 可选 $t.exit：该用例期望的进程退出码（缺省 0）。用于「必须报错退出」的反例。
set -u
cd "$(dirname "$0")/../.." || exit 2

[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

dir="${SERICA_CASES_DIR:-tests/标准库}"
cases=("$@")
if [ ${#cases[@]} -eq 0 ]; then
	while IFS= read -r f; do
		cases+=("$(basename "$f" .serica)")
	done < <(ls "$dir"/*.serica 2>/dev/null | sort)
fi
[ ${#cases[@]} -eq 0 ] && { echo "$dir 下没有用例"; exit 2; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

total=0
bad=0
for t in "${cases[@]}"; do
	expfile="$dir/$t.expected"
	if [ ! -f "$expfile" ]; then
		echo "$t/缺少期望文件"; bad=$((bad+1)); continue
	fi
	exp=$(cat "$expfile")
	for target in llvm-ir go c rust; do
		total=$((total+1))
		out="$tmp/$t-$target"
		if ! ./serica build "$dir/$t.serica" --target "$target" -o "$out" >"$tmp/log" 2>&1; then
			echo "$t/$target BUILD_FAIL"
			sed -n '1,3p' "$tmp/log"
			bad=$((bad+1)); continue
		fi
		got=$("$out" 2>"$tmp/$t.stderr")
		rc=$?
		# R-SER-396：若存在 .stderr 期望文件，把 stderr 也并入比对（用于运行时错误用例）。
		if [ -f "$dir/$t.stderr" ]; then
			experr=$(cat "$dir/$t.stderr")
			goterr=$(cat "$tmp/$t.stderr" 2>/dev/null)
			if [ "$goterr" != "$experr" ]; then
				echo "$t/$target STDERR_MISMATCH got=[$goterr] exp=[$experr]"
				bad=$((bad+1)); continue
			fi
		fi
		exprc=0
		[ -f "$dir/$t.exit" ] && exprc=$(cat "$dir/$t.exit")
		if [ "$got" = "$exp" ] && [ "$rc" -eq "$exprc" ]; then
			echo "$t/$target OK [$got]"
		elif [ "$got" != "$exp" ]; then
			echo "$t/$target MISMATCH out=[$got] exp=[$exp]"
			bad=$((bad+1))
		else
			echo "$t/$target EXIT_MISMATCH rc=$rc exp=$exprc"
			bad=$((bad+1))
		fi
	done
done

echo "——"
echo "four-targets：$((total-bad))/$total OK，失败 $bad"
[ "$bad" -eq 0 ] || exit 1