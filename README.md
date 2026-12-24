# shakedko.com

Personal blog hosted on GitHub Pages with Jekyll.

## Structure

This repository contains a complete GitHub Pages structure using Jekyll:

- **_config.yml** - Jekyll configuration file
- **_posts/** - Directory for blog posts (use format: YYYY-MM-DD-title.md)
- **_layouts/** - HTML templates for pages
  - default.html - Main page layout
  - post.html - Blog post layout
- **_includes/** - Reusable HTML components
  - header.html - Site header with navigation
  - footer.html - Site footer
- **assets/css/** - Stylesheets
  - style.scss - Custom CSS styles
- **index.html** - Homepage that lists blog posts
- **Gemfile** - Ruby dependencies for local development

## Getting Started

### Viewing on GitHub Pages

Once this is merged to the main branch and GitHub Pages is enabled in repository settings, the site will be available at https://shakedko.com

### Local Development

To run locally:

1. Install Ruby and Bundler
2. Run `bundle install` to install dependencies
3. Run `bundle exec jekyll serve` to start the local server
4. Visit http://localhost:4000 in your browser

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

## Creating New Blog Posts

1. Create a new file in `_posts/` with the format: `YYYY-MM-DD-title.md`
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
`scripts/check-x-post-language.sh` before committing; it rejects duplicate
normalized X URLs and collection/language mismatches.

## Content for LLMs and agents

The build publishes these next to the HTML pages, so new posts need no extra
steps:

- `/llms.txt` lists every post with its summary. Its introduction is the
  `description` in `_config.yml`.
- `/llms-full.txt` holds the full text of all posts.
- Every post has a Markdown copy at its own address with `.md` in place of the
  trailing slash, such as `/2018/01/22/discipline.md`.
- `/robots.txt` and `/sitemap.xml` help crawlers find everything.

The local gem in `gems/jekyll-agent-markdown` writes the Markdown copies.
GitHub Pages ignores `_plugins`, so the code has to be a gem. Run
`make check-agents` after a build to validate the output.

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

2. The `jekyll-redirect-from` plugin will automatically create HTML files at those old URLs that redirect to your new post URL.

3. Example: A post created as `_posts/2013-11-23-tinder-privacy-issues.md` will be available at `/2013/11/23/tinder-privacy-issues/`, but can also redirect from `/2013/Nov/23/tinder-privacy-issues.html` by adding it to `redirect_from`.

See `_posts/2013-11-23-tinder-privacy-issues.md` for a working example.

## Example Blog Post

An example blog post has been created at `_posts/2025-11-09-welcome-to-my-blog.md` demonstrating the structure and Markdown features. You can replace or delete this when you're ready.
