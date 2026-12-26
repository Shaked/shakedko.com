// Command blog builds shakedko.com, serves it locally and saves the text of
// the X posts it embeds.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Shaked/shakedko.com/internal/site"
	"github.com/Shaked/shakedko.com/internal/xposts"
)

const usage = `Usage: blog COMMAND [FLAGS]

build    Write the site to _site
serve    Serve the site at http://localhost:4000 and follow changes
sync-x   Save the text of X posts that are embedded but not saved yet
`

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		log.Fatalf("blog: %v", err)
	}
}

func run(command string, args []string) error {
	flags := flag.NewFlagSet("blog "+command, flag.ExitOnError)
	switch command {
	case "build":
		base := flags.String("baseurl", "", "path the site is served under, such as /shakedko")
		out := flags.String("out", "_site", "folder to write, which is emptied first")
		version := flags.String("version", "", "commit to show in the footer")
		_ = flags.Parse(args)
		return build(*base, *out, *version)
	case "serve":
		address := flags.String("addr", "localhost:4000", "address to listen on")
		_ = flags.Parse(args)
		log.Printf("Serving http://%s", *address)
		return http.ListenAndServe(*address, site.NewPreview(os.DirFS(".")))
	case "sync-x":
		refresh := flags.Bool("refresh", false, "fetch saved posts again")
		_ = flags.Parse(args)
		return xposts.Sync(".", *refresh)
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}

func build(base, out, version string) error {
	files, err := site.Build(os.DirFS("."), base, time.Now(), version)
	if err != nil {
		return err
	}
	if err := empty(out); err != nil {
		return err
	}
	for name, data := range files {
		target := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	log.Printf("Wrote %d files to %s", len(files), out)
	return nil
}

// empty removes an earlier build. It keeps the folder itself, which a running
// preview may be serving.
func empty(out string) error {
	entries, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(out, "llms.txt")); len(entries) > 0 && err != nil {
		return fmt.Errorf("%s holds something other than a built site, so it was left alone", out)
	}
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(out, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
