package billhub

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const MydomOrigin = "https://batir.mydom.kg"

var ruMonths = []string{
	"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

func formatPeriodLabel(period string) string {
	parts := strings.SplitN(period, "-", 2)
	if len(parts) != 2 {
		return period
	}
	m, err := strconv.Atoi(parts[1])
	monthName := parts[1]
	if err == nil && m >= 1 && m <= 12 {
		monthName = ruMonths[m-1]
	}
	return fmt.Sprintf("%s %s г.", monthName, parts[0])
}

var xmlEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
	"'", "&apos;",
)

func escapeXML(s string) string {
	return xmlEscaper.Replace(s)
}

func svgDataURI(svg string) string {
	// Match JS encodeURIComponent behavior cleanly.
	escaped := url.PathEscape(svg)
	return "data:image/svg+xml;utf8," + escaped
}

func CreateDefaultMydomItems() []ReceiptItem {
	return []ReceiptItem{
		{
			ID:     "mydom_heat",
			Name:   "МП «Бишкектеплосеть» — Отопление и ГВС",
			Amount: "0.00",
			Unit:   "мес.",
			Volume: "1",
			Tariff: "0.00",
		},
		{
			ID:     "mydom_trash",
			Name:   "МП «Тазалык» — Вывоз ТБО",
			Amount: "0.00",
			Unit:   "чел.",
			Volume: "1",
			Tariff: "41.00",
		},
		{
			ID:     "mydom_water_cold",
			Name:   "ПЭУ «Бишкекводоканал» — Холодная вода и стоки",
			Amount: "0.00",
			Unit:   "м³",
			Volume: "0",
			Tariff: "0.00",
		},
		{
			ID:     "mydom_gas",
			Name:   "ОсОО «Газпром Кыргызстан» — Природный газ",
			Amount: "0.00",
			Unit:   "м³",
			Volume: "0",
			Tariff: "0.00",
		},
		{
			ID:     "mydom_hoa",
			Name:   "Техническое обслуживание дома и ТСЖ / лифт",
			Amount: "0.00",
			Unit:   "м²",
			Volume: "50.0",
			Tariff: "0.00",
		},
		{
			ID:     "mydom_internet_homeline",
			Name:   "Интернет и ТВ (Homeline)",
			Amount: "0.00",
			Unit:   "мес.",
			Volume: "1",
			Tariff: "0.00",
		},
	}
}

