# Build a static binary, then ship it on alpine so the image stays small and
# holds nothing but the API.
FROM golang:1.24-alpine AS build
WORKDIR /src

# Dependencies first, so editing the code does not refetch them.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -u 10001 seats
COPY --from=build /out/api /usr/local/bin/api
# Runs as a normal user, not root.
USER seats
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=5 \
    CMD wget -q -O- http://127.0.0.1:8080/api/v1/health || exit 1
ENTRYPOINT ["/usr/local/bin/api"]
