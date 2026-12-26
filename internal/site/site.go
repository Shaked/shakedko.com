package site

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	htmltemplate "html/template"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	texttemplate "text/template"
	"time"
	"unicode/utf8"
)

// Site holds everything the templates need.
type Site struct {
	config    Config
	base      string
	built     time.Time
	version   string
	posts     map[string][]*Post
	postTypes map[string]PostType
	tweets    map[string]Tweet
	html      *htmltemplate.Template
	text      *texttemplate.Template
}

// Files maps each path of the finished site to its content.
type Files map[string][]byte

// Build renders the site for an address below base, such as /shakedko. The
// footer shows now and version, a commit, which may be empty.
func Build(source fs.FS, base string, now time.Time, version string) (Files, error) {
	s := &Site{base: strings.TrimSuffix(base, "/"), built: now.UTC(), version: version}
	if s.base != "" && !strings.HasPrefix(s.base, "/") {
		return nil, fmt.Errorf("base address %q must start with /", base)
	}
	var postsErr, typesErr error
	s.posts, postsErr = loadPosts(source)
	s.postTypes, typesErr = loadPostTypes(source)
	if err := errors.Join(
		readYAML(source, "_config.yml", &s.config),
		readYAML(source, "_data/tweets.yml", &s.tweets),
		postsErr, typesErr, s.loadTemplates(source),
	); err != nil {
		return nil, err
	}
	files := Files{}
	steps := []func(Files) error{s.addPosts, s.addPages, s.addText, s.addRedirects}
	for _, step := range steps {
		if err := step(files); err != nil {
			return nil, err
		}
	}
	return files, addAssets(source, files)
}

func (s *Site) loadTemplates(source fs.FS) error {
	helpers := map[string]any{
		"rel":      s.relURL,
		"abs":      s.absURL,
		"unix":     func() int64 { return s.built.Unix() },
		"rfc3339":  rfc3339,
		"longDate": longDate,
		"list":     func(posts []*Post, empty, pinned string) postList { return postList{s, posts, empty, pinned} },
		"typeOf":   s.typeOf,
		"summary":  summaryText, "curlyQuotes": curlyQuotes,
		"tweetText": func(p *Post) string { return oneLine(s.tweets[normalizeXLink(p.XLink)].Text) },
		"content":   s.content,
		"xmlEscape": func(text any) string { return html.EscapeString(fmt.Sprint(text)) },
	}
	var htmlErr, textErr error
	s.html, htmlErr = htmltemplate.New("").Funcs(helpers).ParseFS(source, "templates/*.html")
	s.text, textErr = texttemplate.New("").Funcs(helpers).ParseFS(source, "templates/feed.xml", "templates/sitemap.xml", "templates/*.txt")
	return errors.Join(htmlErr, textErr)
}

func rfc3339(date time.Time) string { return date.Format("2006-01-02T15:04:05-07:00") }

var hebrewMonths = [...]string{"ינואר", "פברואר", "מרץ", "אפריל", "מאי", "יוני", "יולי", "אוגוסט", "ספטמבר", "אוקטובר", "נובמבר", "דצמבר"}

func longDate(date time.Time, lang string) string {
	if lang == "he" {
		return fmt.Sprintf("%d ב%s %d", date.Day(), hebrewMonths[date.Month()-1], date.Year())
	}
	return date.Format("Jan 2, 2006")
}

func escapePath(address string) string { return (&url.URL{Path: address}).EscapedPath() }

func (s *Site) relURL(address string) string { return s.base + escapePath(address) }

func (s *Site) absURL(address string) string { return s.config.URL + s.relURL(address) }

func (s *Site) allPosts() []*Post {
	var all []*Post
	for _, c := range collections {
		all = append(all, s.posts[c.lang]...)
	}
	return all
}

// page is what every HTML template gets.
type page struct {
	*Site
	Lang, Title, URL, Description string
	SearchTitle                   string
	Post                          *Post
	Posts                         []*Post
	Content                       htmltemplate.HTML
	StructuredData                map[string]any
}

// Config gives templates the settings of the site.
func (s *Site) Config() Config { return s.config }

// Built is when the site was last updated.
func (s *Site) Built() time.Time { return s.built }

// Version is the commit the site was built from, or empty.
func (s *Site) Version() string { return s.version }

// HasTweet reports whether the page needs X's script.
func (p page) HasTweet() bool { return strings.Contains(string(p.Content), "twitter-tweet") }

// HasCode reports whether the page needs the code block script.
func (p page) HasCode() bool { return strings.Contains(string(p.Content), "<pre") }

type postList struct {
	*Site
	Posts         []*Post
	Empty, Pinned string
}

type typeLabel struct{ Name, Icon string }

