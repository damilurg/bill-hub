package proxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func setupProxyEnv(t *testing.T) string {
	t.Helper()
	t.Setenv("APP_URL", "https://app.test")
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD_HASH", "scrypt-v1:0123456789abcdef0123456789abcdef:"+strings.Repeat("ab", 64))
	t.Setenv("SESSION_SECRET", strings.Repeat("cd", 32))
	t.Setenv("DATABASE_URL", "postgres://billhub:foo@127.0.0.1:5432/billhub_test?sslmode=disable")
	t.Setenv("LIVE_SUBMISSIONS_ENABLED", "false")
	token, err := billhub.CreateSession(time.Now())
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return billhub.CookieName + "=" + token
}

func TestGoProxyAuthAndCSRF(t *testing.T) {
	cookie := setupProxyEnv(t)

	// 1. /api/health bypasses auth
	req := httptest.NewRequest(http.MethodGet, "https://app.test/api/health", nil)
	rec := httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Header().Get("x-middleware-next") != "1" {
		t.Fatalf("expected /api/health to continue, status=%d", rec.Code)
	}

	// 2. /api/state without cookie -> 401
	req = httptest.NewRequest(http.MethodGet, "https://app.test/api/state", nil)
	req.Header.Set("oai-authenticated-user-id", "owner")
	rec = httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for spoofed unauthenticated request, got %d", rec.Code)
	}

	// 3. /api/auth/login with evil origin -> 403
	req = httptest.NewRequest(http.MethodPost, "https://app.test/api/auth/login", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://evil.test")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin login, got %d", rec.Code)
	}

	// 4. Authenticated /api/accounts with valid Origin -> next
	req = httptest.NewRequest(http.MethodPost, "https://app.test/api/accounts", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", cookie)
	rec = httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Header().Get("x-middleware-next") != "1" {
		t.Fatalf("expected valid authenticated POST to continue, status=%d", rec.Code)
	}
	if rec.Header().Get("X-Bill-Hub-Runtime") != "next-go-proxy" {
		t.Fatalf("expected runtime header, got %q", rec.Header().Get("X-Bill-Hub-Runtime"))
	}

	// 5. /api/payments/ingest allows valid X-Webhook-Token without session cookie, rejects wrong token
	t.Setenv("PAYMENT_WEBHOOK_TOKEN", "foo-webhook-secret-token")
	req = httptest.NewRequest(http.MethodPost, "https://app.test/api/payments/ingest", strings.NewReader(`{}`))
	req.Header.Set("X-Webhook-Token", "foo-webhook-secret-token")
	rec = httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Header().Get("x-middleware-next") != "1" {
		t.Fatalf("expected webhook token request to continue, status=%d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "https://app.test/api/payments/ingest", strings.NewReader(`{}`))
	req.Header.Set("X-Webhook-Token", "wrong-token")
	rec = httptest.NewRecorder()
	Proxy(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong webhook token without session, got %d", rec.Code)
	}
}
