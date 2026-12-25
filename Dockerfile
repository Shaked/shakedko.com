FROM ruby:3.4

# Set working directory
WORKDIR /srv/jekyll

# Copy the site
COPY . .

# Install dependencies
RUN bundle install

# Expose port 4000
EXPOSE 4000

# Default command
CMD ["bundle", "exec", "jekyll", "serve", "--host", "0.0.0.0", "--livereload", "--force_polling"]

