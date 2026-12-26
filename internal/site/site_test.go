package site

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/net/html"
)

var repository = os.DirFS("../..")

func buildSite(t *testing.T, source fs.FS, base string) Files {
	t.Helper()
	files, err := Build(source, base, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	return files
}

type element struct{ *html.Node }

func parse(t *testing.T, files Files, name string) element {
	t.Helper()
	data, found := files[name]
	if !found {
		t.Fatalf("%s was not built", name)
	}
	document, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return element{document}
}

func (e element) attr(key string) string {
	for _, attribute := range e.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

func (e element) text() string {
	var out strings.Builder
	for node := range e.Descendants() {
		if node.Type == html.TextNode {
			out.WriteString(node.Data)
		}
	}
	return oneLine(out.String())
}

// all finds elements by tag, class, or tag and class, such as "li.post-item".
func (e element) all(selector string) (found []element) {
	tag, class, _ := strings.Cut(selector, ".")
	for node := range e.Descendants() {
		candidate := element{node}
		if node.Type == html.ElementNode && (tag == "" || node.Data == tag) &&
			(class == "" || slices.Contains(strings.Fields(candidate.attr("class")), class)) {
			found = append(found, candidate)
		}
	}
	return found
}

func (e element) one(t *testing.T, selector string) element {
	t.Helper()
	found := e.all(selector)
	if len(found) != 1 {
		t.Fatalf("found %d of %s, want 1", len(found), selector)
	}
	return found[0]
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s:\n got %v\nwant %v", what, got, want)
	}
}

func isPost(name string, data []byte) bool {
	return path.Base(name) == "index.html" && strings.Contains(string(data), `<article class="post"`)
}

func TestLanguages(t *testing.T) {
	files := buildSite(t, repository, "")
	for name, want := range map[string]string{
		"index.html": "en ", "archive/index.html": "en ",
		"he/index.html": "he rtl", "he/archive/index.html": "he rtl",
	} {
		page := parse(t, files, name).one(t, "html")
		equal(t, name, page.attr("lang")+" "+page.attr("dir"), want)
	}
}

func TestLastUpdate(t *testing.T) {
	files := buildSite(t, repository, "")
	for name, want := range map[string]string{
		"index.html":    "Deployed Jan 2, 2026 · 0123456",
		"he/index.html": "עודכן 2 בינואר 2026 · 0123456",
	} {
		updated := parse(t, files, name).one(t, "p.site-updated")
		equal(t, name, updated.text(), want)
		equal(t, name+" commit", updated.one(t, "a").attr("href"), "https://github.com/shaked/shakedko.com/commit/0123456789abcdef")
	}
	files, err := Build(repository, "", time.Now(), "")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "links without a version", len(parse(t, files, "index.html").one(t, "p.site-updated").all("a")), 0)
}

func TestNavigation(t *testing.T) {
	const x, linkedin = "https://x.com/shakedko", "https://il.linkedin.com/in/shakedklein"
	type link struct{ Href, Text, Label string }
	for _, base := range []string{"", "/shakedko"} {
		files := buildSite(t, repository, base)
		for _, page := range []struct {
			name, label string
			links       []link
		}{
			{"index.html", "Primary navigation", []link{
				{base + "/", "Home", ""}, {x, "", "X profile (opens in a new tab)"}, {linkedin, "", "LinkedIn profile (opens in a new tab)"},
				{base + "/he/", "עברית", ""}, {base + "/archive/", "Archive", ""},
			}},
			{"he/index.html", "תפריט ניווט", []link{
				{base + "/he/", "עמוד הבית", ""}, {x, "", "פרופיל X (נפתח בכרטיסייה חדשה)"}, {linkedin, "", "פרופיל LinkedIn (נפתח בכרטיסייה חדשה)"},
				{base + "/", "English", "מעבר לאנגלית"}, {base + "/he/archive/", "ארכיון", ""},
			}},
		} {
			nav := parse(t, files, page.name).one(t, "nav.site-nav")
			equal(t, page.name+" navigation name", nav.attr("aria-label"), page.label)
			var links []link
			for _, a := range nav.all("a") {
				links = append(links, link{a.attr("href"), a.text(), a.attr("aria-label")})
				if strings.HasPrefix(a.attr("href"), "http") {
					equal(t, "external link", a.attr("target")+" "+a.attr("rel"), "_blank noopener noreferrer")
				}
			}
			equal(t, page.name+" links", links, page.links)
			for _, svg := range nav.all("svg") {
				equal(t, "icon", svg.attr("aria-hidden")+" "+svg.attr("focusable"), "true false")
			}
			// The menu opens with CSS alone, which needs this order.
			var order []string
			for child := range nav.ChildNodes() {
				if child.Type == html.ElementNode {
					order = append(order, child.Data)
				}
			}
			equal(t, "menu order", order, []string{"input", "label", "div"})
		}
		for page, want := range map[string]string{
			"index.html": base + "/he", "he/index.html": base + "/",
			"archive/index.html": base + "/he/archive/", "he/archive/index.html": base + "/archive/",
		} {
			equal(t, page+" language switch", parse(t, files, page).one(t, "div.language-switcher").one(t, "a").attr("href"), want)
		}
	}
}

