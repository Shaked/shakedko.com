---
name: x-posts
description: Agreed way to show X posts (tweets) on the blog. Use before adding, embedding, restyling or removing a tweet, or changing templates/x-embed.html or the X widget script.
---

# X posts

**Bold** rules are Shaked's decisions. The rest is how to apply them. Follow
both without asking again. If Shaked asks for something that goes against one,
do it and update this file in the same change.

- **Keep X's own live embed.** Do not replace it with a custom card,
  a screenshot or plain text.
- **Readers see each post once.** The words of the post also belong in the
  page's HTML, for search engines and for readers without JavaScript. Keep
  them inside the element that X's script replaces, never beside the embed.
- **Nobody types the text by hand.** A script fetches it from the link to
  the post. The link is all that Shaked has to give.
- **Do not invent a title, description, category or tag for a post.** Leave
  existing ones as they are. If a new entry needs one, ask Shaked for it.

`README.md`, under "Sharing an X post", has the steps for adding one and the
language rules. After a change, load a page with a post in a browser. Check
that the live embed appears and that the text is not shown a second time.
