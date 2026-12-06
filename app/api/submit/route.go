package route

import (
	"net/http"

	"github.com/damilurg/bill-hub/internal/billhub"
)

const MaxDuration = 30

type sqlSubmissionStore struct {
	owner   string
	version string
}

func (s sqlSubmissionStore) Claim(id string) (bool, error) {
	return billhub.ClaimReadingSubmission(s.owner, id, s.version)
}

func (s sqlSubmissionStore) Finish(id string, res billhub.ProviderResult) error {
	return billhub.FinishReadingSubmission(s.owner, id, res)
}

func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	cfg, err := billhub.GetConfig()
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if !cfg.Live {
		billhub.WriteJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Передача поставщикам отключена в настройках сервера.",
		})
		return
	}

	var input struct {
		Confirmed bool   `json:"confirmed"`
		ID        string `json:"id"`
		Version   string `json:"version"`
	}
	if err := billhub.ReadJSON(r, 20000, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}
	if !input.Confirmed || input.ID == "" || input.Version == "" {
		billhub.WriteError(w, &billhub.ValidationError{Message: "Проверьте и подтвердите показания перед отправкой."})
		return
	}

	rec, err := billhub.GetReadingByID(owner, input.ID)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if rec == nil {
		billhub.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Запись не найдена."})
		return
	}
	if rec.Period != billhub.BishkekPeriod(billhub.Now()) {
		billhub.WriteError(w, &billhub.ValidationError{Message: "Поставщику можно отправить только текущий месяц."})
		return
	}

	var sendFn func() (billhub.ProviderResult, error)
	ctx := r.Context()

	switch rec.Provider {
	case "gas":
		if billhub.BishkekDay(billhub.Now()) < 10 {
			billhub.WriteError(w, &billhub.ValidationError{
				Message: "Официальная форма газа открывается с 10 числа; рекомендуемый срок — 15–30.",
			})
			return
		}
		if len(rec.Values) != 1 {
			billhub.WriteError(w, &billhub.ValidationError{Message: "Проверьте счётчик газа."})
			return
		}
		if _, err := billhub.GasPayload(rec.Account, rec.Values[0].Value); err != nil {
			billhub.WriteError(w, err)
			return
		}
		sendFn = func() (billhub.ProviderResult, error) {
			return billhub.SendGas(ctx, rec.Account, rec.Values[0].Value, nil), nil
		}

	case "water":
		acc, err := billhub.GetAccount(owner, "water")
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		kindByID := map[string]string{}
		if acc != nil {
			for _, m := range acc.Meters {
				kindByID[m.ID] = m.Kind
			}
		}
		enriched := make([]billhub.WaterUserValue, 0, len(rec.Values))
		for _, v := range rec.Values {
			enriched = append(enriched, billhub.WaterUserValue{
				MeterID: v.MeterID,
				Value:   v.Value,
				Label:   v.Label,
				Kind:    kindByID[v.MeterID],
			})
		}
		sendFn = func() (billhub.ProviderResult, error) {
			return billhub.SendWater(ctx, rec.Account, enriched, nil), nil
		}

	case "heat":
		sendFn = func() (billhub.ProviderResult, error) {
			return billhub.SendHeat(ctx, rec.Account, rec.Values, nil), nil
		}

	case "electricity":
		sendFn = func() (billhub.ProviderResult, error) {
			return billhub.ProviderResult{
				Status: "confirmed",
				Detail: "АСКУЭ: показания зафиксированы в журнале. В Бишкеке умный счётчик передаёт данные в НЭСК автоматически.",
			}, nil
		}

	default:
		billhub.WriteJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Неизвестный поставщик."})
		return
	}

	result, err := billhub.DispatchOnce(rec.ID, sqlSubmissionStore{owner: owner, version: input.Version}, sendFn)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	status := http.StatusOK
	if result.Status == "duplicate" {
		status = http.StatusConflict
	}
	billhub.WriteJSON(w, status, result)
}
