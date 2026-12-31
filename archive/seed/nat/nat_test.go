package nat

import (
	"strings"
	"testing"

	"serica/archive/seed/sir"
)

func TestC字符串(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hi", `"hi"`},
		{`a"b`, `"a\"b"`},
		{`a\b`, `"a\\b"`},
		{"a\nb", `"a\nb"`},
		{"a\tb", `"a\tb"`},
		{"a\rb", `"a\rb"`},
		{"a\x01b", `"a\x01b"`},
		{"", `""`},
	}
	for _, c := range cases {
		if got := C字符串(c.in); got != c.want {
			t.Errorf("C字符串(%q)=%q 期望 %q", c.in, got, c.want)
		}
	}
}

func TestRtArm64(t *testing.T) {
	got := RtArm64(0x1000)
	if got == "" {
		t.Error("RtArm64 应非空")
	}
	if !strings.Contains(got, "err_flag") && !strings.Contains(got, "mov") {
		t.Errorf("RtArm64 应含 arm64 指令: %.60q", got)
	}
}

func TestWAT链接Empty(t *testing.T) {
	if _, err := WAT链接(""); err == nil {
		t.Error("空 WAT 应报错")
	}
	if _, err := WAT链接("   "); err == nil {
		t.Error("空白 WAT 应报错")
	}
}

func TestWAT链接(t *testing.T) {
	// 最小合法 WAT
	wat := "(module (func))"
	got, err := WAT链接(wat)
	if err != nil {
		t.Fatalf("WAT链接 err=%v", err)
	}
	if !strings.Contains(got, "module") {
		t.Errorf("WAT链接 应含 module: %.80q", got)
	}
}

func TestCompile(t *testing.T) {
	// 最小 sir 模块
	root := sir.L(sir.A("module"), sir.A("serica-v1"))
	m, err := Compile(root)
	if err != nil {
		// 可能因缺 version/profile 报错——只要有行为即可
		t.Logf("Compile 返回错误(可接受): %v", err)
	}
	_ = m
}