// Old links that are broken in the posts themselves.
var knownMissing = []string{"/assets/files/frames.rar", "/assets/examples/tictactoe/"}

func TestInternalLinksResolve(t *testing.T) {
	const base = "/shakedko"
	files := buildSite(t, repository, base)
	for name, data := range files {
		if path.Ext(name) != ".html" || strings.HasPrefix(name, "assets/") {
			continue
		}
		for _, node := range parse(t, Files{name: data}, name).all("") {
			for _, key := range []string{"href", "src"} {
				address := node.attr(key)
				if !strings.HasPrefix(address, "/") {
					continue
				}
				inPost := !strings.HasPrefix(address, base+"/") // Posts link from the root.
				target, err := url.Parse(strings.TrimPrefix(address, base))
				if err != nil {
					t.Fatal(err)
				}
				if inPost && slices.Contains(knownMissing, target.Path) {
					continue
				}
				file := strings.TrimPrefix(target.Path, "/")
				if file == "" || strings.HasSuffix(file, "/") {
					file += "index.html"
				}
				if files[file] == nil && files[file+".html"] == nil {
					t.Errorf("%s links to %s, which does not exist", name, address)
				}
			}
		}
	}
}

func TestAgentCopies(t *testing.T) {
	files := buildSite(t, repository, "")
	llms, full, sitemap := string(files["llms.txt"]), string(files["llms-full.txt"]), string(files["sitemap.xml"])
	if !strings.Contains(string(files["robots.txt"]), "\nSitemap: https://shakedko.com/sitemap.xml\n") {
		t.Error("robots.txt must point to the sitemap")
	}
	posts := 0
	for name, data := range files {
		if !isPost(name, data) {
			continue
		}
		posts++
		var canonical, alternate string
		for _, link := range parse(t, files, name).all("link") {
			if link.attr("rel") == "canonical" {
				canonical = link.attr("href")
			}
			if link.attr("type") == "text/markdown" {
				alternate = link.attr("href")
			}
		}
		address := strings.TrimSuffix(canonical, "/") + ".md"
		equal(t, name+" Markdown link", "https://shakedko.com"+alternate, address)
		copied := string(files[path.Dir(name)+".md"])
		for what, ok := range map[string]bool{
			"llms.txt entry":       strings.Contains(llms, "("+address+")"),
			"llms-full.txt entry":  strings.Contains(full, "Source: "+canonical+"\n"),
			"sitemap entry":        strings.Contains(sitemap, "<loc>"+canonical+"</loc>"),
			"address in the copy":  strings.Contains(copied, "url: "+canonical+"\n"),
			"copy without tags":    !strings.Contains(copied, "{%"),
			"copy with full links": !rootRelative.MatchString(copied),
		} {
			if !ok {
				t.Errorf("%s: %s is wrong or missing", name, what)
			}
		}
	}
	source, err := fs.Glob(repository, "_posts_*/*.md")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "number of posts", posts, len(source))
}

