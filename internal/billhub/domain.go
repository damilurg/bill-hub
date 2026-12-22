package billhub

import (
	"crypto/rand"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

// NowFunc can be overridden in tests for deterministic clock behavior.
var NowFunc = time.Now

func Now() time.Time {
	return NowFunc()
}

var bishkekLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Bishkek")
	if err != nil {
		return time.FixedZone("Asia/Bishkek", 6*3600)
	}
	return loc
}()

func BishkekPeriod(t time.Time) string {
	bt := t.In(bishkekLoc)
	return fmt.Sprintf("%04d-%02d", bt.Year(), int(bt.Month()))
}

func BishkekDay(t time.Time) int {
	return t.In(bishkekLoc).Day()
}

func BishkekDate(t time.Time) string {
	return t.In(bishkekLoc).Format("2006-01-02")
}

func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

type ProviderInfo struct {
	Name        string
	Company     string
	Unit        string
	URL         string
	Badge       string
	Explanation string
	API         string
}

var Providers = map[string]ProviderInfo{
	"water": {
		Name:        "Вода",
		Company:     "Бишкекводоканал",
		Unit:        "м³",
		URL:         "https://voda.link.kg/send/",
		Badge:       "API готов",
		Explanation: "Автоотправка в Бишкекводоканал по лицевому счёту через официальный шлюз (voda.link.kg).",
		API:         "Адаптер voda.link.kg активен.",
	},
	"heat": {
		Name:        "Горячая вода",
		Company:     "Бишкектеплосеть",
		Unit:        "м³",
		URL:         "https://data.teploseti.kg/",
		Badge:       "Кабинет подключен",
		Explanation: "Автоотправка в Бишкектеплосеть (data.teploseti.kg). Приём показаний с 20 по 25 число.",
		API:         "Адаптер data.teploseti.kg активен.",
	},
	"gas": {
		Name:        "Газ",
		Company:     "Газпром Кыргызстан",
		Unit:        "м³",
		URL:         "https://www.gazprom.kg/",
		Badge:       "API готов",
		Explanation: "Прямая отправка в Газпром Кыргызстан по 9-значному лицевому счёту (с 10 по 31 число).",
		API:         "Адаптер официального API Газпрома активен.",
	},
	"electricity": {
		Name:        "Свет",
		Company:     "НЭСК · Мой свет",
		Unit:        "кВт·ч",
		URL:         "https://www.nesk.kg/ru/abonentam/moj-svet/",
		Badge:       "АСКУЭ · Авто",
		Explanation: "АСКУЭ передаёт данные счётчика в НЭСК автоматически. В сервисе фиксируется журнал для сверки.",
		API:         "Умный счётчик АСКУЭ передаёт показания напрямую.",
	},
}

type Meter struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Previous string `json:"previous"`
	Kind     string `json:"kind"`
}

type Account struct {
	ID       string  `json:"id,omitempty"`
	Provider string  `json:"provider"`
	Account  string  `json:"account"`
	Meters   []Meter `json:"meters"`
	Updated  string  `json:"updated,omitempty"`
}

type ReadingValue struct {
	MeterID  string `json:"meterId"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	Previous string `json:"previous"`
	Unit     string `json:"unit"`
}

type Reading struct {
	ID       string         `json:"id"`
	Provider string         `json:"provider"`
	Account  string         `json:"account"`
	Period   string         `json:"period"`
	Values   []ReadingValue `json:"values"`
	Status   string         `json:"status"`
	Detail   string         `json:"detail"`
	Created  string         `json:"created"`
}

type ReceiptItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Unit   string `json:"unit,omitempty"`
	Volume string `json:"volume,omitempty"`
	Tariff string `json:"tariff,omitempty"`
}

type Receipt struct {
	ID            string        `json:"id"`
	Period        string        `json:"period"`
	Category      string        `json:"category"`
	Title         string        `json:"title"`
	Account       string        `json:"account"`
	Amount        string        `json:"amount"`
	PaidAmount    string        `json:"paidAmount"`
	Status        string        `json:"status"`
	DueDate       string        `json:"dueDate"`
	PaidDate      string        `json:"paidDate"`
	Items         []ReceiptItem `json:"items"`
	FileName      string        `json:"fileName"`
	FileData      string        `json:"fileData"`
	PaymentMethod string        `json:"paymentMethod"`
	TransactionID string        `json:"transactionId"`
	PaidFileName  string        `json:"paidFileName"`
	PaidFileData  string        `json:"paidFileData"`
	Notes         string        `json:"notes"`
	Created       string        `json:"created,omitempty"`
	Updated       string        `json:"updated,omitempty"`
}

var ReceiptCategoryDefaults = map[string]string{
	"mydom":       "Единая квитанция · Мой дом",
	"tszh":        "Квитанция ТСЖ",
	"water":       "Квитанция за воду и стоки",
	"heat":        "Квитанция за отопление",
	"gas":         "Квитанция за газ",
	"electricity": "Квитанция за электроэнергию",
	"internet":    "Квитанция за интернет",
	"other":       "Счёт на оплату",
}

var (
	reReading    = regexp.MustCompile(`^\d{1,9}(\.\d{1,3})?$`)
	reAccount    = regexp.MustCompile(`^[0-9][0-9-]{3,29}$`)
	reGasAccount = regexp.MustCompile(`^\d{9}$`)
	reGasReading = regexp.MustCompile(`^\d{1,7}$`)
	reMeterID    = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,80}$`)
	rePeriod     = regexp.MustCompile(`^20\d{2}-(0[1-9]|1[0-2])$`)
	reMoney      = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)
)

