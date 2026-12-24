---
name: site-design
description: Agreed look and behaviour of the blog. Use before changing CSS, layouts, includes, code blocks, images, or anything a reader sees, in English or Hebrew.
---

# Site design

These are Shaked's decisions. Follow them without asking again. If a request
goes against one, do what the request says and update this file in the same
change.

## Style

- Keep the current style: white surfaces, purple accents, simple cards.
  Improve it in place. Do not redesign it.
- Take colours, spacing, radii and shadows from the custom properties at the
  top of `assets/css/style.scss`. Add a new property only when none fits.

## Hebrew and English

- Every change must work on both. Hebrew pages are right to left.
- Use logical CSS properties (`margin-inline-start`, not `margin-left`), so
  that one rule serves both directions.
- Text in the interface, such as buttons, labels and dates, appears in the
  language of the page.

## Code blocks

- Code is always left to right and left-aligned, on Hebrew pages too. This
  covers inline code.
- Every block has a copy button.
- Blocks with more than one line have line numbers. Selecting or copying the
  code must never include the numbers.
- Code has syntax colours that suit the purple palette and stay easy to read.
  Give each new block a language so that it can be coloured.
- A long or wide block must be comfortable to read on a phone. Readers can
  expand it or open it in full screen.

## Images

- No broken images. Store images in `assets/images/` instead of linking to
  another site's copy, which can disappear.
- An image that fails in a sandbox may only be blocked there. Check it from an
  open network before you remove or replace it.

## Before you call it done

- Look at the built page in a browser, in English and Hebrew, at desktop and
  phone widths.
- For a code block change, also copy a block with the button and by selecting
  it, and compare the result with the source.
- Then follow the review and push rules in `CLAUDE.md`.