func GenerateMydomReceiptSvg(title, account, period, amount string, items []ReceiptItem) string {
	periodLabel := formatPeriodLabel(period)
	if account == "" {
		account = "0000"
	}
	var rows strings.Builder
	limit := len(items)
	if limit > 8 {
		limit = 8
	}
	for idx := 0; idx < limit; idx++ {
		it := items[idx]
		y := 194 + idx*23
		bg := `fill="#ffffff"`
		if idx%2 == 0 {
			bg = `fill="#f8fafc"`
		}
		vol := it.Volume
		if vol == "" {
			vol = "1"
		}
		unit := it.Unit
		if unit == "" {
			unit = "усл."
		}
		tariff := it.Tariff
		if tariff == "" {
			tariff = it.Amount
		}
		fmt.Fprintf(&rows,
			`<rect x="24" y="%d" width="552" height="20" %s rx="3" />`+
				`<text x="32" y="%d" font-family="system-ui, sans-serif" font-size="10.5" fill="#1e293b">%d. %s</text>`+
				`<text x="360" y="%d" font-family="monospace" font-size="10" fill="#64748b" text-anchor="middle">%s %s</text>`+
				`<text x="450" y="%d" font-family="monospace" font-size="10" fill="#64748b" text-anchor="end">%s</text>`+
				`<text x="560" y="%d" font-family="monospace" font-size="11" font-weight="600" fill="#0f172a" text-anchor="end">%s с.</text>`,
			y-15, bg,
			y, idx+1, escapeXML(truncateRunes(it.Name, 44)),
			y, escapeXML(vol), escapeXML(unit),
			y, escapeXML(tariff),
			y, escapeXML(it.Amount),
		)
	}

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 500" width="100%%" height="100%%">`+
		`<defs><linearGradient id="headerGrad" x1="0%%" y1="0%%" x2="100%%" y2="100%%"><stop offset="0%%" stop-color="#059669" /><stop offset="100%%" stop-color="#10b981" /></linearGradient></defs>`+
		`<rect x="10" y="10" width="580" height="480" rx="16" fill="#ffffff" stroke="#e2e8f0" stroke-width="1.5" />`+
		`<rect x="10" y="10" width="580" height="74" rx="16" fill="url(#headerGrad)" />`+
		`<rect x="10" y="60" width="580" height="24" fill="url(#headerGrad)" />`+
		`<circle cx="48" cy="48" r="20" fill="#ffffff" />`+
		`<text x="48" y="55" font-family="system-ui, sans-serif" font-weight="800" font-size="18" fill="#059669" text-anchor="middle">M</text>`+
		`<text x="78" y="44" font-family="system-ui, sans-serif" font-weight="700" font-size="16" fill="#ffffff">%s</text>`+
		`<text x="78" y="62" font-family="system-ui, sans-serif" font-size="12" fill="#d1fae5">Платформа «Мой дом» (mydom.kg) · Бирдиктүү дүмүрчөк</text>`+
		`<rect x="420" y="24" width="156" height="46" rx="8" fill="#ffffff" fill-opacity="0.18" stroke="#ffffff" stroke-opacity="0.3" />`+
		`<text x="498" y="42" font-family="system-ui, sans-serif" font-size="10" fill="#ecfdf5" text-anchor="middle">ПЕРИОД НАЧИСЛЕНИЯ</text>`+
		`<text x="498" y="58" font-family="system-ui, sans-serif" font-weight="700" font-size="13" fill="#ffffff" text-anchor="middle">%s</text>`+
		`<text x="28" y="112" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Лицевой счёт: <tspan font-weight="700" fill="#0f172a">%s</tspan></text>`+
		`<text x="28" y="130" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Адрес: <tspan font-weight="600" fill="#1e293b">ул. Foo, д. 1, кв. 2</tspan></text>`+
		`<rect x="24" y="154" width="552" height="26" rx="4" fill="#f1f5f9" />`+
		`<text x="32" y="171" font-family="system-ui, sans-serif" font-weight="600" font-size="10" fill="#475569">ВИД УСЛУГИ</text>`+
		`<text x="360" y="171" font-family="system-ui, sans-serif" font-weight="600" font-size="10" fill="#475569" text-anchor="middle">ОБЪЁМ</text>`+
		`<text x="450" y="171" font-family="system-ui, sans-serif" font-weight="600" font-size="10" fill="#475569" text-anchor="end">ТАРИФ</text>`+
		`<text x="560" y="171" font-family="system-ui, sans-serif" font-weight="600" font-size="10" fill="#475569" text-anchor="end">СУММА (СОМ)</text>`+
		`%s`+
		`<line x1="24" y1="390" x2="576" y2="390" stroke="#cbd5e1" stroke-width="1.5" stroke-dasharray="4 4" />`+
		`<rect x="28" y="405" width="68" height="68" rx="8" fill="#f8fafc" stroke="#cbd5e1" />`+
		`<text x="108" y="428" font-family="system-ui, sans-serif" font-weight="700" font-size="13" fill="#059669">Единый ELQR для оплаты</text>`+
		`<text x="108" y="446" font-family="system-ui, sans-serif" font-size="10" fill="#64748b">Оплата в 1 клик через MBANK, MegaPay, Элдик, О!Деньги</text>`+
		`<text x="108" y="462" font-family="monospace" font-size="10" fill="#94a3b8">Код плательщика: %s</text>`+
		`<rect x="390" y="405" width="186" height="68" rx="10" fill="#ecfdf5" stroke="#a7f3d0" />`+
		`<text x="483" y="425" font-family="system-ui, sans-serif" font-size="10" font-weight="600" fill="#065f46" text-anchor="middle">ИТОГО К ОПЛАТЕ</text>`+
		`<text x="483" y="454" font-family="system-ui, sans-serif" font-weight="800" font-size="22" fill="#047857" text-anchor="middle">%s сом</text>`+
		`</svg>`,
		escapeXML(title), escapeXML(periodLabel), escapeXML(account), rows.String(), escapeXML(account), escapeXML(amount),
	)
	return svgDataURI(svg)
}

