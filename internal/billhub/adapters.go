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
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ProviderResult struct {
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

var (
	DefaultHTTPClient HTTPDoer = &http.Client{
		Timeout: 15 * time.Second,
	}
	NoRedirectHTTPClient HTTPDoer = &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
)

type SubmissionStore interface {
	Claim(key string) (bool, error)
	Finish(key string, res ProviderResult) error
}

func DispatchOnce(key string, store SubmissionStore, send func() (ProviderResult, error)) (ProviderResult, error) {
	claimed, err := store.Claim(key)
	if err != nil {
		return ProviderResult{}, err
	}
	if !claimed {
		return ProviderResult{
			Status: "duplicate",
			Detail: "Эта отправка уже обрабатывается или завершена.",
		}, nil
	}
	res, err := send()
	if err != nil {
		res = ProviderResult{
			Status: "unknown",
			Detail: "Результат неизвестен. Нужна проверка поставщика.",
		}
	}
	if finErr := store.Finish(key, res); finErr != nil {
		return res, finErr
	}
	return res, nil
}

// ============================================================================
// Gazprom Kyrgyzstan adapter
// ============================================================================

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

// ============================================================================
// Bishkekvodokanal adapter
// ============================================================================

const WaterOrigin = "https://voda.link.kg"

type WaterMeter struct {
	HYDID    any    `json:"HYDID"`
	HYDNUM   any    `json:"HYDNUM"`
	HG       string `json:"HG"`
	POKAZAN  any    `json:"POKAZAN"`
	ADDRESS  string `json:"ADDRESS"`
	BRANCHID any    `json:"BRANCHID"`
	CLIENTID any    `json:"CLIENTID"`
	VODPP    any    `json:"VODPP"`
}

type WaterUserValue struct {
	MeterID string
	Value   string
	Kind    string
	Label   string
}

func stringifyAny(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	default:
		return fmt.Sprint(val)
	}
}

func MatchWaterValues(meters []WaterMeter, userValues []WaterUserValue) map[string]string {
	out := make(map[string]string, len(meters))
	used := make(map[int]bool, len(userValues))

	for _, m := range meters {
		hydID := stringifyAny(m.HYDID)
		hydNum := stringifyAny(m.HYDNUM)
		key := hydID + ":" + hydNum

		idx := -1
		for i, v := range userValues {
			if used[i] {
				continue
			}
			if v.MeterID == key || v.MeterID == hydNum || v.MeterID == hydID || (hydNum != "" && strings.Contains(v.Label, hydNum)) {
				idx = i
				break
			}
		}
		if idx == -1 {
			neededKind := "hot"
			if m.HG == "H" {
				neededKind = "cold"
			}
			var matches []int
			for i, v := range userValues {
				if !used[i] && v.Kind == neededKind {
					matches = append(matches, i)
				}
			}
			if len(matches) == 1 {
				idx = matches[0]
			}
		}
		if idx != -1 {
			used[idx] = true
			out[key] = userValues[idx].Value
		}
	}
	return out
}

func WaterPayload(account string, meters []WaterMeter, values map[string]string) (map[string]any, error) {
	if len(meters) == 0 || len(values) != len(meters) {
		return nil, errors.New("Нужны показания всех водомеров, включая горячую воду для стоков.")
	}
	data := make([]map[string]string, 0, len(meters))
	for _, m := range meters {
		key := stringifyAny(m.HYDID) + ":" + stringifyAny(m.HYDNUM)
		val, err := NormalizeReading(values[key])
		if err != nil {
			return nil, err
		}
		if strings.Contains(val, ".") {
			return nil, errors.New("Подтвердите целое показание; автоматического округления нет.")
		}
		data = append(data, map[string]string{
			"data-address":  m.ADDRESS,
			"data-branchid": stringifyAny(m.BRANCHID),
			"data-clientid": stringifyAny(m.CLIENTID),
			"data-hg":       m.HG,
			"data-hydid":    stringifyAny(m.HYDID),
			"data-hydnum":   stringifyAny(m.HYDNUM),
			"data-vodpp":    stringifyAny(m.VODPP),
			"value":         val,
		})
	}
	return map[string]any{
		"mode":    "upSert",
		"account": account,
		"data":    data,
	}, nil
}

var rePosInt = regexp.MustCompile(`^[1-9]\d*$`)

