package site

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

var (
	xInclude     = regexp.MustCompile(`\{%-?\s*include\s+twitter-embed\.html\s+username="([^"]*)"\s+status_id="(\d+)"\s*-?%\}`)
	anyInclude   = regexp.MustCompile(`\{%-?\s*include\b.*`)
	instagram    = regexp.MustCompile(`(?s)<blockquote class="instagram-media"[^>]*data-instgrm-permalink="([^"]+)".*?</blockquote>`)
	scriptTag    = regexp.MustCompile(`(?ms)^<script\b.*?</script>[ \t]*\n?`)
	rootRelative = regexp.MustCompile(`\]\(/([^/])`)
)

// checkIncludes rejects an include that would otherwise show as plain text.
func checkIncludes(post *Post) error {
	var err error
	mapProse(post.Body, func(prose string) string {
		if unknown := anyInclude.FindString(xInclude.ReplaceAllString(prose, "")); unknown != "" {
			err = errors.Join(err, fmt.Errorf("%s: cannot read %s", post.file, unknown))
		}
		return prose
	})
	return err
}

// article is a post as Markdown that makes sense outside the site.
func (s *Site) article(post *Post) string {
	body := strings.TrimSpace(mapProse(post.Body, func(prose string) string {
		prose = replaceSubmatches(xInclude, prose, func(m []string) string {
			return s.quoteTweet(m[2], fmt.Sprintf("[Post by @%s on X](https://x.com/%s/status/%s)", m[1], m[1], m[2]))
		})
		prose = instagram.ReplaceAllString(prose, "[Post on Instagram]($1)")
		prose = scriptTag.ReplaceAllString(prose, "")
		return rootRelative.ReplaceAllString(prose, "]("+s.config.URL+s.base+"/$1")
	}))
	if id := path.Base(post.XLink); post.XLink != "" && !strings.Contains(body, "/status/"+id) {
		body = strings.TrimSpace(body + "\n\n" + s.quoteTweet(normalizeXLink(post.XLink), "[Original post on X]("+post.XLink+")"))
	}
	return fmt.Sprintf("# %s\n\n%s\n", post.Title, body)
}

// quoteTweet quotes the saved text of an X post above its link.
func (s *Site) quoteTweet(id, link string) string {
	text := s.tweets[id].Text
	if text == "" {
		return link
	}
	var quote strings.Builder
	for line := range strings.Lines(strings.TrimSpace(text)) {
		quote.WriteString(strings.TrimRight("> "+line, " \n") + "\n")
	}
	return quote.String() + ">\n> " + link
}

func replaceSubmatches(pattern *regexp.Regexp, text string, replace func([]string) string) string {
	return pattern.ReplaceAllStringFunc(text, func(match string) string {
		return replace(pattern.FindStringSubmatch(match))
	})
}

func (s *Site) markdownCopy(post *Post) ([]byte, error) {
	head := struct {
		Title        string   `yaml:"title"`
		Author       string   `yaml:"author,omitempty"`
		Date         string   `yaml:"date"`
		Lang         string   `yaml:"lang"`
		Tags         []string `yaml:"tags,omitempty"`
		URL          string   `yaml:"url"`
		OriginalPost string   `yaml:"original_post,omitempty"`
	}{post.Title, post.Author, post.Date.Format(time.DateOnly), post.Lang, post.Tags, s.absURL(post.URL), post.XLink}
	var out bytes.Buffer
	out.WriteString("---\n")
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := errors.Join(encoder.Encode(head), encoder.Close()); err != nil {
		return nil, err
	}
	out.WriteString("---\n\n" + s.article(post))
	return out.Bytes(), nil
}

// fullText is /llms-full.txt, every post in one file.
func (s *Site) fullText() []byte {
	sections := []string{fmt.Sprintf("# %s\n\n> %s\n", s.config.Title, s.config.Description)}
	for _, post := range s.allPosts() {
		sections = append(sections, fmt.Sprintf("%s\nSource: %s\n", s.article(post), s.absURL(post.URL)))
	}
	return []byte(strings.Join(sections, "\n---\n\n"))
}