func ValidateProviderID(v string) (string, error) {
	if _, ok := Providers[v]; !ok {
		return "", &ValidationError{Message: "Неизвестный поставщик."}
	}
	return v, nil
}

func anyToString(v any) (string, bool) {
	switch val := v.(type) {
	case string:
		return val, true
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return "", false
		}
		return strconv.FormatFloat(val, 'f', -1, 64), true
	case int:
		return strconv.Itoa(val), true
	case int64:
		return strconv.FormatInt(val, 10), true
	default:
		return "", false
	}
}

func NormalizeReading(input any) (string, error) {
	raw, ok := anyToString(input)
	if !ok {
		return "", &ValidationError{Message: "Введите показание счётчика."}
	}
	v := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	if !reReading.MatchString(v) {
		return "", &ValidationError{Message: "Введите число от 0 до 999999999, до трёх знаков после запятой."}
	}
	parts := strings.SplitN(v, ".", 2)
	wholeNum, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return "", &ValidationError{Message: "Введите число от 0 до 999999999, до трёх знаков после запятой."}
	}
	whole := strconv.FormatInt(wholeNum, 10)
	if len(parts) == 2 {
		dec := strings.TrimRight(parts[1], "0")
		if dec != "" {
			return whole + "." + dec, nil
		}
	}
	return whole, nil
}

func ToMilli(v string) (int64, error) {
	norm, err := NormalizeReading(v)
	if err != nil {
		return 0, err
	}
	parts := strings.SplitN(norm, ".", 2)
	w, _ := strconv.ParseInt(parts[0], 10, 64)
	var d int64
	if len(parts) == 2 {
		padded := parts[1]
		for len(padded) < 3 {
			padded += "0"
		}
		d, _ = strconv.ParseInt(padded, 10, 64)
	}
	return w*1000 + d, nil
}

