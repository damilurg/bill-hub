package route

import (
	"net/http"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	if err := billhub.HealthCheck(); err != nil {
		billhub.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	billhub.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
