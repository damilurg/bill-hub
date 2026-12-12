package billhub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"
)

const (
	GasOrigin   = "https://www.gazprom.kg"
	GasEndpoint = "https://api.gazprom.kg/api/v1/facility/readings"
)

var (
	reGasScript    = regexp.MustCompile(`<script\b[^>]*\bsrc=["'](/assets/index-[a-zA-Z0-9_-]+\.js)["']`)
	reGasClientKey = regexp.MustCompile(`\("api-token","([^"\n]+)"\)`)
	reNumericStr   = regexp.MustCompile(`^\d+(\.\d+)?$`)

	gasBootMu    sync.Mutex
	gasBootValue string
	gasBootExp   time.Time
)

func ExtractGasPublicScript(html string) (string, error) {
	m := reGasScript.FindStringSubmatch(html)
	if len(m) < 2 {
		return "", errors.New("Не найден официальный клиент.")
	}
	return GasOrigin + m[1], nil
}

func ExtractGasPublicClientKey(script string) (string, error) {
	m := reGasClientKey.FindStringSubmatch(script)
	if len(m) < 2 || len(m[1]) > 512 {
		return "", errors.New("Изменился формат официального клиента.")
	}
	return m[1], nil
}

func gasBootstrap(ctx context.Context, client HTTPDoer) (string, error) {
	useCache := client == nil || client == NoRedirectHTTPClient
	if client == nil {
		client = NoRedirectHTTPClient
	}
	if useCache {
		gasBootMu.Lock()
		if gasBootValue != "" && gasBootExp.After(Now()) {
			val := gasBootValue
			gasBootMu.Unlock()
			return val, nil
		}
		gasBootMu.Unlock()
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	homeReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, GasOrigin+"/", nil)
	if err != nil {
		return "", err
	}
	homeRes, err := client.Do(homeReq)
	if err != nil {
		return "", errors.New("Сайт поставщика недоступен.")
	}
	defer homeRes.Body.Close()
	if homeRes.StatusCode < 200 || homeRes.StatusCode >= 300 {
		return "", errors.New("Сайт поставщика недоступен.")
	}
	homeBytes, _ := io.ReadAll(io.LimitReader(homeRes.Body, 2<<20))
	scriptURL, err := ExtractGasPublicScript(string(homeBytes))
	if err != nil {
		return "", err
	}

	sCtx, sCancel := context.WithTimeout(ctx, 10*time.Second)
	defer sCancel()
	scriptReq, err := http.NewRequestWithContext(sCtx, http.MethodGet, scriptURL, nil)
	if err != nil {
		return "", err
	}
	scriptRes, err := client.Do(scriptReq)
	if err != nil {
		return "", errors.New("Клиент поставщика недоступен.")
	}
	defer scriptRes.Body.Close()
	if scriptRes.StatusCode < 200 || scriptRes.StatusCode >= 300 {
		return "", errors.New("Клиент поставщика недоступен.")
	}
	scriptBytes, _ := io.ReadAll(io.LimitReader(scriptRes.Body, 8<<20))
	key, err := ExtractGasPublicClientKey(string(scriptBytes))
	if err != nil {
		return "", err
	}

	if useCache {
		gasBootMu.Lock()
		gasBootValue = key
		gasBootExp = Now().Add(15 * time.Minute)
		gasBootMu.Unlock()
	}
	return key, nil
}

type GasPayloadBody struct {
	Account string `json:"account"`
	Reading int    `json:"reading"`
}

func GasPayload(account, reading string) (GasPayloadBody, error) {
	if !reGasAccount.MatchString(account) || !reGasReading.MatchString(reading) {
		return GasPayloadBody{}, &ValidationError{Message: "Некорректные данные для Газпрома."}
	}
	n, err := strconv.Atoi(reading)
	if err != nil || n < 1 {
		return GasPayloadBody{}, &ValidationError{Message: "Некорректные данные для Газпрома."}
	}
	return GasPayloadBody{Account: account, Reading: n}, nil
}

func isNonNegNumeric(v any) bool {
	switch val := v.(type) {
	case float64:
		return !math.IsNaN(val) && !math.IsInf(val, 0) && val >= 0
	case int:
		return val >= 0
	case int64:
		return val >= 0
	case string:
		if !reNumericStr.MatchString(val) {
			return false
		}
		f, err := strconv.ParseFloat(val, 64)
		return err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f >= 0
	default:
		return false
	}
}

