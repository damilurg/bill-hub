package billhub

import (
	"bytes"
	"compress/zlib"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestIntegrationValidationAndSanitization(t *testing.T) {
	// Saving with a token stores it, but sanitized output never leaks the raw secret.
	cfg, err := ValidateIntegrationConfig("mydom", map[string]any{
		"account":  "0000101",
		"phone":    "+996 700 000 000",
		"token":    "secret-foo-token-12345",
		"autoSync": true,
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg["token"] != "secret-foo-token-12345" {
		t.Fatalf("expected stored token, got %v", cfg["token"])
	}
	sanitized := SanitizeIntegrationConfig("mydom", cfg)
	if _, leaked := sanitized["token"]; leaked {
		t.Fatalf("raw token leaked in sanitized config")
	}
	if sanitized["hasToken"] != true {
		t.Fatalf("expected hasToken=true, got %v", sanitized["hasToken"])
	}

	// Subsequent update with empty token preserves existing secret.
	cfg2, err := ValidateIntegrationConfig("mydom", map[string]any{
		"account": "0000102",
		"token":   "",
	}, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg2["token"] != "secret-foo-token-12345" {
		t.Fatalf("expected preserved token, got %v", cfg2["token"])
	}

	// Clearing token explicitly removes it.
	cfg3, err := ValidateIntegrationConfig("mydom", map[string]any{
		"account":    "0000102",
		"clearToken": true,
	}, cfg2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg3["token"] != "" {
		t.Fatalf("expected cleared token, got %v", cfg3["token"])
	}

	// Internet integration validation (billingDay bounds + password masking).
	isp, err := ValidateIntegrationConfig("internet", map[string]any{
		"providerId":   "homeline",
		"providerName": "Homeline (Хоумлайн)",
		"account":      "FOO-10001",
		"plan":         "Стандарт (100 Мбит/с)",
		"tariff":       "1800,00",
		"billingDay":   5,
		"liveMode":     true,
		"password":     "foo-secret-pw",
	}, nil)
	if err != nil {
		t.Fatalf("unexpected internet validation error: %v", err)
	}
	if isp["tariff"] != "1800.00" || isp["billingDay"] != 5 {
		t.Fatalf("unexpected normalized internet config: %+v", isp)
	}
	ispSan := SanitizeIntegrationConfig("internet", isp)
	if _, leaked := ispSan["password"]; leaked {
		t.Fatalf("raw password leaked in sanitized config")
	}
	if ispSan["hasPassword"] != true {
		t.Fatalf("expected hasPassword=true")
	}
	if _, err := ValidateIntegrationConfig("internet", map[string]any{"billingDay": 35}, nil); err == nil {
		t.Fatalf("expected error for billingDay > 28")
	}
}

func TestExtractPDFTextFlateAndCMap(t *testing.T) {
	// Build a minimal synthetic PDF with FlateDecode ToUnicode CMap + positioned BT block.
	cmapRaw := `begincmap
1 beginbfchar
<0001> <041A>
endbfchar
2 beginbfrange
<0002> <0002> <0020>
<0003> <0004> [<043E> <043F>]
endbfrange
endcmap`
	contentRaw := `BT /F1 12 Tf 1 0 0 -1 0 0 Tm 10 -20 Td <0001000200030004> Tj ET`

	compress := func(s string) []byte {
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		_, _ = w.Write([]byte(s))
		_ = w.Close()
		return buf.Bytes()
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	pdf.WriteString("1 0 obj << /Type /Font /Subtype /Type0 /ToUnicode 2 0 R >> endobj\n")
	pdf.WriteString("2 0 obj << /Filter /FlateDecode >> stream\n")
	pdf.Write(compress(cmapRaw))
	pdf.WriteString("\nendstream endobj\n")
	pdf.WriteString("3 0 obj << /Font << /F1 1 0 R >> >> endobj\n")
	pdf.WriteString("4 0 obj << /Filter /FlateDecode >> stream\n")
	pdf.Write(compress(contentRaw))
	pdf.WriteString("\nendstream endobj\n")

	extracted := ExtractPDFText(pdf.Bytes())
	if !strings.Contains(extracted, "К оп") {
		t.Fatalf("expected decoded Cyrillic text 'К оп', got %q", extracted)
	}
}

func TestParseUtilityReceiptBundleText(t *testing.T) {
	sample := strings.Join([]string{
		"ЕДИНАЯ КВИТАНЦИЯ КОММУНАЛЬНЫХ УСЛУГ · Мэрия г. Бишкек",
		"Лицевой счёт: 0000101",
		"МП «Тазалык» — Вывоз ТБО 84.46",
		"МП «Бишкектеплосеть» — Отопление и ГВС 632.00",
		"БАРДЫГЫ / ИТОГО К ОПЛАТЕ 716.46",
		"---",
		`ОАО "НЭСК"`,
		"Лицевой счёт: 000000004",
		"Расход 300 кВт·ч",
		"Бардык төлөм / Итого к оплате 492.00",
	}, "\n")

	bundle := ParseUtilityReceiptBundleText(sample, "foo_2026-12-23.pdf", "2026-12")
	if len(bundle) != 2 {
		t.Fatalf("expected 2 receipts from unified+NESK bundle, got %d", len(bundle))
	}
	if bundle[0].Category != "mydom" || bundle[0].Amount != "716.46" || bundle[0].Account != "0000101" {
		t.Fatalf("unexpected first receipt: %+v", bundle[0])
	}
	if len(bundle[0].Items) != 2 {
		t.Fatalf("expected 2 items in unified receipt, got %d", len(bundle[0].Items))
	}
	if bundle[1].Category != "electricity" || bundle[1].Amount != "492.00" || bundle[1].Account != "000000004" {
		t.Fatalf("unexpected second receipt: %+v", bundle[1])
	}
}

func TestParseHeatInvoiceHTML(t *testing.T) {
	html := `<html><body>
		<div>Отопление · Гкал Начислено вам по тарифу 500,25 сом · 33%</div>
		<div>Горячая вода · куб.м По договору 9,60 По акту 0,00 По факту 2,00 Тариф, сом 141,89 Сумма, сом 283,78 Итого, сом 283,78</div>
		<div>Пеня Тариф 0,10% Итого, сом 0,00</div>
		<div>Итоговые данные Долг на начало месяца, сом 0,00 Оплачено, сом 784,03 Оплачено полностью</div>
	</body></html>`
	r, ok, err := ParseHeatInvoiceHTML(html, "000002-0", "2026-11")
	if err != nil || !ok {
		t.Fatalf("expected parsed heat invoice, ok=%v err=%v", ok, err)
	}
	if r.Category != "heat" || r.Amount != "784.03" || r.Status != "paid" || len(r.Items) != 2 {
		t.Fatalf("unexpected heat receipt: %+v", r)
	}
}

func TestFetchHomelineBillingAndBuildReceipt(t *testing.T) {
	mock := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/api/auth/login":
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"token":"foo-jwt-token"}`)),
			}, nil
		case "/api/info":
			if req.Header.Get("Authorization") != "Bearer foo-jwt-token" {
				t.Fatalf("missing bearer auth header")
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"data":{"account":"FOO-10001","balance":"1850.50","tariff_name":"Стандарт 600","price":"1800.00","speed":"600 Мбит/с","status":"Активен"}}`)),
			}, nil
		default:
			t.Fatalf("unexpected path: %s", req.URL.Path)
			return nil, nil
		}
	})

	info := FetchHomelineBilling(context.Background(), "FOO-10001", "foo-pass", mock)
	if !info.OK || info.Balance != "1850.50" || info.Tariff != "Стандарт 600" || info.Price != "1800.00" {
		t.Fatalf("unexpected Homeline info: %+v", info)
	}
	rec, err := BuildInternetReceipt(map[string]any{
		"providerId":   "homeline",
		"providerName": "Homeline (Хоумлайн)",
		"account":      "FOO-10001",
		"tariff":       "850.00",
		"billingDay":   1,
	}, "2026-12", &info)
	if err != nil {
		t.Fatalf("BuildInternetReceipt error: %v", err)
	}
	if rec.Amount != "1800.00" || rec.DueDate != "2026-12-01" || !strings.Contains(rec.Notes, "1850.50") {
		t.Fatalf("unexpected internet receipt: %+v", rec)
	}
}

