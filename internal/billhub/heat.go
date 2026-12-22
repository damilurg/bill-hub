package billhub

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const HeatOrigin = "https://data.teploseti.kg"

var (
	reCsrf        = regexp.MustCompile(`(?i)name=["']csrf_test_name["'][^>]*value=["']([^"']+)["']`)
	reHeatMeters  = regexp.MustCompile(`(?i)<input\b[^>]*name=["']([^"']+)["'][^>]*data-lk-meter[^>]*>`)
	reHeatForm    = regexp.MustCompile(`(?is)<form\b[^>]*action=["']([^"']+)["'][^>]*>(.*?)</form>`)
	reHiddenInput = regexp.MustCompile(`(?i)<input\b[^>]*type=["']hidden["'][^>]*>`)
	reAttrName    = regexp.MustCompile(`(?i)\bname=["']([^"']+)["']`)
	reAttrValue   = regexp.MustCompile(`(?i)\bvalue=["']([^"']*)["']`)
)

func ExtractCsrf(html string) string {
	m := reCsrf.FindStringSubmatch(html)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func ExtractCookies(res *http.Response) string {
	var parts []string
	for _, c := range res.Header.Values("Set-Cookie") {
		seg := strings.TrimSpace(strings.Split(c, ";")[0])
		if seg != "" {
			parts = append(parts, seg)
		}
	}
	return strings.Join(parts, "; ")
}

type simpleCookieJar map[string]string

func (j simpleCookieJar) absorb(res *http.Response) {
	if res == nil {
		return
	}
	for _, raw := range res.Header.Values("Set-Cookie") {
		seg := strings.TrimSpace(strings.Split(raw, ";")[0])
		eq := strings.IndexByte(seg, '=')
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(seg[:eq])
		v := strings.TrimSpace(seg[eq+1:])
		if v == "deleted" || v == "" {
			delete(j, k)
		} else {
			j[k] = v
		}
	}
}

func (j simpleCookieJar) header() string {
	if len(j) == 0 {
		return ""
	}
	parts := make([]string, 0, len(j))
	for k, v := range j {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "; ")
}

func resolveHeatURL(action string) (string, error) {
	action = strings.TrimSpace(action)
	if action == "" {
		return HeatOrigin + "/", nil
	}
	base, err := url.Parse(HeatOrigin)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(action)
	if err != nil {
		return "", fmt.Errorf("некорректный URL формы Бишкектеплосети: %w", err)
	}
	resolved := base.ResolveReference(ref)
	if resolved.Scheme != "https" || !strings.EqualFold(resolved.Host, base.Host) {
		return "", fmt.Errorf("форма Бишкектеплосети ведёт на сторонний домен: %s", resolved.Host)
	}
	return resolved.String(), nil
}

func extractHiddenFields(formHTML string) url.Values {
	vals := url.Values{}
	for _, tag := range reHiddenInput.FindAllString(formHTML, -1) {
		nm := reAttrName.FindStringSubmatch(tag)
		if len(nm) < 2 {
			continue
		}
		val := ""
		if vm := reAttrValue.FindStringSubmatch(tag); len(vm) >= 2 {
			val = vm[1]
		}
		vals.Set(nm[1], val)
	}
	return vals
}

func findMeterForm(html string) (action string, hidden url.Values, meterNames []string) {
	for _, fm := range reHeatForm.FindAllStringSubmatch(html, -1) {
		body := fm[2]
		matches := reHeatMeters.FindAllStringSubmatch(body, -1)
		if len(matches) > 0 {
			names := make([]string, 0, len(matches))
			for _, m := range matches {
				names = append(names, m[1])
			}
			return fm[1], extractHiddenFields(body), names
		}
	}
	// Fallback for fragment HTML without an enclosing <form> tag (e.g., unit tests).
	matches := reHeatMeters.FindAllStringSubmatch(html, -1)
	if len(matches) > 0 {
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, m[1])
		}
		vals := url.Values{}
		if csrf := ExtractCsrf(html); csrf != "" {
			vals.Set("csrf_test_name", csrf)
		}
		return "/", vals, names
	}
	return "", nil, nil
}

func findConfirmForm(html string) (action string, hidden url.Values, ok bool) {
	for _, fm := range reHeatForm.FindAllStringSubmatch(html, -1) {
		act := fm[1]
		body := fm[2]
		if !strings.Contains(act, "add_pok") {
			continue
		}
		if len(reHeatMeters.FindAllStringSubmatch(body, -1)) > 0 {
			continue
		}
		h := extractHiddenFields(body)
		if len(h) > 0 {
			return act, h, true
		}
	}
	return "", nil, false
}

