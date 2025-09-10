# Multi-stage build
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY src/ ./ 
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /out/hexo-cms

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /out/hexo-cms /app/hexo-cms
COPY src/templates/ /app/templates/
ENV PORT=6201
EXPOSE 6201
CMD ["/app/hexo-cms"]