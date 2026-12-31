package lex

import (
	"strings"
	"testing"
)

func TestTokenizeWord(t *testing.T) {
	l := New("甲")
	toks, errs := l.Tokenize()
	if len(errs) != 0 {
		t.Fatalf("中文词应无错: %v", errs)
	}
	if len(toks) == 0 {
		t.Fatal("应有 token")
	}
}

// SC-03：`的` 是唯一需要整体词边界的结构虚词。
// `甲的排序` 必须切成 甲 + 的 + 排序（修复前切出 `的排序` 标识符，
// 解析器字段访问报 E2023/E2024，即待做清单 §2.20 SC-03 的 5 个失败根因）。
// 其余词表词保持既有前缀优先（词表已按最长优先排序，如 `不小于` 先于 `小于`）。
func TestWordBoundaryDe(t *testing.T) {
	cases := []struct {
		src  string
		want []string
	}{
		{"的排序", []string{"的", "排序"}},
		{"甲的排序", []string{"甲", "的", "排序"}},
		{"存储的打开", []string{"存储", "的", "打开"}},
		{"甲的排序的项数", []string{"甲", "的", "排序", "的", "项数"}},
		{"甲的地址的取值", []string{"甲", "的", "地址", "的", "取值"}},
	}
	for _, c := range cases {
		l := New(c.src)
		toks, errs := l.Tokenize()
		if len(errs) != 0 {
			t.Fatalf("%s 应无词法错: %v", c.src, errs)
		}
		if len(toks) != len(c.want)+1 { // +1 = EOF
			t.Fatalf("%s 应切出 %v，实得 %v", c.src, c.want, toks)
		}
		for i, w := range c.want {
			if toks[i].Literal != w {
				t.Fatalf("%s 第 %d 个 token 应为「%s」，实得「%s」（%v）", c.src, i, w, toks[i].Literal, toks)
			}
		}
	}
}

// 既有合写习惯不受影响（词表前缀优先）：这些写法历史上一直按前缀切。
func TestWordPrefixStillWins(t *testing.T) {
	for _, src := range []string{"不小于5", "首项", "甲乙项"} {
		l := New(src)
		_, errs := l.Tokenize()
		if len(errs) != 0 {
			t.Fatalf("%s 应无词法错: %v", src, errs)
		}
	}
}

func TestTokenizeNumber(t *testing.T) {
	l := New("42")
	toks, errs := l.Tokenize()
	if len(errs) != 0 {
		t.Fatalf("数字应无错: %v", errs)
	}
	if len(toks) == 0 {
		t.Fatal("应有 token")
	}
}

func TestTokenizeTextLiteral(t *testing.T) {
	l := New("「你好」")
	toks, errs := l.Tokenize()
	if len(errs) != 0 {
		t.Fatalf("文本字面量应无错: %v", errs)
	}
	found := false
	for _, tk := range toks {
		if strings.Contains(tk.Literal, "你好") {
			found = true
		}
	}
	if !found {
		t.Error("应含文本字面量 token")
	}
}

func TestTokenizeWhitespace(t *testing.T) {
	l := New("甲 乙") // 半角空格应报错
	_, errs := l.Tokenize()
	if len(errs) == 0 {
		t.Error("半角空格应报错")
	}
}

func TestTokenizeComment(t *testing.T) {
	l := New("甲（这是注释）")
	_, errs := l.Tokenize()
	if len(errs) != 0 {
		t.Fatalf("圆括号注释应无错: %v", errs)
	}
	// 未闭合注释应报错
	l2 := New("甲（未闭合")
	if _, errs2 := l2.Tokenize(); len(errs2) == 0 {
		t.Error("未闭合注释应报错")
	}
}

func TestTokenizeBuiltin(t *testing.T) {
	l := New("如果")
	toks, errs := l.Tokenize()
	if len(errs) != 0 {
		t.Fatalf("内置词应无错: %v", errs)
	}
	if len(toks) == 0 {
		t.Fatal("应有 token")
	}
}

func TestWordStats(t *testing.T) {
	total, unique, _ := WordStats()
	if total == 0 {
		t.Error("词表总数应 >0")
	}
	if unique == 0 {
		t.Error("词表唯一数应 >0")
	}
}

func TestSymbolCount(t *testing.T) {
	if SymbolCount() == 0 {
		t.Error("符号数应 >0")
	}
}

func TestTokenTypeString(t *testing.T) {
	// 至少不 panic
	_ = (TokenType(0)).String()
}
