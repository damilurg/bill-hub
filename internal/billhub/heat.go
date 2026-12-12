package billhub

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const HeatOrigin = "https://data.teploseti.kg"

var (
	reCsrf       = regexp.MustCompile(`(?i)name=["']csrf_test_name["'][^>]*value=["']([^"']+)["']`)
	reHeatMeters = regexp.MustCompile(`(?i)<input\b[^>]*name=["']([^"']+)["'][^>]*data-lk-meter[^>]*>`)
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
		client = DefaultHTTPClient
	}

	gCtx, gCancel := context.WithTimeout(ctx, 15*time.Second)
	defer gCancel()
	getReq, _ := http.NewRequestWithContext(gCtx, http.MethodGet, HeatOrigin+"/", nil)
	getReq.Header.Set("Accept", "text/html")
	getRes, err := client.Do(getReq)
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Сайт Бишкектеплосети недоступен. Показания не отправлялись."}
	}
	defer getRes.Body.Close()
	if getRes.StatusCode < 200 || getRes.StatusCode >= 300 {
		return ProviderResult{Status: "blocked", Detail: fmt.Sprintf("Бишкектеплосеть ответила HTTP %d. Показания не отправлялись.", getRes.StatusCode)}
	}
	getCookies := ExtractCookies(getRes)
	getHTMLBytes, _ := io.ReadAll(io.LimitReader(getRes.Body, 2<<20))
	csrf := ExtractCsrf(string(getHTMLBytes))
	if csrf == "" {
		return ProviderResult{Status: "blocked", Detail: "Не удалось получить форму авторизации Бишкектеплосети."}
	}

	loginForm := url.Values{}
	loginForm.Set("account", account)
	loginForm.Set("csrf_test_name", csrf)

	lCtx, lCancel := context.WithTimeout(ctx, 15*time.Second)
	defer lCancel()
	loginReq, _ := http.NewRequestWithContext(lCtx, http.MethodPost, HeatOrigin+"/", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if getCookies != "" {
		loginReq.Header.Set("Cookie", getCookies)
	}
	loginReq.Header.Set("Referer", HeatOrigin+"/")
	loginRes, err := client.Do(loginReq)
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Не удалось выполнить запрос авторизации в Бишкектеплосеть."}
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 300 {
		return ProviderResult{Status: "blocked", Detail: fmt.Sprintf("Ошибка входа в Бишкектеплосеть (HTTP %d).", loginRes.StatusCode)}
	}
	loginHTMLBytes, _ := io.ReadAll(io.LimitReader(loginRes.Body, 2<<20))
	loginHTML := string(loginHTMLBytes)
	if strings.Contains(loginHTML, "Лицевой счёт не найден") ||
		strings.Contains(loginHTML, `data-lk-error="notfound"`) ||
		strings.Contains(loginHTML, "is-err") {
		return ProviderResult{Status: "rejected", Detail: fmt.Sprintf("Бишкектеплосеть: лицевой счёт %s не найден. Проверьте номер.", account)}
	}

	sessionCookies := getCookies
	if extra := ExtractCookies(loginRes); extra != "" {
		if sessionCookies != "" {
			sessionCookies += "; " + extra
		} else {
			sessionCookies = extra
		}
	}
	submitCsrf := ExtractCsrf(loginHTML)
	if submitCsrf == "" {
		submitCsrf = csrf
	}

	meterMatches := reHeatMeters.FindAllStringSubmatch(loginHTML, -1)
	if len(meterMatches) == 0 {
		day := BishkekDay(Now())
		if day < 20 || day > 25 {
			return ProviderResult{
				Status: "blocked",
				Detail: fmt.Sprintf("Бишкектеплосеть принимает показания с 20 по 25 число месяца (сегодня %d число). Кабинет активен.", day),
			}
		}
		return ProviderResult{
			Status: "unknown",
			Detail: "Бишкектеплосеть: вход выполнен, но поля счётчиков не найдены в HTML кабинета. Проверьте показания вручную на data.teploseti.kg.",
		}
	}

	postParams := url.Values{}
	postParams.Set("csrf_test_name", submitCsrf)
	for idx, m := range meterMatches {
		val := userValues[0].Value
		if idx < len(userValues) && userValues[idx].Value != "" {
			val = userValues[idx].Value
		}
		postParams.Set(m[1], val)
	}

	wCtx, wCancel := context.WithTimeout(ctx, 15*time.Second)
	defer wCancel()
	writeReq, _ := http.NewRequestWithContext(wCtx, http.MethodPost, HeatOrigin+"/", strings.NewReader(postParams.Encode()))
	writeReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if sessionCookies != "" {
		writeReq.Header.Set("Cookie", sessionCookies)
	}
	writeReq.Header.Set("Referer", HeatOrigin+"/")
	writeRes, err := client.Do(writeReq)
	if err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ Бишкектеплосети не получен вовремя. Запрос мог быть принят; автоповтор заблокирован.",
		}
	}
	defer writeRes.Body.Close()
	if writeRes.StatusCode < 200 || writeRes.StatusCode >= 300 {
		return ProviderResult{
			Status: "unknown",
			Detail: fmt.Sprintf("Бишкектеплосеть ответила HTTP %d. Проверьте результат перед повтором.", writeRes.StatusCode),
		}
	}
	writeBytes, _ := io.ReadAll(io.LimitReader(writeRes.Body, 2<<20))
	writeHTML := string(writeBytes)
	if strings.Contains(writeHTML, "error") || strings.Contains(writeHTML, "ошибк") {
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
