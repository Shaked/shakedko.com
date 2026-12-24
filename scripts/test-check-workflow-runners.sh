#!/usr/bin/env sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "$script_dir/.." && pwd)
validator="$script_dir/check-workflow-runners.sh"
fixture=$(mktemp -d "${TMPDIR:-/tmp}/check-workflow-runners.XXXXXX")
trap 'rm -rf "$fixture"' EXIT HUP INT TERM
mkdir -p "$fixture/.github/workflows"

write_workflow() {
  printf 'on: %s\njobs:\n  build:\n    %s\n' "$1" "$2" > "$fixture/.github/workflows/test.yml"
}

expect_success() {
  write_workflow "$2" "$3"
  "$validator" "$fixture" || { printf 'expected success: %s\n' "$1" >&2; exit 1; }
}

expect_failure() {
  write_workflow "$2" "$3"
  if "$validator" "$fixture" 2>/dev/null; then
    printf 'expected failure: %s\n' "$1" >&2
    exit 1
  fi
}

"$validator" "$root"

expect_success 'GitHub-hosted machine' push 'runs-on: ubuntu-latest'
expect_success 'pull requests on a GitHub-hosted machine' '[push, pull_request]' 'runs-on: ubuntu-24.04-arm'
expect_success 'workflow from this repository' push 'uses: ./.github/workflows/other.yml'

expect_failure 'self-hosted label' push 'runs-on: self-hosted'
expect_failure 'list of labels' push 'runs-on: [self-hosted, linux]'
expect_failure 'custom label' push 'runs-on: my-machine'
expect_failure 'label that only starts like a hosted one' push 'runs-on: ubuntu-latest-mine'
expect_failure 'runner group' push 'runs-on: { group: mine }'
expect_failure 'label chosen while running' push 'runs-on: "${{ vars.RUNNER }}"'
expect_failure 'missing machine' push 'steps: []'
expect_failure 'workflow from another repository' push 'uses: someone/else/.github/workflows/ci.yml@main'
expect_failure 'privileged pull request event' '[pull_request_target]' 'runs-on: ubuntu-latest'
expect_failure 'privileged pull request event with settings' '{ pull_request_target: { types: [opened] } }' 'runs-on: ubuntu-latest'
expect_failure 'privileged follow-up event' '{ workflow_run: { workflows: [CI] } }' 'runs-on: ubuntu-latest'
