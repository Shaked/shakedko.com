# Agent instructions

For any change that affects the rendered blog, run the normal checks and the
local checkout's `make review` target when available. Verify the private review
succeeds, include its emitted URL in the final response, and do not push until
the user explicitly approves the push after that successful private review.

Never commit machine-specific paths, hostnames, addresses, network topology, or
credentials. Keep local integrations in the checkout's Git-local support area.

Agreed design, content and X-post decisions are in `.claude/skills/*/SKILL.md`.
Read the matching one before you change the site. When the user makes a new
lasting decision, record it there in the same change instead of asking again
next time. This repository is public, so keep private remarks out.
