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
	var input billhub.SaveReadingRequest
	if err := billhub.ReadJSON(r, billhub.MaxSmallJSONBodyBytes, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}
	provider, err := billhub.ValidateProviderID(input.Provider)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	period, err := billhub.ValidatePeriod(input.Period, billhub.Now())
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	ctx := r.Context()
	acc, err := billhub.GetAccount(ctx, owner, provider)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if acc == nil {
		billhub.WriteError(w, &billhub.ValidationError{Message: "Сначала добавьте лицевой счёт."})
		return
	}

	last, err := billhub.GetLastConfirmedReading(ctx, owner, provider, acc.Account, period)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if last != nil {
		for _, old := range last.Values {
			for i := range acc.Meters {
				if acc.Meters[i].ID == old.MeterID {
					oldM, errOld := billhub.ToMilli(old.Value)
					if errOld != nil {
						continue
					}
					if acc.Meters[i].Previous == "" {
						acc.Meters[i].Previous = old.Value
					} else if prevM, errPrev := billhub.ToMilli(acc.Meters[i].Previous); errPrev == nil && prevM < oldM {
						acc.Meters[i].Previous = old.Value
					}
				}
			}
		}
	}

	values, err := billhub.ValidateValues(*acc, input.Values)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	created := billhub.Now().UTC().Format(time.RFC3339Nano)
	saved, err := billhub.UpsertReadingDraft(ctx, owner, provider, acc.Account, period, values, created)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if !saved {
		billhub.WriteJSON(w, http.StatusConflict, billhub.ErrorResponse{
			Error: "Запись уже отправлялась. Сначала проверьте её статус; автоматическая перезапись выключена.",
		})
		return
	}
	billhub.WriteJSON(w, http.StatusOK, billhub.SaveReadingResponse{OK: true, Status: "draft"})
}
