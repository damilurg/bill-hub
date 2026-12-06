package route

import (
	"net/http"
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
	if err := billhub.ReadJSON(r, 20000, &raw); err != nil {
		billhub.WriteError(w, err)
		return
	}
	acc, err := billhub.ValidateAccount(raw)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	updated := billhub.Now().UTC().Format(time.RFC3339Nano)
	if err := billhub.UpsertAccount(owner, acc, updated); err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
