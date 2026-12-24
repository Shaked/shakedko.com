#!/usr/bin/env sh
set -eu

site_dir=${1:-_site}
css="$site_dir/assets/css/style.css"

fail() {
  printf '%s\n' "$1" >&2
  exit 1
}

[ -f "$css" ] || fail "compiled CSS is missing: $css"
[ -f "$site_dir/assets/js/code-blocks.js" ] || fail 'code block script is missing from the site.'

# Print the declarations of every rule whose selector list is exactly $1.
rule() {
  tr '\n' ' ' < "$css" | tr '}' '\n' | sed 's/^ *//' | grep -F "$1 {" || true
}

shared=$(rule '.post-content code, .post-content pre')
printf '%s' "$shared" | grep -q 'direction: ltr' || fail 'code must be left to right on every page.'
printf '%s' "$shared" | grep -q 'unicode-bidi: isolate' || fail 'code must be isolated from right-to-left text.'
rule '.post-content pre' | grep -q 'white-space: pre-wrap' || fail 'long code lines must wrap.'

pages=$(find "$site_dir" -name '*.html' -exec grep -l 'itemprop="articleBody"' {} +)
[ -n "$pages" ] || fail 'no generated posts were found.'
with_code=0
while IFS= read -r page; do
  if grep -q '<pre' "$page"; then
    with_code=$((with_code + 1))
    grep -q 'assets/js/code-blocks.js?v=[0-9]' "$page" || fail "$page: code block script is not loaded with a version."
    grep -q 'assets/css/style.css?v=[0-9]' "$page" || fail "$page: stylesheet needs a version, or browsers keep the old one after a deploy."
  fi
done <<EOF
$pages
EOF
[ "$with_code" -gt 0 ] || fail 'no generated posts with code were found.'
