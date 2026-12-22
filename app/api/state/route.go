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
	ctx := r.Context()
	accounts, err := billhub.ListAccounts(ctx, owner, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	readings, err := billhub.ListReadings(ctx, owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	receipts, err := billhub.ListReceipts(ctx, owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	integrations, err := billhub.ListIntegrations(ctx, owner, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.StateResponse{
		Accounts:     accounts,
		Readings:     readings,
		Receipts:     receipts,
		Integrations: integrations,
		EnvHints:     billhub.EnvIntegrationHints(),
	})
}