func heatRequest(ctx context.Context, client HTTPDoer, method, targetURL, referer string, jar simpleCookieJar, form url.Values) (*http.Response, error) {
	rCtx, cancel := context.WithTimeout(ctx, ProviderHTTPTimeout)
	defer cancel()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(rCtx, method, targetURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", HeatOrigin)
	}
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	if c := jar.header(); c != "" {
		req.Header.Set("Cookie", c)
	}
	res, err := client.Do(req)
	if err == nil {
		jar.absorb(res)
	}
	return res, err
}

func SendHeat(ctx context.Context, account string, userValues []ReadingValue, client HTTPDoer) ProviderResult {
	if len(userValues) == 0 {
		return ProviderResult{Status: "rejected", Detail: "Не указаны показания горячей воды."}
	}
	for _, v := range userValues {
		norm, err := NormalizeReading(v.Value)
		if err != nil {
			return ProviderResult{Status: "rejected", Detail: err.Error()}
		}
		if strings.Contains(norm, ".") {
			return ProviderResult{Status: "rejected", Detail: "Бишкектеплосеть: показания должны быть целыми числами."}
		}
	}
	if client == nil {
		client = NoRedirectHTTPClient
	}

	jar := simpleCookieJar{}
	getRes, err := heatRequest(ctx, client, http.MethodGet, HeatOrigin+"/", "", jar, nil)
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Сайт Бишкектеплосети недоступен. Показания не отправлялись."}
	}
	defer getRes.Body.Close()
	if getRes.StatusCode < 200 || getRes.StatusCode >= 300 {
		return ProviderResult{Status: "blocked", Detail: fmt.Sprintf("Бишкектеплосеть ответила HTTP %d. Показания не отправлялись.", getRes.StatusCode)}
	}
	getHTMLBytes, _ := io.ReadAll(io.LimitReader(getRes.Body, 2<<20))
	csrf := ExtractCsrf(string(getHTMLBytes))
	if csrf == "" {
		return ProviderResult{Status: "blocked", Detail: "Не удалось получить форму авторизации Бишкектеплосети."}
	}

	loginForm := url.Values{}
	loginForm.Set("account", account)
	loginForm.Set("csrf_test_name", csrf)

	loginRes, err := heatRequest(ctx, client, http.MethodPost, HeatOrigin+"/", HeatOrigin+"/", jar, loginForm)
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Не удалось выполнить запрос авторизации в Бишкектеплосеть."}
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 400 {
		return ProviderResult{Status: "blocked", Detail: fmt.Sprintf("Ошибка входа в Бишкектеплосеть (HTTP %d).", loginRes.StatusCode)}
	}
	loginHTMLBytes, _ := io.ReadAll(io.LimitReader(loginRes.Body, 2<<20))
	loginHTML := string(loginHTMLBytes)
	if strings.Contains(loginHTML, "Лицевой счёт не найден") ||
		strings.Contains(loginHTML, `data-lk-error="notfound"`) ||
		strings.Contains(loginHTML, "is-err") {
		return ProviderResult{Status: "rejected", Detail: fmt.Sprintf("Бишкектеплосеть: лицевой счёт %s не найден. Проверьте номер.", account)}
	}

	formAction, hiddenFields, meterNames := findMeterForm(loginHTML)
	submitReferer := HeatOrigin + "/"

	// New Bishkekteploset cabinet (since Nov 2026) redirects 302 after login and serves meters at /welcome/add_pok/.
	if len(meterNames) == 0 && (loginRes.StatusCode >= 300 || strings.Contains(loginHTML, "/welcome/add_pok/")) {
		pokURL := HeatOrigin + "/welcome/add_pok/"
		pokRes, pokErr := heatRequest(ctx, client, http.MethodGet, pokURL, HeatOrigin+"/", jar, nil)
		if pokErr != nil {
			return ProviderResult{Status: "blocked", Detail: "Не удалось открыть страницу ввода показаний Бишкектеплосети."}
		}
		defer pokRes.Body.Close()
		if pokRes.StatusCode >= 300 && pokRes.StatusCode < 400 {
			return ProviderResult{Status: "rejected", Detail: fmt.Sprintf("Бишкектеплосеть: не удалось войти по счёту %s. Проверьте номер.", account)}
		}
		if pokRes.StatusCode < 200 || pokRes.StatusCode >= 300 {
			return ProviderResult{Status: "blocked", Detail: fmt.Sprintf("Страница показаний Бишкектеплосети ответила HTTP %d.", pokRes.StatusCode)}
		}
		pokBytes, _ := io.ReadAll(io.LimitReader(pokRes.Body, 2<<20))
		pokHTML := string(pokBytes)
		formAction, hiddenFields, meterNames = findMeterForm(pokHTML)
		submitReferer = pokURL
	}

	if len(meterNames) == 0 {
		day := BishkekDay(Now())
		if day < HeatWindowStartDay || day > HeatWindowEndDay {
			return ProviderResult{
				Status: "blocked",
				Detail: fmt.Sprintf("Бишкектеплосеть принимает показания с %d по %d число месяца (сегодня %d число). Кабинет активен.", HeatWindowStartDay, HeatWindowEndDay, day),
			}
		}
		return ProviderResult{
			Status: "unknown",
			Detail: "Бишкектеплосеть: вход выполнен, но поля счётчиков не найдены в HTML кабинета. Проверьте показания вручную на data.teploseti.kg.",
		}
	}

	postParams := hiddenFields
	if postParams == nil {
		postParams = url.Values{}
	}
	if postParams.Get("csrf_test_name") == "" {
		postParams.Set("csrf_test_name", csrf)
	}
	for idx, fieldName := range meterNames {
		val := userValues[0].Value
		if idx < len(userValues) && userValues[idx].Value != "" {
			val = userValues[idx].Value
		}
		postParams.Set(fieldName, val)
	}

	targetURL, err := resolveHeatURL(formAction)
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: err.Error()}
	}
	writeRes, err := heatRequest(ctx, client, http.MethodPost, targetURL, submitReferer, jar, postParams)
	if err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ Бишкектеплосети не получен вовремя. Запрос мог быть принят; автоповтор заблокирован.",
		}
	}
	defer writeRes.Body.Close()
	if writeRes.StatusCode < 200 || writeRes.StatusCode >= 400 {
		return ProviderResult{
			Status: "unknown",
			Detail: fmt.Sprintf("Бишкектеплосеть ответила HTTP %d. Проверьте результат перед повтором.", writeRes.StatusCode),
		}
	}
	writeBytes, err := io.ReadAll(io.LimitReader(writeRes.Body, MaxHTTPBodyMedium))
	if err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Не удалось прочитать ответ Бишкектеплосети. Проверьте результат перед повтором.",
		}
	}
	writeHTML := string(writeBytes)

	// Handle two-step confirmation form (e.g. /welcome/add_pok_2/ -> /welcome/add_pok_3/) if returned.
	if confirmAction, confirmFields, needsConfirm := findConfirmForm(writeHTML); needsConfirm {
		confURL, err := resolveHeatURL(confirmAction)
		if err != nil {
			return ProviderResult{Status: "unknown", Detail: err.Error()}
		}
		confRes, confErr := heatRequest(ctx, client, http.MethodPost, confURL, targetURL, jar, confirmFields)
		if confErr != nil {
			return ProviderResult{
				Status: "unknown",
				Detail: "Ответ Бишкектеплосети на подтверждение не получен вовремя. Проверьте кабинет data.teploseti.kg.",
			}
		}
		defer confRes.Body.Close()
		if confRes.StatusCode < 200 || confRes.StatusCode >= 400 {
			return ProviderResult{
				Status: "unknown",
				Detail: fmt.Sprintf("Бишкектеплосеть ответила HTTP %d на подтверждение.", confRes.StatusCode),
			}
		}
		confBytes, err := io.ReadAll(io.LimitReader(confRes.Body, MaxHTTPBodyMedium))
		if err != nil {
			return ProviderResult{
				Status: "unknown",
				Detail: "Не удалось прочитать ответ подтверждения Бишкектеплосети.",
			}
		}
		writeHTML = string(confBytes)
	}

	lowerHTML := strings.ToLower(writeHTML)
	if strings.Contains(lowerHTML, "ошибк") || strings.Contains(lowerHTML, `data-lk-error`) || strings.Contains(lowerHTML, `class="alert alert-danger"`) {
		return ProviderResult{
			Status: "rejected",
			Detail: "Бишкектеплосеть отклонила показания. Проверьте предыдущее значение в кабинете.",
		}
	}
	return ProviderResult{
		Status: "confirmed",
		Detail: "Бишкектеплосеть подтвердила приём показаний горячей воды.",
	}
}

