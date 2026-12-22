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
	accounts, readings, receipts, err := billhub.ExportSnapshot(r.Context(), owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}

	payload, err := json.MarshalIndent(billhub.ExportPayload{
		Format:     1,
		Standard:   "ISO-8601/ISO-4217",
		Currency:   "KGS",
		Timezone:   "Asia/Bishkek",
		ExportedAt: billhub.Now().UTC().Format(time.RFC3339Nano),
		Accounts:   accounts,
		Readings:   readings,
		Receipts:   receipts,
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
