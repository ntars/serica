#!/bin/bash
# 一.5.4 FFI：外部函数声明在四个目标上构建 + 运行 + 比对标准输出。
# 外部函数在四个目标都不生成实际调用（C 需 -l 链接、Go 需 cgo、Rust 需 #[link]、
# LLVM 需 declare），调用点生成 TODO 注释 + 零值占位。
# 用法：bash scripts/acceptance/ffi.sh
set -u
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

total=0
bad=0

# ffi_check <外部名> <结果类型> <期望输出> <参数列表> <调用参数>
ffi_check() {
	local name="$1" rtype="$2" want="$3" params="$4" callargs="$5"
	local src="$tmp/$name.serica"
	local param_text=""
	if [ -n "$params" ]; then
		param_text="，参数为$params"
	fi
	{
		echo "《外部函数测试》"
		echo ""
		echo "外部：${name}${param_text}，结果为〈${rtype}〉。"
		echo ""
		echo "规则："
		if [ -n "$callargs" ]; then
			echo "甲记为${name}【${callargs}】。"
		else
			echo "甲记为${name}【】。"
		fi
		echo "段结束。"
		echo ""
		echo "输出：甲。"
	} > "$src"
	for target in llvm-ir go c rust; do
		total=$((total+1))
		local out="$tmp/bin-$name-$target"
		if ! ./serica build "$src" --target "$target" -o "$out" >"$tmp/log" 2>&1; then
			echo "$name/$target BUILD_FAIL"
			sed -n '1,2p' "$tmp/log"
			bad=$((bad+1)); continue
		fi
		local got
		got=$(timeout 10 "$out" 2>&1)
		if [ "$got" != "$want" ]; then
			echo "$name/$target RUN_FAIL: want=$want got=$got"
			bad=$((bad+1)); continue
		fi
		echo "OK $name/$target"
	done
}

# 1. 整数结果、单参
ffi_check "单参函" "整数" "0" "甲〈整数〉" "42"
# 2. 小数结果、单参
ffi_check "开方函" "小数" "0" "甲〈小数〉" "3.14"
# 3. 整数结果、双参
ffi_check "双参函" "整数" "0" "甲〈整数〉、乙〈整数〉" "1、2"
# 4. 文本结果
ffi_check "取文函" "文本" "" "甲〈文本〉" "「你好」"

echo ""
if [ "$bad" -eq 0 ]; then
	echo "FFI 覆盖 $total/$total 全部通过"
	exit 0
else
	echo "FFI 覆盖 $bad/$total 失败"
	exit 1
fi
