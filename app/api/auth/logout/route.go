package route

import (
	"net/http"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func POST(w http.ResponseWriter, r *http.Request) {
	if _, err := billhub.Identity(r, true); err != nil {
		billhub.WriteError(w, err)
		return
	}
	w.Header().Set("Set-Cookie", billhub.SessionCookie("", true))
	billhub.WriteJSON(w, http.StatusOK, billhub.OKResponse{OK: true})
}
