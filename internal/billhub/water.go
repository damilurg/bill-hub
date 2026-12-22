package billhub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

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
	if s, ok := anyToString(v); ok {
		return s
	}
	return fmt.Sprint(v)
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

func lookupIndexed(raw any, idx int) (string, bool) {
	switch col := raw.(type) {
	case []any:
		if idx >= 0 && idx < len(col) {
			return stringifyAny(col[idx]), true
		}
	case map[string]any:
		if v, ok := col[strconv.Itoa(idx)]; ok {
			return stringifyAny(v), true
		}
	}
	return "", false
}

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
	rawIDs := result["ID_ROW"]
	var idCount int
	switch v := rawIDs.(type) {
	case []any:
		idCount = len(v)
	case map[string]any:
		idCount = len(v)
	}
	if idCount != expected {
		return "unknown"
	}
	seen := make(map[string]struct{}, idCount)
	for i := 0; i < idCount; i++ {
		s, hasID := lookupIndexed(rawIDs, i)
		if !hasID || !rePosInt.MatchString(s) {
			return "unknown"
		}
		if _, dup := seen[s]; dup {
			return "unknown"
		}
		seen[s] = struct{}{}
		insVal, hasIns := lookupIndexed(result["insert"], i)
		updVal, hasUpd := lookupIndexed(result["update"], i)
		insOK := hasIns && insVal == "1"
		updOK := hasUpd && (updVal == "0" || updVal == "1")
		if !insOK && !updOK {
			return "unknown"
		}
	}
	return "confirmed"
}

func postWaterJSON(ctx context.Context, client HTTPDoer, endpoint string, body any) (*http.Response, error) {
	b, _ := json.Marshal(body)
	reqCtx, cancel := context.WithTimeout(ctx, ProviderHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return client.Do(req)
}

type waterSession struct {
	sessionPath string
	meters      []WaterMeter
}

type waterSessionError struct {
	status string
	detail string
}

func (e *waterSessionError) Error() string {
	return e.detail
}

func loadWaterSession(ctx context.Context, account string, client HTTPDoer) (waterSession, *waterSessionError) {
	loginRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/", map[string]string{
		"mode": "login",
		"data": account,
	})
	if err != nil {
		return waterSession{}, &waterSessionError{status: "blocked", detail: "Сайт Бишкекводоканала недоступен."}
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode < 200 || loginRes.StatusCode >= 300 {
		return waterSession{}, &waterSessionError{
			status: "blocked",
			detail: fmt.Sprintf("Бишкекводоканал ответил HTTP %d.", loginRes.StatusCode),
		}
	}
	var loginData []any
	if err := json.NewDecoder(io.LimitReader(loginRes.Body, 1<<20)).Decode(&loginData); err != nil {
		return waterSession{}, &waterSessionError{status: "blocked", detail: "Получен некорректный ответ от Бишкекводоканала."}
	}
	if len(loginData) == 0 || stringifyAny(loginData[0]) == "0" {
		return waterSession{}, &waterSessionError{
			status: "rejected",
			detail: fmt.Sprintf("Бишкекводоканал: лицевой счёт %s не найден. Проверьте номер счёта.", account),
		}
	}
	sessionPath := ""
	if len(loginData) > 1 {
		sessionPath = stringifyAny(loginData[1])
	}
	if sessionPath == "" {
		return waterSession{}, &waterSessionError{status: "blocked", detail: "Не удалось получить путь сессии от Бишкекводоканала."}
	}

	formRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/"+sessionPath, map[string]string{
		"mode":    "loadForm",
		"account": account,
	})
	if err != nil {
		return waterSession{}, &waterSessionError{status: "blocked", detail: "Не удалось загрузить счётчики с портала Бишкекводоканала."}
	}
	defer formRes.Body.Close()
	if formRes.StatusCode < 200 || formRes.StatusCode >= 300 {
		return waterSession{}, &waterSessionError{
			status: "blocked",
			detail: fmt.Sprintf("Ошибка загрузки формы Бишкекводоканала (HTTP %d).", formRes.StatusCode),
		}
	}
	var formData struct {
		WaterMeters []WaterMeter `json:"waterMeters"`
	}
	if err := json.NewDecoder(io.LimitReader(formRes.Body, 2<<20)).Decode(&formData); err != nil {
		return waterSession{}, &waterSessionError{status: "blocked", detail: "Не удалось прочитать список водомеров Бишкекводоканала."}
	}
	return waterSession{sessionPath: sessionPath, meters: formData.WaterMeters}, nil
}

func SendWater(ctx context.Context, account string, userValues []WaterUserValue, client HTTPDoer) ProviderResult {
	if client == nil {
		client = DefaultHTTPClient
	}
	sess, sessErr := loadWaterSession(ctx, account, client)
	if sessErr != nil {
		detail := sessErr.detail
		if sessErr.status == "blocked" {
			detail += " Показания не отправлялись."
		}
		return ProviderResult{Status: sessErr.status, Detail: detail}
	}
	if len(sess.meters) == 0 {
		return ProviderResult{Status: "rejected", Detail: "В Бишкекводоканале не найдены зарегистрированные водомеры по этому счёту."}
	}
	valuesMap := MatchWaterValues(sess.meters, userValues)
	if len(valuesMap) != len(sess.meters) {
		return ProviderResult{
			Status: "rejected",
			Detail: fmt.Sprintf("Нужны показания для всех водомеров (%d шт.), включая холодную воду и горячую для стоков. Сопоставлено: %d.", len(sess.meters), len(valuesMap)),
		}
	}
	payload, err := WaterPayload(account, sess.meters, valuesMap)
	if err != nil {
		return ProviderResult{Status: "rejected", Detail: err.Error()}
	}

	writeRes, err := postWaterJSON(ctx, client, WaterOrigin+"/send/"+sess.sessionPath, payload)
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
	if WaterReceipt(writeData, len(sess.meters)) == "confirmed" {
		return ProviderResult{
			Status: "confirmed",
			Detail: fmt.Sprintf("Бишкекводоканал подтвердил приём показаний: сохранено счётчиков — %d.", len(sess.meters)),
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
	sess, sessErr := loadWaterSession(ctx, account, client)
	if sessErr != nil {
		return WaterInquiryResult{OK: false, Account: account, Meters: empty, Detail: sessErr.detail}
	}
	meters := make([]WaterInquiryMeter, 0, len(sess.meters))
	address := ""
	if len(sess.meters) > 0 {
		address = sess.meters[0].ADDRESS
	}
	for _, m := range sess.meters {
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
