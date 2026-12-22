package billhub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const HomelineBillingOrigin = "https://billing.homeline.kg"

type HomelineBillingInfo struct {
	OK      bool   `json:"ok"`
	Account string `json:"account"`
	Balance string `json:"balance"`
	Tariff  string `json:"tariff"`
	Price   string `json:"price"`
	Speed   string `json:"speed"`
	Status  string `json:"status"`
	Detail  string `json:"detail"`
}

func firstStringValue(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := anyToString(v); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func flattenBillingMap(root map[string]any) map[string]any {
	flat := make(map[string]any)
	var walk func(m map[string]any, depth int)
	walk = func(m map[string]any, depth int) {
		if depth > 3 {
			return
		}
		for k, v := range m {
			lk := strings.ToLower(k)
			if sub, ok := v.(map[string]any); ok {
				walk(sub, depth+1)
			} else if _, exists := flat[lk]; !exists {
				flat[lk] = v
			}
		}
	}
	walk(root, 0)
	return flat
}

// ResolveHomelineCredentials resolves credentials from stored integration config first,
// falling back to server environment variables HOMELINE_IDENTIFIER / HOMELINE_PASSWORD.
func ResolveHomelineCredentials(cfg map[string]any) (identifier, password string) {
	if cfg != nil {
		identifier = strings.TrimSpace(stringField(cfg, "account"))
		password = strings.TrimSpace(stringField(cfg, "password"))
	}
	if identifier == "" {
		identifier = strings.TrimSpace(os.Getenv("HOMELINE_IDENTIFIER"))
	}
	if password == "" {
		password = strings.TrimSpace(os.Getenv("HOMELINE_PASSWORD"))
	}
	return identifier, password
}

// FetchHomelineBilling authenticates with billing.homeline.kg/api/auth/login and queries /api/info.
func FetchHomelineBilling(ctx context.Context, identifier, password string, client HTTPDoer) HomelineBillingInfo {
	identifier = strings.TrimSpace(identifier)
	password = strings.TrimSpace(password)
	if identifier == "" || password == "" {
		return HomelineBillingInfo{
			OK:     false,
			Detail: "Для живого баланса Homeline укажите логин/ЛС и пароль в настройках или в серверном .env (HOMELINE_IDENTIFIER / HOMELINE_PASSWORD).",
		}
	}
	if client == nil {
		client = DefaultHTTPClient
	}

	loginBody, _ := json.Marshal(map[string]string{
		"identifier": identifier,
		"password":   password,
	})
	lCtx, lCancel := context.WithTimeout(ctx, ProviderHTTPTimeout)
	defer lCancel()
	loginReq, err := http.NewRequestWithContext(lCtx, http.MethodPost, HomelineBillingOrigin+"/api/auth/login", bytes.NewReader(loginBody))
	if err != nil {
		return HomelineBillingInfo{OK: false, Detail: "Не удалось создать запрос к billing.homeline.kg."}
	}
	loginReq.Header.Set("Content-Type", "application/json")
	loginReq.Header.Set("Accept", "application/json")
	loginReq.Header.Set("User-Agent", browserAgent)
	loginReq.Header.Set("Origin", HomelineBillingOrigin)
	loginReq.Header.Set("Referer", HomelineBillingOrigin+"/")

	loginRes, err := client.Do(loginReq)
	if err != nil {
		return HomelineBillingInfo{OK: false, Detail: "Кабинет billing.homeline.kg временно недоступен."}
	}
	defer loginRes.Body.Close()

	jar := simpleCookieJar{}
	jar.absorb(loginRes)

	var loginData map[string]any
	_ = json.NewDecoder(io.LimitReader(loginRes.Body, 1<<20)).Decode(&loginData)
	if loginRes.StatusCode == http.StatusUnauthorized || loginRes.StatusCode == http.StatusForbidden {
		return HomelineBillingInfo{OK: false, Detail: "Homeline отклонил логин или пароль. Проверьте учётные данные."}
	}
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 300 {
		return HomelineBillingInfo{OK: false, Detail: fmt.Sprintf("Homeline auth ответил HTTP %d.", loginRes.StatusCode)}
	}

	flatLogin := flattenBillingMap(loginData)
	token := firstStringValue(flatLogin, "token", "access_token", "accesstoken", "jwt")

	iCtx, iCancel := context.WithTimeout(ctx, ProviderHTTPTimeout)
	defer iCancel()
	infoReq, err := http.NewRequestWithContext(iCtx, http.MethodGet, HomelineBillingOrigin+"/api/info", nil)
	if err != nil {
		return HomelineBillingInfo{OK: false, Detail: "Не удалось запросить /api/info Homeline."}
	}
	infoReq.Header.Set("Accept", "application/json")
	infoReq.Header.Set("User-Agent", browserAgent)
	infoReq.Header.Set("Referer", HomelineBillingOrigin+"/")
	if token != "" {
		infoReq.Header.Set("Authorization", "Bearer "+token)
	}
	if c := jar.header(); c != "" {
		infoReq.Header.Set("Cookie", c)
	}

	infoRes, err := client.Do(infoReq)
	if err != nil {
		return HomelineBillingInfo{OK: false, Detail: "Не удалось получить баланс с billing.homeline.kg/api/info."}
	}
	defer infoRes.Body.Close()
	if infoRes.StatusCode < 200 || infoRes.StatusCode >= 300 {
		return HomelineBillingInfo{OK: false, Detail: fmt.Sprintf("Homeline /api/info ответил HTTP %d.", infoRes.StatusCode)}
	}

	var infoData map[string]any
	if err := json.NewDecoder(io.LimitReader(infoRes.Body, 2<<20)).Decode(&infoData); err != nil || infoData == nil {
		return HomelineBillingInfo{OK: false, Detail: "Не удалось разобрать JSON-ответ Homeline."}
	}
	flat := flattenBillingMap(infoData)
	balance := firstStringValue(flat, "balance", "deposit", "money", "current_balance")
	price := firstStringValue(flat, "price", "tariff_price", "monthly_fee", "abonplata", "fee")
	tariff := firstStringValue(flat, "tariff_name", "tariffname", "tariff", "plan_name", "plan")
	speed := firstStringValue(flat, "speed", "tariff_speed")
	status := firstStringValue(flat, "status", "state", "internet_status")
	account := firstStringValue(flat, "account", "contract", "login", "uid")
	if account == "" {
		account = identifier
	}

	detail := fmt.Sprintf("Homeline синхронизирован · баланс %s сом", balance)
	if tariff != "" {
		detail += " · тариф " + tariff
	}
	if status != "" {
		detail += " (" + status + ")"
	}
	return HomelineBillingInfo{
		OK:      true,
		Account: account,
		Balance: balance,
		Tariff:  tariff,
		Price:   price,
		Speed:   speed,
		Status:  status,
		Detail:  detail,
	}
}

// BuildInternetReceipt creates a monthly recurring internet receipt from saved integration config
// (optionally enriched with live Homeline billing data).
func BuildInternetReceipt(cfg map[string]any, period string, live *HomelineBillingInfo) (Receipt, error) {
	if period == "" {
		period = BishkekPeriod(Now())
	}
	providerID := strings.TrimSpace(stringField(cfg, "providerId"))
	if providerID == "" {
		providerID = "homeline"
	}
	providerName := strings.TrimSpace(stringField(cfg, "providerName"))
	if providerName == "" {
		providerName = "Homeline (Хоумлайн)"
	}
	account := strings.TrimSpace(stringField(cfg, "account"))
	plan := strings.TrimSpace(stringField(cfg, "plan"))
	tariff := strings.TrimSpace(stringField(cfg, "tariff"))
	billingDay := intField(cfg, "billingDay", 1)
	if billingDay < 1 || billingDay > 28 {
		billingDay = 1
	}

	if live != nil && live.OK {
		if live.Account != "" && account == "" {
			account = live.Account
		}
		if live.Tariff != "" {
			plan = live.Tariff
		}
		if live.Price != "" {
			if norm, ok := cleanMoneyString(live.Price); ok && norm != "0.00" {
				tariff = norm
			}
		}
	}
	if account == "" {
		account = providerID
	}
	if tariff == "" {
		tariff = "0.00"
	}
	normTariff, err := NormalizeMoney(tariff)
	if err != nil {
		return Receipt{}, err
	}
	title := "Интернет " + providerName
	if plan != "" {
		title += " · " + plan
	}
	dueDate := fmt.Sprintf("%s-%02d", period, billingDay)
	notes := fmt.Sprintf("Регулярный ежемесячный счёт (%s · день списания: %d).", providerName, billingDay)
	if live != nil && live.OK {
		notes = live.Detail + "."
	}

	itemName := "Абонентская плата " + providerName
	if plan != "" {
		itemName += " (" + plan + ")"
	}
	return ValidateReceipt(map[string]any{
		"id":         fmt.Sprintf("internet_%s_%s", period, providerID),
		"period":     period,
		"category":   "internet",
		"title":      title,
		"account":    account,
		"amount":     normTariff,
		"paidAmount": "0.00",
		"status":     "unpaid",
		"dueDate":    dueDate,
		"items": []any{
			map[string]any{
				"id":     "isp_monthly",
				"name":   itemName,
				"amount": normTariff,
				"unit":   "мес.",
				"volume": "1",
				"tariff": normTariff,
			},
		},
		"notes": notes,
	}, Now())
}
