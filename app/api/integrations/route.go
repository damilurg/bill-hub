package route

import (
	"net/http"
	"strings"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func GET(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	items, err := billhub.ListIntegrations(r.Context(), owner, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.IntegrationsResponse{
		Integrations: items,
		EnvHints:     billhub.EnvIntegrationHints(),
	})
}

func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var payload billhub.SaveIntegrationRequest
	if err := billhub.ReadJSON(r, billhub.MaxSmallJSONBodyBytes, &payload); err != nil {
		billhub.WriteError(w, err)
		return
	}
	kind := strings.TrimSpace(payload.Kind)
	saved, err := billhub.SaveIntegrationValidatedTx(
		r.Context(),
		owner,
		kind,
		payload.Config,
		billhub.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.SaveIntegrationResponse{
		OK:       true,
		Kind:     saved.Kind,
		Config:   billhub.SanitizeIntegrationConfig(saved.Kind, saved.Config),
		Updated:  saved.Updated,
		EnvHints: billhub.EnvIntegrationHints(),
	})
}
