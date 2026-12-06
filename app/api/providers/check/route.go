package route

import (
	"net/http"
	"sync"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

const MaxDuration = 20

func GET(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	accounts, err := billhub.ListAccounts(owner, false)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}

	var waterAcc, gasAcc, elecAcc string
	for _, a := range accounts {
		switch a.Provider {
		case "water":
			waterAcc = a.Account
		case "gas":
			gasAcc = a.Account
		case "electricity":
			elecAcc = a.Account
		}
	}

	ctx := r.Context()
	var (
		wg       sync.WaitGroup
		waterRes billhub.WaterInquiryResult
		gasRes   billhub.GasInquiryResult
	)
	if waterAcc != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			waterRes = billhub.CheckWaterMeters(ctx, waterAcc, nil)
		}()
	} else {
		waterRes = billhub.WaterInquiryResult{
			OK:     false,
			Meters: []billhub.WaterInquiryMeter{},
			Detail: "Лицевой счёт Бишкекводоканала не настроен.",
		}
	}
	if gasAcc != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gasRes = billhub.CheckGasStatus(ctx, gasAcc, nil)
		}()
	} else {
		gasRes = billhub.GasInquiryResult{
			OK:     false,
			Status: "blocked",
			Detail: "Лицевой счёт Газпрома не настроен.",
		}
	}
	wg.Wait()

	elecChannel := map[string]any{
		"ok":       elecAcc != "",
		"account":  elecAcc,
		"provider": "electricity",
		"status":   "blocked",
		"detail":   "Лицевой счёт НЭСК не настроен.",
	}
	if elecAcc != "" {
		elecChannel["status"] = "active"
		elecChannel["detail"] = "ОАО «НЭСК» (Бишкекский энергосбыт): умный счётчик АСКУЭ активен, телеметрия поступает автоматически."
	}

	billhub.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"timestamp": billhub.Now().UTC().Format(time.RFC3339Nano),
		"channels": map[string]any{
			"water": map[string]any{
				"name":     "Бишкекводоканал",
				"provider": "water",
				"ok":       waterRes.OK,
				"account":  waterRes.Account,
				"address":  waterRes.Address,
				"meters":   waterRes.Meters,
				"detail":   waterRes.Detail,
			},
			"gas": map[string]any{
				"name":     "Газпром Кыргызстан",
				"provider": "gas",
				"ok":       gasRes.OK,
				"account":  gasRes.Account,
				"status":   gasRes.Status,
				"detail":   gasRes.Detail,
			},
			"electricity": elecChannel,
		},
	})
}
