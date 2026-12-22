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
	ctx := r.Context()
	accounts, err := billhub.ListAccounts(ctx, owner, false)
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

	elecChannel := billhub.ElectricityChannelStatus{
		OK:       elecAcc != "",
		Account:  elecAcc,
		Provider: "electricity",
		Status:   "blocked",
		Detail:   "Лицевой счёт НЭСК не настроен.",
	}
	if elecAcc != "" {
		elecChannel.Status = "active"
		elecChannel.Detail = "ОАО «НЭСК» (Бишкекский энергосбыт): умный счётчик АСКУЭ активен, телеметрия поступает автоматически."
	}

	billhub.WriteJSON(w, http.StatusOK, billhub.ProviderChannelsResponse{
		OK:        true,
		Timestamp: billhub.Now().UTC().Format(time.RFC3339Nano),
		Channels: billhub.ProviderChannelsMap{
			Water: billhub.WaterChannelStatus{
				Name:     "Бишкекводоканал",
				Provider: "water",
				OK:       waterRes.OK,
				Account:  waterRes.Account,
				Address:  waterRes.Address,
				Meters:   waterRes.Meters,
				Detail:   waterRes.Detail,
			},
			Gas: billhub.GasChannelStatus{
				Name:     "Газпром Кыргызстан",
				Provider: "gas",
				OK:       gasRes.OK,
				Account:  gasRes.Account,
				Status:   gasRes.Status,
				Detail:   gasRes.Detail,
			},
			Electricity: elecChannel,
		},
	})
}
