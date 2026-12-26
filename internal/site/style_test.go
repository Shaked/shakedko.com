package site

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

const phone = "@media screen and (max-width: 600px)"

// declarations joins what the stylesheet says about a selector, either outside
// media queries or inside the phone one.
func declarations(css, media, selector string) string {
	css = regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(css, "")
	var found strings.Builder
	var outer string
	depth, start := 0, 0
	for i, char := range css {
		switch char {
		case '{':
			name := oneLine(css[start:i])
			if strings.HasPrefix(name, "@media") {
				outer, depth = name, 0
			} else {
				depth = 1
				if outer == media && name == selector {
					end := i + strings.IndexByte(css[i:], '}')
					found.WriteString(oneLine(css[i+1:end]) + " ")
				}
			}
			start = i + 1
		case '}':
			if depth == 0 {
				outer = ""
			}
			depth, start = 0, i+1
		case ';':
			start = i + 1
		}
	}
	return found.String()
}

// These rules were agreed for the header, cards and code. They are easy to
// lose in a restyle, and their absence breaks Hebrew or phones first.
func TestStyleContracts(t *testing.T) {
	data, err := fs.ReadFile(repository, "assets/css/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []struct {
		media, selector string
		want, never     []string
	}{
		{"", ".site-header", []string{"position: relative;", "isolation: isolate;", "z-index: 1;", "border-block-start:", "border-block-end:", "padding-block:"}, nil},
		{"", ".header-top", []string{"position: relative;", "gap: var(--space-4);", "border-block-end:", "margin-block-end:"}, nil},
		{"", ".header-quote", []string{"padding-inline-start:", "border-inline-start:", "max-inline-size:"}, nil},
		{"", ".site-nav .trigger", []string{"display: flex;", "flex-wrap: wrap;", "justify-content: flex-end;"}, nil},
		{"", ".site-nav .page-link", []string{"margin-inline-start: 0;", "padding:", "border-radius:"}, nil},
		{"", ".site-nav .page-link:focus-visible", []string{"background-color: var(--color-purple-soft);"}, nil},
		{"", ".site-nav .nav-trigger", []string{"display: none;"}, nil},
		{phone, ".header-top", []string{"min-block-size: 36px;", "padding-inline-end: 52px;"}, nil},
		{phone, ".site-nav .nav-trigger", []string{"display: block;", "position: absolute;", "inline-size: 1px;", "block-size: 1px;", "inset-inline-start: -9999px;", "overflow: hidden;", "clip: rect(0 0 0 0);", "clip-path: inset(50%);"}, []string{"visibility:"}},
		{phone, ".site-nav .nav-trigger:focus-visible + .nav-toggle", []string{"outline: 3px solid var(--color-focus);"}, nil},
		{phone, ".site-nav:has(.nav-trigger:checked)", []string{"inline-size: 44px;"}, nil},
		{phone, `.site-nav label.nav-toggle[for="nav-trigger"]`, []string{"width: 44px;", "height: 44px;"}, nil},
		{phone, ".site-nav .page-link", []string{"min-block-size: 44px;"}, nil},
		{phone, ".mobile-social-links", []string{"min-block-size: 44px;"}, nil},
		{phone, ".nav-trigger:checked ~ .trigger", []string{"position: absolute;", "inset-block-start: 100%;", "inset-inline-end: 0;", "inline-size: 240px;", "background-color: var(--color-surface);", "border: 1px solid var(--color-border);", "box-shadow: var(--shadow-md);"}, nil},
		{"", ".post-item .post-type", []string{"position: absolute;", "inset-block-start:", "inset-inline-start:"}, []string{" left:", " right:", " top:"}},
		{"", ".post-badge", []string{"inset-inline-end:"}, nil},
		{"", ".post-header .post-type", []string{"display: inline-flex;"}, []string{"position: absolute;"}},
		{"", ".post-content code, .post-content pre", []string{"direction: ltr;", "unicode-bidi: isolate;"}, nil},
		{"", ".post-content pre", []string{"white-space: pre-wrap;"}, nil},
	} {
		got := " " + declarations(string(data), rule.media, rule.selector)
		for _, want := range rule.want {
			if !strings.Contains(got, " "+want) {
				t.Errorf("%s %s needs %q", rule.media, rule.selector, want)
			}
		}
		for _, never := range rule.never {
			if strings.Contains(got, never) {
				t.Errorf("%s %s must not have %q", rule.media, rule.selector, never)
			}
		}
	}

	// Minima places the phone menu with a physical inset, so the last rule must undo it.
	all := declarations(string(data), phone, ".site-nav")
	menu := all[strings.LastIndex(all, "position: absolute;"):]
	for _, want := range []string{"inset-inline-end: 15px;", "inset-inline-start: auto;", "z-index: 3;", "inline-size: 44px;", "background-color: transparent;", "border: 0;", "box-shadow: none;", "max-inline-size:"} {
		if !strings.Contains(menu, want) {
			t.Errorf("the phone menu needs %q", want)
		}
	}
	if strings.Contains(menu, " right:") {
		t.Error("the phone menu must not use a physical inset")
	}
	for _, want := range []string{"border-radius: 999px", "padding-block-start: 52px;", "blockquote.x-post"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the stylesheet needs %q", want)
		}
	}
}
