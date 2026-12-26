---
name: site-design
description: Agreed look and behaviour of the blog. Use before changing CSS, layouts, includes, code blocks, images, or anything a reader sees, in English or Hebrew.
---

# Site design

**Bold** rules are Shaked's decisions. The rest is how to apply them. Follow
both without asking again. If Shaked asks for something that goes against one,
do it and update this file in the same change.

## Style

- **Do not change the content.** Improve only how it looks. Do not add, remove or
  reword titles, labels, categories, tags or text. See the `site-content`
  skill.
- **Keep the current style** of white surfaces, purple accents and simple
  cards. Improve it in place. Do not redesign it.
- Take colours, spacing, radii and shadows from the custom properties at the
  top of `assets/css/style.css`. Add a new property only when none fits.

## Last update

- **The footer shows when the site was last deployed, very small and only there
  for those who look.** It has the build time and the short commit, which links
  to GitHub. The deploy fills in both.
- **It says how long ago that was, such as "Deployed 2 hours ago".** The browser
  works out the age. The date shows on hover, and in place of the age when
  scripts are off.

## Hebrew and English

- Every change must work on both. Hebrew pages are right to left.
- Use logical CSS properties (`margin-inline-start`, not `margin-left`), so
  that one rule serves both directions.
- Text in the interface, such as buttons, labels and dates, appears in the
  language of the page.

## Code blocks

- **Code is always left to right**, on Hebrew pages too. This covers inline
  code.
- **Every block has a copy button.**
- **Code has line numbers that are never selected or copied.** One-line blocks
  do not need them.
- **Code is coloured and easy to read.** Use colours that suit the purple
  palette. Do this in the styles and scripts, never by editing a post.
- **Long or wide code reads well on a phone.** Readers can expand it or open
  it in full screen.

## Images

- **No broken images.** Store new images in `assets/images/` instead of linking to
  another site's copy, which can disappear.
- The page hides an image that fails to load. Leave the image in the post, and
  report it.
- An image that fails in a sandbox may only be blocked there. Check it from an
  open network before you call it broken.

## Browser caches

- Browsers keep styles and scripts for hours. Link them with the `?v=` build
  time, as `templates/page.html` does, so that a deploy shows at once.

## Before you call it done

- Look at the built page in a browser, in English and Hebrew, at desktop and
  phone widths.
- For a code block change, also copy a block with the button and by selecting
  it, and compare the result with the source.
- Then follow the review and push rules in `AGENTS.md`.
