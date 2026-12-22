package billhub

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// ParsedPaymentReceipt represents a bank/wallet payment confirmation receipt
// (e.g., О!Деньги, MBANK, MegaPay, Элдик Банк, Optima Bank).
type ParsedPaymentReceipt struct {
	IsPaymentReceipt bool   `json:"isPaymentReceipt"`
	PaymentMethod    string `json:"paymentMethod"`
	Amount           string `json:"amount"`
	PaidDate         string `json:"paidDate"`
	TransactionID    string `json:"transactionId"`
	Account          string `json:"account"`
	CategoryHint     string `json:"categoryHint"`
	Summary          string `json:"summary"`
}

var (
	reBankKeywords = []struct {
		name string
		re   *regexp.Regexp
	}{
		{"О!Деньги", regexp.MustCompile(`(?i)(?:о!деньги|o!dengi|dengi\.kg|грин\s+телеком\s+сервис|о!банк|o!bank)`)},
		{"MBANK", regexp.MustCompile(`(?i)(?:mbank|мбанк|коммерческий\s+банк\s+кыргызстан|кб\s+кыргызстан)`)},
		{"MegaPay", regexp.MustCompile(`(?i)(?:megapay|мегапэй|мегаком)`)},
		{"Элдик Банк", regexp.MustCompile(`(?i)(?:элдик\s+банк|eldik|рск\s+банк)`)},
		{"Optima Bank", regexp.MustCompile(`(?i)(?:optima\s*bank|оптима\s+банк|optima24)`)},
		{"DemirBank", regexp.MustCompile(`(?i)(?:demir\s*bank|демир\s+банк)`)},
		{"Bakai Bank", regexp.MustCompile(`(?i)(?:bakai|бакай\s+банк)`)},
	}
	rePayConfirmSignal = regexp.MustCompile(`(?i)(?:успешно\s+оплачен|плат[её]ж\s+успеш|чек\s+об\s+оплате|квитанция\s+об\s+оплате|статус\s*[:\-]?\s*успешн|статус\s*[:\-]?\s*оплачен|итого\s+оплачено|сумма\s+платежа|фискальн\w+\s+признак|номер\s+транзакции|id\s+транзакции|код\s+операции)`)
	reTxnID            = regexp.MustCompile(`(?i)(?:номер\s+транзакции|транзакция|id\s+транзакции|номер\s+чека|чек\s+об\s+оплате|квитанция\s+об\s+оплате|чек|квитанция|код\s+операции|rrn|reference)\s*[:№#-]?\s*([A-Za-z0-9_-]{4,40})`)
	rePayAmount        = regexp.MustCompile(`(?i)(?:сумма\s+платежа|итого\s+оплачено|оплачено|сумма|итого)\s*[:\-]?\s*(\d{1,3}(?:[\s\x{00a0}]\d{3})*[.,]\d{2}|\d+[.,]\d{2})`)
	rePayDateDMY       = regexp.MustCompile(`(\d{2})\.(\d{2})\.(20\d{2}|\d{2})`)
	rePayDateISO       = regexp.MustCompile(`(20\d{2})-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])`)
)

// ParsePaymentReceiptText detects whether extracted text (PDF or push notification)
// is a bank/wallet payment confirmation receipt and parses its reconciliation fields.
func ParsePaymentReceiptText(text, fileName string) ParsedPaymentReceipt {
	lower := strings.ToLower(text)
	bank := ""
	for _, b := range reBankKeywords {
		if b.re.MatchString(text) {
			bank = b.name
			break
		}
	}

	hasSignal := rePayConfirmSignal.MatchString(text)
	// Avoid misclassifying incoming municipal bills that merely mention "Оплата через MBANK, О!Деньги" as a payment receipt.
	looksLikeIncomingBill := (strings.Contains(lower, "единая квитанция") || strings.Contains(lower, "бирдиктүү")) &&
		strings.Contains(lower, "итого к оплате") &&
		!strings.Contains(lower, "чек об оплате") &&
		!strings.Contains(lower, "успешно оплачен") &&
		!strings.Contains(lower, "платеж выполнен") &&
		!strings.Contains(lower, "платёж выполнен") &&
		!strings.Contains(lower, "статус: успешно") &&
		!strings.Contains(lower, "статус: оплачено")

	isReceipt := !looksLikeIncomingBill && (hasSignal || (bank != "" && (strings.Contains(lower, "оплата") || strings.Contains(lower, "списан") || strings.Contains(lower, "чек"))))
	if !isReceipt {
		return ParsedPaymentReceipt{IsPaymentReceipt: false}
	}
	if bank == "" {
		bank = "Банк / Кошелёк"
	}

	amount := "0.00"
	if m := rePayAmount.FindStringSubmatch(text); len(m) >= 2 {
		if norm, ok := cleanMoneyString(m[1]); ok {
			amount = norm
		}
	}
	if amount == "0.00" {
		if m := reMoneyVal.FindStringSubmatch(text); len(m) >= 2 {
			if norm, ok := cleanMoneyString(m[1]); ok {
				amount = norm
			}
		}
	}

	paidDate := ""
	if m := rePayDateISO.FindStringSubmatch(text); len(m) == 4 {
		paidDate = fmt.Sprintf("%s-%s-%s", m[1], m[2], m[3])
	} else if m := rePayDateDMY.FindStringSubmatch(text); len(m) == 4 {
		paidDate = normalizeDMYToISO(m[1], m[2], m[3])
	} else if m := rePayDateISO.FindStringSubmatch(fileName); len(m) == 4 {
		paidDate = fmt.Sprintf("%s-%s-%s", m[1], m[2], m[3])
	}
	if paidDate == "" {
		paidDate = BishkekDate(Now())
	}

	txnID := ""
	if m := reTxnID.FindStringSubmatch(text); len(m) >= 2 {
		txnID = strings.TrimSpace(m[1])
	}

	account := ""
	for _, re := range reAccPatterns {
		if m := re.FindStringSubmatch(text); len(m) >= 2 {
			account = strings.TrimSpace(m[1])
			break
		}
	}

	catHint := ""
	switch {
	case strings.Contains(lower, "нэск") || strings.Contains(lower, "электроэнерг") || strings.Contains(lower, "энергосбыт") || strings.Contains(lower, "свет"):
		catHint = "electricity"
	case strings.Contains(lower, "мой дом") || strings.Contains(lower, "мэрия") || strings.Contains(lower, "единая квитанция") || strings.Contains(lower, "тазалык"):
		catHint = "mydom"
	case strings.Contains(lower, "теплосет") || strings.Contains(lower, "отоплен"):
		catHint = "heat"
	case strings.Contains(lower, "газпром") || strings.Contains(lower, "природный газ"):
		catHint = "gas"
	case strings.Contains(lower, "водоканал") || strings.Contains(lower, "холодная вода"):
		catHint = "water"
	case strings.Contains(lower, "homeline") || strings.Contains(lower, "хоумлайн") || strings.Contains(lower, "aknet") || strings.Contains(lower, "интернет"):
		catHint = "internet"
	}

	summary := fmt.Sprintf("Чек %s на %s сом (%s)", bank, amount, paidDate)
	if txnID != "" {
		summary += " · №" + txnID
	}
	return ParsedPaymentReceipt{
		IsPaymentReceipt: true,
		PaymentMethod:    bank,
		Amount:           amount,
		PaidDate:         paidDate,
		TransactionID:    txnID,
		Account:          account,
		CategoryHint:     catHint,
		Summary:          summary,
	}
}

