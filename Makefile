.PHONY: help build serve test e2e lint fmt sync-x clean open up stop down logs review review-stop review-status

# Default target
help:
	@echo "Available commands:"
	@echo "  make serve      - Serve the site at http://localhost:4000 and follow changes"
	@echo "  make build      - Write the site to _site"
	@echo "  make test       - Run all tests, including the checks of the built site"
	@echo "  make e2e        - Build the site with Jekyll and with Go and compare every file (needs Docker)"
	@echo "  make lint       - Run go vet and golangci-lint"
	@echo "  make fmt        - Format the Go code"
	@echo "  make sync-x     - Save the text of X posts that are not saved yet"
	@echo "  make clean      - Remove _site"
	@echo "  make open       - Open the local site in your browser"
	@echo "  make up         - Like serve, in Docker and in the background, without Go"
	@echo "  make logs       - Show the container's logs"
	@echo "  make stop       - Stop the container"
	@echo "  make down       - Stop and remove the container"
	@echo "  make review     - Build and start the installed private review helper"

serve:
	go run ./cmd/blog serve

build:
	go run ./cmd/blog build

test:
	go test -race ./...

e2e:
	scripts/build-jekyll.sh _e2e
	JEKYLL_SITES="$(CURDIR)/_e2e" go test -count=1 -tags e2e -v ./internal/e2e

lint:
	go vet ./...
	golangci-lint run

fmt:
	gofmt -w .

sync-x:
	go run ./cmd/blog sync-x

clean:
	rm -rf _site _e2e

open:
	open http://localhost:4000

up:
	docker-compose up -d

stop:
	docker-compose stop

down:
	docker-compose down

logs:
	docker-compose logs -f

review:
	@command -v shakedko-review >/dev/null || { echo "Private review tooling is not installed." >&2; exit 2; }
	@shakedko-review start "$(CURDIR)"

review-stop:
	@command -v shakedko-review >/dev/null || { echo "Private review tooling is not installed." >&2; exit 2; }
	@shakedko-review stop "$(CURDIR)"

review-status:
	@command -v shakedko-review >/dev/null || { echo "Private review tooling is not installed." >&2; exit 2; }
	@shakedko-review status "$(CURDIR)"

