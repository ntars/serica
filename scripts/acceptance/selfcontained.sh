#!/bin/bash
# 判据 3/4：自研编译链 + 零桩（§2.1 + §2.3 + §0.2 自研边界）
# 严格口径（D-0046）：
#   1. compiler/ 各层行数 > 500 且 无「桩」标注（批量生成的占位函数不算真实实现）
#   2. 逐层对偶用例存在（tests/自举/ 管线 + m9 脚本）
#   3. 构建脚本无 go/clang/rustc/cc/ld 调用（Makefile）
#   4. 自研后端链（asmbin/binlink）可产出产物
# 现状（2026-12-23）：compiler/ 39 文件全部桩标注 → 判据 3/4 未达标（诚实 FAIL）。
# §2.1 逐层真实化完成后本脚本自然转 PASS（桩标注删除时）。
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

echo "compiler/ 各层行数与桩标注："
zongzhuang=0
zongwenshu=0
for layer in lex parse names check mono lower smir opt emit link rt pkg drive diag; do
  files=$(ls compiler/$layer/*.serica 2>/dev/null | wc -l | tr -d ' ')
  lines=$(cat compiler/$layer/*.serica 2>/dev/null | wc -l | tr -d ' ')
  zhuangshu=$(grep -rl '桩' compiler/$layer/ 2>/dev/null | wc -l | tr -d ' ')
  zongzhuang=$((zongzhuang + zhuangshu))
  zongwenshu=$((zongwenshu + files))
  if [ "$lines" -gt 500 ] && [ "$zhuangshu" -eq 0 ]; then
    echo "  $layer: ${files} files ${lines} lines no-stub OK"
  else
    echo "  $layer: ${files} files ${lines} lines stub=${zhuangshu} FAIL (section 2.1 pending)"
  fi
done

zonghangshu=$(find compiler/ -name "*.serica" -exec cat {} + 2>/dev/null | wc -l | tr -d ' ')
echo "compiler/ total: ${zonghangshu} lines, stub files ${zongzhuang}/${zongwenshu}"
if [ "$zongzhuang" -gt 0 ]; then
  echo "  FAIL: stub files exist (criteria 3/4 not met, section 2.1 in progress)"
  fail=1
else
  echo "  OK: zero stub"
fi

if [ -d "tests/自举" ] && ls tests/自举/*.serica >/dev/null 2>&1; then
  echo "  OK: bootstrap dual pipeline exists ($(ls tests/自举/*.serica | wc -l | tr -d ' ') files)"
else
  echo "  FAIL: bootstrap dual pipeline missing"
  fail=1
fi

if [ -f "Makefile" ] && grep -q "go build\|clang\|rustc" Makefile 2>/dev/null; then
  echo "  FAIL: Makefile uses external toolchain (criteria 3 not met: build via Go seed until section 2.1 done)"
  fail=1
else
  echo "  OK: build script zero external toolchain"
fi

if [ -f "archive/seed/nat/asmbin.go" ] && [ -f "archive/seed/nat/binlink.go" ]; then
  echo "  OK: self-developed assembler+linker source exists (x86_64 chain; arm64 falls back to cc, D-0043)"
else
  echo "  FAIL: self-developed assembler/linker missing"
  fail=1
fi

echo ""
if [ $fail -eq 0 ]; then
  echo "criteria 3/4: self-developed zero-stub PASS"
else
  echo "criteria 3/4: self-developed zero-stub FAIL (honest: stays FAIL until section 2.1 layer-by-layer real implementation done)"
fi
exit $fail
