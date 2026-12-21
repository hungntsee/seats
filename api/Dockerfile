# syntax=docker/dockerfile:1

# Build a fully static binary, then ship it on scratch: the runtime image holds
# the binary and a CA bundle and nothing else, so there is no package manager,
# no shell and no distro to keep patched.
FROM golang:1.25-alpine AS build
WORKDIR /src

# Dependencies first, so editing the code does not refetch them.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM scratch
# For TLS to an SMTP provider. Nothing sends mail under compose, but an image
# that cannot verify a certificate is a trap for whoever deploys this later.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/api /api
# Numeric, because scratch has no /etc/passwd: the API never runs as root.
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/api"]
