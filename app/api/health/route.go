package route

import (
	"net/http"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	now := billhub.Now().UTC().Format(time.RFC3339)
	if err := billhub.HealthCheck(); err != nil {
		billhub.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":    "unavailable",
			"timestamp": now,
			"timezone":  "Asia/Bishkek",
		})
		return
	}
	billhub.WriteJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"timestamp": now,
		"timezone":  "Asia/Bishkek",
	})
}
