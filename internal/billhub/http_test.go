package billhub

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIdentityAndReadJSONSafety(t *testing.T) {
	setupUnitEnv(t)
	token, err := CreateSession(time.Now())
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	cookie := CookieName + "=" + token

	// Unauthenticated -> 401
	req := httptest.NewRequest(http.MethodPost, "https://app.test/api/submit", nil)
	if _, err := Identity(req, false); err == nil {
		t.Fatal("expected 401 for unauthenticated request")
	}

	// Spoofed hosting header does not authenticate
	spoof := httptest.NewRequest(http.MethodPost, "https://app.test/api/submit", nil)
	spoof.Header.Set("oai-authenticated-user-id", "owner")
	if _, err := Identity(spoof, false); err == nil {
		t.Fatal("spoofed header should not authenticate")
	}

	// Cross-origin, non-JSON, cross-site Sec-Fetch-Site rejected on mutation
	badHeaders := []map[string]string{
		{"Cookie": cookie, "Origin": "https://evil.test", "Content-Type": "application/json"},
		{"Cookie": cookie, "Origin": "https://app.test", "Content-Type": "text/plain"},
		{"Cookie": cookie, "Origin": "https://app.test", "Content-Type": "application/json", "Sec-Fetch-Site": "cross-site"},
	}
	for i, hdrs := range badHeaders {
		r := httptest.NewRequest(http.MethodPost, "https://app.test/api/submit", nil)
		for k, v := range hdrs {
			r.Header.Set(k, v)
		}
		if _, err := Identity(r, true); err == nil {
			t.Fatalf("case %d: expected mutation rejection", i)
		}
	}

	// Same-origin mutation passes
	good := httptest.NewRequest(http.MethodPost, "https://app.test/api/submit", nil)
	good.Header.Set("Cookie", cookie)
	good.Header.Set("Origin", "https://app.test")
	good.Header.Set("Content-Type", "application/json")
	owner, err := Identity(good, true)
	if err != nil || owner != "owner" {
		t.Fatalf("expected owner, got %q err=%v", owner, err)
	}

	// Malformed & oversized JSON rejected
	for _, body := range []string{"{bad", strings.Repeat(" ", 20001)} {
		r := httptest.NewRequest(http.MethodPost, "https://app.test/api/submit", strings.NewReader(body))
		var dst map[string]any
		if err := ReadJSON(r, 20000, &dst); err == nil {
			t.Fatalf("expected ReadJSON failure for len=%d", len(body))
		}
	}
}

type memSubmissionStore struct {
	mu      sync.Mutex
	claimed map[string]bool
	results map[string]ProviderResult
	finErr  error
}

func newMemSubmissionStore() *memSubmissionStore {
	return &memSubmissionStore{
		claimed: make(map[string]bool),
		results: make(map[string]ProviderResult),
	}
}

func (s *memSubmissionStore) Claim(key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimed[key] {
		return false, nil
	}
	s.claimed[key] = true
	return true, nil
}

func (s *memSubmissionStore) Finish(key string, res ProviderResult) error {
	if s.finErr != nil {
		return s.finErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results[key] = res
	return nil
}

func TestDispatchOnceGuarantees(t *testing.T) {
	// 1. Simultaneous duplicate clicks cause only one provider write
	store := newMemSubmissionStore()
	var mu sync.Mutex
	calls := 0
	send := func() (ProviderResult, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		return ProviderResult{Status: "confirmed", Detail: "receipt"}, nil
	}
	statuses := make([]string, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			r, err := DispatchOnce("same", store, send)
			if err != nil {
				t.Errorf("DispatchOnce err: %v", err)
			}
			statuses[idx] = r.Status
		}(i)
	}
	wg.Wait()
	sort.Strings(statuses)
	if calls != 1 || statuses[0] != "confirmed" || statuses[1] != "duplicate" {
		t.Fatalf("expected 1 call and [confirmed duplicate], got calls=%d statuses=%v", calls, statuses)
	}

	// 2. Uncertain outcome cannot automatically retry same key
	store2 := newMemSubmissionStore()
	calls2 := 0
	failSend := func() (ProviderResult, error) {
		calls2++
		return ProviderResult{}, errors.New("lost response")
	}
	r1, err := DispatchOnce("same", store2, failSend)
	if err != nil || r1.Status != "unknown" {
		t.Fatalf("expected unknown, got %+v err=%v", r1, err)
	}
	r2, err := DispatchOnce("same", store2, failSend)
	if err != nil || r2.Status != "duplicate" || calls2 != 1 || store2.results["same"].Status != "unknown" {
		t.Fatalf("expected locked duplicate with 1 call, got r2=%+v calls=%d saved=%+v", r2, calls2, store2.results["same"])
	}

	// 3. Persist failure leaves claim locked, preventing blind retry
	store3 := newMemSubmissionStore()
	store3.finErr = errors.New("database unavailable")
	calls3 := 0
	okSend := func() (ProviderResult, error) {
		calls3++
		return ProviderResult{Status: "confirmed", Detail: "receipt"}, nil
	}
	if _, err := DispatchOnce("same", store3, okSend); err == nil {
		t.Fatal("expected finish error")
	}
	if r, err := DispatchOnce("same", store3, okSend); err != nil || r.Status != "duplicate" || calls3 != 1 {
		t.Fatalf("expected locked duplicate after finish error, got %+v err=%v calls=%d", r, err, calls3)
	}
}

func TestLocaleNegotiationRequestIDAndRFC9457(t *testing.T) {
	// Accept-Language quality negotiation
	r1 := httptest.NewRequest(http.MethodGet, "https://app.test/api/health", nil)
	r1.Header.Set("Accept-Language", "en-US,en;q=0.9,ru;q=0.7")
	if got := ResolveLocale(r1); got != "en" {
		t.Fatalf("expected en from Accept-Language, got %q", got)
	}
	// Explicit cookie overrides Accept-Language
	r1.AddCookie(&http.Cookie{Name: LocaleCookieName, Value: "ru"})
	if got := ResolveLocale(r1); got != "ru" {
		t.Fatalf("expected ru from cookie override, got %q", got)
	}

	// RFC 9562 X-Request-Id minted and RFC 9457 Problem Details returned
	rec := httptest.NewRecorder()
	WriteError(rec, &ValidationError{Message: "bad field"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("expected RFC 9457 application/problem+json, got %q", ct)
	}
	reqID := rec.Header().Get("X-Request-Id")
	if len(reqID) != 36 {
		t.Fatalf("expected UUIDv4 X-Request-Id, got %q", reqID)
	}
	var problem ProblemDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("unmarshal problem: %v", err)
	}
	if problem.Status != 400 || problem.Detail != "bad field" || problem.Error != "bad field" || problem.RequestID != reqID {
		t.Fatalf("unexpected problem payload: %+v", problem)
	}
}
