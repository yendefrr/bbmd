// This package converts BBCode to Markdown.
package bbmd

import (
	"fmt"
	"regexp"
	"strings"
)

type rule struct {
	re   *regexp.Regexp
	repl string
}

var inlineRules []rule

func init() {
	pairs := []struct{ pattern, repl string }{
		{`(?is)\[b\](.*?)\[/b\]`, `**$1**`},
		{`(?is)\[i\](.*?)\[/i\]`, `*${1}*`},
		{`(?is)\[u\](.*?)\[/u\]`, `${1}`},
		{`(?is)\[s\](.*?)\[/s\]`, `~~$1~~`},

		{`(?is)\[h1\](.*?)\[/h1\]`, "# $1"},
		{`(?is)\[h2\](.*?)\[/h2\]`, "## $1"},
		{`(?is)\[h3\](.*?)\[/h3\]`, "### $1"},

		{`(?is)\[url=(.*?)\](.*?)\[/url\]`, `[$2]($1)`},
		{`(?is)\[url\](.*?)\[/url\]`, `$1`},

		{`(?is)\[img\](.*?)\[/img\]`, `![]($1)`},

		{`(?is)\[code=(.*?)\](.*?)\[/code\]`, "```$1\n$2\n```"},
		{`(?is)\[code\](.*?)\[/code\]`, "```\n$1\n```"},

		{`(?is)\[color=[^\]]*\](.*?)\[/color\]`, `$1`},
		{`(?is)\[size=[^\]]*\](.*?)\[/size\]`, `$1`},
		{`(?is)\[font=[^\]]*\](.*?)\[/font\]`, `$1`},
		{`(?is)\[align=[^\]]*\](.*?)\[/align\]`, `$1`},
	}

	for _, p := range pairs {
		inlineRules = append(inlineRules, rule{
			re:   regexp.MustCompile(p.pattern),
			repl: p.repl,
		})
	}
}

var (
	quoteNamedRe = regexp.MustCompile(`(?is)\[quote=([^\]]*)\](.*?)\[/quote\]`)
	quoteAnonRe  = regexp.MustCompile(`(?is)\[quote\](.*?)\[/quote\]`)

	bitrixMidRe    = regexp.MustCompile(`\]_+\[`)
	bitrixAfterRe  = regexp.MustCompile(`\](_+)([^\[])`)
	bitrixBeforeRe = regexp.MustCompile(`([^\]])(_+)\[`)

	unknownTagRe = regexp.MustCompile(`\[/?[a-zA-Z][a-zA-Z0-9]*(?:=[^\]]*)?\]`)
	mdLinkRe     = regexp.MustCompile(`\[[^\]]+\]\([^)]*\)`)
)

func nlSep(underscores string) string {
	if len(underscores) > 1 {
		return "\n\n"
	}
	return "\n"
}

func expandBitrixSeps(s string) string {
	s = bitrixMidRe.ReplaceAllStringFunc(s, func(m string) string {
		return "]" + nlSep(m[1:len(m)-1]) + "["
	})
	s = bitrixAfterRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := bitrixAfterRe.FindStringSubmatch(m)
		return "]" + nlSep(sub[1]) + sub[2]
	})
	s = bitrixBeforeRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := bitrixBeforeRe.FindStringSubmatch(m)
		return sub[1] + nlSep(sub[2]) + "["
	})
	return s
}

func prefixLines(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = prefix + l
	}
	return strings.Join(lines, "\n")
}

func convertQuotes(s string) string {
	s = quoteNamedRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := quoteNamedRe.FindStringSubmatch(m)
		name := strings.TrimSpace(sub[1])
		body := strings.TrimSpace(sub[2])
		return "\n\n> **" + name + ":**\n" + prefixLines(body, "> ") + "\n\n"
	})
	s = quoteAnonRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := quoteAnonRe.FindStringSubmatch(m)
		body := strings.TrimSpace(sub[1])
		return "\n\n" + prefixLines(body, "> ") + "\n\n"
	})
	return s
}

