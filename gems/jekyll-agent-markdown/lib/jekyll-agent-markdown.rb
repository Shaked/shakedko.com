# frozen_string_literal: true

require "fileutils"
require "jekyll"
require "yaml"

module AgentMarkdown
  # A generated file that is written as is, without Liquid or Markdown rendering.
  class TextFile < Jekyll::StaticFile
    def initialize(site, url, content)
      super(site, site.source, File.dirname(url), File.basename(url))
      @content = content
    end

    def modified_time
      @site.time
    end

    def write(dest)
      path = destination(dest)
      FileUtils.mkdir_p(File.dirname(path))
      File.write(path, @content)
      true
    end
  end

  # Turns the source of a post into Markdown that makes sense outside the site.
  class PostMarkdown
    FENCED_CODE = /^ {0,3}(`{3,}|~{3,}).*?^ {0,3}\1[`~]*[ \t]*$/m.freeze
    TWEET_INCLUDE = /\{%-?\s*include\s+twitter-embed\.html\s+(.*?)-?%\}/m.freeze
    INSTAGRAM_EMBED = %r{<blockquote class="instagram-media"[^>]*data-instgrm-permalink="([^"]+)".*?</blockquote>}m.freeze
    SCRIPT = %r{^<script\b.*?</script>[ \t]*\n?}m.freeze
    ROOT_RELATIVE_LINK = %r{\]\(/(?!/)}.freeze

    def initialize(site, doc)
      @base_url = "#{site.config["url"]}#{site.config["baseurl"]}"
      @tweets = site.data["tweets"] || {}
      @doc = doc
    end

    def to_s
      "#{front_matter}---\n\n#{article}"
    end

    def article
      "# #{@doc.data["title"]}\n\n#{body}\n"
    end

    def canonical_url
      "#{@base_url}#{@doc.url}"
    end

    private

    def front_matter
      {
        "title" => @doc.data["title"],
        "author" => @doc.data["author"],
        "date" => @doc.date.strftime("%Y-%m-%d"),
        "lang" => @doc.data["lang"],
        "tags" => @doc.data["tags"],
        "url" => canonical_url,
        "original_post" => @doc.data["xlink"],
      }.compact.to_yaml(:line_width => -1)
    end

    def body
      text = outside_fenced_code(@doc.content) { |prose| clean(prose) }.strip
      xlink = @doc.data["xlink"]
      return text if xlink.nil? || text.include?("/status/#{File.basename(xlink)}")

      "#{text}\n\n#{quote_tweet(File.basename(xlink), "[Original post on X](#{xlink})")}".strip
    end

    def outside_fenced_code(text)
      result = +""
      position = 0
      text.scan(FENCED_CODE) do
        match = Regexp.last_match
        result << yield(text[position...match.begin(0)]) << match[0]
        position = match.end(0)
      end
      result << yield(text[position..-1])
    end

    def clean(prose)
      prose
        .gsub(TWEET_INCLUDE) { tweet(Regexp.last_match(1)) }
        .gsub(INSTAGRAM_EMBED) { "[Post on Instagram](#{Regexp.last_match(1)})" }
        .gsub(SCRIPT, "")
        .gsub(ROOT_RELATIVE_LINK, "](#{@base_url}/")
    end

    def tweet(attributes)
      values = attributes.scan(/(\w+)="([^"]*)"/).to_h
      username = values.fetch("username")
      status_id = values.fetch("status_id")
      quote_tweet(status_id, "[Post by @#{username} on X](https://x.com/#{username}/status/#{status_id})")
    end

    # The stored text of the post above its link, or only the link without one.
    def quote_tweet(status_id, link)
      text = @tweets.dig(status_id, "text")
      return link unless text

      quote = text.strip.lines(:chomp => true).map { |line| "> #{line}".rstrip }
      [*quote, ">", "> #{link}"].join("\n")
    end
  end

  # Adds a Markdown copy next to every post, and /llms-full.txt with all of them.
  # Templates can link to a copy through the post's `markdown_url`.
  class Generator < Jekyll::Generator
    safe true
    priority :low

    COLLECTIONS = %w(posts_en posts_he).freeze

    def generate(site)
      sections = posts(site).map do |doc|
        doc.data["markdown_url"] = "#{doc.url.chomp("/")}.md"
        markdown = PostMarkdown.new(site, doc)
        path = Jekyll::URL.unescape_path(doc.data["markdown_url"])
        site.static_files << TextFile.new(site, path, markdown.to_s)
        "#{markdown.article}\nSource: #{markdown.canonical_url}\n"
      end

      site.static_files << TextFile.new(site, "/llms-full.txt", full_text(site, sections))
    end

    private

    def posts(site)
      COLLECTIONS.flat_map do |name|
        site.collections.fetch(name).docs.select(&:published?).sort_by(&:date).reverse
      end
    end

    def full_text(site, sections)
      ["# #{site.config["title"]}\n\n> #{site.config["description"]}\n", *sections].join("\n---\n\n")
    end
  end
end
