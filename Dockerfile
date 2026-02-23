FROM golang:1.23 AS builder
WORKDIR /app

# go.sum が無い前提でも動くように、go.mod のみコピーする
COPY go.mod ./
RUN go mod download || true

# ソースコードをすべてコピー
COPY . .

# バイナリをビルド
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server main.go

# 実行用イメージ
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /app/server .

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/app/server"]