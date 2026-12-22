package route

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

const MaxDuration = 30

func mergeReceiptWithExisting(incoming billhub.Receipt, existing *billhub.Receipt) billhub.Receipt {
	if existing == nil {
		return incoming
	}
	r := incoming
	r.ID = existing.ID
	r.Created = existing.Created
	r.PaymentMethod = existing.PaymentMethod
	r.TransactionID = existing.TransactionID
	r.PaidFileName = existing.PaidFileName
	r.PaidFileData = existing.PaidFileData

	existingPaid, _ := strconv.ParseFloat(existing.PaidAmount, 64)
	if existingPaid > 0 {
		r.PaidAmount = existing.PaidAmount
	}
	if existing.PaidDate != "" {
		r.PaidDate = existing.PaidDate
	}
	effPaid, _ := strconv.ParseFloat(r.PaidAmount, 64)
	effAmt, _ := strconv.ParseFloat(r.Amount, 64)
	switch {
	case effAmt > 0 && effPaid >= effAmt:
		r.Status = "paid"
	case effPaid > 0:
		r.Status = "partial"
	default:
		if r.Status != "paid" {
			r.Status = "unpaid"
		}
	}
	if strings.HasPrefix(existing.FileData, "data:application/pdf") {
		r.FileName = existing.FileName
		r.FileData = existing.FileData
	}
	return r
}

