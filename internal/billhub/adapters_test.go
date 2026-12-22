package billhub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func gasMockClient(finalFn func(*http.Request) (*http.Response, error)) (HTTPDoer, *[]*http.Request) {
	var calls []*http.Request
	client := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req)
		switch len(calls) {
		case 1:
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(`<script type="module" src="/assets/index-Foo1.js"></script>`)),
			}, nil
		case 2:
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(`set("api-token","public-test-key")`)),
			}, nil
		default:
			return finalFn(req)
		}
	})
	return client, &calls
}

func TestGasPayloadAndBootstrapValidation(t *testing.T) {
	body, err := GasPayload("000000001", "123")
	if err != nil {
		t.Fatalf("GasPayload: %v", err)
	}
	if body.Account != "000000001" || body.Reading != 123 {
		t.Fatalf("unexpected GasPayload: %+v", body)
	}

	calls := 0
	res := SendGas(context.Background(), "000000001", "3.2", roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		return jsonResp(200, `{}`), nil
	}))
	if res.Status != "rejected" || calls != 0 {
		t.Fatalf("expected pre-network rejection for fractional reading, got %+v calls=%d", res, calls)
	}

	scriptURL, err := ExtractGasPublicScript(`<script src="/assets/index-Ab1.js"></script>`)
	if err != nil || scriptURL != "https://www.gazprom.kg/assets/index-Ab1.js" {
		t.Fatalf("ExtractGasPublicScript unexpected: %q err=%v", scriptURL, err)
	}
	for _, bad := range []string{
		`<script src="https://evil.test/key.js"></script>`,
		`<script src="/assets/../../private.js"></script>`,
	} {
		if _, err := ExtractGasPublicScript(bad); err == nil {
			t.Fatalf("expected error for unsafe script html %q", bad)
		}
	}
	if _, err := ExtractGasPublicClientKey("unrecognized"); err == nil {
		t.Fatal("expected error for unrecognized client key")
	}
}

func TestGasSendAndReceiptEdgeCases(t *testing.T) {
	// 1. Sends correct endpoint, anonymous headers and single write
	client, calls := gasMockClient(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != GasEndpoint {
			t.Errorf("unexpected endpoint: %s", req.URL.String())
		}
		if req.Header.Get("auth-token") != "" {
			t.Errorf("unexpected auth-token header")
		}
		if req.Header.Get("api-token") != "public-test-key" {
			t.Errorf("missing api-token header")
		}
		var payload map[string]any
		_ = json.NewDecoder(req.Body).Decode(&payload)
		if payload["account"] != "000000001" {
			t.Errorf("expected preserved account zeros, got %v", payload["account"])
		}
		return jsonResp(200, `{"consumption":5,"payAmount":100,"tariff":20}`), nil
	})
	if res := SendGas(context.Background(), "000000001", "123", client); res.Status != "confirmed" || len(*calls) != 3 {
		t.Fatalf("expected confirmed with 3 calls, got %+v calls=%d", res, len(*calls))
	}

	// 2. Does not post when bootstrap fails
	bootCalls := 0
	res := SendGas(context.Background(), "000000001", "123", roundTripFunc(func(req *http.Request) (*http.Response, error) {
		bootCalls++
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("unavailable"))}, nil
	}))
	if res.Status != "blocked" || bootCalls != 1 {
		t.Fatalf("expected blocked with 1 call, got %+v calls=%d", res, bootCalls)
	}

	// 3. 409 is rejected without retry
	client409, calls409 := gasMockClient(func(req *http.Request) (*http.Response, error) {
		return jsonResp(409, `{"message":"low"}`), nil
	})
	if r := SendGas(context.Background(), "000000001", "123", client409); r.Status != "rejected" || len(*calls409) != 3 {
		t.Fatalf("expected rejected on 409, got %+v calls=%d", r, len(*calls409))
	}

	// 4. Timeout after write stays unknown and is never retried
	clientTimeout, callsTimeout := gasMockClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("timeout")
	})
	if r := SendGas(context.Background(), "000000001", "123", clientTimeout); r.Status != "unknown" || len(*callsTimeout) != 3 {
		t.Fatalf("expected unknown on timeout, got %+v calls=%d", r, len(*callsTimeout))
	}

	// 5. HTTP 500 and HTML with HTTP 200 never count as accepted
	for _, resp := range []*http.Response{
		{StatusCode: 500, Body: io.NopCloser(strings.NewReader("error"))},
		{StatusCode: 200, Body: io.NopCloser(strings.NewReader("<html>login</html>"))},
	} {
		c, _ := gasMockClient(func(req *http.Request) (*http.Response, error) { return resp, nil })
		if r := SendGas(context.Background(), "000000001", "123", c); r.Status != "unknown" {
			t.Fatalf("expected unknown, got %+v", r)
		}
	}

	// 6. GasReceipt requires valid numeric calculation fields
	badReceipts := []any{
		nil,
		map[string]any{},
		true,
		[]any{},
		map[string]any{"ok": true},
		map[string]any{"consumption": 5.0, "payAmount": 100.0, "tariff": 20.0, "success": false},
		map[string]any{"consumption": -1.0, "payAmount": 100.0, "tariff": 20.0},
		map[string]any{"consumption": 5.0, "payAmount": 100.0, "tariff": nil},
		map[string]any{"consumption": 5.0, "payAmount": "", "tariff": 20.0},
	}
	for i, bad := range badReceipts {
		if r := GasReceipt(bad); r.Status != "unknown" {
			t.Fatalf("case %d: expected unknown, got %+v", i, r)
		}
	}
	if r := GasReceipt(map[string]any{"consumption": 5.0, "payAmount": "100.00", "tariff": 20.0}); r.Status != "confirmed" {
		t.Fatalf("expected confirmed for numeric string payAmount, got %+v", r)
	}
}

