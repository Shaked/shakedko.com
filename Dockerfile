FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /blog ./cmd/blog

FROM scratch
COPY --from=build /blog /blog
COPY --from=build /src /src
WORKDIR /src
EXPOSE 4000
ENTRYPOINT ["/blog"]
CMD ["serve", "--addr", "0.0.0.0:4000"]
