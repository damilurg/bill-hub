package route

import (
	"net/http"
	"strings"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var raw map[string]any
	if err := billhub.ReadJSON(r, billhub.MaxReceiptJSONBodyBytes, &raw); err != nil {
		billhub.WriteError(w, err)
		return
	}
	receipt, err := billhub.ValidateReceipt(raw, billhub.Now())
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
	saved, err := billhub.UpsertReceipt(r.Context(), owner, receipt, nowISO)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.SaveReceiptResponse{
		OK:      true,
		Receipt: saved,
	})
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var input billhub.DeleteReceiptRequest
	if err := billhub.ReadJSON(r, billhub.MaxSmallJSONBodyBytes, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		billhub.WriteError(w, &billhub.ValidationError{Message: "Укажите идентификатор квитанции."})
		return
	}
	deleted, err := billhub.DeleteReceipt(r.Context(), owner, id)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if !deleted {
		billhub.WriteError(w, &billhub.ValidationError{Message: "Квитанция не найдена."})
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.DeleteReceiptResponse{
		OK:      true,
		Deleted: id,
	})
}
