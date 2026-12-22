package billhub

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResp(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func setupUnitEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_URL", "https://app.test")
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD_HASH", "scrypt-v1:0123456789abcdef0123456789abcdef:"+strings.Repeat("ab", 64))
	t.Setenv("SESSION_SECRET", strings.Repeat("cd", 32))
	t.Setenv("DATABASE_URL", "postgres://billhub:foo@127.0.0.1:5432/billhub_test?sslmode=disable")
	t.Setenv("LIVE_SUBMISSIONS_ENABLED", "true")
}

func setupPostgresEnv(t *testing.T) {
	t.Helper()
	baseURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if baseURL == "" {
		t.Skip("Set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	setupUnitEnv(t)

	schema := fmt.Sprintf("billhub_test_%d", time.Now().UnixNano())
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
	ResetDBForTests()

	t.Cleanup(func() {
		ResetDBForTests()
		_, _ = adminDB.Exec(`DROP SCHEMA IF EXISTS "` + schema + `" CASCADE`)
		_ = adminDB.Close()
	})

	db, err := GetDB()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	entries, err := filepath.Glob("../../drizzle/*.sql")
	if err != nil || len(entries) == 0 {
		t.Fatalf("glob migrations: %v (found %d)", err, len(entries))
	}
	for _, f := range entries {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read migration %s: %v", f, err)
		}
		if _, err := db.Exec(string(sqlBytes)); err != nil {
			t.Fatalf("exec migration %s: %v", f, err)
		}
	}
}

func TestSessionLifecycleAndLimiter(t *testing.T) {
	setupUnitEnv(t)
	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	token, err := CreateSession(now)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	owner, ok := VerifySession(token, now.Add(time.Hour))
	if !ok || owner != "owner" {
		t.Fatalf("expected valid owner session, got %q %v", owner, ok)
	}
	if _, ok := VerifySession(token+"tamper", now); ok {
		t.Fatal("tampered token should be rejected")
	}
	if _, ok := VerifySession(token, now.Add((SessionSeconds+10)*time.Second)); ok {
		t.Fatal("expired token should be rejected")
	}

	lim := &LoginLimiter{}
	for i := 0; i < 8; i++ {
		if wait := lim.Reserve(now); wait != 0 {
			t.Fatalf("attempt %d unexpectedly limited: %d", i, wait)
		}
	}
	if wait := lim.Reserve(now); wait <= 0 {
		t.Fatal("9th attempt should be rate limited")
	}
	lim.Reset()
	if wait := lim.Reserve(now); wait != 0 {
		t.Fatalf("after reset expected 0 wait, got %d", wait)
	}
}

func TestDomainValidationAndBishkekPeriod(t *testing.T) {
	utcBoundary := time.Date(2026, 11, 30, 19, 0, 0, 0, time.UTC)
	if p := BishkekPeriod(utcBoundary); p != "2026-12" {
		t.Fatalf("expected 2026-12 at UTC boundary, got %s", p)
	}

	norm, err := NormalizeReading("0012,500")
	if err != nil || norm != "12.5" {
		t.Fatalf("expected 12.5, got %q (%v)", norm, err)
	}

	acc, err := ValidateAccount(map[string]any{
		"provider": "water",
		"account":  "000000123",
		"meters": []any{
			map[string]any{"id": "foo-cold", "kind": "cold", "label": "Foo ХВС", "previous": "10"},
			map[string]any{"id": "bar-hot", "kind": "hot", "label": "Bar ГВС", "previous": "2"},
		},
	})
	if err != nil {
		t.Fatalf("ValidateAccount: %v", err)
	}
	if acc.Account != "000000123" {
		t.Fatalf("leading zeros lost: %q", acc.Account)
	}
	if _, err := ValidateValues(acc, map[string]any{"foo-cold": "9", "bar-hot": "3"}); err == nil {
		t.Fatal("expected rejection for reading lower than previous")
	}
	vals, err := ValidateValues(acc, map[string]any{"foo-cold": "11", "bar-hot": "3"})
	if err != nil || len(vals) != 2 {
		t.Fatalf("ValidateValues failed: %v", err)
	}
}

func TestAtomicSubmissionClaimAndPostgresCRUD(t *testing.T) {
	setupPostgresEnv(t)
	now := time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC)
	NowFunc = func() time.Time { return now }
	t.Cleanup(func() { NowFunc = time.Now })

	ctx := context.Background()
	acc := Account{
		Provider: "gas",
		Account:  "000000001",
		Meters:   []Meter{{ID: "foo-gas", Label: "Foo газ", Kind: "gas", Previous: "10"}},
	}
	if err := UpsertAccount(ctx, "owner", acc, now.Format(time.RFC3339Nano)); err != nil {
		t.Fatalf("UpsertAccount: %v", err)
	}
	created := now.Format(time.RFC3339Nano)
	ok, err := UpsertReadingDraft(ctx, "owner", "gas", acc.Account, "2026-10", []ReadingValue{
		{MeterID: "foo-gas", Label: "Foo газ", Previous: "10", Value: "12", Unit: "м³"},
	}, created)
	if err != nil || !ok {
		t.Fatalf("UpsertReadingDraft: ok=%v err=%v", ok, err)
	}
	list, err := ListReadings(ctx, "owner")
	if err != nil || len(list) != 1 {
		t.Fatalf("ListReadings: %d %v", len(list), err)
	}
	rec := list[0]

	var wg sync.WaitGroup
	var mu sync.Mutex
	claimedCount := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claimed, err := ClaimReadingSubmission(ctx, "owner", rec.ID, rec.Created)
			if err != nil {
				t.Errorf("ClaimReadingSubmission err: %v", err)
				return
			}
			if claimed {
				mu.Lock()
				claimedCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if claimedCount != 1 {
		t.Fatalf("expected exactly 1 concurrent claim, got %d", claimedCount)
	}
	if err := FinishReadingSubmission(ctx, "owner", rec.ID, ProviderResult{Status: "confirmed", Detail: "ok"}); err != nil {
		t.Fatalf("FinishReadingSubmission: %v", err)
	}
	overwritten, err := UpsertReadingDraft(ctx, "owner", "gas", acc.Account, "2026-10", []ReadingValue{
		{MeterID: "foo-gas", Label: "Foo газ", Previous: "10", Value: "15", Unit: "м³"},
	}, now.Add(time.Second).Format(time.RFC3339Nano))
	if err != nil || overwritten {
		t.Fatalf("confirmed reading should not be overwritten: overwritten=%v err=%v", overwritten, err)
	}
}

func TestAdaptersMocked(t *testing.T) {
	gasClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case GasOrigin + "/":
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<script src="/assets/index-Foo.js"></script>`))}, nil
		case GasOrigin + "/assets/index-Foo.js":
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`set("api-token","foo-bar-key")`))}, nil
		case GasEndpoint:
			var body map[string]any
			_ = json.NewDecoder(req.Body).Decode(&body)
			if body["account"] != "000000001" {
				t.Errorf("expected preserved leading zeros, got %v", body["account"])
			}
			return jsonResp(200, `{"consumption":2,"payAmount":40,"tariff":20}`), nil
		default:
			t.Fatalf("unexpected url: %s", req.URL.String())
			return nil, nil
		}
	})
	res := SendGas(context.Background(), "000000001", "12", gasClient)
	if res.Status != "confirmed" {
		t.Fatalf("expected gas confirmed, got %+v", res)
	}

	waterClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		if req.URL.String() == WaterOrigin+"/send/" {
			return jsonResp(200, `[1,"foo-tok"]`), nil
		}
		if bytes.Contains(raw, []byte(`"loadForm"`)) {
			return jsonResp(200, `{"waterMeters":[{"HYDID":"1","HYDNUM":"foo","HG":"H","POKAZAN":"10"},{"HYDID":"2","HYDNUM":"bar","HG":"G","POKAZAN":"2"}]}`), nil
		}
		return jsonResp(200, `{"ok":true,"result":{"ID_ROW":[1,2],"insert":[1,1]}}`), nil
	})
	wRes := SendWater(context.Background(), "0000001-0", []WaterUserValue{
		{MeterID: "foo", Kind: "cold", Value: "28"},
		{MeterID: "bar", Kind: "hot", Value: "10"},
	}, waterClient)
	if wRes.Status != "confirmed" {
		t.Fatalf("expected water confirmed, got %+v", wRes)
	}

	NowFunc = func() time.Time { return time.Date(2026, 12, 23, 6, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { NowFunc = time.Now })
	heatClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodGet {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Set-Cookie": []string{"ci_session=foo; Path=/"}},
				Body:       io.NopCloser(strings.NewReader(`<input name="csrf_test_name" value="bar123">`)),
			}, nil
		}
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(`<div>Личный кабинет без полей ввода</div>`)),
		}, nil
	})
	hRes := SendHeat(context.Background(), "0000002-0", []ReadingValue{{MeterID: "foo", Value: "15"}}, heatClient)
	if hRes.Status != "unknown" {
		t.Fatalf("expected heat unknown when inputs missing on day 23, got %+v", hRes)
	}
}
