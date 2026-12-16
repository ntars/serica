#!/usr/bin/env python3
"""Serica Playground 后端（一.7.4 #5）。

提供 /api/build 接口：接收 {code, target}，调用 serica CLI 编译+运行，返回 stdout。

用法：
  python3 tools/playground/server.py [--port 8080] [--serica-bin ./serica]

前端：tools/playground/index.html
"""
import http.server
import json
import os
import shutil
import subprocess
import tempfile
import argparse


class Handler(http.server.SimpleHTTPRequestHandler):
    serica_bin = "./serica"

    def do_POST(self):
        if self.path != "/api/build":
            self.send_error(404)
            return
        length = int(self.headers.get("Content-Length", 0))
        body = self.rfile.read(length)
        try:
            req = json.loads(body)
        except json.JSONDecodeError:
            self._json({"error": "invalid JSON"})
            return
        code = req.get("code", "")
        target = req.get("target", "go")
        if target not in ("go", "llvm-ir", "c", "rust"):
            self._json({"error": f"unknown target: {target}"})
            return
        result = self._build_and_run(code, target)
        self._json(result)

    def _build_and_run(self, code, target):
        tmpdir = tempfile.mkdtemp(prefix="serica-pg-")
        try:
            src = os.path.join(tmpdir, "main.serica")
            with open(src, "w", encoding="utf-8") as f:
                f.write(code)
            exe = os.path.join(tmpdir, "main")
            # build
            build = subprocess.run(
                [self.serica_bin, "build", src, "--target", target, "-o", exe],
                capture_output=True, text=True, timeout=60,
            )
            if build.returncode != 0:
                return {"error": build.stderr.strip() or build.stdout.strip()}
            # run
            run = subprocess.run(
                [exe], capture_output=True, text=True, timeout=30,
            )
            out = {"stdout": run.stdout, "exit": run.returncode}
            if run.stderr:
                out["stderr"] = run.stderr
            if run.returncode != 0:
                out["error"] = "runtime error (exit %d)" % run.returncode
            return out
        except subprocess.TimeoutExpired:
            return {"error": "timeout"}
        except Exception as e:
            return {"error": str(e)}
        finally:
            shutil.rmtree(tmpdir, ignore_errors=True)

    def _json(self, obj):
        data = json.dumps(obj, ensure_ascii=False).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()
        self.wfile.write(data)

    def do_OPTIONS(self):
        self.send_response(204)
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Methods", "POST, OPTIONS")
        self.send_header("Access-Control-Allow-Headers", "Content-Type")
        self.end_headers()

    def translate_path(self, path):
        # 从 playground 目录服务静态文件
        return os.path.join(os.path.dirname(__file__), path.lstrip("/"))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, default=8080)
    ap.add_argument("--serica-bin", default="./serica")
    args = ap.parse_args()
    Handler.serica_bin = args.serica_bin
    os.chdir(os.path.dirname(__file__))
    server = http.server.HTTPServer(("0.0.0.0", args.port), Handler)
    print(f"Serica Playground: http://localhost:{args.port}")
    print(f"serica bin: {args.serica_bin}")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass


if __name__ == "__main__":
    main()
