#!/bin/bash
# 一致性认证运行器（§2.17 H-02）：给定实现二进制，跑全量，报告 PASS/FAIL 与条款覆盖
set -u -o pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${1:-$ROOT/serica}"
[ -x "$BIN" ] || { echo "缺二进制 $BIN"; exit 2; }
MANIFEST="$ROOT/conformance/manifest.json"
[ -f "$MANIFEST" ] || { echo "缺 manifest $MANIFEST"; exit 1; }
python3 "$ROOT/conformance/_run.py" "$BIN" "$MANIFEST" "$ROOT"
exit $?
