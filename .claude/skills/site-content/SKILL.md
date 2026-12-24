---
name: site-content
description: Agreed rules for writing, search metadata and agent access on the blog. Use before writing or editing posts, titles, descriptions, structured data, feeds, llms.txt, Markdown copies, robots.txt or the sitemap.
---

# Site content

These are Shaked's decisions. Follow them without asking again. If a request
goes against one, do what the request says and update this file in the same
change.

## Writing and search

- Posts are in Shaked's own voice. Do not rewrite them to fix style, and do
  not add text that sounds generated.
- Use the full name, Shaked Klein Orbach, for the author everywhere it
  appears, including metadata and structured data.
- Help search with accurate titles, descriptions and author data. Do not add
  slogans, self-praise, repeated keywords or a biography to every post.

## People and agents

- The site is for people first. Agent access must not change what a reader
  sees.
- Agents get the same content in plain form: an `llms.txt` index and
  a Markdown copy of every post.
- The build generates these files. A new post must need no extra step, and
  nobody edits a generated copy.
- Anything a post can contain, such as an embed, must also make sense in its
  Markdown copy.
- Repository files, such as setup notes and scripts, are not published.
