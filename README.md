# shakedko.com

Personal blog, built by a small Go program and hosted on GitHub Pages.

## Structure

- **_posts_en/**, **_posts_he/** - Posts in Markdown, named `YYYY-MM-DD-title.md`
- **templates/** - HTML, feed, sitemap and text templates
- **assets/** - Styles, scripts, icons and images, copied as they are
- **_config.yml** - Site title, description, author and redirects
- **_data/** - Post type labels and the saved text of X posts
- **cmd/blog/** - The command that builds and serves the site
- **internal/** - The generator, the X post sync and their tests

Go is the only thing you need. `go.mod` has the version and the libraries.

## Getting Started

```bash
make serve   # http://localhost:4000, follows changes when you reload
make test    # tests the generator and the pages it builds
make build   # writes _site
```

Without Go, `make up` runs the same server in Docker.

A push to `main` deploys the site to https://shakedko.com.

### Keep a preview running

On a Mac with Docker and Caddy, one command builds the site and keeps it served
at `http://127.0.0.1:8081/shakedko/`. It starts at login and restarts if it
stops:

```bash
scripts/preview-service.sh install
```

It serves a copy of the build, so switching branches does not change it. Run
`scripts/preview-service.sh build` to refresh the copy from the current
checkout. `status` shows whether it answers, and `remove` deletes it. It listens
on this machine only. Set `PREVIEW_PORT` or `PREVIEW_PATH` during `install` to
change the address. The other commands, and later installs, reuse what you set.

The Caddy admin address is `127.0.0.1:2021`, so a review tool can show another
build for a while. The next restart brings the installed copy back.

## Comparing with Jekyll

Jekyll built this site until December 2026. `make e2e` takes the last Jekyll
version from the Git history, gives it the current posts, builds the site with
both and compares every file. It needs Docker, and it runs on every pull
request.

The test fails on any difference that `internal/e2e/e2e_test.go` does not list
under `expected`. It ignores what readers never get, such as spacing in the
source, and the colours inside code blocks. When you change the look of the
site on purpose, the two stop matching: list the difference there, or remove the
test once it has done its job.

## Creating New Blog Posts

1. Create a new file in `_posts_en/` or `_posts_he/` with the format: `YYYY-MM-DD-title.md`
2. Add front matter at the top:
   ```yaml
   ---
   layout: post
   title: "Your Post Title"
   date: YYYY-MM-DD HH:MM:SS -0500
   categories: category1 category2
   tags: [tag1, tag2]
   ---
   ```
3. Write your content in Markdown below the front matter
4. Commit and push to publish

### Sharing an X post

The site shows X's own embed. The deploy workflow also saves the post's text to
`_data/tweets.yml` and puts it inside the embed's markup, where X's script
replaces it. Nothing has to be copied by hand.

X-post entries are language-specific. Create the document in exactly one
collection and include the original URL in `xlink`:

- English posts go in `_posts_en/` and are published under `/`.
- Hebrew posts go in `_posts_he/` and are published under `/he/`.

The collection defaults set the effective `lang` value (`en` or `he`). Do not
copy an X-post document into the other collection. If a document declares
`lang` explicitly, it must match its collection. Use the canonical status URL
without fragments (for example, no trailing `#`). Run
`make build` before committing; it rejects duplicate X posts and
collection/language mismatches.

## Content for LLMs and agents

The build publishes these next to the HTML pages, so new posts need no extra
steps:

- `/llms.txt` lists every post with its summary. Its introduction is the
  `description` in `_config.yml`.
- `/llms-full.txt` holds the full text of all posts.
- Every post has a Markdown copy at its own address with `.md` in place of the
  trailing slash, such as `/2018/01/22/discipline.md`.
- `/robots.txt` and `/sitemap.xml` help crawlers find everything.

## Redirecting Old URLs

If you're migrating content from an old blog and want to preserve old URLs, you can use the `redirect_from` feature:

1. Add a `redirect_from` field to your post's front matter with a list of old URLs:
   ```yaml
   ---
   layout: post
   title: "Your Post Title"
   date: 2013-11-23 10:00:00 -0500
   redirect_from:
     - /2013/Nov/23/old-url.html
     - /old-blog/2013/old-url.html
   ---
   ```

2. The build creates HTML files at those old URLs that redirect to your new post URL.

3. Example: A post created as `_posts_en/2013-11-23-tinder-privacy-issues.md` will be available at `/2013/11/23/tinder-privacy-issues/`, but can also redirect from `/2013/Nov/23/tinder-privacy-issues.html` by adding it to `redirect_from`.

See `_posts_en/2013-11-23-tinder-privacy-issues.md` for a working example.
