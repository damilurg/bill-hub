package route

import (
	"net/http"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	now := billhub.Now().UTC().Format(time.RFC3339)
	if err := billhub.HealthCheck(r.Context()); err != nil {
		billhub.WriteJSON(w, http.StatusServiceUnavailable, billhub.HealthResponse{
			Status:    "unavailable",
			Timestamp: now,
			Timezone:  "Asia/Bishkek",
		})
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.HealthResponse{
		Status:    "ok",
		Timestamp: now,
		Timezone:  "Asia/Bishkek",
	})
}