func TestFeeds(t *testing.T) {
	files := buildSite(t, repository, "")
	posts, err := loadPosts(repository)
	if err != nil {
		t.Fatal(err)
	}
	for lang, name := range map[string]string{"en": "feed.xml", "he": "he/feed.xml"} {
		advertised := false
		for _, link := range parse(t, files, path.Join(path.Dir(name), "index.html")).all("link") {
			advertised = advertised || link.attr("type") == "application/atom+xml" && link.attr("href") == "/"+name
		}
		if !advertised {
			t.Errorf("%s is not advertised", name)
		}
		var feed struct {
			XMLName xml.Name `xml:"http://www.w3.org/2005/Atom feed"`
			Entries []struct {
				Title     string    `xml:"title"`
				ID        string    `xml:"id"`
				Published time.Time `xml:"published"`
				Updated   time.Time `xml:"updated"`
				Content   string    `xml:"content"`
				Link      struct {
					Href string `xml:"href,attr"`
				} `xml:"link"`
			} `xml:"entry"`
		}
		if err := xml.Unmarshal(files[name], &feed); err != nil {
			t.Fatal(err)
		}
		if len(feed.Entries) != len(posts[lang]) {
			t.Fatalf("%s has %d entries, want %d", name, len(feed.Entries), len(posts[lang]))
		}
		for i, entry := range feed.Entries {
			post := posts[lang][i]
			address := "https://shakedko.com" + escapePath(post.URL)
			equal(t, "id", entry.ID, strings.TrimSuffix(address, "/"))
			equal(t, "link", entry.Link.Href, orDefault(post.XLink, address))
			equal(t, "title", strings.NewReplacer("“", `"`, "”", `"`).Replace(entry.Title), post.Title)
			if !entry.Published.Equal(post.Date.Truncate(time.Second)) || entry.Updated.IsZero() {
				t.Errorf("%s has the wrong time", entry.ID)
			}
			if post.Body != "" && !strings.Contains(entry.Content, "<p>") {
				t.Errorf("%s has no content", entry.ID)
			}
		}
	}
}

func TestPostTypes(t *testing.T) {
	types, err := loadPostTypes(repository)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"featured": "Featured מומלץ", "ai": "AI בינה מלאכותית", "security": "Security אבטחה", "infrastructure": "Infrastructure תשתיות",
		"development": "Development פיתוח", "craft": "Craft יצירה", "building": "Building בנייה", "thoughts": "Thoughts מחשבות",
	} {
		equal(t, key, types[key].Label["en"]+" "+types[key].Label["he"], want)
	}
	unsafe := regexp.MustCompile(`(?i)<script|<foreignObject|<(image|use|iframe|object|embed|audio|video|canvas|link|meta|base|style)|\son[a-z0-9:_-]*\s*=|\s(href|src|xlink:href)\s*=|url\(|javascript:|data:`)
	icons, err := fs.Glob(repository, "assets/icons/post-types/*.svg")
	if err != nil {
		t.Fatal(err)
	}
	for _, icon := range icons {
		data, err := fs.ReadFile(repository, icon)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if unsafe.Match(data) || !strings.Contains(text, `aria-hidden="true"`) || !strings.Contains(text, `focusable="false"`) {
			t.Errorf("%s must be a decorative image without scripts or links", icon)
		}
	}

	files := buildSite(t, repository, "")
	marker := parse(t, files, "2013/11/23/tinder-privacy-issues/index.html").one(t, "div.post-type")
	equal(t, "marker", marker.text()+" "+marker.one(t, "img").attr("src"), "Featured /assets/icons/post-types/featured.svg")
	hebrew := parse(t, files, "מעצמת-הסייבר-וקופות-החולים/index.html")
	equal(t, "Hebrew marker", hebrew.one(t, "div.post-type").text(), "אבטחה")
	equal(t, "Hebrew tags", hebrew.one(t, "aside.post-tags").attr("aria-label"), "תגיות")
	equal(t, "pinned", parse(t, files, "index.html").one(t, "div.post-badge").text(), "📌 Pinned")
}

func TestXCards(t *testing.T) {
	files := buildSite(t, repository, "")
	posts, err := loadPosts(repository)
	if err != nil {
		t.Fatal(err)
	}
	for lang, name := range map[string]string{"en": "index.html", "he": "he/index.html"} {
		var want, got []string
		for _, post := range posts[lang] {
			if post.XLink != "" && !post.Archived {
				want = append(want, normalizeXLink(post.XLink))
			}
		}
		page := parse(t, files, name)
		for _, card := range page.all("li.x-post-card") {
			link := card.one(t, "a.x-post-link")
			equal(t, "link", link.attr("target")+" "+link.attr("rel"), "_blank noopener noreferrer")
			// X's script takes the last link of the quote for the post itself.
			links := card.one(t, "blockquote.twitter-tweet").all("a")
			equal(t, "last link", links[len(links)-1].attr("class"), "x-post-link")
			got = append(got, path.Base(link.attr("href")))
		}
		equal(t, name+" cards", got, want)
		scripted := strings.Contains(string(files[name]), "https://platform.twitter.com/widgets.js")
		equal(t, name+" loads X's script", scripted, len(want) > 0)
	}
}

