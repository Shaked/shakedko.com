Requires the stack and its required skills.
# Agent instructions

## Review before push

For any change that affects the rendered blog:

1. Run the normal checks and the local checkout's `make review` target when available.
2. Verify the private review succeeds, and include its emitted URL in the final response.
3. Do not push until the user explicitly approves the push after that successful private review.

## This repository is public

- Never commit machine-specific paths, hostnames, addresses, network topology, or credentials.
- Keep local integrations in the checkout's Git-local support area.
- Keep private remarks out.

## Agreed decisions

- Design, content and X-post decisions are in `.claude/skills/*/SKILL.md`. Read the matching one before you change the site.
- When the user makes a new lasting decision, record it there in the same change instead of asking again next time.
