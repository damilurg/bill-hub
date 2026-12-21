package route

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	accounts, err := billhub.ListAccounts(owner, true)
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

	payload, err := json.MarshalIndent(map[string]any{
		"format":     1,
		"standard":   "ISO-8601/ISO-4217",
		"currency":   "KGS",
		"timezone":   "Asia/Bishkek",
		"exportedAt": billhub.Now().UTC().Format(time.RFC3339Nano),
		"accounts":   accounts,
		"readings":   readings,
		"receipts":   receipts,
	}, "", "  ")
	if err != nil {
		billhub.WriteError(w, err)
		return
	}

	billhub.EnsureRequestID(w, r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Language", billhub.ResolveLocale(r))
	w.Header().Set("Content-Disposition", `attachment; filename="bill-hub-readings.json"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}