func TestCodeBlocks(t *testing.T) {
	files := buildSite(t, repository, "")
	withCode := 0
	for name, data := range files {
		if !isPost(name, data) {
			continue
		}
		text := string(data)
		if !regexp.MustCompile(`assets/css/style\.css\?v=\d`).MatchString(text) {
			t.Errorf("%s: the stylesheet needs a version, or browsers keep the old one", name)
		}
		hasCode := strings.Contains(text, "<pre")
		if hasCode {
			withCode++
		}
		equal(t, name+" loads the code block script", regexp.MustCompile(`assets/js/code-blocks\.js\?v=\d`).MatchString(text), hasCode)
	}
	if withCode == 0 {
		t.Error("no post with code was built")
	}
}

func TestMarkdown(t *testing.T) {
	for source, want := range map[string]string{
		"a {{X}} b `{{Y}}`":      "<p>a  b ``</p>\n",
		"3. a":                   "<ol>\n<li>a</li>\n</ol>\n",
		"![\"a\"](/b.png) \"c\"": "<p><img src=\"/b.png\" alt=\"&quot;a&quot;\"> &ldquo;c&rdquo;</p>\n",
		"**Note:**text":          "<p><strong>Note:</strong>text</p>\n",
		"## כותרת אחת\n\n## כותרת אחת": "<h2 id=\"כותרת-אחת\">כותרת אחת</h2>\n<h2 id=\"כותרת-אחת-1\">כותרת אחת</h2>\n",
		"```\na < b {{x}}\n```":        "<div class=\"language-plaintext highlighter-rouge\"><div class=\"highlight\"><pre class=\"highlight\"><code>a &lt; b {{x}}\n</code></pre></div></div>\n",
		"```php\n$a;\n```":             "<div class=\"language-php highlighter-rouge\"><div class=\"highlight\"><pre class=\"highlight\"><code><span class=\"nv\">$a</span><span class=\"p\">;</span>\n</code></pre></div></div>\n",
	} {
		got, err := renderMarkdown(source)
		if err != nil {
			t.Fatal(err)
		}
		equal(t, source, got, want)
	}
}

func TestCodeColours(t *testing.T) {
	for _, test := range []struct{ language, code, want string }{
		{"go", "f(6)", "f:nx (:p 6:mi ):p"},
		{"js", "1E3", "1:mi E3:nx"},
		{"json", `"a": ["b"]`, `"a":nl ::p [:p "b":s2 ]:p`},
		{"bash", "$ ls -la | wc", "$:nv ls:nb -la:nt |: wc:nb"},
	} {
		var out strings.Builder
		if err := highlight(&out, test.language, test.code); err != nil {
			t.Fatal(err)
		}
		document, err := html.Parse(strings.NewReader("<pre>" + out.String() + "</pre>"))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for node := range document.Descendants() {
			if text := strings.TrimSpace(node.Data); node.Type == html.TextNode && text != "" {
				got = append(got, text+":"+element{node.Parent}.attr("class"))
			}
		}
		equal(t, test.language, strings.Join(got, " "), test.want)
	}
}

const (
	xDate = "2025-11-08 12:41:35.066 +0000"
	xPost = "---\ntitle: X\ndate: " + xDate + "\nxlink: https://x.com/a/status/1987138427695804731\n---\n"
)

// fixture is this repository's site with other posts.
func fixture(t *testing.T, posts map[string]string) fstest.MapFS {
	t.Helper()
	source := fstest.MapFS{}
	for name, text := range posts {
		source[name] = &fstest.MapFile{Data: []byte(text)}
	}
	for _, pattern := range []string{"_config.yml", "_data/*", "templates/*", "assets/icons/post-types/*"} {
		names, err := fs.Glob(repository, pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			data, err := fs.ReadFile(repository, name)
			if err != nil {
				t.Fatal(err)
			}
			source[name] = &fstest.MapFile{Data: data}
		}
	}
	return source
}

