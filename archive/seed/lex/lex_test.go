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