func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var input billhub.SyncReceiptsRequest
	if err := billhub.ReadJSON(r, billhub.MaxSmallJSONBodyBytes, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}

	category := strings.TrimSpace(input.Category)
	if category == "" {
		category = "mydom"
	}
	period := strings.TrimSpace(input.Period)
	if period == "" {
		period = billhub.BishkekPeriod(billhub.Now())
	}
	ctx := r.Context()
	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)

	mydomRec, err := billhub.GetIntegration(ctx, owner, "mydom")
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	ispRec, err := billhub.GetIntegration(ctx, owner, "internet")
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	var heatAcc *billhub.Account
	if category == "heat" || category == "all" {
		heatAcc, err = billhub.GetAccount(ctx, owner, "heat")
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
	}

	// Resolve Moy Dom token: request -> saved DB -> MYDOM_BEARER_TOKEN env.
	effectiveMydomToken := strings.TrimSpace(input.Token)
	if effectiveMydomToken == "" && mydomRec != nil {
		if t, ok := mydomRec.Config["token"].(string); ok {
			effectiveMydomToken = strings.TrimSpace(t)
		}
	}
	if effectiveMydomToken == "" {
		effectiveMydomToken = strings.TrimSpace(os.Getenv("MYDOM_BEARER_TOKEN"))
	}

	// Pre-flight validation for single-category requests before launching network fetches.
	wantMydom := category == "mydom" || (category == "all" && effectiveMydomToken != "")
	mydomAcc := strings.TrimSpace(input.Account)
	if mydomAcc == "" && mydomRec != nil {
		if a, ok := mydomRec.Config["account"].(string); ok {
			mydomAcc = strings.TrimSpace(a)
		}
	}
	if category == "mydom" && mydomAcc == "" && effectiveMydomToken == "" {
		billhub.WriteProblem(w, http.StatusBadRequest, "Укажите лицевой счёт и Bearer-токен «Мой дом» в настройках или загрузите PDF квитанцию через «Импорт PDF».")
		return
	}
	if mydomAcc == "" {
		mydomAcc = "0000"
	}

	wantHeat := (category == "heat" || category == "all") && heatAcc != nil && strings.TrimSpace(heatAcc.Account) != ""
	if category == "heat" && !wantHeat {
		billhub.WriteProblem(w, http.StatusBadRequest, "Сначала добавьте лицевой счёт Бишкектеплосети в разделе «Подключения».")
		return
	}

	var ispCfg map[string]any
	if ispRec != nil {
		ispCfg = ispRec.Config
	}
	if category == "internet" && ispCfg == nil {
		billhub.WriteProblem(w, http.StatusBadRequest, "Сначала сохраните параметры интернет-провайдера в настройках «Интернет и ТВ».")
		return
	}
	wantInternet := false
	wantHomelineLive := false
	var homelineIdent, homelinePass string
	if (category == "internet" || category == "all") && ispCfg != nil {
		providerID, _ := ispCfg["providerId"].(string)
		liveFlag, _ := ispCfg["liveMode"].(bool)
		autoGen, hasAuto := ispCfg["autoGenerate"].(bool)
		if !hasAuto {
			autoGen = true
		}
		if category == "internet" || autoGen {
			wantInternet = true
			if providerID == "homeline" && (liveFlag || input.Live) {
				homelineIdent, homelinePass = billhub.ResolveHomelineCredentials(ispCfg)
				if homelineIdent != "" && homelinePass != "" {
					wantHomelineLive = true
				} else if category == "internet" && input.Live {
					billhub.WriteProblem(w, http.StatusBadRequest, "Укажите логин/ЛС и пароль Homeline в настройках (или в .env) для проверки живого баланса.")
					return
				}
			}
		}
	}

	// Fetch external providers concurrently to stay well within MaxDuration.
	var (
		wg           sync.WaitGroup
		mydomRes     billhub.MydomSyncResult
		mydomErr     error
		heatRec      billhub.Receipt
		heatSrc      string
		heatErr      error
		liveHomeline *billhub.HomelineBillingInfo
	)

	if wantMydom {
		wg.Add(1)
		go func(acc, tok string) {
			defer wg.Done()
			mydomRes, mydomErr = billhub.SyncMydomReceipt(ctx, acc, tok, period, nil)
		}(mydomAcc, effectiveMydomToken)
	}
	if wantHeat {
		wg.Add(1)
		go func(acc string) {
			defer wg.Done()
			heatRec, heatSrc, heatErr = billhub.FetchHeatInvoice(ctx, acc, period, nil)
		}(heatAcc.Account)
	}
	if wantHomelineLive {
		wg.Add(1)
		go func(ident, pw string) {
			defer wg.Done()
			info := billhub.FetchHomelineBilling(ctx, ident, pw, nil)
			liveHomeline = &info
		}(homelineIdent, homelinePass)
	}
	wg.Wait()

	// Persist merged receipts sequentially in transactions to avoid write conflicts.
	synced := make([]billhub.Receipt, 0, 3)
	notes := make([]string, 0, 4)

	if wantMydom {
		if mydomErr != nil {
			billhub.WriteError(w, mydomErr)
			return
		}
		saved, err := billhub.UpsertMergedReceiptTx(ctx, owner, mydomRes.Receipt, nowISO, mergeReceiptWithExisting)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		synced = append(synced, saved)
		notes = append(notes, "Мой дом ("+mydomRes.Source+")")
	}

	if wantHeat {
		if heatErr == nil {
			coveredByMydom := false
			if category == "all" {
				allExisting, listErr := billhub.ListReceiptsMeta(ctx, owner)
				if listErr != nil {
					billhub.WriteError(w, listErr)
					return
				}
				for _, ex := range allExisting {
					if ex.Period == period && ex.Category == "mydom" {
						for _, it := range ex.Items {
							ln := strings.ToLower(it.Name)
							if strings.Contains(ln, "теплосет") || strings.Contains(ln, "отоплен") || strings.Contains(ln, "гвс") {
								coveredByMydom = true
								if heatRec.Status == "paid" && !strings.Contains(ex.Notes, "Бишкектеплосеть подтвердила оплату") {
									noteAddition := "Бишкектеплосеть подтвердила оплату ГВС/отопления (" + heatRec.Amount + " сом)."
									if _, uErr := billhub.UpsertMergedReceiptTx(ctx, owner, ex, nowISO, func(in billhub.Receipt, cur *billhub.Receipt) billhub.Receipt {
										target := in
										if cur != nil {
											target = *cur
										}
										if !strings.Contains(target.Notes, "Бишкектеплосеть подтвердила оплату") {
											target.Notes = strings.TrimSpace(target.Notes + " " + noteAddition)
										}
										return target
									}); uErr != nil {
										billhub.Logger.Warn("sync_mydom_heat_note_failed", "receipt_id", ex.ID, "error", uErr.Error())
									}
								}
								break
							}
						}
					}
				}
			}
			if coveredByMydom {
				notes = append(notes, "Теплосеть уже учтена в Единой квитанции (дубль не создан, статус: "+heatRec.Status+")")
			} else {
				saved, err := billhub.UpsertMergedReceiptTx(ctx, owner, heatRec, nowISO, mergeReceiptWithExisting)
				if err != nil {
					billhub.WriteError(w, err)
					return
				}
				synced = append(synced, saved)
				notes = append(notes, heatSrc)
			}
		} else if category == "heat" {
			billhub.WriteProblem(w, http.StatusBadGateway, heatErr.Error())
			return
		} else {
			notes = append(notes, "Теплосеть: "+heatErr.Error())
		}
	}

	if wantInternet {
		if liveHomeline != nil {
			if liveHomeline.OK {
				patch := map[string]any{
					"lastBalance": liveHomeline.Balance,
					"lastStatus":  liveHomeline.Status,
					"lastSpeed":   liveHomeline.Speed,
					"lastSync":    nowISO,
				}
				if liveHomeline.Tariff != "" {
					patch["plan"] = liveHomeline.Tariff
					ispCfg["plan"] = liveHomeline.Tariff
				}
				if liveHomeline.Price != "" {
					if norm, err := billhub.NormalizeMoney(strings.ReplaceAll(liveHomeline.Price, ",", ".")); err == nil && norm != "0.00" {
						patch["tariff"] = norm
						ispCfg["tariff"] = norm
					}
				}
				if pErr := billhub.PatchIntegrationFieldsTx(ctx, owner, "internet", patch, nowISO); pErr != nil {
					billhub.Logger.Warn("sync_isp_patch_failed", "error", pErr.Error())
				}
				notes = append(notes, liveHomeline.Detail)
			} else if category == "internet" && input.Live {
				billhub.WriteProblem(w, http.StatusBadGateway, liveHomeline.Detail)
				return
			} else {
				notes = append(notes, liveHomeline.Detail)
			}
		}
		rec, err := billhub.BuildInternetReceipt(ispCfg, period, liveHomeline)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		saved, err := billhub.UpsertMergedReceiptTx(ctx, owner, rec, nowISO, mergeReceiptWithExisting)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		synced = append(synced, saved)
		if liveHomeline == nil || !liveHomeline.OK {
			notes = append(notes, "Интернет ("+rec.Title+")")
		}
	}

	var first *billhub.Receipt
	if len(synced) > 0 {
		first = &synced[0]
	}

	msg := fmt.Sprintf("Синхронизировано квитанций: %d за %s.", len(synced), period)
	if len(notes) > 0 {
		msg += " " + strings.Join(notes, " · ")
	}
	if category == "all" && effectiveMydomToken == "" {
		msg += " Для «Мой дом» и «НЭСК» используйте «Импорт PDF»."
	}

	billhub.WriteJSON(w, http.StatusOK, billhub.SyncReceiptsResponse{
		OK:       true,
		Message:  msg,
		Receipts: synced,
		Receipt:  first,
		Homeline: liveHomeline,
	})
}
