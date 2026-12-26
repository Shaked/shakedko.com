//go:build e2e

// Package e2e builds the site twice from the same posts, with Jekyll as it was
// before the move to Go and with this repository, and compares every file.
// Run it with `make e2e`.
package e2e

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Shaked/shakedko.com/internal/site"
	"go.yaml.in/yaml/v4"
	"golang.org/x/net/html"
)

// Jekyll copied these from its theme and plugins. Nothing links to them.
var onlyJekyll = []string{"assets/main.css", "assets/minima-social-icons.svg", "redirects.json"}

// expected holds every other difference: the lines that only Jekyll wrote and
// the lines that only Go wrote. The test also fails when one no longer occurs.
var expected = map[string]change{
	"2011/07/15/using-iframes-and-cross-domain-scripting/index.html":           list,
	"2015/06/29/couchsurfing-privacy-issues/index.html":                        couchsurfing,
	"2015/07/08/hinge-privacy-issues/index.html":                               hinge,
	"2015/08/24/how-to-write-a-privacy-oriented-api-when-using-sso/index.html": sso,
	"feed.xml": {
		slices.Concat(sso.jekyll, hinge.jekyll, couchsurfing.jekyll, list.jekyll),
		slices.Concat(sso.golang, hinge.golang, couchsurfing.golang, list.golang),
	},
}

type lines = []string

type change struct{ jekyll, golang lines }

// The pages and the feed differ in the same way.
var (
	// The post numbers this list from 3. Jekyll always started at 1.
	list = change{lines{
		`<ol>`,
	}, lines{
		`<ol start=3>`,
	}}
	// Jekyll dropped the placeholders that these three posts contain.
	couchsurfing = change{lines{
		`On your desktop, search for the following URL: https://hapi.couchsurfing.com/api/v2/users/`,
		`On your desktop, search for the following URL: https://hapi.couchsurfing.com/api/v2/users/`,
	}, lines{
		`On your desktop, search for the following URL: https://hapi.couchsurfing.com/api/v2/users/{{user-id}}`,
		`On your desktop, search for the following URL: https://hapi.couchsurfing.com/api/v2/users/{{user-id}}`,
	}}
	hinge = change{lines{
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users//profile//?origin=potential_match&subject_fbid=`,
		`https://www.facebook.com/profile.php?id=`,
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users//profile//?origin=potential_match&subject_fbid=`,
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users//profile//?origin=potential_match&subject_fbid=`,
		`Change the with another FacebookID and hit the URL again. If it user is not in their database, the following result will come back:`,
	}, lines{
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users/{{UserID}}/profile/{{ProfileID}}/?origin=potential_match&subject_fbid={{FacebookID}}`,
		`https://www.facebook.com/profile.php?id={{FacebookID}}`,
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users/{{UserID}}/profile/{{ProfileID}}/?origin=potential_match&subject_fbid={{FacebookID}}`,
		`On your desktop, search for the following URL: https://prod-hinge-mobileservices.herokuapp.com/api/v1/users/{{UserID}}/profile/{{ProfileID}}/?origin=potential_match&subject_fbid={{FacebookID}}`,
		`Change the {{FacebookID}} with another FacebookID and hit the URL again. If it user is not in their database, the following result will come back:`,
	}}
	sso = change{lines{
		`<a href=https://www.facebook.com/photo.php?fbid=>`,
		`https://www.facebook.com/photo.php?fbid=`,
		`while replacing ` + "`" + `` + "`" + ` with the relevant photo id. I know that this can be blocked by the user as well, but I think that the actual responsibility belongs to the company.`,
	}, lines{
		`<a href=https://www.facebook.com/photo.php?fbid=%7B%7BFacebookPictureID%7D%7D>`,
		`https://www.facebook.com/photo.php?fbid={{FacebookPictureID}}`,
		`while replacing`,
		`<code>`,
		`{{FacebookPictureID}}`,
		`</code>`,
		`with the relevant photo id. I know that this can be blocked by the user as well, but I think that the actual responsibility belongs to the company.`,
	}}
)