func TestParsePaymentReceiptAndMatch(t *testing.T) {
	odengiText := strings.Join([]string{
		"О!Деньги · ОсОО Грин Телеком Сервис",
		"Чек об оплате № ODG-998877",
		"Статус: Успешно оплачено",
		"Услуга: Единая квитанция · Мэрия г. Бишкек",
		"Лицевой счёт: 0000101",
		"Сумма платежа: 716.46 сом",
		"Дата: 23.12.2026 11:20",
	}, "\n")

	pay := ParsePaymentReceiptText(odengiText, "odengi_check.pdf")
	if !pay.IsPaymentReceipt {
		t.Fatalf("expected O!Dengi text to be recognized as payment receipt")
	}
	if pay.PaymentMethod != "О!Деньги" || pay.Amount != "716.46" || pay.TransactionID != "ODG-998877" || pay.PaidDate != "2026-12-23" {
		t.Fatalf("unexpected parsed payment: %+v", pay)
	}

	candidates := []Receipt{
		{ID: "r1", Period: "2026-12", Category: "electricity", Title: "ОАО «НЭСК»", Account: "000000004", Amount: "492.00", PaidAmount: "0.00", Status: "unpaid"},
		{ID: "r2", Period: "2026-12", Category: "mydom", Title: "Единая квитанция", Account: "0000101", Amount: "716.46", PaidAmount: "0.00", Status: "unpaid"},
	}
	matched := MatchPaymentToReceipt(pay, candidates)
	if matched == nil || matched.ID != "r2" {
		t.Fatalf("expected match r2, got %+v", matched)
	}

	updated, err := ApplyPaymentToReceipt(*matched, pay, "odengi_check.pdf", "data:application/pdf;base64,JVBERi0x")
	if err != nil {
		t.Fatalf("ApplyPaymentToReceipt error: %v", err)
	}
	if updated.Status != "paid" || updated.PaidAmount != "716.46" || updated.PaymentMethod != "О!Деньги" || updated.TransactionID != "ODG-998877" || updated.PaidFileName != "odengi_check.pdf" {
		t.Fatalf("unexpected updated receipt: %+v", updated)
	}

	// Incoming unified bill mentioning MBANK/О!Деньги must NOT be misclassified as a payment confirmation receipt.
	incomingBill := "ЕДИНАЯ КВИТАНЦИЯ КОММУНАЛЬНЫХ УСЛУГ\nОплата через MBANK, О!Деньги\nБАРДЫГЫ / ИТОГО К ОПЛАТЕ 716.46"
	if got := ParsePaymentReceiptText(incomingBill, "bill.pdf"); got.IsPaymentReceipt {
		t.Fatalf("incoming municipal bill was misclassified as payment receipt: %+v", got)
	}
}
