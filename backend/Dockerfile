FROM docker.io/library/golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sirius-api ./cmd/api

FROM docker.io/library/alpine:3.20

RUN addgroup -S -g 10001 sirius && adduser -S -u 10001 -G sirius sirius \
    && apk add --no-cache ca-certificates tzdata wget \
    && mkdir -p /var/lib/sirius-os/uploads \
    && chown -R sirius:sirius /var/lib/sirius-os

WORKDIR /app

COPY --from=builder /out/sirius-api /usr/local/bin/sirius-api

ENV API_PORT=8080 \
    UPLOAD_DIR=/var/lib/sirius-os/uploads

USER sirius

EXPOSE 8080

CMD ["sirius-api"]
