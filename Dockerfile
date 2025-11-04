ARG ALPINE_VERSION=3.15
ARG GO_VERSION=1.18

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} as builder
RUN apk add --no-cache build-base git
WORKDIR /build
COPY . ./
RUN go build . 

FROM alpine:${ALPINE_VERSION}
RUN apk add --no-cache ca-certificates
RUN addgroup -g 1000 cookieproxy
RUN adduser -u 1000 -G cookieproxy -H -D -h /app cookieproxy
USER 1000:1000
EXPOSE 8080
WORKDIR /app
ENTRYPOINT ["/app/cookieproxy"]

COPY --from=builder --chown=cookieproxy:cookieproxy /build/cookieproxy .
