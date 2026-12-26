// Package xposts keeps a local copy of the text of every X post the site
// embeds, so the words are in the page itself and not only in X's widget.
package xposts

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Shaked/shakedko.com/internal/site"
	"go.yaml.in/yaml/v4"
)

const (
	oembed = "https://publish.x.com/oembed"
	header = "# Saved X posts, keyed by status ID. Written by `blog sync-x`.\n---\n"
)

var errGone = errors.New("not available on X")

// Sync fetches the posts that are not saved yet, or all of them. A post that X
// does not return is skipped, because its embed works without the saved text.
func Sync(root string, refresh bool) error { return sync(root, oembed, refresh) }

func sync(root, endpoint string, refresh bool) error {
	file := filepath.Join(root, "_data", "tweets.yml")
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	saved := map[string]site.Tweet{}
	if err := yaml.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	ids, err := referencedIDs(os.DirFS(root))
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	changed := false
	for _, id := range ids {
		known, found := saved[id]
		if found && !refresh {
			continue
		}
		tweet, err := fetch(client, endpoint, id)
		if errors.Is(err, errGone) && !found {
			tweet, err = site.Tweet{Unavailable: true}, nil
		}
		if err != nil {
			log.Printf("%s: skipped (%v)", id, err)
			continue
		}
		if !found || !reflect.DeepEqual(known, tweet) {
			saved[id], changed = tweet, true
			log.Printf("saved %s (@%s)", id, tweet.Handle)
		}
	}
	if !changed {
		return nil
	}
	out, err := encode(saved)
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o644)
}

var reference = regexp.MustCompile(`(?m)^xlink:\s*["']?https?://(?:www\.)?(?:x|twitter)\.com/[^/\s]+/status/(\d+)|twitter-embed\.html[^%]*status_id="(\d+)"`)

func referencedIDs(source fs.FS) ([]string, error) {
	files, err := fs.Glob(source, "_posts_*/*.md")
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, file := range files {
		text, err := fs.ReadFile(source, file)
		if err != nil {
			return nil, err
		}
		for _, match := range reference.FindAllSubmatch(text, -1) {
			if id := string(match[1]) + string(match[2]); !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

// encode writes the newest post first.
func encode(saved map[string]site.Tweet) ([]byte, error) {
	ids := make([]string, 0, len(saved))
	for id := range saved {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(b, a))
	})
	out := bytes.NewBufferString(header)
	for _, id := range ids {
		entry, err := yaml.Marshal(map[string]site.Tweet{id: saved[id]})
		if err != nil {
			return nil, err
		}
		out.Write(entry)
	}
	return out.Bytes(), nil
}

type embed struct {
	HTML       string `json:"html"`
	AuthorName string `json:"author_name"`
	AuthorURL  string `json:"author_url"`
}

// fetch reads one post from X's public oEmbed service.
func fetch(client *http.Client, endpoint, id string) (site.Tweet, error) {
	query := url.Values{"url": {"https://x.com/i/status/" + id}, "omit_script": {"1"}, "dnt": {"1"}}
	response, err := client.Get(endpoint + "?" + query.Encode())
	if err != nil {
		return site.Tweet{}, err
	}
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden, http.StatusNotFound:
		return site.Tweet{}, errGone
	default:
		return site.Tweet{}, errors.New(response.Status)
	}
	var answer embed
	if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
		return site.Tweet{}, err
	}
	return record(answer, id)
}

var (
	paragraph  = regexp.MustCompile(`(?s)<p\b([^>]*)>(.*)</p>`)
	langAttr   = regexp.MustCompile(`lang="([^"]*)"`)
	threadMark = regexp.MustCompile(`\s*(?:&gt;|\x{1F9F5}|\x{1F447})+\s*$`)
	blankLines = regexp.MustCompile(`(?:\s*<br>\s*){2,}`)
	anyTag     = regexp.MustCompile(`<[^>]+>`)
)

func record(answer embed, id string) (site.Tweet, error) {
	match := paragraph.FindStringSubmatch(answer.HTML)
	if match == nil {
		return site.Tweet{}, errors.New("the answer has no text")
	}
	posted, err := site.XStatusTime(id)
	if err != nil {
		return site.Tweet{}, err
	}
	marked, media, links := clean(match[2])
	body := threadMark.ReplaceAllString(marked, "")
	tweet := site.Tweet{
		Author: answer.AuthorName, Handle: path.Base(answer.AuthorURL),
		Date:   posted.Format(time.RFC3339),
		Text:   html.UnescapeString(anyTag.ReplaceAllString(strings.ReplaceAll(body, "<br>", "\n"), "")),
		Thread: body != marked, HasMedia: media, Links: links,
	}
	if lang := langAttr.FindStringSubmatch(match[1]); lang != nil {
		tweet.Lang = lang[1]
	}
	if tweet.Lang == "iw" {
		tweet.Lang = "he"
	}
	for _, part := range blankLines.Split(body, -1) {
		tweet.HTML += "<p>" + strings.TrimSpace(part) + "</p>"
	}
	return tweet, nil
}

var (
	piece       = regexp.MustCompile(`(?s)<a href="([^"]*)"[^>]*>(.*?)</a>|(<br\s*/?>)|([^<]+)`)
	tracking    = regexp.MustCompile(`[?&](?:amp;)?(?:src|ref_src)=.*$`)
	lastLink    = regexp.MustCompile(`\s*<a href="(https://t\.co/\w+)"[^>]*>https://t\.co/\w+</a>$`)
	breakSpaces = regexp.MustCompile(` *<br> *`)
)

// clean rebuilds the post from text, line breaks and links only. The
// pic.twitter.com stub and trailing shortened links come out of the text and
// are kept as facts.
func clean(markup string) (body string, media bool, links []string) {
	var out strings.Builder
	for _, match := range piece.FindAllStringSubmatch(markup, -1) {
		href, label, line, text := match[1], match[2], match[3], match[4]
		switch {
		case line != "":
			out.WriteString("<br>")
		case text != "":
			out.WriteString(escape(text))
		case strings.HasPrefix(label, "pic.twitter.com"), strings.HasPrefix(label, "pic.x.com"):
			media = true
		default:
			fmt.Fprintf(&out, `<a href="%s" rel="noopener noreferrer">%s</a>`, escape(tracking.ReplaceAllString(href, "")), escape(label))
		}
	}
	body = strings.TrimSpace(out.String())
	for match := lastLink.FindStringSubmatchIndex(body); match != nil; match = lastLink.FindStringSubmatchIndex(body) {
		links = append([]string{body[match[2]:match[3]]}, links...)
		body = body[:match[0]]
	}
	return strings.TrimSpace(breakSpaces.ReplaceAllString(body, "<br>")), media, links
}

func escape(markup string) string { return html.EscapeString(html.UnescapeString(markup)) }
