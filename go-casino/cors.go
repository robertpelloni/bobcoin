package main

// CORS hardening. Credentialed cross-origin requests must never use the `*`
// wildcard for Access-Control-Allow-Origin: any website could then ride a
// user's session against these local services. Instead we reflect a single,
// concrete origin and only for hosts we trust: loopback (the local dev stack --
// the Vite frontend, dashboards, local tooling) plus any origin explicitly
// allow-listed through the ALLOWED_ORIGINS env var (comma-separated exact
// origins). Everything else gets no Access-Control-Allow-Origin header at all,
// so the browser blocks the cross-site request.

import (
	"net/http"
	"net/url"
	"os"
	"strings"
)

// allowedOrigin returns the exact origin to echo back for a request, or "" when
// the origin must not be granted cross-site access. Returning "" causes the
// caller to omit the header entirely (safe default-deny).
func allowedOrigin(origin string) string {
	if origin == "" {
		return ""
	}
	if extra := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")); extra != "" {
		for _, o := range strings.Split(extra, ",") {
			if strings.TrimSpace(o) == origin {
				return origin
			}
		}
	}
	u, err := url.Parse(origin)
	if err != nil {
		return ""
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return origin
	}
	return ""
}

// applyCORS writes the CORS headers for a request. It reflects at most one
// allowed origin (never a wildcard), enables credentials only alongside a
// concrete origin, and always varies on Origin so shared caches never reuse one
// origin's response for another.
func applyCORS(w http.ResponseWriter, r *http.Request) {
	if origin := allowedOrigin(r.Header.Get("Origin")); origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	w.Header().Add("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
}
