package dap

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

// 帧 构造一个 Content-Length 帧。
func 帧(body string) string {
	return "Content-Length: " + itoa(len(body)) + "\r\n\r\n" + body
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestRunEOF(t *testing.T) {
	// 空 Content-Length → 读一条返回 nil → Run 正常退出
	in := 帧("")
	var out bytes.Buffer
	err := Run(bufio.NewReader(strings.NewReader(in)), bufio.NewWriter(&out))
	if err != nil {
		t.Fatalf("空帧应正常退出，err=%v", err)
	}
}

func TestRunInitialize(t *testing.T) {
	// initialize 请求 → 应回 initialized 事件 + initialize 响应
	req := `{"seq":1,"type":"request","command":"initialize","body":{}}`
	in := 帧(req) + 帧("") // 处理后空帧退出
	var out bytes.Buffer
	err := Run(bufio.NewReader(strings.NewReader(in)), bufio.NewWriter(&out))
	if err != nil {
		t.Fatalf("initialize 后应正常退出，err=%v", err)
	}
	got := out.String()
	if !strings.Contains(got, "Content-Length") {
		t.Error("应有 DAP 响应帧")
	}
	if !strings.Contains(got, "initialize") && !strings.Contains(got, "initialized") {
		t.Errorf("应含 initialize 响应: %.120q", got)
	}
}

func TestRunSetBreakpoints(t *testing.T) {
	// 先 initialize，再 setBreakpoints（带 source+lines）
	req1 := `{"seq":1,"type":"request","command":"initialize","body":{}}`
	req2 := `{"seq":2,"type":"request","command":"setBreakpoints","body":{"source":{"path":"/tmp/a.serica"},"lines":[3,7]}}`
	in := 帧(req1) + 帧(req2) + 帧("")
	var out bytes.Buffer
	err := Run(bufio.NewReader(strings.NewReader(in)), bufio.NewWriter(&out))
	if err != nil {
		t.Fatalf("setBreakpoints 后应正常退出，err=%v", err)
	}
	got := out.String()
	if !strings.Contains(got, "setBreakpoints") {
		t.Errorf("应含 setBreakpoints 响应: %.160q", got)
	}
}
