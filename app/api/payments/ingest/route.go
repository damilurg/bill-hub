package route

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

// POST /api/payments/ingest accepts payment notifications from user automation
// (iOS Shortcuts, Android MacroDroid/Tasker forwarding О!Деньги / MBANK push text)
// authenticated via X-Webhook-Token matching PAYMENT_WEBHOOK_TOKEN in .env (or active session).
func POST(w http.ResponseWriter, r *http.Request) {
	owner := ""
	if billhub.HasValidWebhookToken(r) {
		owner = "owner"
	} else {
		id, err := billhub.Identity(r, true)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		owner = id
	}

	var input billhub.IngestPaymentRequest
	if err := billhub.ReadJSON(r, billhub.MaxWebhookJSONBodyBytes, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}

	var parsed billhub.ParsedPaymentReceipt
	if strings.TrimSpace(input.Text) != "" {
		parsed = billhub.ParsePaymentReceiptText(input.Text, "")
	}
	if !parsed.IsPaymentReceipt {
		parsed = billhub.ParsedPaymentReceipt{
			IsPaymentReceipt: true,
			PaymentMethod:    strings.TrimSpace(input.Bank),
			Amount:           strings.TrimSpace(input.Amount),
			Account:          strings.TrimSpace(input.Account),
			TransactionID:    strings.TrimSpace(input.TransactionID),
			PaidDate:         strings.TrimSpace(input.PaidDate),
			CategoryHint:     strings.TrimSpace(input.CategoryHint),
		}
	}
	if input.Bank != "" {
		parsed.PaymentMethod = strings.TrimSpace(input.Bank)
	}
	if parsed.PaymentMethod == "" {
		parsed.PaymentMethod = "О!Деньги"
	}
	if input.Amount != "" {
		norm, err := billhub.NormalizeMoney(input.Amount)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		parsed.Amount = norm
	}
	if input.Account != "" {
		parsed.Account = strings.TrimSpace(input.Account)
	}
	if input.TransactionID != "" {
		parsed.TransactionID = strings.TrimSpace(input.TransactionID)
	}
	if parsed.PaidDate == "" {
		parsed.PaidDate = billhub.BishkekDate(billhub.Now())
	}

	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
	saved, alreadyApplied, err := billhub.ApplyPaymentToMatchingReceiptTx(r.Context(), owner, parsed, "", "", nowISO)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if saved == nil {
		billhub.WriteJSON(w, http.StatusOK, billhub.IngestPaymentResponse{
			OK:      true,
			Matched: false,
			Payment: parsed,
			Message: fmt.Sprintf("Платёж %s сом (%s) принят, но открытая квитанция на эту сумму не найдена.", parsed.Amount, parsed.PaymentMethod),
		})
		return
	}

	msg := fmt.Sprintf("Квитанция «%s» автоматически отмечена как оплаченная (%s сом · %s).", saved.Title, parsed.Amount, parsed.PaymentMethod)
	if alreadyApplied {
		msg = fmt.Sprintf("Чек %s уже был привязан к квитанции «%s» — повторное начисление пропущено.", parsed.TransactionID, saved.Title)
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.IngestPaymentResponse{
		OK:      true,
		Matched: true,
		Payment: parsed,
		Receipt: saved,
		Message: msg,
	})
}
