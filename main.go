package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const ListenAddrEnvVar = "COOKIEPROXY_LISTEN_ADDR"

func urlMustParse(s string) *url.URL {
	res, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return res
}

type DebugTransport struct {
	UnderlyingTransport http.RoundTripper
}

func (dt DebugTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	b, err := httputil.DumpRequestOut(r, true)
	if err != nil {
		return nil, err
	}
	fmt.Println(string(b))
	r.Host = r.URL.Host
	if dt.UnderlyingTransport == nil {
		return http.DefaultTransport.RoundTrip(r)
	}
	return dt.UnderlyingTransport.RoundTrip(r)
}

type HeaderMangler map[string][]string

func (hr HeaderMangler) ModifyResponse(resp *http.Response) error {
	for header, value := range hr {
		if oldVal, ok := resp.Header[header]; ok {
			log.Printf("Modifying header %s: %v\n", header, oldVal)
		}
		if len(value) == 0 {
			log.Printf("  deleting header %s\n", header)
			delete(resp.Header, header)
		} else {
			log.Printf("  overriding header %s\n", header)
			resp.Header[header] = value
		}
	}
	// Fix up cookie:
	if cookieVals, ok := resp.Header["Set-Cookie"]; ok {
		for i, cookieVal := range cookieVals {
			log.Printf("  fixing cookie samesite\n")
			if !strings.Contains(cookieVal, " SameSite=") {
				if !strings.Contains(cookieVal, " Secure") {
					cookieVals[i] = cookieVal + "; SameSite=None; Secure"
				}
			}
		}
	}
	b, err := httputil.DumpResponse(resp, false)
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

var NotableHeaders HeaderMangler = map[string][]string{
	"Alt-Svc":         {},
	"X-Frame-Options": {},
	"Content-Security-Policy": {
		"frame-ancestors 'self' https://nlcamarillo.github.io/; frame-src 'self' https://accounts.google.com/gsi/ https://www.google.com; connect-src 'self' https://accounts.google.com/gsi",
		// "script-src https://accounts.google.com/gsi/client",
		// "frame-src https://accounts.google.com/gsi/",
		// https://www.google.com/",
		// "connect-src https://dakboard.unaddressable.org/",
		// "connect-src https://accounts.google.com/gsi/",
	},
	"Access-Control-Allow-Origin": {"https://nlcamarillo.github.io/"},
	"Vary":                        {"Origin"},
}

func main() {
	// if we add more args, use something like urfavcli, but for just one
	// we avoid the dep
	listenAddr := os.Getenv(ListenAddrEnvVar)
	switch listenAddr {
	case "":
		listenAddr = "0.0.0.0:8080"
		log.Print("No address provided via ", ListenAddrEnvVar, ", defaulting to", listenAddr)
	default:
		log.Print("Overriding listen address found in ", ListenAddrEnvVar, " to ", listenAddr)
	}

	proxy := httputil.NewSingleHostReverseProxy(
		urlMustParse("https://dakboard.com/"),
	)
	proxy.Transport = DebugTransport{
		UnderlyingTransport: proxy.Transport,
	}

	proxy.ModifyResponse = NotableHeaders.ModifyResponse

	router := mux.NewRouter()
	router.PathPrefix("/").Handler(
		proxy,
	)
	handler := handlers.CompressHandler(router)
	handler = handlers.RecoveryHandler(handlers.PrintRecoveryStack(true))(handler)
	handler = handlers.LoggingHandler(os.Stdout, handler)
	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           handler,
		MaxHeaderBytes:    1 << 20,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := httpServer.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal("http server terminated", zap.Error(err))
	}
}
