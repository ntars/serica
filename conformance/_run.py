#!/usr/bin/env python3
import json, subprocess, os, sys
bin_path, manifest_path, root = sys.argv[1], sys.argv[2], sys.argv[3]
m = json.load(open(manifest_path))
cases = m["cases"]
total = len(cases)
pass_n = 0
fail_n = 0
clauses = set()
for c in cases:
    name = c["name"]
    clause = c["clause"]
    clauses.add(clause)
    src = os.path.join(root, "conformance", name + ".serica")
    exp = os.path.join(root, "conformance", c["expect"])
    if not os.path.exists(src):
        fail_n += 1
        print(f"  {name}: 缺源文件 FAIL")
        continue
    try:
        r = subprocess.run([bin_path, "run", src], capture_output=True, text=True, timeout=10)
        out = r.stdout.strip()
    except Exception as e:
        fail_n += 1
        print(f"  {name}: 异常 FAIL ({e})")
        continue
    with open(exp) as f:
        expected = f.read().strip()
    if out == expected:
        pass_n += 1
        print(f"  {name}: PASS ({clause})")
    else:
        fail_n += 1
        print(f"  {name}: FAIL (期望「{expected}」实得「{out}」)")
print(f"conformance：{pass_n}/{total} 通过，{fail_n} 失败，条款覆盖 {len(clauses)} 条")
sys.exit(0 if fail_n == 0 else 1)
