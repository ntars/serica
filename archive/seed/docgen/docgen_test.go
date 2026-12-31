package docgen

import (
	"strings"
	"testing"

	"serica/archive/seed/parse"
)

func TestGenerateNil(t *testing.T) {
	if got := Generate(nil); got != "" {
		t.Errorf("nil 应空，得 %q", got)
	}
}

func TestGenerateArticle(t *testing.T) {
	a := &parse.Article{Name: "测试篇"}
	got := Generate(a)
	if !strings.Contains(got, "# 测试篇") {
		t.Errorf("应含篇名标题: %q", got)
	}
	if !strings.Contains(got, "0 个段") {
		t.Errorf("应含段数: %q", got)
	}
}

func TestGenerateWithSections(t *testing.T) {
	a := &parse.Article{
		Name: "测试篇",
		Sections: []parse.Section{
			&parse.RuleSection{},
			&parse.OutputSection{},
		},
	}
	got := Generate(a)
	if !strings.Contains(got, "2 个段") {
		t.Errorf("应含 2 段: %q", got)
	}
}