func WaterReceipt(input any, expected int) string {
	r, ok := input.(map[string]any)
	if !ok || expected < 1 {
		return "unknown"
	}
	okFlag, _ := r["ok"].(bool)
	if !okFlag {
		return "unknown"
	}
	result, _ := r["result"].(map[string]any)
	if result == nil {
		return "unknown"
	}
	ids, _ := result["ID_ROW"].([]any)
	inserts, _ := result["insert"].([]any)
	updates, _ := result["update"].([]any)
	if len(ids) != expected {
		return "unknown"
	}
	seen := make(map[string]struct{}, len(ids))
	for i, rawID := range ids {
		s := stringifyAny(rawID)
		if !rePosInt.MatchString(s) {
			return "unknown"
		}
		if _, dup := seen[s]; dup {
			return "unknown"
		}
		seen[s] = struct{}{}
		insOK := i < len(inserts) && stringifyAny(inserts[i]) == "1"
		updOK := i < len(updates) && (stringifyAny(updates[i]) == "0" || stringifyAny(updates[i]) == "1")
		if !insOK && !updOK {
			return "unknown"
		}
	}
	return "confirmed"
}

func postWaterJSON(ctx context.Context, client HTTPDoer, endpoint string, body any) (*http.Response, error) {
	b, _ := json.Marshal(body)
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return client.Do(req)
}

func SendWater(ctx context.Context, account string, userValues []WaterUserValue, client HTTPDoer) ProviderResult {
	if client == nil {
		client = DefaultHTTPClient
	}
	loginRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/", map[string]string{
		"mode": "login",
		"data": account,
	})
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Сайт Бишкекводоканала недоступен. Показания не отправлялись."}
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 300 {
		return ProviderResult{
			Status: "blocked",
			Detail: fmt.Sprintf("Бишкекводоканал ответил HTTP %d. Показания не отправлялись.", loginRes.StatusCode),
		}
	}
	var loginData []any
	if err := json.NewDecoder(io.LimitReader(loginRes.Body, 1<<20)).Decode(&loginData); err != nil {
		return ProviderResult{Status: "blocked", Detail: "Получен некорректный ответ от Бишкекводоканала. Показания не отправлялись."}
	}
	if len(loginData) == 0 || stringifyAny(loginData[0]) == "0" {
		return ProviderResult{
			Status: "rejected",
			Detail: fmt.Sprintf("Бишкекводоканал: лицевой счёт %s не найден. Проверьте номер счёта.", account),
		}
	}
	sessionPath := ""
	if len(loginData) > 1 {
		sessionPath = stringifyAny(loginData[1])
	}
	if sessionPath == "" {
		return ProviderResult{Status: "blocked", Detail: "Не удалось получить путь сессии от Бишкекводоканала."}
	}

	formRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/"+sessionPath, map[string]string{
		"mode":    "loadForm",
		"account": account,
	})
	if err != nil {
		return ProviderResult{Status: "blocked", Detail: "Не удалось загрузить счётчики с портала Бишкекводоканала."}
	}
	defer formRes.Body.Close()
	if formRes.StatusCode < 200 || formRes.StatusCode >= 300 {
		return ProviderResult{
			Status: "blocked",
			Detail: fmt.Sprintf("Ошибка загрузки формы Бишкекводоканала (HTTP %d).", formRes.StatusCode),
		}
	}
	var formData struct {
		WaterMeters []WaterMeter `json:"waterMeters"`
	}
	if err := json.NewDecoder(io.LimitReader(formRes.Body, 2<<20)).Decode(&formData); err != nil {
		return ProviderResult{Status: "blocked", Detail: "Не удалось прочитать список водомеров Бишкекводоканала."}
	}
	if len(formData.WaterMeters) == 0 {
		return ProviderResult{Status: "rejected", Detail: "В Бишкекводоканале не найдены зарегистрированные водомеры по этому счёту."}
	}
	valuesMap := MatchWaterValues(formData.WaterMeters, userValues)
	if len(valuesMap) != len(formData.WaterMeters) {
		return ProviderResult{
			Status: "rejected",
			Detail: fmt.Sprintf("Нужны показания для всех водомеров (%d шт.), включая холодную воду и горячую для стоков. Сопоставлено: %d.", len(formData.WaterMeters), len(valuesMap)),
		}
	}
	payload, err := WaterPayload(account, formData.WaterMeters, valuesMap)
	if err != nil {
		return ProviderResult{Status: "rejected", Detail: err.Error()}
	}

	writeRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/"+sessionPath, payload)
	if err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Ответ от Бишкекводоканала не получен вовремя. Запрос мог быть принят; автоповтор заблокирован.",
		}
	}
	defer writeRes.Body.Close()
	if writeRes.StatusCode < 200 || writeRes.StatusCode >= 300 {
		return ProviderResult{
			Status: "unknown",
			Detail: fmt.Sprintf("Бишкекводоканал ответил HTTP %d. Проверьте результат перед повтором.", writeRes.StatusCode),
		}
	}
	var writeData any
	if err := json.NewDecoder(io.LimitReader(writeRes.Body, 1<<20)).Decode(&writeData); err != nil {
		return ProviderResult{
			Status: "unknown",
			Detail: "Бишкекводоканал вернул ответ без подтверждения. Проверьте показания на сайте voda.link.kg.",
		}
	}
	if WaterReceipt(writeData, len(formData.WaterMeters)) == "confirmed" {
		return ProviderResult{
			Status: "confirmed",
			Detail: fmt.Sprintf("Бишкекводоканал подтвердил приём показаний: сохранено счётчиков — %d.", len(formData.WaterMeters)),
		}
	}
	return ProviderResult{
		Status: "unknown",
		Detail: "Бишкекводоканал вернул ответ без подтверждения. Проверьте показания на сайте voda.link.kg.",
	}
}