func TestPostOptions(t *testing.T) {
	files := buildSite(t, fixture(t, map[string]string{
		"_posts_en/2025-11-08-x.md":   xPost,
		"_posts_en/2024-01-01-a.md":   "---\ntitle: <A>\ndate: 2024-01-01 23:00:00 -0500\npost_type: brand_new\n---\n\nText\n\n```\n{% include twitter-embed.html username=\"a\" status_id=\"1\" %}\n```\n",
		"_posts_en/2023-01-01-b.md":   "---\ntitle: B\ndate: 2023-01-01\npinned: true\nredirect_from:\n  - /old\n---\n\nText\n",
		"_posts_en/2022-01-01-c.md":   "---\ntitle: C\ndate: 2022-01-01\narchived: true\n---\n\nText\n",
		"_posts_en/2021-01-01-d.md":   "---\ntitle: D\ndate: 2021-01-01\npublished: false\n---\n\nText\n",
		"_posts_he/2020-01-01-עבר.md": "---\ntitle: ה\ndate: 2020-01-01\n---\n\nטקסט\n",
	}), "")
	titles := func(name string) (found []string) {
		for _, link := range parse(t, files, name).all("a.post-link") {
			found = append(found, link.text())
		}
		return found
	}
	equal(t, "home", titles("index.html"), []string{"B", "<A>"})
	equal(t, "archive", titles("archive/index.html"), []string{"C"})
	equal(t, "Hebrew home", titles("he/index.html"), []string{"ה"})
	// The address uses the UTC day.
	post := parse(t, files, "2024/01/02/a/index.html")
	equal(t, "type without a label", post.one(t, "div.post-type").text(), "Brand new")
	if !strings.Contains(post.one(t, "article.post").text(), "Shaked Klein Orbach") || strings.Contains(string(files["feed.xml"]), "<name></name>") {
		t.Error("a post without an author needs the default one")
	}
	equal(t, "code is not an embed", len(post.all("blockquote.twitter-tweet")), 0)
	if !strings.Contains(string(files["old.html"]), "https://shakedko.com/2023/01/01/b/") {
		t.Error("the old address does not redirect")
	}
	for name := range files {
		if strings.Contains(name, "2021/") {
			t.Errorf("%s belongs to an unpublished post", name)
		}
	}
	card := parse(t, files, "index.html").one(t, "li.x-post-card")
	equal(t, "X card", card.one(t, "a.x-post-link").attr("href"), "https://x.com/a/status/1987138427695804731")
}

func TestRejectedPosts(t *testing.T) {
	const good = "_posts_en/2025-11-08-x.md"
	replace := func(old, new string) string { return strings.Replace(xPost, old, new, 1) }
	for want, posts := range map[string]map[string]string{
		"same X post":              {good: xPost, "_posts_he/2025-11-08-y.md": replace("https://x.com/a", "https://www.twitter.com/b") + "\n"},
		"same X post as":           {good: xPost, "_posts_en/2025-11-08-y.md": replace("4731", "4731/?s=20#top")},
		"does not match":           {good: replace("title: X", "title: X\nlang: he")},
		"time of the X post":       {good: replace(".066", ".067")},
		"day of the X post":        {"_posts_en/2025-11-09-x.md": xPost},
		"not an X status ID":       {good: replace("/1987", "/01987")},
		"is not an X status":       {good: replace("1987138427695804731", "19871384276958047310")},
		"file name must look like": {"_posts_en/x.md": xPost},
		"front matter is missing":  {good: "Text"},
		"cannot read":              {good: xPost + "\n{% include other.html %}\n"},
		"two pages would be":       {"_posts_en/2023-01-01-b.md": "---\ntitle: B\ndate: 2023-01-01\nredirect_from: [/index.html]\n---\nText\n"},
	} {
		_, err := Build(fixture(t, posts), "", time.Now(), "")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got error %v, want %q", err, want)
		}
	}
}

func TestPreview(t *testing.T) {
	source := fixture(t, map[string]string{"_posts_en/2023-01-01-b.md": "---\ntitle: Before\ndate: 2023-01-01\n---\nText\n", "_posts_he/2023-01-01-b.md": "---\ntitle: B\ndate: 2023-01-01\n---\nText\n"})
	preview := NewPreview(source)
	get := func(address string) *httptest.ResponseRecorder {
		answer := httptest.NewRecorder()
		preview.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, address, nil))
		return answer
	}
	for address, want := range map[string]int{"/": 200, "/he": 200, "/he/": 200, "/archive": 301, "/llms.txt": 200, "/nothing": 404} {
		equal(t, address, get(address).Code, want)
	}
	changed := maps.Clone(source)
	changed["_posts_en/2023-01-01-b.md"] = &fstest.MapFile{Data: []byte("---\ntitle: After\ndate: 2023-01-01\n---\nText\n"), ModTime: time.Now()}
	preview.source = changed
	if !strings.Contains(get("/").Body.String(), "After") {
		t.Error("the preview does not follow changes")
	}
}
