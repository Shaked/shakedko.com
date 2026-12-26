// Package site turns the posts, templates and assets of this repository into
// the static files of shakedko.com.
package site

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// Config is _config.yml.
type Config struct {
	Title           string            `yaml:"title"`
	Description     string            `yaml:"description"`
	URL             string            `yaml:"url"`
	XProfile        string            `yaml:"x_profile"`
	XHandle         string            `yaml:"x_handle"`
	LinkedinProfile string            `yaml:"linkedin_profile"`
	GithubProfile   string            `yaml:"github_profile"`
	GithubHandle    string            `yaml:"github_handle"`
	Redirects       map[string]string `yaml:"redirects"`
}

// PostType is one entry of _data/post_types.yml.
type PostType struct {
	Label map[string]string `yaml:"label"`
	Icon  string            `yaml:"icon"`
}

// Tweet is one entry of _data/tweets.yml, which internal/xposts writes.
type Tweet struct {
	Author      string   `yaml:"author,omitempty"`
	Handle      string   `yaml:"handle,omitempty"`
	Date        string   `yaml:"date,omitempty"`
	Lang        string   `yaml:"lang,omitempty"`
	Text        string   `yaml:"text,omitempty"`
	HTML        string   `yaml:"html,omitempty"`
	Thread      bool     `yaml:"thread,omitempty"`
	HasMedia    bool     `yaml:"has_media,omitempty"`
	Links       []string `yaml:"links,omitempty"`
	Unavailable bool     `yaml:"unavailable,omitempty"`
}

type frontMatter struct {
	Title        string   `yaml:"title"`
	Date         string   `yaml:"date"`
	Tags         []string `yaml:"tags"`
	Author       string   `yaml:"author"`
	Lang         string   `yaml:"lang"`
	Image        string   `yaml:"image"`
	Summary      string   `yaml:"summary"`
	PostType     string   `yaml:"post_type"`
	XLink        string   `yaml:"xlink"`
	Pinned       bool     `yaml:"pinned"`
	Archived     bool     `yaml:"archived"`
	Published    *bool    `yaml:"published"`
	RedirectFrom []string `yaml:"redirect_from"`
}

// Post is a Markdown file with its front matter.
type Post struct {
	Title, Author, Lang, Image, Summary, PostType string
	Tags, RedirectFrom                            []string
	Pinned, Archived                              bool
	Date                                          time.Time
	// XLink is the X post this entry shares, if any.
	XLink string
	// URL is the unescaped address of the page, such as /2018/01/22/discipline/.
	URL string
	// Body is the Markdown below the front matter.
	Body string

	file string
}

// MarkdownURL is the address of the plain Markdown copy.
func (p *Post) MarkdownURL() string { return strings.TrimSuffix(p.URL, "/") + ".md" }

// ID is the address feeds have always used to name the post.
func (p *Post) ID() string { return strings.TrimSuffix(p.URL, "/") }

type collection struct {
	dir, lang string
	url       func(date time.Time, slug string) string
}

var collections = []collection{
	{"_posts_en", "en", func(date time.Time, slug string) string { return date.Format("/2006/01/02/") + slug + "/" }},
	{"_posts_he", "he", func(_ time.Time, slug string) string { return "/" + slug + "/" }},
}

func readYAML(source fs.FS, name string, into any) error {
	data, err := fs.ReadFile(source, name)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// defaultAuthor wrote every post that does not name someone else.
const defaultAuthor = "Shaked Klein Orbach"

// loadPosts returns the published posts by language, newest first.
func loadPosts(source fs.FS) (map[string][]*Post, error) {
	posts := map[string][]*Post{}
	shared := map[string]string{}
	var problems []error
	for _, c := range collections {
		files, err := fs.Glob(source, c.dir+"/*.md")
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			post, err := loadPost(source, file, c)
			if err != nil {
				problems = append(problems, fmt.Errorf("%s: %w", file, err))
				continue
			}
			if post == nil {
				continue
			}
			if post.XLink != "" {
				key := normalizeXLink(post.XLink)
				if first, found := shared[key]; found {
					problems = append(problems, fmt.Errorf("%s: shares the same X post as %s", file, first))
				}
				shared[key] = file
			}
			posts[c.lang] = append(posts[c.lang], post)
		}
		slices.SortStableFunc(posts[c.lang], func(a, b *Post) int { return b.Date.Compare(a.Date) })
	}
	return posts, errors.Join(problems...)
}