func TestCheckGasStatus(t *testing.T) {
	if invalid := CheckGasStatus(context.Background(), "123", nil); invalid.OK || invalid.Status != "blocked" {
		t.Fatalf("expected blocked for invalid account, got %+v", invalid)
	}

	mockClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), "gazprom.kg/assets/") {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`set("api-token","public_client_key_gazprom_99")`))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<html><script type="module" src="/assets/index-sample.js"></script></html>`))}, nil
	})
	valid := CheckGasStatus(context.Background(), "000000001", mockClient)
	if !valid.OK || valid.Status != "active" || !strings.Contains(valid.Detail, "активен") {
		t.Fatalf("expected active gas status, got %+v", valid)
	}
}

func TestWaterPayloadMatchingReceiptAndCheck(t *testing.T) {
	meters := []WaterMeter{
		{HYDID: "1", HYDNUM: "foo-cold", HG: "H", POKAZAN: "10", ADDRESS: "ул. Foo, д. 1, кв. 2"},
		{HYDID: "2", HYDNUM: "bar-hot", HG: "G", POKAZAN: "3", ADDRESS: "ул. Foo, д. 1, кв. 2"},
	}

	p, err := WaterPayload("000001", meters, map[string]string{"1:foo-cold": "11", "2:bar-hot": "4"})
	if err != nil || p["mode"] != "upSert" {
		t.Fatalf("WaterPayload failed: %+v err=%v", p, err)
	}
	if _, err := WaterPayload("000001", meters, map[string]string{"1:foo-cold": "11"}); err == nil {
		t.Fatal("expected error for incomplete water meters")
	}
	if _, err := WaterPayload("000001", meters, map[string]string{"1:foo-cold": "11.1", "2:bar-hot": "4"}); err == nil {
		t.Fatal("expected error for fractional water reading")
	}

	if WaterReceipt(map[string]any{
		"ok":     true,
		"result": map[string]any{"ID_ROW": []any{21.0, 22.0}, "insert": []any{1.0, 1.0}},
	}, 2) != "confirmed" {
		t.Fatal("expected confirmed water receipt")
	}
	// PHP sparse array encoded as JSON object ({"0": 1, "1": 1})
	if WaterReceipt(map[string]any{
		"ok":     true,
		"result": map[string]any{"ID_ROW": []any{21.0, 22.0}, "update": map[string]any{"0": 1.0, "1": 0.0}},
	}, 2) != "confirmed" {
		t.Fatal("expected confirmed water receipt for PHP object flags")
	}
	for i, bad := range []any{
		map[string]any{"ok": true},
		map[string]any{"ok": true, "result": map[string]any{"ID_ROW": []any{21.0}}},
		map[string]any{"ok": true, "result": map[string]any{"ID_ROW": []any{21.0, 21.0}, "insert": []any{1.0, 1.0}}},
		map[string]any{"ok": true, "result": map[string]any{"ID_ROW": []any{21.0, 22.0}}},
	} {
		if WaterReceipt(bad, 2) != "unknown" {
			t.Fatalf("bad water receipt %d should be unknown", i)
		}
	}

	mapped := MatchWaterValues(meters, []WaterUserValue{
		{MeterID: "cold-meter", Kind: "cold", Value: "15"},
		{MeterID: "hot-meter", Kind: "hot", Value: "8"},
	})
	if mapped["1:foo-cold"] != "15" || mapped["2:bar-hot"] != "8" {
		t.Fatalf("unexpected MatchWaterValues: %+v", mapped)
	}

	// SendWater account not found and network failure
	userVals := []WaterUserValue{
		{MeterID: "1:foo-cold", Kind: "cold", Value: "15"},
		{MeterID: "2:bar-hot", Kind: "hot", Value: "8"},
	}
	notFoundClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResp(200, `[0,"000001"]`), nil
	})
	if r := SendWater(context.Background(), "000001", userVals, notFoundClient); r.Status != "rejected" {
		t.Fatalf("expected rejected for missing water account, got %+v", r)
	}
	downClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})
	if r := SendWater(context.Background(), "000001", userVals, downClient); r.Status != "blocked" {
		t.Fatalf("expected blocked on water network down, got %+v", r)
	}

	// CheckWaterMeters happy path + errors
	checkClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		if bytes.Contains(raw, []byte(`"login"`)) {
			return jsonResp(200, `[1,"sess_abc123"]`), nil
		}
		if bytes.Contains(raw, []byte(`"loadForm"`)) {
			return jsonResp(200, `{"waterMeters":[{"HYDID":"101","HYDNUM":"foo-001","HG":"H","POKAZAN":"315","ADDRESS":"ул. Foo, д. 1, кв. 2"},{"HYDID":"102","HYDNUM":"bar-002","HG":"G","POKAZAN":"180","ADDRESS":"ул. Foo, д. 1, кв. 2"}]}`), nil
		}
		return jsonResp(404, `{}`), nil
	})
	inq := CheckWaterMeters(context.Background(), "1000001-0", checkClient)
	if !inq.OK || len(inq.Meters) != 2 || inq.Meters[0].SerialNumber != "foo-001" || inq.Meters[0].Kind != "cold" || inq.Meters[1].Kind != "hot" || inq.Address != "ул. Foo, д. 1, кв. 2" {
		t.Fatalf("unexpected CheckWaterMeters result: %+v", inq)
	}
	if fail := CheckWaterMeters(context.Background(), "1000001-0", downClient); fail.OK || len(fail.Meters) != 0 {
		t.Fatalf("expected failed CheckWaterMeters on network down, got %+v", fail)
	}
	if nf := CheckWaterMeters(context.Background(), "0000000-0", notFoundClient); nf.OK || !strings.Contains(nf.Detail, "не найден") {
		t.Fatalf("expected not-found CheckWaterMeters, got %+v", nf)
	}
}

func TestHeatSendEdgeCases(t *testing.T) {
	if csrf := ExtractCsrf(`<input type="hidden" name="csrf_test_name" value="token123">`); csrf != "token123" {
		t.Fatalf("ExtractCsrf failed: %q", csrf)
	}
	if dec := SendHeat(context.Background(), "1234567-1", []ReadingValue{{MeterID: "m1", Value: "10.5"}}, nil); dec.Status != "rejected" {
		t.Fatalf("expected decimal rejection, got %+v", dec)
	}

	notFoundClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodGet {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<input type="hidden" name="csrf_test_name" value="tok">`))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<div data-lk-error="notfound">Лицевой счёт не найден</div>`))}, nil
	})
	if rej := SendHeat(context.Background(), "9999999-9", []ReadingValue{{MeterID: "m1", Value: "15"}}, notFoundClient); rej.Status != "rejected" {
		t.Fatalf("expected rejected for missing heat account, got %+v", rej)
	}

	okClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodGet {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Set-Cookie": []string{"ci_session=sess123"}},
				Body:       io.NopCloser(strings.NewReader(`<input type="hidden" name="csrf_test_name" value="tok">`)),
			}, nil
		}
		raw, _ := io.ReadAll(req.Body)
		if strings.Contains(string(raw), "account=") {
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(`<input type="hidden" name="csrf_test_name" value="tok2"><input name="meter[1]" data-lk-meter data-prev="10">`)),
			}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<div>Показания приняты</div>`))}, nil
	})
	if ok := SendHeat(context.Background(), "1234567-1", []ReadingValue{{MeterID: "m1", Value: "15"}}, okClient); ok.Status != "confirmed" {
		t.Fatalf("expected confirmed heat send, got %+v", ok)
	}

	// Outside days 20..25 with no meter inputs -> blocked
	NowFunc = func() time.Time { return time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { NowFunc = time.Now })
	noInputsClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodGet {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<input name="csrf_test_name" value="tok">`))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<div>Кабинет без полей</div>`))}, nil
	})
	if blk := SendHeat(context.Background(), "1234567-1", []ReadingValue{{MeterID: "m1", Value: "15"}}, noInputsClient); blk.Status != "blocked" {
		t.Fatalf("expected blocked outside 20..25 window, got %+v", blk)
	}

	// New Nov 2026 cabinet flow: 302 login -> GET /welcome/add_pok/ -> POST /welcome/add_pok_2/ -> confirm /welcome/add_pok_3/
	var hitAddPok, hitAddPok2, hitAddPok3 bool
	newCabinetClient := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/":
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Set-Cookie": []string{"ci_session=s1; Path=/", "csrf_cookie_name=c1; Path=/"}},
				Body:       io.NopCloser(strings.NewReader(`<input type="hidden" name="csrf_test_name" value="c1">`)),
			}, nil
		case req.Method == http.MethodPost && req.URL.Path == "/":
			return &http.Response{
				StatusCode: 302,
				Header:     http.Header{"Location": []string{HeatOrigin + "/"}, "Set-Cookie": []string{"ls_ls=acc; Path=/", "ci_session=s2; Path=/"}},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		case req.Method == http.MethodGet && req.URL.Path == "/welcome/add_pok/":
			hitAddPok = true
			if !strings.Contains(req.Header.Get("Cookie"), "ci_session=s2") || strings.Contains(req.Header.Get("Cookie"), "ci_session=s1") {
				t.Errorf("cookie jar did not replace ci_session: %q", req.Header.Get("Cookie"))
			}
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`<form name="dataform" action="/welcome/add_pok_2/" method="post">` +
						`<input name="pre_form" type="hidden" value="1">` +
						`<input name="preform[1][g]" data-lk-meter data-prev="7">` +
						`<input type="hidden" name="csrf_test_name" value="c2"></form>`,
				)),
			}, nil
		case req.Method == http.MethodPost && req.URL.Path == "/welcome/add_pok_2/":
			hitAddPok2 = true
			raw, _ := io.ReadAll(req.Body)
			if !strings.Contains(string(raw), "pre_form=1") || !strings.Contains(string(raw), "preform%5B1%5D%5Bg%5D=14") {
				t.Errorf("unexpected add_pok_2 body: %s", string(raw))
			}
			return &http.Response{
				StatusCode: 200,
				Body: io.NopCloser(strings.NewReader(
					`<form action="/welcome/add_pok_3/" method="post">` +
						`<input type="hidden" name="confirm" value="1">` +
						`<input type="hidden" name="csrf_test_name" value="c3"></form>`,
				)),
			}, nil
		case req.Method == http.MethodPost && req.URL.Path == "/welcome/add_pok_3/":
			hitAddPok3 = true
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`<div>Показания приняты</div>`))}, nil
		default:
			t.Fatalf("unexpected heat request: %s %s", req.Method, req.URL.String())
			return nil, nil
		}
	})
	if res := SendHeat(context.Background(), "1234567-1", []ReadingValue{{MeterID: "m1", Value: "14"}}, newCabinetClient); res.Status != "confirmed" || !hitAddPok || !hitAddPok2 || !hitAddPok3 {
		t.Fatalf("new cabinet flow failed: %+v flags=%v,%v,%v", res, hitAddPok, hitAddPok2, hitAddPok3)
	}

	// Off-origin form action must be rejected to prevent cookie/reading exfiltration.
	if _, err := resolveHeatURL("https://evil.test/steal"); err == nil {
		t.Fatal("expected resolveHeatURL to reject off-origin host")
	}
	if u, err := resolveHeatURL("/welcome/add_pok_2/"); err != nil || u != HeatOrigin+"/welcome/add_pok_2/" {
		t.Fatalf("expected valid relative heat URL, got %q err=%v", u, err)
	}
}