// typeOf falls back to the readable name of a type without a label or icon.
func (s *Site) typeOf(post *Post) typeLabel {
	if kind, found := s.postTypes[post.PostType]; found {
		return typeLabel{kind.Label[post.Lang], kind.Icon}
	}
	name := strings.NewReplacer("_", " ", "-", " ").Replace(post.PostType)
	first, size := utf8.DecodeRuneInString(name)
	return typeLabel{Name: strings.ToUpper(string(first)) + name[size:]}
}

// curlyQuotes writes a title for search results the way posts are typeset.
func curlyQuotes(title string) (string, error) {
	rendered, err := renderMarkdown(title)
	return plainText(rendered), err
}

func summaryText(post *Post) (string, error) {
	rendered, err := renderMarkdown(post.Summary)
	return plainText(rendered), err
}

var xMarker = regexp.MustCompile(`<!--x-post:(.*?):(\d+)-->`)

// content renders the body of a post. X posts go through Markdown as a comment,
// so nothing in their text is read as Markdown.
func (s *Site) content(post *Post) (htmltemplate.HTML, error) {
	body := mapProse(post.Body, func(prose string) string {
		return xInclude.ReplaceAllString(prose, "<!--x-post:$1:$2-->")
	})
	rendered, err := renderMarkdown(body)
	if err != nil {
		return "", err
	}
	rendered = replaceSubmatches(xMarker, rendered, func(m []string) string {
		embed, embedErr := s.xEmbed(m[1], m[2], post.Lang)
		err = errors.Join(err, embedErr)
		return embed
	})
	return htmltemplate.HTML(rendered), err
}

// ContentWithX adds the shared X post to an entry whose body does not embed it.
func (s *Site) ContentWithX(post *Post) (htmltemplate.HTML, error) {
	content, err := s.content(post)
	if err != nil || post.XLink == "" || strings.Contains(string(content), "twitter-tweet") {
		return content, err
	}
	link, _, _ := strings.Cut(post.XLink, "?")
	match := xStatus.FindStringSubmatch(strings.TrimRight(link, "/"))
	embed, err := s.xEmbed(match[1], match[2], post.Lang)
	return content + htmltemplate.HTML(embed), err
}

func (s *Site) xEmbed(username, id, lang string) (string, error) {
	tweet := s.tweets[id]
	data := struct {
		Tweet
		Address, PageLang, Dir string
		Text                   htmltemplate.HTML
		Posted                 time.Time
	}{Tweet: tweet, Address: "https://x.com/" + username + "/status/" + id, PageLang: lang, Dir: "ltr", Text: htmltemplate.HTML(tweet.HTML)}
	if "@"+tweet.Handle == s.config.XHandle {
		data.Author = s.config.Title
	}
	if tweet.Lang == "he" || tweet.Lang == "ar" {
		data.Dir = "rtl"
	}
	if tweet.HTML != "" {
		posted, err := time.Parse(time.RFC3339, tweet.Date)
		if err != nil {
			return "", fmt.Errorf("saved X post %s: %w", id, err)
		}
		data.Posted = posted
	}
	return s.execute("x-embed.html", data)
}

func (s *Site) execute(name string, data any) (string, error) {
	var out bytes.Buffer
	err := s.html.ExecuteTemplate(&out, name, data)
	return out.String(), err
}

func (s *Site) addPage(files Files, name, template string, p page) error {
	p.Site = s
	p.Description = orDefault(p.Description, s.config.Description)
	var err error
	if p.SearchTitle, err = curlyQuotes(p.Title); err != nil {
		return err
	}
	p.StructuredData = s.structuredData(p)
	content, err := s.execute(template, p)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	p.Content = htmltemplate.HTML(content)
	full, err := s.execute("page.html", p)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return files.add(name, []byte(full))
}

func (f Files) add(name string, data []byte) error {
	name = strings.TrimPrefix(name, "/")
	if !fs.ValidPath(name) {
		return fmt.Errorf("%q is not a valid path for a page", name)
	}
	if _, taken := f[name]; taken {
		return fmt.Errorf("two pages would be written to %s", name)
	}
	f[name] = data
	return nil
}

func (s *Site) addPosts(files Files) error {
	for _, post := range s.allPosts() {
		if err := checkIncludes(post); err != nil {
			return err
		}
		first, _, _ := strings.Cut(strings.TrimSpace(post.Body), "\n\n")
		excerpt, err := renderMarkdown(first)
		if err != nil {
			return err
		}
		if err := s.addPage(files, post.URL+"index.html", "post.html", page{
			Lang: post.Lang, Title: post.Title, URL: post.URL, Description: plainText(excerpt), Post: post,
		}); err != nil {
			return err
		}
		copied, err := s.markdownCopy(post)
		if err != nil {
			return err
		}
		if err := files.add(post.MarkdownURL(), copied); err != nil {
			return err
		}
	}
	return files.add("llms-full.txt", s.fullText())
}