var fileName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(\S+)\.md$`)

func loadPost(source fs.FS, file string, c collection) (*Post, error) {
	name := fileName.FindStringSubmatch(path.Base(file))
	if name == nil {
		return nil, errors.New("the file name must look like 2006-01-02-title.md")
	}
	data, err := fs.ReadFile(source, file)
	if err != nil {
		return nil, err
	}
	rest, found := bytes.CutPrefix(data, []byte("---\n"))
	head, body, closed := bytes.Cut(rest, []byte("\n---\n"))
	if !found || !closed {
		return nil, errors.New("front matter is missing")
	}
	var fm frontMatter
	if err := yaml.Unmarshal(head, &fm); err != nil {
		return nil, err
	}
	if fm.Published != nil && !*fm.Published {
		return nil, nil
	}
	if fm.Title == "" {
		return nil, errors.New("title is missing")
	}
	if fm.Lang != "" && fm.Lang != c.lang {
		return nil, fmt.Errorf("lang: %s does not match %s", fm.Lang, c.dir)
	}
	date, err := parseDate(fm.Date)
	if err != nil {
		return nil, err
	}
	if err := checkXDate(fm.XLink, fm.Date, name[1]); err != nil {
		return nil, err
	}
	return &Post{
		Title: fm.Title, Lang: c.lang, Image: fm.Image, Summary: fm.Summary, XLink: fm.XLink,
		Author: orDefault(fm.Author, defaultAuthor), PostType: orDefault(fm.PostType, "thoughts"),
		Tags: fm.Tags, RedirectFrom: fm.RedirectFrom, Pinned: fm.Pinned, Archived: fm.Archived,
		Date: date, URL: c.url(date, name[2]), Body: string(body), file: file,
	}, nil
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// parseDate returns UTC, because the published addresses use the UTC day.
func parseDate(value string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05 -0700", time.RFC3339, time.DateOnly} {
		if date, err := time.Parse(layout, value); err == nil {
			return date.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("date %q must look like 2006-01-02 15:04:05 -0500", value)
}

var xStatus = regexp.MustCompile(`^https?://(?:www\.)?(?:x|twitter)\.com/([^/]+)/status/([1-9]\d*)$`)

func normalizeXLink(link string) string {
	link, _, _ = strings.Cut(link, "?")
	link, _, _ = strings.Cut(link, "#")
	link = strings.TrimRight(link, "/")
	if match := xStatus.FindStringSubmatch(link); match != nil {
		return match[2]
	}
	return link
}

// XStatusTime reads the time of posting out of an X status ID.
func XStatusTime(status string) (time.Time, error) {
	id, err := strconv.ParseInt(status, 10, 64)
	if err != nil || id <= 0 {
		return time.Time{}, fmt.Errorf("%q is not an X status ID", status)
	}
	return time.UnixMilli(id>>22 + 1_288_834_974_657).UTC(), nil
}

// checkXDate makes sure a shared X post carries the exact time of the original.
func checkXDate(link, date, day string) error {
	if link == "" {
		return nil
	}
	posted, err := XStatusTime(normalizeXLink(link))
	if err != nil {
		return fmt.Errorf("xlink: %w", err)
	}
	if want := posted.Format("2006-01-02 15:04:05.000 -0700"); date != want {
		return fmt.Errorf("date must be the time of the X post, %s", want)
	}
	if want := posted.Format(time.DateOnly); day != want {
		return fmt.Errorf("the file name must start with the day of the X post, %s", want)
	}
	return nil
}

var (
	typeKey  = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	iconName = regexp.MustCompile(`^[a-z0-9_-]+\.svg$`)
)

func loadPostTypes(source fs.FS) (map[string]PostType, error) {
	var types map[string]PostType
	if err := readYAML(source, "_data/post_types.yml", &types); err != nil {
		return nil, err
	}
	var problems []error
	for key, kind := range types {
		if !typeKey.MatchString(key) {
			problems = append(problems, fmt.Errorf("post type %q has an invalid name", key))
		}
		for _, c := range collections {
			if strings.TrimSpace(kind.Label[c.lang]) == "" {
				problems = append(problems, fmt.Errorf("post type %s has no %s label", key, c.lang))
			}
		}
		if !iconName.MatchString(kind.Icon) {
			problems = append(problems, fmt.Errorf("post type %s needs a local SVG icon", key))
		} else if _, err := fs.Stat(source, "assets/icons/post-types/"+kind.Icon); err != nil {
			problems = append(problems, fmt.Errorf("post type %s: %w", key, err))
		}
	}
	return types, errors.Join(problems...)
}
