#!/bin/bash
# SC-02 二进制守卫断言（可被 selfcontained.sh 与 sc02_red_probe.sh 复用）。
# 验证指定 BIN（默认 ./serica）不是 81,920 字节空壳，且真能 version + 编译运行示例。
# 用法：bash scripts/acceptance/sc02_gate.sh
#       SC02_BIN=/tmp/x bash scripts/acceptance/sc02_gate.sh
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2

BIN="${SC02_BIN:-./serica}"
fail=0
ok() { echo "  OK: $*"; }
bad() { echo "  FAIL: $*"; fail=1; }

if [ ! -x "$BIN" ]; then
  echo "sc02_gate: FAIL（$BIN 不存在或不可执行）"
  exit 1
fi

bytes=$(wc -c < "$BIN" | tr -d ' ')
if [ "$bytes" -gt 100000 ]; then
  ok "$BIN 大小 ${bytes} 字节（非 81,920 空壳）"
else
  bad "$BIN 大小 ${bytes} 字节（疑为空壳；SC-02 实测空壳为 81,920 字节）"
fi

ver=$("$BIN" version 2>&1); vrc=$?
if [ "$vrc" -eq 0 ] && [ "$ver" = "1.0.0" ]; then
  ok "$BIN version → 1.0.0"
else
  bad "$BIN version 失败：rc=${vrc} 输出「${ver}」（期望 rc=0 输出 1.0.0）"
fi

tmpbin=$(mktemp /tmp/sc02-gate-build.XXXXXX)
rm -f "$tmpbin"
tmplog=$(mktemp /tmp/sc02-gate-build.log.XXXXXX)
if "$BIN" build examples/位运算示例.serica --target go -o "$tmpbin" >"$tmplog" 2>&1; then
  ok "$BIN compiles examples/位运算示例.serica --target go"
else
  bad "$BIN build examples/位运算示例.serica --target go 失败"
  tail -10 "$tmplog" | sed 's/^/    /'
fi

if [ -x "$tmpbin" ]; then
  out=$("$tmpbin" 2>/dev/null); rrc=$?
  got=$(printf '%s' "$out" | tr '\n' ' ' | sed 's/ *$//')
  if [ "$rrc" -eq 0 ] && [ "$got" = "1 7 6" ]; then
    ok "冒烟产物运行输出 1/7/6（rc=0）"
  else
    bad "冒烟产物运行失败：rc=${rrc} 输出「${got}」（期望 rc=0 输出 1 7 6）"
  fi
else
  bad "冒烟产物未生成：$tmpbin"
fi
rm -f "$tmpbin" "$tmplog"

if [ "$fail" -eq 0 ]; then
  echo "sc02_gate: PASS（$BIN 可用且非空壳）"
  exit 0
fi
echo "sc02_gate: FAIL（$BIN 未通过 SC-02 守卫）"
exit 1
