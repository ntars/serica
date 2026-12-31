#!/bin/bash
# Serica 安装脚本（§2.16 V-02 通道）
set -u -o pipefail
CH="stable"
PREFIX="${HOME}/.serica"
while [ $# -gt 0 ]; do
  case "$1" in
    --通道) CH="$2"; shift 2 ;;
    --通道=*) CH="${1#*=}"; shift ;;
    --前缀) PREFIX="$2"; shift 2 ;;
    --前缀=*) PREFIX="${1#*=}"; shift ;;
    *) shift ;;
  esac
done
case "$CH" in
  stable|beta|rc|alpha) ;;
  *) echo "invalid channel: $CH (need stable/beta/rc/alpha)" >&2; exit 2 ;;
esac
MANIFEST="$(cd "$(dirname "$0")/.." && pwd)/packaging/channels/manifest.json"
[ -f "$MANIFEST" ] || { echo "缺 manifest: $MANIFEST" >&2; exit 1; }
VER=$(python3 -c "import json;print(json.load(open('$MANIFEST'))['channels']['$CH']['latest'])")
mkdir -p "$PREFIX/bin"
echo "serica $VER ($CH) 安装到 $PREFIX/bin"
echo "（实际下载与签名校验待 Release 产物入库后启用）"
exit 0
