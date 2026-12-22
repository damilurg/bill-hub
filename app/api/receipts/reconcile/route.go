package route

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

const MaxDuration = 30

// POST /api/receipts/reconcile queries open provider billing portals (Bishkekteploset & Homeline live)
// concurrently to verify which receipts are already settled at the provider side.
func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var input billhub.ReconcileRequest
	_ = billhub.ReadJSON(r, billhub.MaxShortJSONBodyBytes, &input)
	period := strings.TrimSpace(input.Period)
	if period == "" {
		period = billhub.BishkekPeriod(billhub.Now())
	}

	ctx := r.Context()
	receipts, err := billhub.ListReceiptsMeta(ctx, owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	heatAcc, err := billhub.GetAccount(ctx, owner, "heat")
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	ispRec, err := billhub.GetIntegration(ctx, owner, "internet")
	if err != nil {
		billhub.WriteError(w, err)
		return
	}

	// Perform independent external portal checks concurrently.
	var (
		wg          sync.WaitGroup
		heatChecked bool
		heatRec     billhub.Receipt
		heatErr     error
		ispChecked  bool
		ispInfo     billhub.HomelineBillingInfo
	)

	if heatAcc != nil && strings.TrimSpace(heatAcc.Account) != "" {
		heatChecked = true
		wg.Add(1)
		go func(acc string) {
			defer wg.Done()
			heatRec, _, heatErr = billhub.FetchHeatInvoice(ctx, acc, period, nil)
		}(heatAcc.Account)
	}

	if ispRec != nil {
		pid, _ := ispRec.Config["providerId"].(string)
		live, _ := ispRec.Config["liveMode"].(bool)
		if pid == "homeline" && live {
			ident, pw := billhub.ResolveHomelineCredentials(ispRec.Config)
			if ident != "" && pw != "" {
				ispChecked = true
				wg.Add(1)
				go func(id, secret string) {
					defer wg.Done()
					ispInfo = billhub.FetchHomelineBilling(ctx, id, secret, nil)
				}(ident, pw)
			}
		}
	}

	wg.Wait()

	// Persist reconciliation results sequentially to avoid concurrent write races.
	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
	todayBishkek := billhub.BishkekDate(billhub.Now())
	updated := make([]billhub.Receipt, 0)
	checks := make([]billhub.ReconcileCheck, 0, 2)

	if heatChecked {
		if heatErr == nil {
			checks = append(checks, billhub.ReconcileCheck{
				Provider: "heat",
				Status:   heatRec.Status,
				Amount:   heatRec.Amount,
				Detail:   fmt.Sprintf("Бишкектеплосеть: статус «%s» (%s сом)", heatRec.Status, heatRec.Amount),
			})
			if heatRec.Status == "paid" {
				for _, existing := range receipts {
					if existing.Period == period && existing.Category == "heat" && existing.Status != "paid" {
						saved, uErr := billhub.UpsertMergedReceiptTx(ctx, owner, existing, nowISO, func(in billhub.Receipt, cur *billhub.Receipt) billhub.Receipt {
							target := in
							if cur != nil {
								target = *cur
							}
							target.Status = "paid"
							target.PaidAmount = target.Amount
							target.PaidDate = todayBishkek
							if target.PaymentMethod == "" {
								target.PaymentMethod = "Подтверждено в Бишкектеплосети"
							}
							return target
						})
						if uErr != nil {
							billhub.Logger.Warn("reconcile_heat_update_failed", "receipt_id", existing.ID, "error", uErr.Error())
							continue
						}
						updated = append(updated, saved)
					}
				}
			}
		} else {
			checks = append(checks, billhub.ReconcileCheck{
				Provider: "heat",
				Status:   "unavailable",
				Detail:   "Бишкектеплосеть: " + heatErr.Error(),
			})
		}
	}

	if ispChecked {
		checks = append(checks, billhub.ReconcileCheck{
			Provider: "internet",
			Status:   ispInfo.Status,
			Balance:  ispInfo.Balance,
			Detail:   ispInfo.Detail,
		})
		if ispInfo.OK {
			patch := map[string]any{
				"lastBalance": ispInfo.Balance,
				"lastStatus":  ispInfo.Status,
				"lastSync":    nowISO,
			}
			if pErr := billhub.PatchIntegrationFieldsTx(ctx, owner, "internet", patch, nowISO); pErr != nil {
				billhub.Logger.Warn("reconcile_isp_patch_failed", "error", pErr.Error())
			}
		}
	}

	parts := make([]string, 0, len(checks))
	for _, c := range checks {
		if c.Detail != "" {
			parts = append(parts, c.Detail)
		}
	}
	msg := fmt.Sprintf("Сверка оплат завершена (обновлено квитанций: %d).", len(updated))
	if len(parts) > 0 {
		msg += " " + strings.Join(parts, " · ")
	} else {
		msg = "Открытые биллинги не подключены. Для сверки оплат через О!Деньги/MBANK загрузите PDF-чек через «Импорт PDF» или отметьте оплату вручную."
	}

	billhub.WriteJSON(w, http.StatusOK, billhub.ReconcileResponse{
		OK:      true,
		Updated: updated,
		Checks:  checks,
		Message: msg,
	})
}