func ValidateAccount(raw map[string]any) (Account, error) {
	if raw == nil {
		return Account{}, &ValidationError{Message: "Проверьте лицевой счёт."}
	}
	provStr, _ := raw["provider"].(string)
	provider, err := ValidateProviderID(provStr)
	if err != nil {
		return Account{}, err
	}
	accRaw, _ := anyToString(raw["account"])
	account := strings.TrimSpace(accRaw)
	if !reAccount.MatchString(account) {
		return Account{}, &ValidationError{Message: "Лицевой счёт: 4–30 цифр и дефисов."}
	}
	if provider == "gas" && !reGasAccount.MatchString(account) {
		return Account{}, &ValidationError{Message: "Газпром: лицевой счёт должен содержать 9 цифр."}
	}

	metersRaw, ok := raw["meters"].([]any)
	if !ok || len(metersRaw) == 0 || len(metersRaw) > MaxAccountMeters || (provider == "gas" && len(metersRaw) != 1) {
		return Account{}, &ValidationError{Message: "Добавьте счётчики. Для газа поддерживается один счётчик."}
	}

	seen := make(map[string]struct{}, len(metersRaw))
	meters := make([]Meter, 0, len(metersRaw))
	for _, item := range metersRaw {
		m, ok := item.(map[string]any)
		if !ok {
			return Account{}, &ValidationError{Message: "Некорректный идентификатор счётчика."}
		}
		id, _ := anyToString(m["id"])
		if !reMeterID.MatchString(id) {
			return Account{}, &ValidationError{Message: "Некорректный идентификатор счётчика."}
		}
		labelRaw, _ := anyToString(m["label"])
		label := strings.TrimSpace(labelRaw)
		if label == "" || len([]rune(label)) > MaxMeterLabelRunes {
			return Account{}, &ValidationError{Message: "Укажите название счётчика до 80 символов."}
		}
		kind, _ := anyToString(m["kind"])
		validKind := false
		switch provider {
		case "water":
			validKind = kind == "cold" || kind == "hot"
		case "heat":
			validKind = kind == "hot"
		default:
			validKind = kind == provider
		}
		if !validKind {
			return Account{}, &ValidationError{Message: "Проверьте тип счётчика."}
		}
		prev := ""
		if pVal, exists := m["previous"]; exists && pVal != nil && pVal != "" {
			norm, err := NormalizeReading(pVal)
			if err != nil {
				return Account{}, err
			}
			prev = norm
		}
		if _, dup := seen[id]; dup {
			return Account{}, &ValidationError{Message: "Идентификаторы счётчиков должны отличаться."}
		}
		seen[id] = struct{}{}
		meters = append(meters, Meter{
			ID:       id,
			Label:    label,
			Kind:     kind,
			Previous: prev,
		})
	}
	return Account{
		Provider: provider,
		Account:  account,
		Meters:   meters,
	}, nil
}

func ValidatePeriod(v string, now time.Time) (string, error) {
	if !rePeriod.MatchString(v) {
		return "", &ValidationError{Message: "Некорректный месяц."}
	}
	if v > BishkekPeriod(now) {
		return "", &ValidationError{Message: "Нельзя сохранить показания за будущий месяц."}
	}
	return v, nil
}

func ValidateValues(acc Account, input map[string]any) ([]ReadingValue, error) {
	if input == nil {
		return nil, &ValidationError{Message: "Введите показания всех счётчиков."}
	}
	if len(input) != len(acc.Meters) {
		return nil, &ValidationError{Message: "Показания должны соответствовать всем счётчикам."}
	}
	meterSet := make(map[string]struct{}, len(acc.Meters))
	for _, m := range acc.Meters {
		meterSet[m.ID] = struct{}{}
	}
	for id := range input {
		if _, ok := meterSet[id]; !ok {
			return nil, &ValidationError{Message: "Показания должны соответствовать всем счётчикам."}
		}
	}

	unit := Providers[acc.Provider].Unit
	out := make([]ReadingValue, 0, len(acc.Meters))
	for _, m := range acc.Meters {
		val, err := NormalizeReading(input[m.ID])
		if err != nil {
			return nil, err
		}
		if m.Previous != "" {
			valM, _ := ToMilli(val)
			prevM, _ := ToMilli(m.Previous)
			if valM < prevM {
				return nil, &ValidationError{
					Message: fmt.Sprintf("%s: новое показание меньше предыдущего. При замене счётчика обновите начальное значение в настройках.", m.Label),
				}
			}
		}
		if acc.Provider == "gas" {
			num, err := strconv.Atoi(val)
			if err != nil || !reGasReading.MatchString(val) || num == 0 {
				return nil, &ValidationError{Message: "Газпром: целое показание от 1 до 9999999, только чёрные цифры."}
			}
		}
		out = append(out, ReadingValue{
			MeterID:  m.ID,
			Label:    m.Label,
			Previous: m.Previous,
			Value:    val,
			Unit:     unit,
		})
	}
	return out, nil
}

func NormalizeMoney(input any) (string, error) {
	if input == nil || input == "" {
		return "0.00", nil
	}
	raw, ok := anyToString(input)
	if !ok {
		return "", &ValidationError{Message: "Введите корректную сумму в сомах (например, 1450.50)."}
	}
	s := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	if s == "" {
		return "0.00", nil
	}
	if !reMoney.MatchString(s) {
		return "", &ValidationError{Message: "Введите корректную сумму в сомах (например, 1450.50)."}
	}
	num, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(num) || math.IsInf(num, 0) || num < 0 || num > MaxMoneyAmountSom {
		return "", &ValidationError{Message: "Сумма должна быть в пределах от 0 до 10 000 000 сом."}
	}
	return fmt.Sprintf("%.2f", num), nil
}

func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > max {
		return string(r[:max])
	}
	return string(r)
}

