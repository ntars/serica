package main

import (
	"strings"
	"testing"

	"serica/archive/seed/parse"
)

func TestEscapeString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "(空)"},
		{"hi", "hi"},
		{"a\nb", "a\\nb"},
		{"a\tb", "a\\tb"},
	}
	for _, c := range cases {
		if got := escapeString(c.in); got != c.want {
			t.Errorf("escapeString(%q)=%q 期望 %q", c.in, got, c.want)
		}
	}
	// 超长截断
	long := strings.Repeat("甲", 60)
	got := escapeString(long)
	if !strings.HasSuffix(got, "…") {
		t.Errorf("超长应截断加省略号: %.60q", got)
	}
}

func Test类型文本(t *testing.T) {
	if got := 类型文本("整数"); got == "" {
		t.Error("类型文本(整数) 应非空")
	}
}

func Test数导入(t *testing.T) {
	// 无导入
	a := &parse.Article{Name: "t"}
	if got := 数导入(a); got != 0 {
		t.Errorf("无导入应 0，得 %d", got)
	}
	// 有导入（Imports 切片长度）
	a2 := &parse.Article{
		Name: "t",
		Sections: []parse.Section{
			&parse.ImportSection{Name: "数学", Imports: []parse.ImportEntry{{Path: "数学"}}},
		},
	}
	if got := 数导入(a2); got != 1 {
		t.Errorf("1 导入应 1，得 %d", got)
	}
}

func TestExprToString(t *testing.T) {
	if got := exprToString(nil); got != "(空)" {
		t.Errorf("nil 应 (空)，得 %q", got)
	}
	e := &parse.IdentRef{Name: "甲"}
	if got := exprToString(e); got == "" {
		t.Error("exprToString(标识符) 应非空")
	}
	n := &parse.NumberLit{Value: "42"}
	if got := exprToString(n); got != "42" {
		t.Errorf("数字字面量=%q", got)
	}
}
