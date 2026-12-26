package site

import (
	"html"
	"io"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// piece is a part of a code block that gets one colour from style.css.
type piece struct{ class, text string }

func highlight(w io.StringWriter, language, code string) error {
	pieces := []piece{{"", code}}
	if lexer := lexers.Get(language); lexer != nil {
		tokens, err := chroma.Coalesce(lexer).Tokenise(nil, code)
		if err != nil {
			return err
		}
		pieces = nil
		for token := range tokens.Stdlib() {
			pieces = append(pieces, piece{tokenClass(token.Type), token.Value})
		}
		if adjust := adjustments[lexer.Config().Name]; adjust != nil {
			pieces = adjust(pieces)
		}
	}
	for _, piece := range pieces {
		text := html.EscapeString(piece.text)
		if piece.class != "" {
			text = `<span class="` + piece.class + `">` + text + `</span>`
		}
		if _, err := w.WriteString(text); err != nil {
			return err
		}
	}
	return nil
}

func tokenClass(kind chroma.TokenType) string {
	for kind > 0 {
		if class, found := chroma.StandardTypes[kind]; found {
			return class
		}
		kind = kind.Parent()
	}
	return ""
}

// adjustments give code the colours it had with Rouge, Jekyll's highlighter.
var adjustments = map[string]func([]piece) []piece{
	"Bash": bashColours, "Go": goColours, "JavaScript": javaScriptColours, "JSON": jsonColours,
}

func goColours(pieces []piece) []piece {
	for i := range pieces {
		if pieces[i].class == "nf" {
			pieces[i].class = "nx"
		}
	}
	return pieces
}

var exponent = regexp.MustCompile(`^(\d+)(E\d+)$`)

func javaScriptColours(pieces []piece) (out []piece) {
	for _, p := range pieces {
		if parts := exponent.FindStringSubmatch(p.text); parts != nil {
			out = append(out, piece{"mi", parts[1]}, piece{"nx", parts[2]})
			continue
		}
		if p.class == "o" && (p.text == "?" || p.text == ":") {
			p.class = "p"
		}
		if last := len(p.text) - 1; (p.class == "s1" || p.class == "s2") && last > 0 {
			out = append(out, piece{"dl", p.text[:1]}, piece{p.class, p.text[1:last]}, piece{"dl", p.text[last:]})
			continue
		}
		if n := len(out); p.class == "p" && n > 0 && out[n-1].class == "p" {
			out[n-1].text += p.text
			continue
		}
		out = append(out, p)
	}
	return out
}

// jsonColours marks keys, also in a fragment without its outer braces.
func jsonColours(pieces []piece) []piece {
	key := -1
	for i, p := range pieces {
		text := strings.TrimSpace(p.text)
		switch {
		case text == "":
		case strings.HasPrefix(text, `"`):
			key = i
		case strings.HasPrefix(text, ":") && key >= 0:
			pieces[key].class = "nl"
			if p.class == "" {
				pieces[i].class = "p"
			}
			key = -1
		default:
			key = -1
		}
	}
	return pieces
}

var bashWord = regexp.MustCompile(`\$|(?:^|\s)--?[A-Za-z][\w-]*|\b(?:awk|cat|chmod|chown|cp|curl|cut|find|grep|head|ls|mkdir|mv|rm|sed|sort|sudo|tail|tar|touch|tr|uniq|wc|wget|xargs)\b`)

func bashColours(pieces []piece) (out []piece) {
	for _, p := range pieces {
		if p.class == "m" || p.text == "|" {
			p.class = ""
		}
		if p.class != "" {
			out = append(out, p)
			continue
		}
		rest := p.text
		for _, at := range bashWord.FindAllStringIndex(p.text, -1) {
			done := len(p.text) - len(rest)
			word := p.text[at[0]:at[1]]
			class := "nb"
			if word == "$" {
				class = "nv"
			} else if strings.Contains(word, "-") {
				class = "nt"
			}
			out = append(out, piece{"", p.text[done:at[0]]}, piece{class, word})
			rest = p.text[at[1]:]
		}
		out = append(out, piece{"", rest})
	}
	return out
}
