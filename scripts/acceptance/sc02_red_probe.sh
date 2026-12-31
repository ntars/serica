#!/bin/bash
# SC-02 红探针（待做清单 §2.20 SC-02 ④）：
#   探针 A：把旧配方 `$(BIN) build compiler/bootstrap/引导器.serica --target arm64 -o $(BIN)`
#           直写目标写回 Makefile 副本 → 临时 BIN 被 81,920 字节空壳覆盖 → sc02_gate 必须 FAIL。
#   探针 B：把 build 的生成行换成产空壳到 $(BIN).new → make build 必须 exit 1，且旧 BIN
#           sha256 不变、$(BIN).new 被清理（冒烟失败保留旧二进制）。
#   探针 C（对照）：当前真实 Makefile 以临时 BIN 构建 → 冒烟通过、sc02_gate PASS。
# 不触碰真实 ./serica（全部用临时目录与临时 BIN）；探针期望全部成立时 exit 0。
#
# 2026-12-31 实测（bash scripts/acceptance/sc02_red_probe.sh → rc=0）：
#   探针 A：旧配方直写 $(BIN) → make rc=0，产物 81,920 字节；sc02_gate rc=1
#           （version rc=137 无输出、build 失败、冒烟产物未生成）
#   探针 B：产空壳到 $(BIN).new → make rc=2；旧 BIN sha256 前后一致=yes；
#           旧 BIN version rc=0 输出「1.0.0」；残留 .new=no
#   探针 C：当前 Makefile 构建到临时 BIN → make rc=0；大小 12,396,626 字节；
#           sc02_gate rc=0（version 1.0.0、编译示例成功、运行输出 1/7/6）
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica"; exit 2; }

tmp=$(mktemp -d /tmp/serica-sc02-red.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
fail=0

echo "== 探针 A：旧配方直写 \$(BIN) → 空壳覆盖 → sc02_gate 必须红 =="
cp ./serica "$tmp/serica_direct"
python3 - "$tmp/Makefile.direct" <<'PY'
import re, sys
src = open('Makefile', encoding='utf-8').read()
m = re.search(r'(?ms)^build:\n.*?(?=^(?:#|[A-Za-z0-9_.-]+:))', src)
assert m, 'Makefile 中找不到 build 配方'
old = 'build:\n\t@$(BIN) build compiler/bootstrap/引导器.serica --target arm64 -o $(BIN)\n\n'
open(sys.argv[1], 'w', encoding='utf-8').write(src[:m.start()] + old + src[m.end():])
PY
make -f "$tmp/Makefile.direct" BIN="$tmp/serica_direct" build > "$tmp/probeA_make.log" 2>&1
arc=$?
asize=$(wc -c < "$tmp/serica_direct" | tr -d ' ')
SC02_BIN="$tmp/serica_direct" bash scripts/acceptance/sc02_gate.sh > "$tmp/probeA_gate.log" 2>&1
agrc=$?
echo "  旧配方 make rc=${arc}，产物大小=${asize} 字节；sc02_gate rc=${agrc}"
sed 's/^/    /' "$tmp/probeA_gate.log"
if [ "$asize" -eq 81920 ] && [ "$agrc" -ne 0 ]; then
  echo "  [红探针 A 符合预期] 直接写 \$(BIN) 的空壳被 sc02_gate 打红"
else
  echo "  [红探针 A 不符合预期] 期望产物 81920 字节且 sc02_gate 非 0，实得 size=$asize gate_rc=$agrc"
  fail=1
fi

echo "== 探针 B：生成空壳到 \$(BIN).new → make build 必须 exit 1 且旧 BIN 不变 =="
cp ./serica "$tmp/serica_protected"
old_hash=$(shasum -a 256 "$tmp/serica_protected" | awk '{print $1}')
python3 - "$tmp/Makefile.badnew" <<'PY'
import sys
src = open('Makefile', encoding='utf-8').read()
old = '\t@$(GO) build -o $(NEW) ./archive/seed\n'
new = '\t@$(BIN) build compiler/bootstrap/引导器.serica --target arm64 -o $(NEW)\n'
assert old in src, 'Makefile build 生成行已变化，红探针需同步'
open(sys.argv[1], 'w', encoding='utf-8').write(src.replace(old, new, 1))
PY
make -f "$tmp/Makefile.badnew" BIN="$tmp/serica_protected" build > "$tmp/probeB_make.log" 2>&1
brc=$?
new_hash=$(shasum -a 256 "$tmp/serica_protected" | awk '{print $1}')
bver=$("$tmp/serica_protected" version 2>&1); bvrc=$?
leftover=no; [ -e "$tmp/serica_protected.new" ] && leftover=yes
echo "  make rc=${brc}；旧 BIN sha256 前后一致=$([ "$old_hash" = "$new_hash" ] && echo yes || echo no)；旧 BIN version rc=${bvrc} 输出「${bver}」；残留 .new=${leftover}"
sed 's/^/    /' "$tmp/probeB_make.log" | head -8
if [ "$brc" -ne 0 ] && [ "$old_hash" = "$new_hash" ] && [ "$bvrc" -eq 0 ] && [ "$bver" = "1.0.0" ] && [ "$leftover" = "no" ]; then
  echo "  [红探针 B 符合预期] 冒烟失败保留旧二进制并 exit 1"
else
  echo "  [红探针 B 不符合预期] 期望 make 非 0、旧 BIN 不变且无残留 .new"
  fail=1
fi

echo "== 探针 C（对照）：当前 Makefile 安全构建到临时 BIN → 冒烟通过 =="
make BIN="$tmp/serica_safe" build > "$tmp/probeC_make.log" 2>&1
crc=$?
SC02_BIN="$tmp/serica_safe" bash scripts/acceptance/sc02_gate.sh > "$tmp/probeC_gate.log" 2>&1
cgrc=$?
csize=$(wc -c < "$tmp/serica_safe" 2>/dev/null | tr -d ' ')
echo "  make rc=${crc}；临时 BIN 大小=${csize} 字节；sc02_gate rc=${cgrc}"
tail -4 "$tmp/probeC_make.log" | sed 's/^/    /'
sed 's/^/    /' "$tmp/probeC_gate.log"
if [ "$crc" -eq 0 ] && [ "$cgrc" -eq 0 ]; then
  echo "  [对照 C 符合预期] 安全配方产出可用编译器且冒烟通过"
else
  echo "  [对照 C 不符合预期] 期望 make=0 且 sc02_gate=0，实得 make=$crc gate=$cgrc"
  fail=1
fi

echo ""
if [ "$fail" -eq 0 ]; then
  echo "sc02_red_probe: PASS（红探针 A/B 真打红，安全对照 C 通过）"
  exit 0
fi
echo "sc02_red_probe: FAIL"
exit 1
