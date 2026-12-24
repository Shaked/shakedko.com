---
name: x-posts
description: Agreed way to show X posts (tweets) on the blog. Use before adding, embedding, restyling or removing a tweet, or changing twitter-embed.html or the X widget script.
---

# X posts

These are Shaked's decisions. Follow them without asking again. If a request
goes against one, do what the request says and update this file in the same
change.

- **Keep X's own live embed.** Do not replace it with a custom card,
  a screenshot or plain text.
- **Readers see each post once.** The words of the post also belong in the
  page's HTML, for search engines and for readers without JavaScript. Keep
  them inside the element that X's script replaces, never beside the embed.
- **Nobody types the text by hand.** A script fetches it from the link to
  the post. The link is all that Shaked has to give.
- **Give a shared post a real title and description** that say what it is
  about, in the language of the post. "Shared from X" is not a title.
- **Load X's script only on pages that contain a post.**

`README.md`, under "Sharing an X post", has the steps for adding one and the
language rules. After a change, load a page with a post in a browser. Check
that the live embed appears and that the text is not shown a second time.