type WaterInquiryMeter struct {
	MeterID         string `json:"meterId"`
	SerialNumber    string `json:"serialNumber"`
	Kind            string `json:"kind"`
	PreviousReading string `json:"previousReading"`
	Address         string `json:"address,omitempty"`
}

type WaterInquiryResult struct {
	OK      bool                `json:"ok"`
	Account string              `json:"account"`
	Address string              `json:"address,omitempty"`
	Meters  []WaterInquiryMeter `json:"meters"`
	Detail  string              `json:"detail"`
}

func CheckWaterMeters(ctx context.Context, account string, client HTTPDoer) WaterInquiryResult {
	if client == nil {
		client = DefaultHTTPClient
	}
	empty := []WaterInquiryMeter{}
	loginRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/", map[string]string{
		"mode": "login",
		"data": account,
	})
	if err != nil {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: "Сайт Бишкекводоканала недоступен."}
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 300 {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: fmt.Sprintf("Бишкекводоканал ответил HTTP %d.", loginRes.StatusCode)}
	}
	var loginData []any
	if err := json.NewDecoder(io.LimitReader(loginRes.Body, 1<<20)).Decode(&loginData); err != nil {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: "Получен некорректный ответ от Бишкекводоканала."}
	}
	if len(loginData) == 0 || stringifyAny(loginData[0]) == "0" {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: fmt.Sprintf("Лицевой счёт %s не найден в Бишкекводоканале.", account)}
	}
	sessionPath := ""
	if len(loginData) > 1 {
		sessionPath = stringifyAny(loginData[1])
	}
	if sessionPath == "" {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: "Не удалось получить путь сессии от Бишкекводоканала."}
	}
	formRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/"+sessionPath, map[string]string{
		"mode":    "loadForm",
		"account": account,
	})
	if err != nil {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: "Не удалось загрузить счётчики с портала Бишкекводоканала."}
	}
	defer formRes.Body.Close()
	if formRes.StatusCode < 200 || formRes.StatusCode >= 300 {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: fmt.Sprintf("Ошибка загрузки формы Бишкекводоканала (HTTP %d).", formRes.StatusCode)}
	}
	var formData struct {
		WaterMeters []WaterMeter `json:"waterMeters"`
	}
	if err := json.NewDecoder(io.LimitReader(formRes.Body, 2<<20)).Decode(&formData); err != nil {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: "Не удалось прочитать список водомеров Бишкекводоканала."}
	}
	meters := make([]WaterInquiryMeter, 0, len(formData.WaterMeters))
	address := ""
	if len(formData.WaterMeters) > 0 {
		address = formData.WaterMeters[0].ADDRESS
	}
	for _, m := range formData.WaterMeters {
		kind := "hot"
		if m.HG == "H" {
			kind = "cold"
		}
		prev := stringifyAny(m.POKAZAN)
		if prev == "" {
			prev = "0"
		}
		meters = append(meters, WaterInquiryMeter{
			MeterID:         stringifyAny(m.HYDID) + ":" + stringifyAny(m.HYDNUM),
			SerialNumber:    stringifyAny(m.HYDNUM),
			Kind:            kind,
			PreviousReading: prev,
			Address:         m.ADDRESS,
		})
	}
	addrNote := ""
	if address != "" {
		addrNote = fmt.Sprintf(" (Адрес: %s)", address)
	}
	return WaterInquiryResult{
		OK:      true,
		Account: account,
		Address: address,
		Meters:  meters,
		Detail:  fmt.Sprintf("Бишкекводоканал: в базе зарегистрировано водомеров: %d шт.%s. Шлюз активен.", len(meters), addrNote),
	}
}

// ============================================================================
// Bishkekteploset adapter
// ============================================================================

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