var (
	reHTMLTags      = regexp.MustCompile(`<[^>]+>`)
	reHeatTariffAmt = regexp.MustCompile(`(?i)Начислено\s+вам\s+по\s+тарифу\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
	reHeatHotWater  = regexp.MustCompile(`(?is)Горячая\s+вода.*?По\s+факту\s+([\d.,]+).*?Тариф,\s*сом\s+([\d.,]+).*?Итого,\s*сом\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
	reHeatPenalty   = regexp.MustCompile(`(?is)Пеня.*?Итого,\s*сом\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
	reHeatPaidAmt   = regexp.MustCompile(`(?i)Оплачено,\s*сом\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
	reHeatDebtStart = regexp.MustCompile(`(?i)Долг\s+на\s+начало\s+месяца,\s*сом\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
	reHeatToPay     = regexp.MustCompile(`(?i)К\s+оплате(?:,\s*сом)?\s+(\d[\d\s\x{00a0}]*[.,]\d{2})`)
)

// ParseHeatInvoiceHTML parses the HTML returned by data.teploseti.kg/welcome/invoice/.
func ParseHeatInvoiceHTML(html, account, period string) (Receipt, bool, error) {
	plain := reMultiSpace.ReplaceAllString(strings.ReplaceAll(reHTMLTags.ReplaceAllString(html, " "), "\u00a0", " "), " ")
	if !strings.Contains(plain, "Отопление") && !strings.Contains(plain, "Горячая вода") && !strings.Contains(plain, "Итоговые данные") {
		return Receipt{}, false, nil
	}

	items := make([]any, 0, 3)
	var sum float64

	if m := reHeatTariffAmt.FindStringSubmatch(plain); len(m) >= 2 {
		if norm, ok := cleanMoneyString(m[1]); ok && norm != "0.00" {
			f, _ := strconv.ParseFloat(norm, 64)
			sum += f
			items = append(items, map[string]any{
				"id":     "heat_heating",
				"name":   "МП «Бишкектеплосеть» — Отопление",
				"amount": norm,
				"unit":   "мес.",
				"volume": "1",
			})
		}
	}

	if m := reHeatHotWater.FindStringSubmatch(plain); len(m) >= 4 {
		vol := strings.ReplaceAll(strings.TrimSpace(m[1]), ",", ".")
		tariff := strings.ReplaceAll(strings.TrimSpace(m[2]), ",", ".")
		if norm, ok := cleanMoneyString(m[3]); ok && norm != "0.00" {
			f, _ := strconv.ParseFloat(norm, 64)
			sum += f
			items = append(items, map[string]any{
				"id":     "heat_gvs",
				"name":   "МП «Бишкектеплосеть» — Горячая вода (ГВС)",
				"amount": norm,
				"unit":   "м³",
				"volume": vol,
				"tariff": tariff,
			})
		}
	}

	if m := reHeatPenalty.FindStringSubmatch(plain); len(m) >= 2 {
		if norm, ok := cleanMoneyString(m[1]); ok && norm != "0.00" {
			f, _ := strconv.ParseFloat(norm, 64)
			sum += f
			items = append(items, map[string]any{
				"id":     "heat_penalty",
				"name":   "Пеня",
				"amount": norm,
			})
		}
	}

	totalAmount := fmt.Sprintf("%.2f", sum)
	if sum == 0 {
		if m := reHeatToPay.FindStringSubmatch(plain); len(m) >= 2 {
			if norm, ok := cleanMoneyString(m[1]); ok {
				totalAmount = norm
				sum, _ = strconv.ParseFloat(norm, 64)
			}
		}
	}

	paidAmount := "0.00"
	status := "unpaid"
	paidDate := ""
	if strings.Contains(strings.ToLower(plain), "оплачено полностью") {
		paidAmount = totalAmount
		status = "paid"
		paidDate = BishkekDate(Now())
	} else if m := reHeatPaidAmt.FindStringSubmatch(plain); len(m) >= 2 {
		if norm, ok := cleanMoneyString(m[1]); ok {
			pf, _ := strconv.ParseFloat(norm, 64)
			if pf > 0 && sum > 0 {
				if pf >= sum {
					paidAmount = totalAmount
					status = "paid"
					paidDate = BishkekDate(Now())
				} else {
					paidAmount = norm
					status = "partial"
				}
			}
		}
	}

	notes := "Автоматически загружено из кабинета Бишкектеплосети (data.teploseti.kg/welcome/invoice/)."
	if m := reHeatDebtStart.FindStringSubmatch(plain); len(m) >= 2 {
		if norm, ok := cleanMoneyString(m[1]); ok && norm != "0.00" {
			notes += " Долг на начало месяца: " + norm + " сом."
		}
	}

	r, err := ValidateReceipt(map[string]any{
		"id":         fmt.Sprintf("receipt_heat_%s_%s", period, account),
		"period":     period,
		"category":   "heat",
		"title":      "Бишкектеплосеть · Отопление и ГВС",
		"account":    account,
		"amount":     totalAmount,
		"paidAmount": paidAmount,
		"status":     status,
		"dueDate":    period + "-25",
		"paidDate":   paidDate,
		"items":      items,
		"fileName":   fmt.Sprintf("teploset_%s_%s.svg", period, account),
		"fileData":   "",
		"notes":      notes,
	}, Now())
	if err != nil {
		return Receipt{}, false, err
	}
	r.FileData = GenerateReceiptBillSvg(r)
	return r, true, nil
}

// FetchHeatInvoice logs into data.teploseti.kg with the account number and fetches the monthly invoice.
func FetchHeatInvoice(ctx context.Context, account, period string, client HTTPDoer) (Receipt, string, error) {
	account = strings.TrimSpace(account)
	if account == "" {
		return Receipt{}, "", &ValidationError{Message: "Сначала добавьте лицевой счёт Бишкектеплосети."}
	}
	if period == "" {
		period = BishkekPeriod(Now())
	}
	if client == nil {
		client = NoRedirectHTTPClient
	}

	jar := simpleCookieJar{}
	getRes, err := heatRequest(ctx, client, http.MethodGet, HeatOrigin+"/", "", jar, nil)
	if err != nil {
		return Receipt{}, "", fmt.Errorf("сайт Бишкектеплосети недоступен: %w", err)
	}
	defer getRes.Body.Close()
	getBytes, _ := io.ReadAll(io.LimitReader(getRes.Body, 2<<20))
	csrf := ExtractCsrf(string(getBytes))
	if csrf == "" {
		return Receipt{}, "", fmt.Errorf("не удалось получить CSRF-токен Бишкектеплосети")
	}

	loginForm := url.Values{}
	loginForm.Set("account", account)
	loginForm.Set("csrf_test_name", csrf)
	loginRes, err := heatRequest(ctx, client, http.MethodPost, HeatOrigin+"/", HeatOrigin+"/", jar, loginForm)
	if err != nil {
		return Receipt{}, "", fmt.Errorf("не удалось войти в кабинет Бишкектеплосети: %w", err)
	}
	defer loginRes.Body.Close()
	_, _ = io.ReadAll(io.LimitReader(loginRes.Body, 1<<20))

	// Try exact period URL (/welcome/invoice/0/0/<MM>/<YYYY>) first, then default latest /welcome/invoice/.
	urls := []string{}
	parts := strings.SplitN(period, "-", 2)
	if len(parts) == 2 {
		urls = append(urls, fmt.Sprintf("%s/welcome/invoice/0/0/%s/%s", HeatOrigin, parts[1], parts[0]))
	}
	urls = append(urls, HeatOrigin+"/welcome/invoice/")

	for idx, u := range urls {
		invRes, invErr := heatRequest(ctx, client, http.MethodGet, u, HeatOrigin+"/", jar, nil)
		if invErr != nil {
			continue
		}
		invBytes, _ := io.ReadAll(io.LimitReader(invRes.Body, 2<<20))
		_ = invRes.Body.Close()
		if invRes.StatusCode < 200 || invRes.StatusCode >= 300 {
			continue
		}
		r, ok, parseErr := ParseHeatInvoiceHTML(string(invBytes), account, period)
		if parseErr != nil {
			return Receipt{}, "", parseErr
		}
		if ok {
			src := "Бишкектеплосеть (" + period + ")"
			if idx > 0 {
				src = "Бишкектеплосеть (последний выставленный счёт)"
			}
			return r, src, nil
		}
	}
	return Receipt{}, "", fmt.Errorf("квитанция Бишкектеплосети за %s пока не сформирована в кабинете", period)
}
