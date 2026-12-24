# frozen_string_literal: true

Gem::Specification.new do |spec|
  spec.name = "jekyll-agent-markdown"
  spec.version = "0.1.0"
  spec.summary = "Publishes Markdown copies of posts for LLMs and agents"
  spec.authors = ["Shaked Klein Orbach"]
  spec.files = ["lib/jekyll-agent-markdown.rb"]
  spec.required_ruby_version = ">= 2.7"
  spec.add_runtime_dependency "jekyll", ">= 3.8", "< 5.0"
end