// MatchPaymentToReceipt finds the best open (unpaid/partial) receipt matching a parsed payment.
// Scoring prioritizes exact account + exact amount, then category + amount, then exact amount alone.
func MatchPaymentToReceipt(pay ParsedPaymentReceipt, candidates []Receipt) *Receipt {
	payAmt, err := strconv.ParseFloat(pay.Amount, 64)
	if err != nil || payAmt <= 0 {
		return nil
	}

	var best *Receipt
	bestScore := 0

	for i := range candidates {
		c := &candidates[i]
		if c.Status == "paid" {
			continue
		}
		billAmt, _ := strconv.ParseFloat(c.Amount, 64)
		alreadyPaid, _ := strconv.ParseFloat(c.PaidAmount, 64)
		remaining := math.Max(0, billAmt-alreadyPaid)

		score := 0
		exactAmt := math.Abs(payAmt-billAmt) <= MatchAmountToleranceSom || math.Abs(payAmt-remaining) <= MatchAmountToleranceSom
		if exactAmt {
			score += MatchScoreExactAmount
		} else if billAmt > 0 && payAmt < billAmt && payAmt > 0 {
			// Possible partial payment if account or category matches strongly.
			score += MatchScorePartialAmount
		}

		if pay.Account != "" && c.Account != "" && strings.EqualFold(pay.Account, c.Account) {
			score += MatchScoreAccount
		}
		if pay.CategoryHint != "" && c.Category == pay.CategoryHint {
			score += MatchScoreCategory
		}

		// Require either exact amount match OR strong account match to avoid false positives.
		if !exactAmt && (pay.Account == "" || !strings.EqualFold(pay.Account, c.Account)) {
			continue
		}
		if score > bestScore {
			bestScore = score
			best = c
		}
	}
	if bestScore < MatchMinConfidenceScore {
		return nil
	}
	return best
}

// ApplyPaymentToReceipt returns an updated copy of receipt with payment details applied.
func ApplyPaymentToReceipt(r Receipt, pay ParsedPaymentReceipt, paidFileName, paidFileData string) (Receipt, error) {
	payAmt, err := strconv.ParseFloat(pay.Amount, 64)
	if err != nil || payAmt <= 0 {
		return Receipt{}, &ValidationError{Message: "Некорректная сумма оплаты в чеке."}
	}
	billAmt, _ := strconv.ParseFloat(r.Amount, 64)
	prevPaid, _ := strconv.ParseFloat(r.PaidAmount, 64)
	totalPaid := prevPaid + payAmt
	if billAmt > 0 && totalPaid > billAmt && math.Abs(payAmt-billAmt) <= MatchAmountToleranceSom {
		totalPaid = billAmt
	}

	status := "partial"
	if billAmt == 0 || totalPaid >= billAmt-PaidSettlementToleranceSom {
		status = "paid"
		if billAmt > 0 && totalPaid < billAmt {
			totalPaid = billAmt
		}
	}

	noteLine := fmt.Sprintf("Оплачено %s сом через %s (%s)", pay.Amount, pay.PaymentMethod, pay.PaidDate)
	if pay.TransactionID != "" {
		noteLine += " · чек " + pay.TransactionID
	}
	notes := r.Notes
	if notes == "" {
		notes = noteLine + "."
	} else if !strings.Contains(notes, noteLine) {
		notes = notes + "\n" + noteLine + "."
	}

	updated := r
	updated.PaidAmount = fmt.Sprintf("%.2f", totalPaid)
	updated.Status = status
	updated.PaidDate = pay.PaidDate
	updated.PaymentMethod = pay.PaymentMethod
	if pay.TransactionID != "" {
		updated.TransactionID = pay.TransactionID
	}
	if paidFileName != "" && paidFileData != "" {
		updated.PaidFileName = paidFileName
		updated.PaidFileData = paidFileData
	}
	updated.Notes = notes
	return updated, nil
}
