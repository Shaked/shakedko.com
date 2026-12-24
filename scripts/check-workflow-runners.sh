#!/usr/bin/env sh
set -eu

# This repository is public, so anyone can open a pull request that runs code.
# Every job must therefore run on a throwaway machine that GitHub hosts.

root=${1:-.}

LC_ALL=C.UTF-8 ruby - "$root/.github/workflows" <<'RUBY'
require 'yaml'

HOSTED = /\A(ubuntu|windows|macos)-(latest|\d+(\.\d+)?)(-arm)?\z/
PRIVILEGED_EVENTS = %w[pull_request_target workflow_run].freeze

files = Dir.glob(File.join(ARGV.fetch(0), '*.{yml,yaml}')).sort
abort 'no workflows were found.' if files.empty?

problems = files.flat_map do |file|
  workflow = YAML.safe_load(File.read(file), aliases: true)
  # YAML reads the bare key `on` as true.
  events = workflow.key?('on') ? workflow['on'] : workflow[true]
  names = events.is_a?(Hash) ? events.keys : Array(events)

  found = (names & PRIVILEGED_EVENTS).map { |name| "#{file}: #{name} gives outside pull requests access to this repository." }
  workflow.fetch('jobs').each do |id, job|
    if job.key?('uses')
      found << "#{file}: job #{id} must not call a workflow from another repository." unless job['uses'].start_with?('./')
    elsif !(job['runs-on'].is_a?(String) && job['runs-on'].match?(HOSTED))
      found << "#{file}: job #{id} must name a GitHub-hosted machine in runs-on, such as ubuntu-latest."
    end
  end
  found
end

abort problems.join("\n") unless problems.empty?
RUBY