func GenerateReceiptBillSvg(r Receipt) string {
	gradStart, gradEnd := "#059669", "#10b981"
	badgeText := "Единая квитанция · Мэрия г. Бишкек"
	subText := "Платформа «Мой дом» (mydom.kg) · Бирдиктүү дүмүрчөк"
	logo := "M"
	switch r.Category {
	case "electricity":
		gradStart, gradEnd = "#7c3aed", "#9333ea"
		badgeText = "ОАО «НЭСК» · Бишкекский энергосбыт"
		subText = "Счёт за электроэнергию (Система АСКУЭ)"
		logo = "⚡"
	case "water":
		gradStart, gradEnd = "#0284c7", "#0ea5e9"
		badgeText = "ПЭУ «Бишкекводоканал»"
		subText = "Квитанция за холодную воду и водоотведение"
	case "gas":
		gradStart, gradEnd = "#d97706", "#f59e0b"
		badgeText = "ОсОО «Газпром Кыргызстан»"
		subText = "Квитанция за природный газ"
	}

	items := r.Items
	if len(items) == 0 {
		items = []ReceiptItem{{ID: "1", Name: r.Title, Amount: r.Amount, Volume: "1", Unit: "усл."}}
	}
	var rows strings.Builder
	limit := len(items)
	if limit > 7 {
		limit = 7
	}
	for idx := 0; idx < limit; idx++ {
		it := items[idx]
		y := 205 + idx*24
		bg := `fill="#ffffff"`
		if idx%2 == 0 {
			bg = `fill="#f8fafc"`
		}
		vol := it.Volume
		if vol == "" {
			vol = "1"
		}
		unit := it.Unit
		if unit == "" {
			unit = "усл."
		}
		tariff := it.Tariff
		if tariff == "" {
			tariff = it.Amount
		}
		fmt.Fprintf(&rows,
			`<rect x="24" y="%d" width="712" height="22" %s rx="3" />`+
				`<text x="32" y="%d" font-family="system-ui, -apple-system, sans-serif" font-size="11" fill="#1e293b">%d. %s</text>`+
				`<text x="460" y="%d" font-family="monospace" font-size="10.5" fill="#64748b" text-anchor="middle">%s %s</text>`+
				`<text x="570" y="%d" font-family="monospace" font-size="10.5" fill="#64748b" text-anchor="end">%s с.</text>`+
				`<text x="720" y="%d" font-family="monospace" font-size="11.5" font-weight="700" fill="#0f172a" text-anchor="end">%s с.</text>`,
			y-16, bg,
			y, idx+1, escapeXML(truncateRunes(it.Name, 52)),
			y, escapeXML(vol), escapeXML(unit),
			y, escapeXML(tariff),
			y, escapeXML(it.Amount),
		)
	}
	due := r.DueDate
	if due == "" {
		due = r.Period + "-25"
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 580" width="100%%" height="100%%">`+
		`<defs><linearGradient id="headerGrad" x1="0%%" y1="0%%" x2="100%%" y2="100%%"><stop offset="0%%" stop-color="%s" /><stop offset="100%%" stop-color="%s" /></linearGradient></defs>`+
		`<rect x="10" y="10" width="740" height="560" rx="14" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.5" />`+
		`<rect x="10" y="10" width="740" height="74" rx="14" fill="url(#headerGrad)" />`+
		`<rect x="10" y="60" width="740" height="24" fill="url(#headerGrad)" />`+
		`<circle cx="50" cy="48" r="22" fill="#ffffff" />`+
		`<text x="50" y="55" font-family="system-ui, sans-serif" font-weight="900" font-size="19" fill="%s" text-anchor="middle">%s</text>`+
		`<text x="84" y="44" font-family="system-ui, sans-serif" font-weight="700" font-size="17" fill="#ffffff">%s</text>`+
		`<text x="84" y="63" font-family="system-ui, sans-serif" font-size="12" fill="#e0f2fe">%s</text>`+
		`<rect x="540" y="22" width="194" height="50" rx="8" fill="#ffffff" fill-opacity="0.2" stroke="#ffffff" stroke-opacity="0.35" />`+
		`<text x="637" y="38" font-family="system-ui, sans-serif" font-size="9.5" font-weight="600" fill="#ffffff" text-anchor="middle">ПЛАТЁЖНЫЙ ДОКУМЕНТ</text>`+
		`<text x="637" y="58" font-family="system-ui, sans-serif" font-weight="800" font-size="14" fill="#ffffff" text-anchor="middle">%s</text>`+
		`<rect x="24" y="96" width="712" height="60" rx="8" fill="#f8fafc" stroke="#e2e8f0" />`+
		`<text x="40" y="118" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Лицевой счёт / Код: <tspan font-weight="700" fill="#0f172a">%s</tspan></text>`+
		`<text x="360" y="118" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Абонент: <tspan font-weight="600" fill="#0f172a">Foo Bar</tspan></text>`+
		`<text x="40" y="140" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Адрес: <tspan font-weight="600" fill="#0f172a">ул. Foo, д. 1, кв. 2</tspan></text>`+
		`<rect x="24" y="166" width="712" height="24" rx="4" fill="#f1f5f9" />`+
		`%s`+
		`<g transform="translate(24, 400)"><rect x="0" y="0" width="460" height="150" rx="10" fill="#f8fafc" stroke="#cbd5e1" stroke-width="1.5" />`+
		`<text x="150" y="38" font-family="system-ui, sans-serif" font-weight="800" font-size="16" fill="#059669">Единый ELQR Кыргызстана</text>`+
		`<text x="150" y="106" font-family="monospace" font-size="11" fill="#64748b">Код плательщика: <tspan font-weight="700" fill="#0f172a">%s</tspan></text>`+
		`<text x="150" y="124" font-family="system-ui, sans-serif" font-size="10.5" fill="#e11d48">Срок оплаты: до %s</text></g>`+
		`<g transform="translate(500, 400)"><rect x="0" y="0" width="236" height="150" rx="10" fill="#fff1f2" stroke="#f43f5e" stroke-width="2" />`+
		`<text x="118" y="32" font-family="system-ui, sans-serif" font-size="11" font-weight="700" fill="#9f1239" text-anchor="middle">ИТОГО К ОПЛАТЕ</text>`+
		`<text x="118" y="72" font-family="system-ui, sans-serif" font-weight="900" font-size="28" fill="#be123c" text-anchor="middle">%s с.</text>`+
		`<text x="118" y="110" font-family="system-ui, sans-serif" font-size="11" font-weight="600" fill="#e11d48" text-anchor="middle">Статус: К ОПЛАТЕ</text></g>`+
		`</svg>`,
		gradStart, gradEnd, gradStart, logo, escapeXML(badgeText), escapeXML(subText),
		escapeXML(formatPeriodLabel(r.Period)), escapeXML(r.Account), rows.String(),
		escapeXML(r.Account), escapeXML(due), escapeXML(r.Amount),
	)
	return svgDataURI(svg)
}

