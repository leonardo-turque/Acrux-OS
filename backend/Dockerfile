FROM docker.io/library/golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/acrux-api ./cmd/api

FROM docker.io/library/alpine:3.20

RUN addgroup -S -g 10001 acrux && adduser -S -u 10001 -G acrux acrux \
    && apk add --no-cache ca-certificates tzdata wget \
    && mkdir -p /var/lib/acrux-os/uploads \
    && chown -R acrux:acrux /var/lib/acrux-os

WORKDIR /app

COPY --from=builder /out/acrux-api /usr/local/bin/acrux-api

ENV API_PORT=8080 \
    UPLOAD_DIR=/var/lib/acrux-os/uploads

USER acrux

EXPOSE 8080

CMD ["acrux-api"]