func (s *Site) addPages(files Files) error {
	home := func(lang string) []*Post {
		var pinned, regular []*Post
		for _, post := range s.posts[lang] {
			switch {
			case post.Archived:
			case post.Pinned:
				pinned = append(pinned, post)
			default:
				regular = append(regular, post)
			}
		}
		return append(pinned, regular...)
	}
	archive := func(lang string) []*Post {
		var archived []*Post
		for _, post := range s.posts[lang] {
			if post.Archived {
				archived = append(archived, post)
			}
		}
		return archived
	}
	return errors.Join(
		s.addPage(files, "index.html", "home.html", page{Lang: "en", Title: "Home", URL: "/", Posts: home("en")}),
		s.addPage(files, "he/index.html", "home.html", page{Lang: "he", Title: "עמוד הבית", URL: "/he/", Posts: home("he")}),
		s.addPage(files, "archive/index.html", "archive.html", page{Lang: "en", Title: "Archive", URL: "/archive/", Posts: archive("en")}),
		s.addPage(files, "he/archive/index.html", "archive.html", page{Lang: "he", Title: "ארכיון", URL: "/he/archive/", Posts: archive("he")}),
	)
}

func (s *Site) addText(files Files) error {
	type feed struct {
		Config
		Built                   time.Time
		Title, SelfURL, HomeURL string
		Posts                   []*Post
	}
	for _, file := range []struct {
		name, template string
		data           any
	}{
		{"feed.xml", "feed.xml", feed{s.config, s.built, s.config.Title, "/feed.xml", "/", s.posts["en"]}},
		{"he/feed.xml", "feed.xml", feed{s.config, s.built, s.config.Title + " — עברית", "/he/feed.xml", "/he/", s.posts["he"]}},
		{"sitemap.xml", "sitemap.xml", s.allPosts()},
		{"robots.txt", "robots.txt", nil},
		{"llms.txt", "llms.txt", map[string]any{"Config": s.config, "English": s.posts["en"], "Hebrew": s.posts["he"]}},
	} {
		var out bytes.Buffer
		if err := s.text.ExecuteTemplate(&out, file.template, file.data); err != nil {
			return err
		}
		if err := files.add(file.name, out.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

func (s *Site) addRedirects(files Files) error {
	owners := map[string]string{}
	add := func(from, to string) error {
		from, err := url.PathUnescape(from)
		if err != nil {
			return err
		}
		switch {
		case strings.HasSuffix(from, "/"):
			from += "index.html"
		case path.Ext(from) != ".html":
			from += ".html"
		}
		if owner, taken := owners[from]; taken && owner == to {
			return nil // Posts list /old and /old.html, which share a file.
		}
		owners[from] = to
		redirect, err := s.execute("redirect.html", s.absURL(to))
		if err != nil {
			return err
		}
		if err := files.add(from, []byte(redirect)); err != nil {
			return fmt.Errorf("redirect to %s: %w", to, err)
		}
		return nil
	}
	for from, to := range s.config.Redirects {
		if err := add(from, to); err != nil {
			return err
		}
	}
	for _, post := range s.allPosts() {
		for _, from := range post.RedirectFrom {
			if unescaped, err := url.PathUnescape(from); err == nil && unescaped == post.URL {
				continue // An escaped spelling of the page's own address.
			}
			if err := add(from, post.URL); err != nil {
				return err
			}
		}
	}
	return nil
}

func addAssets(source fs.FS, files Files) error {
	return fs.WalkDir(source, "assets", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			return err
		}
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		return files.add(name, data)
	})
}

// structuredData describes a page to search engines.
func (s *Site) structuredData(p page) map[string]any {
	data := map[string]any{
		"@context": "https://schema.org", "@type": "WebPage",
		"headline": p.SearchTitle, "description": p.Description, "url": s.absURL(p.URL),
	}
	switch {
	case p.Post != nil:
		data["@type"] = "BlogPosting"
		data["author"] = map[string]any{"@type": "Person", "name": p.Post.Author, "url": s.config.URL + "/"}
		data["datePublished"] = rfc3339(p.Post.Date)
		data["dateModified"] = rfc3339(p.Post.Date)
		data["mainEntityOfPage"] = map[string]any{"@type": "WebPage", "@id": s.absURL(p.URL)}
		if p.Post.Image != "" {
			data["image"] = s.absURL(p.Post.Image)
		}
	case p.URL == "/":
		data["@type"] = "WebSite"
		data["name"] = s.config.Title
		data["sameAs"] = []string{s.config.XProfile, s.config.GithubProfile, s.config.LinkedinProfile}
	}
	return data
}
