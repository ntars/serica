#!/usr/bin/env python3
"""规范书拼装脚本（§2.17 H-01）：从 spec/ 汇编成书。"""
import os, sys, glob

SPEC_DIR = "spec"
OUT = "docs/规范书/Serica-1.0.md"

# 章节映射：spec 子目录 → 规范书章
CHAPTERS = [
    ("词法", "spec/语法/词法.md"),
    ("语法", "spec/语法/语法.md"),
    ("类型", "spec/语义/类型检查.md"),
    ("语义", "spec/语义/求值顺序.md"),
    ("IR", "spec/IR/README.md"),
    ("运行时", "spec/语义/运行时.md"),
    ("标准库", "spec/builtins/README.md"),
    ("错误码", "spec/semantics/README.md"),
    ("术语", "spec/README.md"),
]

def main():
    lines = ["# Serica 语言规范书 v1.0", "", "## 目录", ""]
    for i, (title, path) in enumerate(CHAPTERS, 1):
        lines.append(f"{i}. {title}")
    lines.append("")
    for i, (title, path) in enumerate(CHAPTERS, 1):
        lines.append(f"## 第{i}章 {title}")
        lines.append("")
        if os.path.exists(path):
            with open(path) as f:
                content = f.read()
                # 跳过原标题（避免重复）
                content_lines = content.split("\n")
                # 去掉第一行（通常是 # 标题）
                if content_lines and content_lines[0].startswith("#"):
                    content_lines = content_lines[1:]
                lines.append("\n".join(content_lines))
        else:
            lines.append(f"（缺：{path}）")
            print(f"ERROR: 缺 {path}", file=sys.stderr)
            sys.exit(1)
        lines.append("")
    os.makedirs("docs/规范书", exist_ok=True)
    with open(OUT, "w") as f:
        f.write("\n".join(lines))
    n = len(CHAPTERS)
    print(f"规范书拼装完成：{n} 章 → {OUT}")
    sys.exit(0)

if __name__ == "__main__":
    main()
