package site

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.Footnote, extension.Typographer),
	goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithASTTransformers(util.Prioritized(listsFromOne{}, 100))),
	goldmark.WithRendererOptions(
		goldmarkhtml.WithUnsafe(), // Posts are written by the owner and embed HTML.
		renderer.WithNodeRenderers(util.Prioritized(codeRenderer{}, 100)),
	),
)

// boldBeforeWord finds "**Note:**text", which CommonMark does not read as bold.
var boldBeforeWord = regexp.MustCompile("\\*\\*([^*`\\n]+[:.!?])\\*\\*(\\pL)")

// placeholder is a Liquid variable. Jekyll replaced all of them with nothing,
// so readers never saw the ones that some posts contain.
var placeholder = regexp.MustCompile(`\{\{[^{}]*\}\}`)

// listsFromOne numbers every list from 1, whatever number the post starts at.
type listsFromOne struct{}

func (listsFromOne) Transform(document *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(document, func(node ast.Node, _ bool) (ast.WalkStatus, error) {
		if list, ok := node.(*ast.List); ok && list.IsOrdered() {
			list.Start = 1
		}
		return ast.WalkContinue, nil
	})
}

func renderMarkdown(source string) (string, error) {
	source = mapProse(source, func(prose string) string {
		prose = placeholder.ReplaceAllString(prose, "")
		return boldBeforeWord.ReplaceAllString(prose, "<strong>$1</strong>$2")
	})
	var out bytes.Buffer
	context := parser.NewContext(parser.WithIDs(headingIDs{}))
	if err := markdown.Convert([]byte(source), &out, parser.WithContext(context)); err != nil {
		return "", err
	}
	return imageText.ReplaceAllStringFunc(out.String(), straightQuotes.Replace), nil
}

// The description of an image keeps the quotes as they were typed.
var (
	imageText      = regexp.MustCompile(`<img [^>]*\balt="[^"]*"`)
	straightQuotes = strings.NewReplacer("&ldquo;", "&quot;", "&rdquo;", "&quot;", "&lsquo;", "'", "&rsquo;", "'")
)

// headingIDs names headings after their words in any script, so links to
// sections of Hebrew posts work too.
type headingIDs map[string]int

func (ids headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	id := strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			return unicode.ToLower(r)
		}
		return -1
	}, strings.TrimSpace(string(value)))
	if id == "" {
		id = "section"
	}
	count := ids[id]
	ids[id]++
	if count > 0 {
		id = fmt.Sprintf("%s-%d", id, count)
	}
	return []byte(id)
}

func (ids headingIDs) Put(value []byte) { ids[string(value)]++ }

// codeRenderer writes code blocks with the markup and token classes that
// style.css and code-blocks.js expect.
type codeRenderer struct{}

func (r codeRenderer) RegisterFuncs(register renderer.NodeRendererFuncRegisterer) {
	register.Register(ast.KindFencedCodeBlock, r.render)
	register.Register(ast.KindCodeBlock, r.render)
}

func (codeRenderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	language := "plaintext"
	if fenced, ok := node.(*ast.FencedCodeBlock); ok && fenced.Language(source) != nil {
		language = string(fenced.Language(source))
	}
	code := string(node.Lines().Value(source))
	_, _ = fmt.Fprintf(w, `<div class="language-%s highlighter-rouge"><div class="highlight"><pre class="highlight"><code>`, html.EscapeString(language))
	if err := highlight(w, language, code); err != nil {
		return ast.WalkStop, err
	}
	_, err := w.WriteString("</code></pre></div></div>\n")
	return ast.WalkContinue, err
}

var (
	htmlTag = regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`)
	spaces  = regexp.MustCompile(`\s+`)
)

// plainText returns the words of an HTML fragment on one line.
func plainText(fragment string) string {
	return oneLine(html.UnescapeString(htmlTag.ReplaceAllString(fragment, "")))
}

func oneLine(text string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

var fence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")

// mapProse applies change to the text outside fenced code blocks.
func mapProse(text string, change func(string) string) string {
	var out, prose strings.Builder
	open := ""
	flush := func() {
		out.WriteString(change(prose.String()))
		prose.Reset()
	}
	for line := range strings.Lines(text) {
		match := fence.FindStringSubmatch(line)
		switch {
		case open == "" && match != nil:
			flush()
			open = match[1]
			out.WriteString(line)
		case open == "":
			prose.WriteString(line)
		default:
			out.WriteString(line)
			if match != nil && strings.HasPrefix(match[1], open) && strings.TrimSpace(line) == match[1] {
				open = ""
			}
		}
	}
	flush()
	return out.String()
}
