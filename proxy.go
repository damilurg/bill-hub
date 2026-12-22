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

var policyRouter = newPolicyRouter()

// newPolicyRouter declares access and CSRF policies per method+path using Go 1.22+ ServeMux routing.
func newPolicyRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Public & token-authenticated endpoints (GET patterns match both GET and HEAD in Go's ServeMux).
	mux.HandleFunc("GET /api/health", allowNext)
	mux.HandleFunc("POST /api/auth/login", requireSameOrigin)
	mux.HandleFunc("POST /api/payments/ingest", requireWebhookOrOwnerWrite)

	// Authenticated owner read endpoints (GET + HEAD).
	mux.HandleFunc("GET /api/", requireOwnerRead)

	// Authenticated owner mutating endpoints (session + same-origin CSRF).
	mux.HandleFunc("POST /api/", requireOwnerWrite)
	mux.HandleFunc("PUT /api/", requireOwnerWrite)
	mux.HandleFunc("PATCH /api/", requireOwnerWrite)
	mux.HandleFunc("DELETE /api/", requireOwnerWrite)

	// Any other method falls back to strict owner write check.
	mux.HandleFunc("/api/", requireOwnerWrite)
	return mux
}

func forwardNext(w http.ResponseWriter, r *http.Request) {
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

func allowNext(w http.ResponseWriter, _ *http.Request) {
	proxy.Next(w)
}

func requireSameOrigin(w http.ResponseWriter, r *http.Request) {
	if err := billhub.SameOrigin(r); err != nil {
		billhub.WriteError(w, err)
		return
	}
	proxy.Next(w)
}

func requireWebhookOrOwnerWrite(w http.ResponseWriter, r *http.Request) {
	if billhub.HasValidWebhookToken(r) {
		forwardNext(w, r)
		return
	}
	requireOwnerWrite(w, r)
}

func requireOwnerRead(w http.ResponseWriter, r *http.Request) {
	if _, err := billhub.Identity(r, false); err != nil {
		billhub.WriteError(w, err)
		return
	}
	forwardNext(w, r)
}

func requireOwnerWrite(w http.ResponseWriter, r *http.Request) {
	if _, err := billhub.Identity(r, true); err != nil {
		billhub.WriteError(w, err)
		return
	}
	forwardNext(w, r)
}

func Proxy(w http.ResponseWriter, r *http.Request) {
	reqID := billhub.EnsureRequestID(w, r)
	locale := billhub.ResolveLocale(r)
	w.Header().Set("Content-Language", locale)
	w.Header().Set("X-Bill-Hub-Runtime", "next-go-proxy")
	billhub.Logger.Info("api_request",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"locale", locale,
	)

	policyRouter.ServeHTTP(w, r)
}