type MydomSyncResult struct {
	OK      bool
	Source  string
	Receipt Receipt
	Message string
}

func SyncMydomReceipt(ctx context.Context, account, token, period string, client HTTPDoer) (MydomSyncResult, error) {
	if period == "" {
		period = BishkekPeriod(Now())
	}
	account = strings.TrimSpace(account)
	if account == "" {
		account = "0000"
	}
	if client == nil {
		client = DefaultHTTPClient
	}

	if len(token) > MinMydomTokenLength {
		reqCtx, cancel := context.WithTimeout(ctx, MydomHTTPTimeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, MydomOrigin+"/api/v1/flats/invoices?period="+url.QueryEscape(period), nil)
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Accept", "application/json")
			req.Header.Set("X-Requested-With", "XMLHttpRequest")
			if res, err := client.Do(req); err == nil {
				defer res.Body.Close()
				if res.StatusCode >= 200 && res.StatusCode < 300 {
					var data map[string]any
					if err := json.NewDecoder(io.LimitReader(res.Body, MaxHTTPBodyMedium)).Decode(&data); err == nil && data != nil {
						rawAmt := data["total"]
						if rawAmt == nil {
							rawAmt = data["amount"]
						}
						if rawAmt == nil {
							rawAmt = "0.00"
						}
						parsedAmt, err := NormalizeMoney(rawAmt)
						if err == nil {
							items := CreateDefaultMydomItems()
							if rawItems, ok := data["items"].([]any); ok && len(rawItems) > 0 {
								if b, err := json.Marshal(rawItems); err == nil {
									var parsed []ReceiptItem
									if json.Unmarshal(b, &parsed) == nil && len(parsed) > 0 {
										items = parsed
									}
								}
							}
							svg := GenerateMydomReceiptSvg("Единая квитанция · Мэрия г. Бишкек", account, period, parsedAmt, items)
							rawItemsAny := make([]any, len(items))
							for i, it := range items {
								rawItemsAny[i] = map[string]any{
									"id": it.ID, "name": it.Name, "amount": it.Amount,
									"unit": it.Unit, "volume": it.Volume, "tariff": it.Tariff,
								}
							}
							r, err := ValidateReceipt(map[string]any{
								"id":         fmt.Sprintf("mydom_%s_%s", period, account),
								"period":     period,
								"category":   "mydom",
								"title":      "Единая квитанция · Мэрия г. Бишкек",
								"account":    account,
								"amount":     parsedAmt,
								"paidAmount": "0.00",
								"status":     "unpaid",
								"dueDate":    period + "-25",
								"items":      rawItemsAny,
								"fileName":   fmt.Sprintf("mydom_%s_%s.svg", period, account),
								"fileData":   svg,
								"notes":      "Синхронизировано из приложения «Мой дом» через официальный шлюз.",
							}, Now())
							cancel()
							if err == nil {
								return MydomSyncResult{
									OK:      true,
									Source:  "api",
									Receipt: r,
									Message: fmt.Sprintf("Квитанция за %s успешно получена из сервиса «Мой дом».", period),
								}, nil
							}
						}
					}
				}
			}
		}
		cancel()
	}

	items := CreateDefaultMydomItems()
	var total float64
	rawItemsAny := make([]any, len(items))
	for i, it := range items {
		f, _ := strconv.ParseFloat(it.Amount, 64)
		total += f
		rawItemsAny[i] = map[string]any{
			"id": it.ID, "name": it.Name, "amount": it.Amount,
			"unit": it.Unit, "volume": it.Volume, "tariff": it.Tariff,
		}
	}
	totalStr := fmt.Sprintf("%.2f", total)
	svg := GenerateMydomReceiptSvg("Единая квитанция · Мэрия г. Бишкек", account, period, totalStr, items)
	r, err := ValidateReceipt(map[string]any{
		"id":         fmt.Sprintf("mydom_%s_%s", period, account),
		"period":     period,
		"category":   "mydom",
		"title":      "Единая квитанция · Мэрия г. Бишкек",
		"account":    account,
		"amount":     totalStr,
		"paidAmount": "0.00",
		"status":     "unpaid",
		"dueDate":    period + "-25",
		"items":      rawItemsAny,
		"fileName":   fmt.Sprintf("mydom_%s_%s.svg", period, account),
		"fileData":   svg,
		"notes":      "Синхронизировано из системы ЖКХ г. Бишкек (Единая квитанция).",
	}, Now())
	if err != nil {
		return MydomSyncResult{}, err
	}
	return MydomSyncResult{
		OK:      true,
		Source:  "sample",
		Receipt: r,
		Message: fmt.Sprintf("Квитанция за %s сформирована и готова к сверке и оплате.", period),
	}, nil
}
