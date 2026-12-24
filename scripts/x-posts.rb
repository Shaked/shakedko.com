#!/usr/bin/env ruby
# Keeps a local copy of the text of every X post the site embeds, so the words
# are in the page itself and not only in X's widget.
#
#   ruby scripts/x-posts.rb sync             fetch posts referenced but not saved yet
#   ruby scripts/x-posts.rb sync --refresh   fetch all of them again
#
# The deploy workflow runs sync before each build, so this never has to be done
# by hand. If X can't be reached, the build goes on and the embed still works.
require 'cgi'
require 'json'
require 'open-uri'
require 'time'
require 'yaml'

module XPosts
  ROOT = ENV.fetch('X_POSTS_ROOT', File.expand_path('..', __dir__))
  DATA = File.join(ROOT, '_data', 'tweets.yml')
  ENDPOINT = 'https://publish.x.com/oembed'.freeze
  HEADER = "# Saved X posts, keyed by status ID. Written by scripts/x-posts.rb.\n".freeze

  module_function

  def status_id(url)
    url.to_s[%r{\Ahttps?://(?:www\.)?(?:x|twitter)\.com/[^/]+/status/(\d+)}, 1]
  end

  def posted_at(id)
    Time.at(0, (id.to_i >> 22) + 1_288_834_974_657, :millisecond).utc
  end

  def referenced_ids
    Dir.glob(File.join(ROOT, '_posts_{en,he}', '*.{md,markdown}')).sort.flat_map do |path|
      text = File.read(path, encoding: 'UTF-8')
      [status_id(text[/^xlink:\s*["']?(\S+?)["']?\s*$/, 1])] +
        text.scan(/twitter-embed\.html[^%]*status_id="(\d+)"/).flatten
    end.compact.uniq
  end

  def load_data
    File.exist?(DATA) ? (YAML.safe_load(File.read(DATA, encoding: 'UTF-8')) || {}) : {}
  end

  def save(data)
    sorted = data.sort_by { |id, _| -id.to_i }.to_h
    File.write(DATA, HEADER + YAML.dump(sorted, line_width: -1))
  end

  # X's public oEmbed service. Returns nil when the post is gone or private.
  def fetch(id)
    query = URI.encode_www_form(url: "https://x.com/i/status/#{id}", omit_script: 1, dnt: 1)
    json = JSON.parse(URI.parse("#{ENDPOINT}?#{query}").read)
    record(json, id)
  rescue OpenURI::HTTPError => e
    raise unless e.message.start_with?('403', '404')
  end

  def record(json, id)
    markup = json.fetch('html')
    lang = markup[/<p lang="([^"]*)"/, 1]
    body, media, links = clean(markup[%r{<p\b[^>]*>(.*)</p>}m, 1])
    thread = !body.sub!(/\s*(?:&gt;|\u{1F9F5}|\u{1F447})+\s*\z/, '').nil?
    entry = {
      'author' => json.fetch('author_name'),
      'handle' => json.fetch('author_url').split('/').last,
      'date' => posted_at(id).iso8601,
      'lang' => lang == 'iw' ? 'he' : lang,
      'text' => plain(body),
      'html' => body.split(/(?:\s*<br>\s*){2,}/).map { |paragraph| "<p>#{paragraph.strip}</p>" }.join
    }
    entry['thread'] = true if thread
    entry['has_media'] = true if media
    entry['links'] = links if links.any?
    entry
  end

  # Rebuilds the post from text, line breaks and links only. The pic.twitter.com
  # stub and trailing shortened links come out of the text and are kept as facts.
  def clean(markup)
    media = false
    parts = markup.scan(%r{<a href="([^"]*)"[^>]*>(.*?)</a>|(<br\s*/?>)|([^<]+)}m).map do |href, label, line, text|
      if line then '<br>'
      elsif text then escape(text)
      elsif label.start_with?('pic.twitter.com', 'pic.x.com')
        media = true
        ''
      else %(<a href="#{escape(href.sub(/[?&](?:amp;)?(?:src|ref_src)=.*\z/, ''))}" rel="noopener noreferrer">#{escape(label)}</a>)
      end
    end
    body = parts.join.strip
    links = []
    while body.sub!(%r{\s*<a href="(https://t\.co/\w+)"[^>]*>https://t\.co/\w+</a>\z}, '')
      links.unshift(Regexp.last_match(1))
    end
    [body.gsub(/ *<br> */, '<br>').strip, media, links]
  end

  def escape(markup)
    CGI.escapeHTML(CGI.unescapeHTML(markup))
  end

  def plain(body)
    CGI.unescapeHTML(body.gsub('<br>', "\n").gsub(/<[^>]+>/, ''))
  end

  def sync(refresh: false)
    data = load_data
    referenced_ids.each do |id|
      next if data[id] && !refresh

      entry = fetch(id)
      if entry
        data[id] = entry
        puts "saved #{id} (@#{data[id]['handle']})"
      else
        warn "#{id}: not available on X, #{data[id] ? 'keeping the saved copy' : 'the page will show a plain link'}"
        data[id] ||= { 'unavailable' => true }
      end
    rescue OpenURI::HTTPError, SocketError, SystemCallError, Timeout::Error, OpenSSL::SSL::SSLError, JSON::ParserError => e
      warn "#{id}: skipped, X could not be read (#{e.message})"
    end
    save(data)
  end
end

if $PROGRAM_NAME == __FILE__
  case ARGV.shift
  when 'sync' then XPosts.sync(refresh: ARGV.include?('--refresh'))
  else abort File.read(__FILE__)[/^# Keeps.*?(?=^require)/m].gsub(/^# ?/, '')
  end
end
