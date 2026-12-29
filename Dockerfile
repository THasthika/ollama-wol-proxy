FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /ollama-wol-proxy ./cmd/proxy

FROM scratch
COPY --from=builder /ollama-wol-proxy /ollama-wol-proxy
EXPOSE 11434
ENTRYPOINT ["/ollama-wol-proxy"]