func GasReceipt(data any) ProviderResult {
	d, ok := data.(map[string]any)
	if !ok || d == nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Получен неожиданный ответ. Проверьте результат у поставщика перед повторной отправкой.",
		}
	}
	if errVal, hasErr := d["error"]; hasErr && errVal != nil && errVal != false && errVal != "" {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ не подтверждает приём. Проверьте лицевой счёт на сайте Газпрома.",
		}
	}
	if succ, hasSucc := d["success"].(bool); hasSucc && !succ {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ не подтверждает приём. Проверьте лицевой счёт на сайте Газпрома.",
		}
	}
	if !isNonNegNumeric(d["consumption"]) || !isNonNegNumeric(d["payAmount"]) || !isNonNegNumeric(d["tariff"]) {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ не подтверждает приём. Проверьте лицевой счёт на сайте Газпрома.",
		}
	}
	return ProviderResult{
		Status: "confirmed",
		Detail: fmt.Sprintf(
			"Поставщик вернул расчёт: расход %v м³; к оплате %v сом; тариф %v. Отдельный номер квитанции API не возвращает.",
			d["consumption"], d["payAmount"], d["tariff"],
		),
	}
}

func SendGas(ctx context.Context, account, reading string, client HTTPDoer) ProviderResult {
	body, err := GasPayload(account, reading)
	if err != nil {
		return ProviderResult{Status: "rejected", Detail: err.Error()}
	}
	if client == nil {
		client = NoRedirectHTTPClient
	}
	key, err := gasBootstrap(ctx, client)
	if err != nil {
		return ProviderResult{
			Status: "blocked",
			Detail: "Не удалось загрузить официальный клиент. Показания не отправлялись.",
		}
	}
	payloadBytes, _ := json.Marshal(body)
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, GasEndpoint, bytes.NewReader(payloadBytes))
	if err != nil {
		return ProviderResult{Status: "unknown", Detail: "Ответ не получен. Запрос мог быть принят; проверьте сайт Газпрома. Автоповтор выключен."}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Lang", "ru")
	req.Header.Set("api-token", key)

	res, err := client.Do(req)
	if err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ не получен. Запрос мог быть принят; проверьте сайт Газпрома. Автоповтор выключен.",
		}
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusConflict {
		return ProviderResult{
			Status: "rejected",
			Detail: "Газпром отклонил показание: проверьте предыдущее значение в кабинете. Автоматический перерасчёт не выполнялся.",
		}
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return ProviderResult{
			Status: "unknown",
			Detail: fmt.Sprintf("Поставщик ответил HTTP %d. Повторная отправка заблокирована до проверки результата.", res.StatusCode),
		}
	}
	var parsed any
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&parsed); err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Получен неожиданный ответ. Проверьте результат у поставщика перед повторной отправкой.",
		}
	}
	return GasReceipt(parsed)
}

type GasInquiryResult struct {
	OK      bool   `json:"ok"`
	Account string `json:"account"`
	Detail  string `json:"detail"`
	Status  string `json:"status"`
}

func CheckGasStatus(ctx context.Context, account string, client HTTPDoer) GasInquiryResult {
	if !reGasAccount.MatchString(account) {
		return GasInquiryResult{
			OK:      false,
			Account: account,
			Status:  "blocked",
			Detail:  "Лицевой счёт Газпрома должен содержать ровно 9 цифр.",
		}
	}
	key, err := gasBootstrap(ctx, client)
	if err != nil {
		return GasInquiryResult{
			OK:      false,
			Account: account,
			Status:  "unknown",
			Detail:  fmt.Sprintf("Сайт Газпром Кыргызстан временно недоступен: %s", err.Error()),
		}
	}
	if key == "" {
		return GasInquiryResult{
			OK:      false,
			Account: account,
			Status:  "blocked",
			Detail:  "Не удалось получить токен официального клиента Газпрома.",
		}
	}
	return GasInquiryResult{
		OK:      true,
		Account: account,
		Status:  "active",
		Detail:  "Официальный публичный REST API Газпром Кыргызстан активен. Шлюз готов к приёму показаний.",
	}
}
