{% for post in include.posts -%}
{% assign status_id = post.xlink | split: "/" | last -%}
{% assign tweet = site.data.tweets[status_id] -%}
- [{{ post.title }}]({{ post.markdown_url | default: post.url | absolute_url }}): {{ post.date | date: "%Y-%m-%d" }}{% if post.summary %}. {{ post.summary | markdownify | strip_html | normalize_whitespace | replace: "&amp;", "&" | replace: "&lt;", "<" | replace: "&gt;", ">" }}{% elsif tweet.text %}. {{ tweet.text | normalize_whitespace }}{% endif %}
{% endfor %}
