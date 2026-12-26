#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'USAGE'
Usage: scripts/preview-service.sh install|build|status|remove

install  Build the site and keep it served on this Mac, now and at every login
build    Rebuild the served copy from this checkout
status   Show whether the service is loaded and answering
remove   Stop the service and delete its files
USAGE
}

label=com.shakedko.preview
root=$(cd "$(dirname "$0")/.." && pwd)
state=$HOME/.local/share/shakedko-preview
plist=$HOME/Library/LaunchAgents/$label.plist

setting() {
  local saved
  if [ -n "${!1:-}" ]; then
    printf '%s\n' "${!1}"
  elif [ -f "$plist" ] && saved=$(plutil -extract "EnvironmentVariables.$1" raw "$plist" 2>/dev/null); then
    printf '%s\n' "$saved"
  else
    printf '%s\n' "$2"
  fi
}

port=$(setting PREVIEW_PORT 8081)
path=$(setting PREVIEW_PATH /shakedko)
log=$HOME/Library/Logs/shakedko-preview.log
domain=gui/$(id -u)
url=http://127.0.0.1:$port$path/

fail() { printf 'preview: %s\n' "$1" >&2; exit 1; }

find_tool() { command -v "$1" || fail "$1 is not installed"; }

is_loaded() { launchctl print "$domain/$label" >/dev/null 2>&1; }

answers() { curl --fail --silent --max-time 5 --output /dev/null "$url"; }

wait_until() {
  local _
  for _ in $(seq 1 50); do
    if "$@"; then return 0; fi
    sleep 0.2
  done
  return 1
}

is_unloaded() { ! is_loaded; }

unload() {
  is_loaded || return 0
  launchctl bootout "$domain/$label"
  wait_until is_unloaded || fail 'the old service did not stop'
}

build() {
  local compose
  compose=$(find_tool docker-compose)
  (cd "$root" && "$compose" run --rm blog go run ./cmd/blog build --baseurl "$path")
  [ -s "$root/_site/index.html" ] || fail 'the build has no index.html'
  mkdir -p "$state/site"
  rsync -a --delete "$root/_site/" "$state/site/"
}

write_plist() {
  local caddy=$1
  mkdir -p "$(dirname "$plist")" "$(dirname "$log")"
  rm -f "$plist"
  plutil -create xml1 "$plist"
  plutil -insert Label -string "$label" "$plist"
  plutil -insert ProgramArguments -json '[]' "$plist"
  local argument
  for argument in "$caddy" run --config "$state/Caddyfile" --adapter caddyfile; do
    plutil -insert ProgramArguments -string "$argument" -append "$plist"
  done
  plutil -insert EnvironmentVariables -json '{}' "$plist"
  plutil -insert EnvironmentVariables.PREVIEW_PORT -string "$port" "$plist"
  plutil -insert EnvironmentVariables.PREVIEW_PATH -string "$path" "$plist"
  plutil -insert EnvironmentVariables.PREVIEW_SITE -string "$state/site" "$plist"
  plutil -insert RunAtLoad -bool true "$plist"
  plutil -insert KeepAlive -bool true "$plist"
  plutil -insert ThrottleInterval -integer 10 "$plist"
  plutil -insert StandardOutPath -string "$log" "$plist"
  plutil -insert StandardErrorPath -string "$log" "$plist"
}

install_service() {
  local caddy
  caddy=$(find_tool caddy)
  build
  cp "$root/scripts/preview.Caddyfile" "$state/Caddyfile"
  PREVIEW_PORT=$port PREVIEW_PATH=$path PREVIEW_SITE=$state/site \
    "$caddy" validate --config "$state/Caddyfile" --adapter caddyfile >/dev/null 2>&1 ||
    fail 'the Caddy configuration is not valid'
  unload
  if lsof -t -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null; then
    fail "port $port is in use; stop what runs there first"
  fi
  write_plist "$caddy"
  launchctl bootstrap "$domain" "$plist"
  wait_until answers || fail "$url does not answer; see $log"
  printf 'Running: %s\n' "$url"
}

show_status() {
  is_loaded || fail 'the service is not loaded'
  answers || fail "the service is loaded, but $url does not answer; see $log"
  printf 'Running: %s\n' "$url"
}

remove_service() {
  unload
  rm -f "$plist"
  rm -rf "$state"
  printf 'Removed.\n'
}

case "${1:-}" in
  install) install_service ;;
  build) build ;;
  status) show_status ;;
  remove) remove_service ;;
  *) usage >&2; exit 2 ;;
esac
