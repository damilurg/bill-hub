package proxy

import (
	"net/http"

	"github.com/damilurg/bill-hub/internal/billhub"
	"nextjs.org/go/proxy"
)

var Config = proxy.Config{
	Matcher: []proxy.Matcher{
		{Source: "/api/:path*"},
	},
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func Proxy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Bill-Hub-Runtime", "next-go-proxy")

	path := r.URL.Path
	if path == "/api/health" {
		proxy.Next(w)
		return
	}

	if path == "/api/auth/login" {
		if isMutating(r.Method) {
			if err := billhub.SameOrigin(r); err != nil {
				billhub.WriteError(w, err)
				return
			}
		}
		proxy.Next(w)
		return
	}

	// All other /api/* routes require a valid signed owner session cookie.
	if _, err := billhub.Identity(r, isMutating(r.Method)); err != nil {
		billhub.WriteError(w, err)
		return
	}

	if r.Header.Get("oai-authenticated-user-id") != "" {
		headers := r.Header.Clone()
		headers.Set("Host", r.Host)
		headers.Del("oai-authenticated-user-id")
		headers.Del("X-Forwarded-Proto")
		proxy.Next(w, proxy.WithRequestHeaders(headers))
		return
	}

	proxy.Next(w)
}
