package route

import (
	"net/http"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	accounts, err := billhub.ListAccounts(owner, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	readings, err := billhub.ListReadings(owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	receipts, err := billhub.ListReceipts(owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, map[string]any{
		"accounts": accounts,
		"readings": readings,
		"receipts": receipts,
	})
}
