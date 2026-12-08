package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	accountsroute "github.com/damilurg/bill-hub/app/api/accounts"
	exportroute "github.com/damilurg/bill-hub/app/api/export"
	healthroute "github.com/damilurg/bill-hub/app/api/health"
	readingsroute "github.com/damilurg/bill-hub/app/api/readings"
	receiptsroute "github.com/damilurg/bill-hub/app/api/receipts"
	syncroute "github.com/damilurg/bill-hub/app/api/receipts/sync"
	stateroute "github.com/damilurg/bill-hub/app/api/state"
	submitroute "github.com/damilurg/bill-hub/app/api/submit"
	"github.com/damilurg/bill-hub/internal/billhub"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func setupRoutesTest(t *testing.T) string {
	t.Helper()
	baseURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if baseURL == "" {
		t.Skip("Set TEST_DATABASE_URL to run PostgreSQL Go route integration tests")
	}

	t.Setenv("APP_URL", "https://app.test")
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD_HASH", "scrypt-v1:0123456789abcdef0123456789abcdef:"+strings.Repeat("ab", 64))
	t.Setenv("SESSION_SECRET", strings.Repeat("cd", 32))
	t.Setenv("LIVE_SUBMISSIONS_ENABLED", "true")

	schema := fmt.Sprintf("routes_test_%d", time.Now().UnixNano())
	adminDB, err := sql.Open("pgx", baseURL)
	if err != nil {
		t.Fatalf("open admin pg: %v", err)
	}
	if _, err := adminDB.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
		_ = adminDB.Close()
		t.Fatalf("create schema: %v", err)
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	t.Setenv("DATABASE_URL", u.String())
	billhub.ResetDBForTests()

	t.Cleanup(func() {
		billhub.ResetDBForTests()
		_, _ = adminDB.Exec(`DROP SCHEMA IF EXISTS "` + schema + `" CASCADE`)
		_ = adminDB.Close()
	})

	db, err := billhub.GetDB()
	if err != nil {
		t.Fatalf("GetDB: %v", err)
	}
	entries, err := filepath.Glob("../drizzle/*.sql")
	if err != nil || len(entries) == 0 {
		t.Fatalf("glob migrations: %v", err)
	}
	for _, f := range entries {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := db.Exec(string(b)); err != nil {
			t.Fatalf("exec %s: %v", f, err)
		}
	}

	clock := time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC)
	billhub.NowFunc = func() time.Time { return clock }
	t.Cleanup(func() { billhub.NowFunc = time.Now })

	token, err := billhub.CreateSession(clock)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return billhub.CookieName + "=" + token
}

func doRoute(handler http.HandlerFunc, method, path string, body any, cookie, origin string) (int, map[string]any) {
	var rBody io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rBody = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, "https://app.test"+path, rBody)
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	handler(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestGoRoutesEndToEnd(t *testing.T) {
	cookie := setupRoutesTest(t)

	code, data := doRoute(healthroute.GET, http.MethodGet, "/api/health", nil, "", "")
	if code != 200 || data["status"] != "ok" {
		t.Fatalf("health failed: %d %v", code, data)
	}

	if code, _ := doRoute(stateroute.GET, http.MethodGet, "/api/state", nil, "", "https://app.test"); code != 401 {
		t.Fatalf("expected 401, got %d", code)
	}
	waterAcc := map[string]any{
		"provider": "water",
		"account":  "000000123",
		"meters": []any{
			map[string]any{"id": "foo", "kind": "cold", "label": "Foo cold", "previous": "10"},
			map[string]any{"id": "bar", "kind": "hot", "label": "Bar hot", "previous": "2"},
		},
	}
	if code, _ := doRoute(accountsroute.POST, http.MethodPost, "/api/accounts", waterAcc, cookie, "https://evil.test"); code != 403 {
		t.Fatalf("expected 403, got %d", code)
	}
	if code, _ := doRoute(accountsroute.POST, http.MethodPost, "/api/accounts", waterAcc, cookie, "https://app.test"); code != 200 {
		t.Fatalf("expected 200 saving account, got %d", code)
	}

	if code, _ := doRoute(readingsroute.POST, http.MethodPost, "/api/readings", map[string]any{
		"provider": "water", "period": "2026-10", "values": map[string]any{"foo": "9", "bar": "3"},
	}, cookie, "https://app.test"); code != 400 {
		t.Fatalf("expected 400 for lower reading, got %d", code)
	}
	if code, _ := doRoute(readingsroute.POST, http.MethodPost, "/api/readings", map[string]any{
		"provider": "water", "period": "2026-10", "values": map[string]any{"foo": "11", "bar": "3"},
	}, cookie, "https://app.test"); code != 200 {
		t.Fatalf("expected 200 for valid reading, got %d", code)
	}

	origDefault := billhub.DefaultHTTPClient
	t.Cleanup(func() { billhub.DefaultHTTPClient = origDefault })
	var posts int
	var mu sync.Mutex
	billhub.DefaultHTTPClient = rtFunc(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		if req.URL.String() == billhub.WaterOrigin+"/send/" {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[1,"foo-tok"]`))}, nil
		}
		if bytes.Contains(raw, []byte(`"loadForm"`)) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"waterMeters":[{"HYDID":"1","HYDNUM":"foo","HG":"H","POKAZAN":"10"},{"HYDID":"2","HYDNUM":"bar","HG":"G","POKAZAN":"2"}]}`))}, nil
		}
		mu.Lock()
		posts++
		mu.Unlock()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":{"ID_ROW":[1,2],"insert":[1,1]}}`))}, nil
	})

	_, st := doRoute(stateroute.GET, http.MethodGet, "/api/state", nil, cookie, "https://app.test")
	readingsList := st["readings"].([]any)
	rec := readingsList[0].(map[string]any)
	submitBody := map[string]any{"id": rec["id"], "version": rec["created"], "confirmed": true}

	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c, _ := doRoute(submitroute.POST, http.MethodPost, "/api/submit", submitBody, cookie, "https://app.test")
			codes[idx] = c
		}(i)
	}
	wg.Wait()
	if !((codes[0] == 200 && codes[1] == 409) || (codes[0] == 409 && codes[1] == 200)) {
		t.Fatalf("expected one 200 and one 409, got %v", codes)
	}
	if posts != 1 {
		t.Fatalf("expected exactly 1 provider write, got %d", posts)
	}

	syncCode, syncData := doRoute(syncroute.POST, http.MethodPost, "/api/receipts/sync", map[string]any{
		"account": "0000100", "period": "2026-10",
	}, cookie, "https://app.test")
	if syncCode != 200 || syncData["ok"] != true {
		t.Fatalf("sync failed: %d %v", syncCode, syncData)
	}
	savedReceipt := syncData["receipt"].(map[string]any)
	delCode, _ := doRoute(receiptsroute.DELETE, http.MethodDelete, "/api/receipts", map[string]any{
		"id": savedReceipt["id"],
	}, cookie, "https://app.test")
	if delCode != 200 {
		t.Fatalf("delete receipt failed: %d", delCode)
	}
	expCode, expData := doRoute(exportroute.GET, http.MethodGet, "/api/export", nil, cookie, "https://app.test")
	if expCode != 200 || expData["format"] != float64(1) {
		t.Fatalf("export failed: %d %v", expCode, expData)
	}
}
