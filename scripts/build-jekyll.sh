#!/usr/bin/env bash
# Builds the current posts with the site's last Jekyll version, at the root and
# under a subpath, into OUT/root and OUT/subpath.
set -euo pipefail

last_jekyll_commit=40dfd30e18355529f58176bad73c75d016ed3534
image=shakedko-jekyll

[ $# = 1 ] || { echo "Usage: scripts/build-jekyll.sh OUT" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
rm -rf "$1/source" "$1/root" "$1/subpath"
mkdir -p "$1/source" "$1/root" "$1/subpath"
out=$(cd "$1" && pwd)

git -C "$root" archive "$last_jekyll_commit" | tar -x -C "$out/source"
for content in _posts_en _posts_he _data/tweets.yml assets/examples assets/files assets/icons assets/images; do
  rm -rf "${out:?}/source/$content"
  cp -R "$root/$content" "$out/source/$content"
done

docker build --tag "$image" --file - "$out/source" <<'DOCKERFILE'
FROM ruby:3.4
WORKDIR /gems
COPY Gemfile Gemfile.lock ./
COPY gems gems
RUN bundle install
ENV BUNDLE_GEMFILE=/gems/Gemfile JEKYLL_ENV=production LANG=C.UTF-8 HOME=/tmp
DOCKERFILE

docker run --rm --user "$(id -u):$(id -g)" --volume "$out:/out" --workdir /out/source "$image" sh -c '
  bundle exec jekyll build --destination /out/root &&
  bundle exec jekyll build --destination /out/subpath --baseurl /shakedko'
rm -rf "$out/source"
