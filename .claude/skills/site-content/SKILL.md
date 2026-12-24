---
name: site-content
description: Agreed rules for writing, search metadata and agent access on the blog. Use before writing or editing posts, titles, descriptions, structured data, feeds, llms.txt, Markdown copies, robots.txt or the sitemap.
---

# Site content

**Bold** rules are Shaked's decisions. The rest is how to apply them. Follow
both without asking again. If Shaked asks for something that goes against one,
do it and update this file in the same change.

## Content belongs to Shaked

- **Do not change the content.** Work on the site improves only how it looks,
  unless Shaked asks for a content change in so many words.
- Content is everything a reader reads: post text, titles, summaries, dates,
  categories, tags and labels. It includes adding a category label such as
  "בינה מלאכותית" to a post that did not show one.
- If you find a mistake or a gap in the content, report it. Do not fix it.
- **Nothing on the site sounds generated or promotional.** Do not add slogans,
  self-praise or repeated keywords.

## Search

- Use the full name, Shaked Klein Orbach, for the author in metadata and
  structured data.
- Build metadata from what the post already says. Do not write new titles or
  descriptions for it.

## People and agents

- **The site is easy to read for people and for agents.** Agent access must not
  change what a reader sees.
- Agents get the same content in plain form: an `llms.txt` index and
  a Markdown copy of every post.
- The build generates the copies. A new post must need no extra step, and
  nobody edits a generated copy.
- Anything a post can contain, such as an embed, must also make sense in its
  Markdown copy.
