ARG ALPINE_VERSION=3.15
ARG GO_VERSION=1.18

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} as builder
RUN apk add --no-cache build-base git
WORKDIR /build
COPY . ./
RUN go build . 

FROM alpine:${ALPINE_VERSION}
RUN apk add --no-cache ca-certificates
RUN addgroup -g 1000 iframe-header-stripper
RUN adduser -u 1000 -G iframe-header-stripper -H -D -h /app iframe-header-stripper
USER 1000:1000
EXPOSE 8080
WORKDIR /app
ENTRYPOINT ["/app/iframe-header-stripper"]

COPY --from=builder --chown=iframe-header-stripper:iframe-header-stripper /build/iframe-header-stripper .
