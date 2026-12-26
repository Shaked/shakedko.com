package xposts

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Shaked/shakedko.com/internal/site"
	"go.yaml.in/yaml/v4"
)

const id = "1987138427695804731"

func read(t *testing.T, file string) map[string]site.Tweet {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]site.Tweet
	if err := yaml.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestSavedPostsSurviveRewriting(t *testing.T) {
	saved := read(t, "../../_data/tweets.yml")
	data, err := encode(saved)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "tweets.yml")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if again := read(t, file); !reflect.DeepEqual(saved, again) {
		t.Errorf("saved posts changed:\n%v\n%v", saved, again)
	}
}

func TestSync(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("url"); !strings.HasSuffix(got, "/"+id) {
			t.Errorf("asked for %s", got)
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, `{"author_name":"Shaked","author_url":"https://twitter.com/shakedko","html":"<blockquote><p lang=\"iw\" dir=\"rtl\">A &amp; <a href=\"https://twitter.com/x?ref_src=twsrc\">@x</a><br><br>B 🧵 <a href=\"https://t.co/abc\">https://t.co/abc</a> <a href=\"https://t.co/p\">pic.twitter.com/p</a></p>&mdash; Shaked</blockquote>"}`)
	}))
	defer server.Close()

	root := t.TempDir()
	file := filepath.Join(root, "_data", "tweets.yml")
	for name, text := range map[string]string{
		"_data/tweets.yml":          "{}\n",
		"_posts_he/2025-11-08-x.md": "---\nxlink: https://x.com/a/status/" + id + "\n---\n{% include twitter-embed.html username=\"a\" status_id=\"" + id + "\" %}\n",
	} {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(answer int, refresh bool) site.Tweet {
		t.Helper()
		status = answer
		if err := sync(root, server.URL, refresh); err != nil {
			t.Fatal(err)
		}
		return read(t, file)[id]
	}
	if got := run(http.StatusInternalServerError, false); !reflect.DeepEqual(got, site.Tweet{}) {
		t.Errorf("a failed answer was saved: %+v", got)
	}
	want := site.Tweet{
		Author: "Shaked", Handle: "shakedko", Date: "2025-11-08T12:41:35Z", Lang: "he",
		Text: "A & @x\n\nB", HTML: `<p>A &amp; <a href="https://twitter.com/x" rel="noopener noreferrer">@x</a></p><p>B</p>`,
		Thread: true, HasMedia: true, Links: []string{"https://t.co/abc"},
	}
	if got := run(http.StatusOK, false); !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
	if got := run(http.StatusNotFound, true); !reflect.DeepEqual(got, want) {
		t.Errorf("a removed post lost its saved text: %+v", got)
	}
}
