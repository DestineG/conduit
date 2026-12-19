# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27
FROM golang:${GO_VERSION}-alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY gateway/go.mod gateway/go.sum ./gateway/
RUN cd gateway && go mod download
COPY gateway ./gateway
RUN cd gateway && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/conduit-relay ./cmd/conduit-relay

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/conduit-relay /usr/local/bin/conduit-relay
EXPOSE 18430
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/conduit-relay"]
