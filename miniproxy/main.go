// miniproxy is a small HTTP reverse proxy / load balancer with active health
// checks and round-robin across healthy backends. Inspired by trending Go
// networking tooling (traefik-style, scaled way down).
package main

import (
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"

	"github.com/shubhgnitk-coder/go-trending-trio/miniproxy/internal/pool"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	backends := flag.String("backends", "", "comma-separated backend URLs, e.g. http://localhost:9001,http://localhost:9002")
	healthPath := flag.String("health-path", "/", "path polled on each backend for health")
	interval := flag.Duration("health-interval", 10*time.Second, "health check interval")
	flag.Parse()

	if *backends == "" {
		log.Fatal("at least one -backends URL is required")
	}
	targets := splitNonEmpty(*backends)
	p, err := pool.New(targets)
	if err != nil {
		log.Fatalf("parse backends: %v", err)
	}

	go healthLoop(p, *healthPath, *interval)

	proxy := &httputil.ReverseProxy{
		Director: func(r *http.Request) {
			b := p.Next()
			if b == nil {
				return // handled below via a custom RoundTripper check
			}
			r.URL.Scheme = b.URL.Scheme
			r.URL.Host = b.URL.Host
			r.Host = b.URL.Host
			r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Printf("proxy error: %v", err)
			http.Error(w, "bad gateway", http.StatusBadGateway)
		},
	}

	mux := http.NewServeMux()
	// Liveness endpoint for the proxy itself.
	mux.HandleFunc("/_miniproxy/health", func(w http.ResponseWriter, _ *http.Request) {
		if p.HealthyCount() == 0 {
			http.Error(w, "no healthy backends", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if p.HealthyCount() == 0 {
			http.Error(w, "no healthy backends", http.StatusServiceUnavailable)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	log.Printf("miniproxy listening on %s → %v", *addr, targets)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func healthLoop(p *pool.Pool, path string, every time.Duration) {
	client := &http.Client{Timeout: 3 * time.Second}
	check := func() {
		for _, b := range p.Backends() {
			resp, err := client.Get(strings.TrimRight(b.URL.String(), "/") + path)
			alive := err == nil && resp.StatusCode < 500
			if resp != nil {
				resp.Body.Close()
			}
			if b.Alive() != alive {
				log.Printf("backend %s health: %v", b.URL.Host, alive)
			}
			b.SetAlive(alive)
		}
	}
	check()
	t := time.NewTicker(every)
	defer t.Stop()
	for range t.C {
		check()
	}
}

func splitNonEmpty(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
