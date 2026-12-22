package billhub

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestCreateDefaultMydomItems(t *testing.T) {
	items := CreateDefaultMydomItems()
	if len(items) < 5 {
		t.Fatalf("expected at least 5 default items, got %d", len(items))
	}
	joined := ""
	for _, it := range items {
		joined += " " + it.Name
	}
	for _, kw := range []string{"ТСЖ", "лифт", "Тазалык", "Бишкекводоканал", "Homeline"} {
		if !strings.Contains(joined, kw) {
			t.Fatalf("expected %q in default mydom items", kw)
		}
	}
}

func TestGenerateMydomReceiptSvg(t *testing.T) {
	items := CreateDefaultMydomItems()
	uri := GenerateMydomReceiptSvg("Единая квитанция · Мой дом", "0000001", "2026-11", "2985.60", items)
	if !strings.HasPrefix(uri, "data:image/svg+xml;utf8,") {
		t.Fatalf("expected svg data URI, got prefix %q", uri[:min(30, len(uri))])
	}
	decoded, err := url.PathUnescape(strings.TrimPrefix(uri, "data:image/svg+xml;utf8,"))
	if err != nil {
		t.Fatalf("PathUnescape: %v", err)
	}
	for _, token := range []string{"Мой дом", "0000001", "ELQR"} {
		if !strings.Contains(decoded, token) {
			t.Fatalf("expected %q in SVG", token)
		}
	}
}

func TestSyncMydomReceiptFallbackAndLiveMock(t *testing.T) {
	res, err := SyncMydomReceipt(context.Background(), "0000001", "", "2026-11", nil)
	if err != nil {
		t.Fatalf("SyncMydomReceipt fallback: %v", err)
	}
	if !res.OK || res.Source != "sample" || res.Receipt.Category != "mydom" || res.Receipt.Period != "2026-11" || res.Receipt.Status != "unpaid" {
		t.Fatalf("unexpected fallback result: %+v", res)
	}
	amt, err := strconv.ParseFloat(res.Receipt.Amount, 64)
	if err != nil || amt < 0 {
		t.Fatalf("expected valid non-negative amount, got %q", res.Receipt.Amount)
	}
	if !strings.HasPrefix(res.Receipt.FileData, "data:image/svg+xml") {
		t.Fatalf("expected SVG fileData")
	}

	mockClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResp(200, `{"total":"3500.00","items":[{"id":"1","name":"ТСЖ Foo","amount":"2000.00"},{"id":"2","name":"Отопление и ГВС","amount":"1500.00"}]}`), nil
	})
	live, err := SyncMydomReceipt(context.Background(), "0000001", "valid-test-bearer-token-12345", "2026-11", mockClient)
	if err != nil {
		t.Fatalf("SyncMydomReceipt live: %v", err)
	}
	if !live.OK || live.Source != "api" || live.Receipt.Amount != "3500.00" || len(live.Receipt.Items) != 2 || live.Receipt.Items[0].Name != "ТСЖ Foo" {
		t.Fatalf("unexpected live sync result: %+v", live)
	}
}
