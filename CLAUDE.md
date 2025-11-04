# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

iframe-header-stripper is a reverse proxy specifically designed to strip security headers from DakBoard's website to enable iframe embedding in CastDeck (a Chromecast app). The proxy modifies HTTP responses to remove X-Frame-Options and Content-Security-Policy headers that prevent iframe embedding.

## Architecture

This is a single-file Go application (`main.go`) that implements a reverse proxy using Go's `httputil.ReverseProxy`. The architecture is straightforward:

1. **Target**: Proxies all requests to `https://dakboard.com/`
2. **Header Modification**: Uses `HeaderMangler` (a custom type wrapping `map[string][]string`) to modify response headers via the `ModifyResponse` callback
3. **Cookie Handling**: Automatically adds `SameSite=None; Secure` attributes to cookies that don't already have SameSite set
4. **Debug Transport**: Wraps the HTTP transport to dump requests/responses for debugging

Key components:
- `HeaderMangler`: Implements `ModifyResponse(*http.Response)` to strip/modify security headers
- `DebugTransport`: Wraps `http.RoundTripper` to log all requests
- `NotableHeaders`: The specific header modifications needed for DakBoard iframe embedding

## Commands

Build the binary:
```bash
go build .
```

Run locally:
```bash
go run main.go
# Listens on 0.0.0.0:8080 by default
```

Run with custom listen address:
```bash
COOKIEPROXY_LISTEN_ADDR="127.0.0.1:3000" go run main.go
```

Build Docker image:
```bash
docker build -t iframe-header-stripper .
```

Run Docker container:
```bash
docker run -p 8080:8080 iframe-header-stripper
```

## Configuration

The only configuration is the listen address via `COOKIEPROXY_LISTEN_ADDR` environment variable (defaults to `0.0.0.0:8080`).

## Cloudflare Workers Implementation

The functionality has been migrated to Cloudflare Workers (`worker.js`). The worker implements the same proxy logic as the Go application:

1. Proxies all requests to `dakboard.com`
2. Strips `Alt-Svc` and `X-Frame-Options` headers from responses
3. Overrides `Content-Security-Policy` to allow `frame-ancestors` from the CastDeck origin
4. Sets CORS headers (`Access-Control-Allow-Origin`, `Vary`)
5. Fixes cookies by adding `SameSite=None; Secure` attributes

### Cloudflare Workers Commands

Install Wrangler CLI (Cloudflare Workers deployment tool):
```bash
npm install -g wrangler
```

Authenticate with Cloudflare:
```bash
wrangler login
```

Deploy to Cloudflare Workers:
```bash
wrangler deploy
```

Test locally (requires Node.js and Wrangler):
```bash
wrangler dev
```

The worker will be available at `https://iframe-header-stripper.<your-subdomain>.workers.dev` after deployment. To use a custom domain, configure routes in `wrangler.toml` and ensure the domain is added to your Cloudflare account.