func TestSameSiteAsJekyll(t *testing.T) {
	jekyll := os.Getenv("JEKYLL_SITES")
	if jekyll == "" {
		t.Fatal("JEKYLL_SITES must name the folder that scripts/build-jekyll.sh wrote")
	}
	for name, base := range map[string]string{"root": "", "subpath": "/shakedko"} {
		t.Run(name, func(t *testing.T) {
			before := readSite(t, os.DirFS(path.Join(jekyll, name)))
			after, err := site.Build(os.DirFS("../.."), base, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			compare(t, before, after)
		})
	}
}

func readSite(t *testing.T, folder fs.FS) site.Files {
	t.Helper()
	files := site.Files{}
	err := fs.WalkDir(folder, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[name], err = fs.ReadFile(folder, name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func compare(t *testing.T, before, after site.Files) {
	for _, name := range onlyJekyll {
		if before[name] == nil || after[name] != nil {
			t.Errorf("%s should come from Jekyll only", name)
		}
		delete(before, name)
	}
	names := map[string]bool{}
	for name := range before {
		names[name] = true
	}
	for name := range after {
		names[name] = true
	}
	identical, equivalent := 0, 0
	for _, name := range slices.Sorted(maps.Keys(names)) {
		old, inOld := before[name]
		current, inNew := after[name]
		if !inOld || !inNew {
			t.Errorf("%s: written by Jekyll %t, by Go %t", name, inOld, inNew)
			continue
		}
		want := expected[name]
		if bytes.Equal(old, current) && want.jekyll == nil && want.golang == nil {
			identical++
			continue
		}
		removed, added := difference(meaning(t, name, old), meaning(t, name, current))
		if !slices.Equal(removed, want.jekyll) || !slices.Equal(added, want.golang) {
			t.Errorf("%s\nonly in Jekyll:\n  %s\nonly in Go:\n  %s", name, strings.Join(removed, "\n  "), strings.Join(added, "\n  "))
			continue
		}
		if removed == nil && added == nil {
			equivalent++
		}
	}
	t.Logf("%d files: %d identical, %d the same apart from notation, %d with an expected difference", len(names), identical, equivalent, len(expected))
}

var (
	version       = regexp.MustCompile(`\?v=\d+`)
	scriptComment = regexp.MustCompile(`(?m)^\s*//.*$`)
	quotes        = strings.NewReplacer("“", `"`, "”", `"`)
)

// meaning turns a file into lines that are equal when browsers, feed readers
// and people get the same thing from it.
func meaning(t *testing.T, name string, data []byte) []string {
	t.Helper()
	text := string(data)
	var lines []string
	var err error
	switch path.Ext(name) {
	case ".html":
		lines, err = htmlLines(text)
	case ".xml":
		lines, err = xmlLines(data)
		if name == "sitemap.xml" {
			// The order of pages has no meaning.
			pages := strings.Split(strings.Join(lines, "\n")+"\n", "urlset url\n")
			slices.Sort(pages)
			lines = pages
		}
	case ".css":
		lines = cssLines(text)
	case ".js":
		// The script names its stylesheet in a comment.
		lines = strings.Split(strings.ReplaceAll(text, "style.scss", "style.css"), "\n")
	case ".md":
		lines, err = markdownLines(text)
	case ".txt":
		for line := range strings.Lines(text) {
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
	default:
		t.Errorf("%s must be the same in every byte", name)
	}
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return lines
}

// htmlLines lists tags and text. It leaves out the colours inside code blocks,
// the time in addresses of styles and scripts, and the name of the generator.
func htmlLines(text string) ([]string, error) {
	document, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	var head, body, scripts []string
	lines := &head
	var words strings.Builder
	flush := func(parent string, code bool) {
		text := words.String()
		words.Reset()
		if parent == "script" {
			text = script(text)
		}
		if !code {
			text = strings.Join(strings.Fields(text), " ")
		}
		if text != "" {
			*lines = append(*lines, text)
		}
	}
	var walk func(node *html.Node, code bool)
	walk = func(node *html.Node, code bool) {
		parent := ""
		if node.Parent != nil {
			parent = node.Parent.Data
		}
		if node.Type == html.TextNode {
			words.WriteString(node.Data)
			return
		}
		show := node.Type == html.ElementNode && (!code || node.Data != "span") && !isGenerator(node)
		if show {
			flush(parent, code)
			if node.Data == "body" {
				lines = &body
			}
			if node.Data == "script" && lines == &body {
				// Scripts run in the same order from anywhere in the page.
				lines = &scripts
				defer func() { lines = &body }()
			}
			*lines = append(*lines, tag(node))
		}
		inside := code || node.Data == "pre"
		for child := range node.ChildNodes() {
			walk(child, inside)
		}
		if show {
			flush(node.Data, inside)
			*lines = append(*lines, "</"+node.Data+">")
		}
	}
	walk(document, false)
	flush("", false)
	slices.Sort(head) // The order of metadata has no meaning.
	return slices.Concat(head, body, scripts), nil
}

// script puts structured data in one order and drops comments.
func script(text string) string {
	var data any
	if json.Unmarshal([]byte(text), &data) == nil {
		sorted, _ := json.Marshal(data)
		return string(sorted)
	}
	return scriptComment.ReplaceAllString(text, "")
}

func isGenerator(node *html.Node) bool {
	return node.Data == "meta" && slices.Contains(node.Attr, html.Attribute{Key: "name", Val: "generator"})
}

func tag(node *html.Node) string {
	var attributes []string
	for _, attribute := range node.Attr {
		value := version.ReplaceAllString(attribute.Val, "")
		switch {
		case attribute.Key == "alt":
			value = quotes.Replace(value)
		case node.Data == "code" && value == "language-plaintext highlighter-rouge":
			continue // No style uses these names on code in a sentence.
		}
		attributes = append(attributes, " "+attribute.Key+"="+value)
	}
	slices.Sort(attributes)
	return "<" + node.Data + strings.Join(attributes, "") + ">"
}

// xmlLines lists elements with their text. Posts inside a feed are read as HTML.
func xmlLines(data []byte) (lines []string, err error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var open []string
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.StartElement:
			open = append(open, token.Name.Local)
			if token.Name.Local == "generator" {
				continue
			}
			line := strings.Join(open, " ")
			for _, attribute := range token.Attr {
				// Plain text is what a missing type means, and schema hints are for validators.
				if attribute.Name.Local == "schemaLocation" || attribute.Name.Local == "xsi" || strings.HasSuffix(line, "title") {
					continue
				}
				line += " " + attribute.Name.Local + "=" + attribute.Value
			}
			lines = append(lines, line)
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			text := strings.TrimSpace(string(token))
			switch where := strings.Join(open, " "); {
			case text == "":
			case where == "feed updated": // The time of the build.
			case where == "feed generator":
			case strings.HasSuffix(where, "content"):
				content, err := htmlLines(text)
				if err != nil {
					return nil, err
				}
				lines = append(lines, content...)
			default:
				lines = append(lines, html.UnescapeString(text))
			}
		}
	}
}

var (
	cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssSpace   = regexp.MustCompile(`\s*([{}:;,>+/])\s*`)
	cssColours = strings.NewReplacer("color:teal", "color:#008080", "color:purple", "color:#800080", "color:navy", "color:#000080")
)

func cssLines(text string) []string {
	text = cssComment.ReplaceAllString(text, "")
	text = strings.Join(strings.Fields(text), " ")
	text = cssSpace.ReplaceAllString(text, "$1")
	text = cssColours.Replace(strings.ReplaceAll(text, ";}", "}"))
	return strings.Split(strings.ReplaceAll(text, "}", "}\n"), "\n")
}

// markdownLines reads the front matter as data, because YAML can be written in
// several ways, and keeps the text as it is.
func markdownLines(text string) ([]string, error) {
	parts := strings.SplitN(text, "---\n", 3)
	if len(parts) != 3 {
		return nil, errors.New("front matter is missing")
	}
	var data map[string]any
	if err := yaml.Unmarshal([]byte(parts[1]), &data); err != nil {
		return nil, err
	}
	head, err := yaml.Marshal(data)
	return strings.Split(string(head)+parts[2], "\n"), err
}

// difference returns the lines that only one side has, in order.
func difference(a, b []string) (onlyA, onlyB []string) {
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	// common[i][j] is the length of the longest common part of a[i:] and b[j:].
	common := make([][]int, len(a)+1)
	for i := range common {
		common[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			i, j = i+1, j+1
		case j == len(b) || i < len(a) && common[i+1][j] >= common[i][j+1]:
			onlyA, i = append(onlyA, a[i]), i+1
		default:
			onlyB, j = append(onlyB, b[j]), j+1
		}
	}
	return onlyA, onlyB
}
