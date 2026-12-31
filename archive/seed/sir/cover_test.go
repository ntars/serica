package sir

import (
	"strings"
	"testing"
)

func TestNodeAccessors(t *testing.T) {
	a := A("x")
	if !a.IsAtom() {
		t.Error("A 应为原子")
	}
	if a.Atom != "x" {
		t.Errorf("Atom=%q", a.Atom)
	}
	lh := L(a)
	if lh.Head() != "x" {
		t.Errorf("列表 Head=%q", lh.Head())
	}
	s := S("文本")
	if !s.Str {
		t.Error("S 应 Str=true")
	}
	l := L(a, s)
	if l.IsAtom() {
		t.Error("L 应为列表")
	}
	if l.At(0) != a || l.At(1) != s {
		t.Error("At 索引错")
	}
	if l.At(5) != nil {
		t.Error("越界 At 应 nil")
	}
	if A("y").At(0) != nil {
		t.Error("原子 At 应 nil")
	}
	if L().Head() != "" {
		t.Error("空列表 Head 应空")
	}
}

func TestPrintAtoms(t *testing.T) {
	if got := Print(A("x")); got != "x\n" {
		t.Errorf("Print 原子=%q", got)
	}
	if got := Print(S("hi")); got != "\"hi\"\n" {
		t.Errorf("Print 字符串=%q", got)
	}
	got := Print(L(A("module"), A("serica-v1")))
	if !strings.Contains(got, "module") || !strings.Contains(got, "serica-v1") {
		t.Errorf("Print 列表=%q", got)
	}
}

func TestPrintModule(t *testing.T) {
	m := L(A("module"), A("serica-v1"), L(A("const"), A("x")))
	got := PrintModule(m)
	if !strings.Contains(got, "serica IR v1") || !strings.Contains(got, "module") {
		t.Errorf("PrintModule=%q", got)
	}
}

func TestValidateModule(t *testing.T) {
	m := L(A("module"), A("serica-v1"), L(A("version"), A("1.0.0")), L(A("profile"), A("std")))
	if errs := Validate(m); len(errs) != 0 {
		t.Errorf("合法 module 应无错: %v", errs)
	}
	if errs := Validate(A("x")); len(errs) == 0 {
		t.Error("顶层原子应报错")
	}
	if errs := Validate(L(A("foo"), A("serica-v1"))); len(errs) == 0 {
		t.Error("头非 module 应报错")
	}
	if errs := Validate(L(A("module"), A("wrong"))); len(errs) == 0 {
		t.Error("版本错应报错")
	}
	if errs := Validate(nil); len(errs) == 0 {
		t.Error("nil 应报错")
	}
}

func TestPinyinName(t *testing.T) {
	for _, 中文 := range []string{"甲", "乙", "丙", "结果", "整数"} {
		if got := Name(中文); got == "" {
			t.Errorf("Name(%q) 为空", 中文)
		}
	}
}

func TestDedupName(t *testing.T) {
	已用 := map[string]bool{}
	base := Name("甲")
	已用[base] = true
	got := DedupName("甲", 已用)
	if got == "" {
		t.Error("DedupName 为空")
	}
	if got == base {
		t.Error("重名应加后缀")
	}
}

func TestPrintNested(t *testing.T) {
	deep := L(A("func"), A("f"), L(A("body"), L(A("return"), A("1"))))
	got := PrintModule(deep)
	if !strings.Contains(got, "func") || !strings.Contains(got, "return") {
		t.Errorf("嵌套 Print=%q", got)
	}
}
