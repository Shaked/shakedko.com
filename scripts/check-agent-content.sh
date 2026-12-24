#!/usr/bin/env sh
set -eu

root=${1:-.}
site_dir=${2:-"$root/_site"}

LC_ALL=C.UTF-8 ruby - "$site_dir" <<'RUBY'
site_dir = ARGV.fetch(0)

def fail(message)
  warn message
  exit 1
end

def read(path)
  fail "#{path}: missing from the built site." unless File.file?(path)
  File.read(path)
end

llms = read(File.join(site_dir, 'llms.txt'))
full = read(File.join(site_dir, 'llms-full.txt'))
sitemap = read(File.join(site_dir, 'sitemap.xml'))
fail 'robots.txt must point to the sitemap.' unless read(File.join(site_dir, 'robots.txt')).match?(%r{^Sitemap: \S+/sitemap\.xml$})

posts = Dir.glob(File.join(site_dir, '**', 'index.html')).select do |path|
  File.read(path).include?('<article class="post"')
end
fail 'no built posts were found.' if posts.empty?

posts.each do |path|
  html = File.read(path)
  markdown = read("#{File.dirname(path)}.md")
  canonical = html[/<link rel="canonical" href="([^"]+)"/, 1]
  link = html[/<link rel="alternate" type="text\/markdown"[^>]* href="([^"]+)"/, 1]

  fail "#{path}: no link to its Markdown copy." unless link
  fail "#{path}: Markdown link does not match its address." unless "#{canonical.chomp('/')}.md".end_with?(link)
  fail "#{path}: missing from llms.txt." unless llms.include?("(#{canonical.chomp('/')}.md)")
  fail "#{path}: missing from llms-full.txt." unless full.include?("Source: #{canonical}\n")
  fail "#{path}: missing from sitemap.xml." unless sitemap.include?("<loc>#{canonical}</loc>")
  fail "#{path}: Markdown copy does not name its page." unless markdown.include?("url: #{canonical}\n")
  fail "#{path}: Markdown copy contains an unrendered Liquid tag." if markdown.include?('{%')
  fail "#{path}: Markdown copy contains a site-relative link." if markdown.match?(%r{\]\(/(?!/)})
end
RUBY