func ValidateReceipt(raw map[string]any, now time.Time) (Receipt, error) {
	if raw == nil {
		return Receipt{}, &ValidationError{Message: "Проверьте данные квитанции."}
	}
	idRaw, _ := anyToString(raw["id"])
	id := strings.TrimSpace(idRaw)
	if id == "" {
		id = NewUUID()
	}

	periodRaw, _ := raw["period"].(string)
	period, err := ValidatePeriod(periodRaw, now)
	if err != nil {
		return Receipt{}, err
	}

	catRaw, _ := anyToString(raw["category"])
	cat := strings.TrimSpace(catRaw)
	if cat == "" {
		cat = "mydom"
	}
	defaultTitle, ok := ReceiptCategoryDefaults[cat]
	if !ok {
		return Receipt{}, &ValidationError{Message: "Неизвестная категория квитанции."}
	}

	titleRaw, _ := anyToString(raw["title"])
	title := truncateRunes(titleRaw, MaxReceiptTitleRunes)
	if title == "" {
		title = defaultTitle
	}

	accRaw, _ := anyToString(raw["account"])
	account := truncateRunes(accRaw, MaxReceiptAccountRunes)

	amount, err := NormalizeMoney(raw["amount"])
	if err != nil {
		return Receipt{}, err
	}
	paidAmount, err := NormalizeMoney(raw["paidAmount"])
	if err != nil {
		return Receipt{}, err
	}

	status, _ := anyToString(raw["status"])
	if status != "unpaid" && status != "paid" && status != "partial" {
		status = "unpaid"
	}
	amtF, _ := strconv.ParseFloat(amount, 64)
	paidF, _ := strconv.ParseFloat(paidAmount, 64)
	if amtF > 0 {
		switch {
		case paidF == 0:
			status = "unpaid"
		case paidF >= amtF:
			status = "paid"
		case paidF > 0 && paidF < amtF:
			status = "partial"
		}
	}

	strField := func(key string, limit int) string {
		s, _ := anyToString(raw[key])
		return truncateRunes(s, limit)
	}
	rawStr := func(key string) string {
		s, _ := raw[key].(string)
		return s
	}

	items := make([]ReceiptItem, 0)
	if list, ok := raw["items"].([]any); ok {
		maxItems := len(list)
		if maxItems > MaxReceiptItems {
			maxItems = MaxReceiptItems
		}
		for i := 0; i < maxItems; i++ {
			m, _ := list[i].(map[string]any)
			if m == nil {
				m = map[string]any{}
			}
			itemID, _ := anyToString(m["id"])
			if strings.TrimSpace(itemID) == "" {
				itemID = fmt.Sprintf("item_%d", i+1)
			}
			itemName, _ := anyToString(m["name"])
			name := truncateRunes(itemName, MaxReceiptItemName)
			if name == "" {
				name = "Услуга"
			}
			itemAmt, err := NormalizeMoney(m["amount"])
			if err != nil {
				return Receipt{}, err
			}
			unitRaw, _ := anyToString(m["unit"])
			volRaw, _ := anyToString(m["volume"])
			tarRaw, _ := anyToString(m["tariff"])
			items = append(items, ReceiptItem{
				ID:     itemID,
				Name:   name,
				Amount: itemAmt,
				Unit:   truncateRunes(unitRaw, MaxReceiptItemUnit),
				Volume: truncateRunes(volRaw, MaxReceiptItemUnit),
				Tariff: truncateRunes(tarRaw, MaxReceiptItemUnit),
			})
		}
	}

	return Receipt{
		ID:            id,
		Period:        period,
		Category:      cat,
		Title:         title,
		Account:       account,
		Amount:        amount,
		PaidAmount:    paidAmount,
		Status:        status,
		DueDate:       strField("dueDate", MaxReceiptDateRunes),
		PaidDate:      strField("paidDate", MaxReceiptDateRunes),
		Items:         items,
		FileName:      strField("fileName", MaxReceiptFileRunes),
		FileData:      rawStr("fileData"),
		PaymentMethod: strField("paymentMethod", MaxReceiptMetaRunes),
		TransactionID: strField("transactionId", MaxReceiptMetaRunes),
		PaidFileName:  strField("paidFileName", MaxReceiptFileRunes),
		PaidFileData:  rawStr("paidFileData"),
		Notes:         strField("notes", MaxReceiptNotesRunes),
		Created:       rawStr("created"),
		Updated:       rawStr("updated"),
	}, nil
}
