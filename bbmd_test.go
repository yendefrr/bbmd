package bbmd_test

import (
	"strings"
	"testing"

	"github.com/yendefrr/bbmd"
)

func TestInlineFormatting(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"bold", "[b]text[/b]", "**text**"},
		{"italic", "[i]text[/i]", "*text*"},
		{"strike", "[s]text[/s]", "~~text~~"},
		{"underline strips", "[u]text[/u]", "text"},
		{"bold case insensitive", "[B]text[/B]", "**text**"},
		{"nested bold italic", "[b][i]text[/i][/b]", "***text***"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHeadings(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"[h1]Title[/h1]", "# Title"},
		{"[h2]Title[/h2]", "## Title"},
		{"[h3]Title[/h3]", "### Title"},
	}
	for _, tt := range tests {
		got := bbmd.ToMarkdown(tt.in)
		if got != tt.want {
			t.Errorf("ToMarkdown(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLinks(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"url with label", "[url=https://example.com]click[/url]", "[click](https://example.com)"},
		{"url bare", "[url]https://example.com[/url]", "https://example.com"},
		{"img", "[img]https://example.com/img.png[/img]", "![](https://example.com/img.png)"},
		{"mailto", "[url=mailto:a@b.com]email[/url]", "[email](mailto:a@b.com)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain code", "[code]x := 1[/code]", "```\nx := 1\n```"},
		{"code with lang", "[code=go]x := 1[/code]", "```go\nx := 1\n```"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLists(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			"unordered",
			"[list][*]one[*]two[*]three[/list]",
			"- one\n- two\n- three",
		},
		{
			"ordered",
			"[list=1][*]first[*]second[/list]",
			"1. first\n2. second",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestQuotes(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantPart string
	}{
		{"anonymous", "[quote]hello[/quote]", "> hello"},
		{"named", "[quote=Alice]hi[/quote]", "> **Alice:**\n> hi"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if !strings.Contains(got, tt.wantPart) {
				t.Errorf("got %q, want it to contain %q", got, tt.wantPart)
			}
		})
	}
}

func TestTable(t *testing.T) {
	in := "[table][tr][th]A[/th][th]B[/th][/tr][tr][td]1[/td][td]2[/td][/tr][/table]"
	got := bbmd.ToMarkdown(in)

	wantLines := []string{
		"| A | B |",
		"| --- | --- |",
		"| 1 | 2 |",
	}
	for _, line := range wantLines {
		if !strings.Contains(got, line) {
			t.Errorf("output missing %q\nfull output:\n%s", line, got)
		}
	}

	// No blank lines between table rows
	if strings.Contains(got, "|\n\n|") {
		t.Errorf("blank lines between table rows detected:\n%s", got)
	}
}

func TestTableCaseInsensitive(t *testing.T) {
	in := "[TABLE][TR][TD]cell[/TD][/TR][/TABLE]"
	got := bbmd.ToMarkdown(in)
	if !strings.Contains(got, "| cell |") {
		t.Errorf("case insensitive table not handled, got: %s", got)
	}
}

func TestDecorativeTags(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"color", "[color=red]text[/color]", "text"},
		{"size", "[size=12]text[/size]", "text"},
		{"font", "[font=Arial]text[/font]", "text"},
		{"align", "[align=center]text[/align]", "text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBitrixSeparators(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantPart string
	}{
		{
			"between tags single _ is line break",
			"[b]one[/b]_[b]two[/b]",
			"**one**\n**two**",
		},
		{
			"double underscore between text and tag",
			"intro__[b]bold[/b]",
			"intro\n\n**bold**",
		},
		{
			"double underscore after tag before text",
			"[b]bold[/b]__more",
			"**bold**\n\nmore",
		},
		{
			"trailing underscore in cell",
			"[table][tr][td]value_[/td][/tr][/table]",
			"| value |",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bbmd.ToMarkdown(tt.in)
			if !strings.Contains(got, tt.wantPart) {
				t.Errorf("got %q, want it to contain %q", got, tt.wantPart)
			}
		})
	}
}

func TestPlainTextSeparators(t *testing.T) {
	in := "section one)_line two_line three:__paragraph one_paragraph two"
	got := bbmd.ToMarkdown(in)

	wantParts := []string{
		"section one)",
		"line two",
		"line three:",
		"paragraph one",
		"paragraph two",
	}
	for _, part := range wantParts {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in output:\n%s", part, got)
		}
	}
	if strings.Contains(got, "_") {
		t.Errorf("underscore not converted in output:\n%s", got)
	}
}

func TestUnknownTagsStripped(t *testing.T) {
	in := "[unknown]text[/unknown]"
	got := bbmd.ToMarkdown(in)
	if strings.Contains(got, "[unknown]") {
		t.Errorf("unknown tag not stripped, got: %s", got)
	}
	if got != "text" {
		t.Errorf("got %q, want %q", got, "text")
	}
}

func TestMarkdownLinksPreserved(t *testing.T) {
	in := "[link text](https://example.com)"
	got := bbmd.ToMarkdown(in)
	if got != in {
		t.Errorf("Markdown link modified: got %q, want %q", got, in)
	}
}