func convertLists(s string) string {
	listRe := regexp.MustCompile(`(?is)\[list(=\d+)?\](.*?)\[/list\]`)

	return listRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := listRe.FindStringSubmatch(m)
		ordered := sub[1] != ""
		parts := regexp.MustCompile(`(?i)\[\*\]`).Split(sub[2], -1)
		var sb strings.Builder
		n := 0
		for _, part := range parts[1:] {
			text := strings.TrimSpace(part)
			if text == "" {
				continue
			}
			n++
			if ordered {
				fmt.Fprintf(&sb, "%d. %s\n", n, text)
			} else {
				fmt.Fprintf(&sb, "- %s\n", text)
			}
		}
		return sb.String()
	})
}

func convertTables(s string) string {
	tableRe := regexp.MustCompile(`(?is)\[table[^\]]*\](.*?)\[/table\]`)
	rowRe := regexp.MustCompile(`(?is)\[tr[^\]]*\](.*?)\[/tr\]`)
	thRe := regexp.MustCompile(`(?is)\[th[^\]]*\](.*?)\[/th\]`)
	tdRe := regexp.MustCompile(`(?is)\[td[^\]]*\](.*?)\[/td\]`)

	return tableRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := tableRe.FindStringSubmatch(m)
		rows := rowRe.FindAllStringSubmatch(sub[1], -1)
		if len(rows) == 0 {
			return m
		}

		var lines []string
		for i, row := range rows {
			cells := thRe.FindAllStringSubmatch(row[1], -1)
			if len(cells) == 0 {
				cells = tdRe.FindAllStringSubmatch(row[1], -1)
			}
			if len(cells) == 0 {
				continue
			}
			parts := make([]string, len(cells))
			for j, c := range cells {
				parts[j] = strings.Trim(strings.TrimSpace(c[1]), "_")
			}
			lines = append(lines, "| "+strings.Join(parts, " | ")+" |")
			if i == 0 {
				seps := make([]string, len(cells))
				for j := range seps {
					seps[j] = "---"
				}
				lines = append(lines, "| "+strings.Join(seps, " | ")+" |")
			}
		}
		if len(lines) == 0 {
			return m
		}
		return "\n\n" + strings.Join(lines, "\n") + "\n\n"
	})
}

// Converts BBCode to Markdown.
func ToMarkdown(s string) string {
	s = expandBitrixSeps(s)
	s = convertLists(s)
	s = convertQuotes(s)

	for _, r := range inlineRules {
		s = r.re.ReplaceAllString(s, r.repl)
	}

	var mdLinks []string
	s = mdLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		i := len(mdLinks)
		mdLinks = append(mdLinks, m)
		return fmt.Sprintf("\x00LINK%d\x00", i)
	})

	fenceRe := regexp.MustCompile("(?s)```[^\n]*\n.*?\n```")
	var fenced []string
	s = fenceRe.ReplaceAllStringFunc(s, func(m string) string {
		i := len(fenced)
		fenced = append(fenced, m)
		return fmt.Sprintf("\x00FENCE%d\x00", i)
	})

	s = regexp.MustCompile(`_{2,}`).ReplaceAllString(s, "\n\n")
	s = regexp.MustCompile(`_`).ReplaceAllString(s, "\n")

	for i, block := range fenced {
		s = strings.ReplaceAll(s, fmt.Sprintf("\x00FENCE%d\x00", i), block)
	}

	s = convertTables(s)

	s = unknownTagRe.ReplaceAllString(s, "")

	for i, link := range mdLinks {
		s = strings.ReplaceAll(s, fmt.Sprintf("\x00LINK%d\x00", i), link)
	}

	s = regexp.MustCompile(`\n{3,}`).ReplaceAllString(s, "\n\n")

	return strings.TrimSpace(s)
}
