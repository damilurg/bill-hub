package route

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
	case effPaid >= effAmt:
		r.Status = "paid"
	case effPaid > 0:
		r.Status = "partial"
	default:
		r.Status = "unpaid"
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
	var input struct {
		Category string `json:"category"`
		Period   string `json:"period"`
		Account  string `json:"account"`
		Phone    string `json:"phone"`
		Token    string `json:"token"`
	}
	if err := billhub.ReadJSON(r, 20000, &input); err != nil {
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
	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
	synced := make([]billhub.Receipt, 0, 2)

	if category == "all" || category == "mydom" {
		acc := strings.TrimSpace(input.Account)
		if acc == "" {
			acc = "0000"
		}
		res, err := billhub.SyncMydomReceipt(r.Context(), acc, strings.TrimSpace(input.Token), period, nil)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		existing, err := billhub.GetReceiptByKey(owner, res.Receipt.Period, res.Receipt.Category, res.Receipt.Account)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		merged := mergeReceiptWithExisting(res.Receipt, existing)
		saved, err := billhub.UpsertReceipt(owner, merged, nowISO)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		synced = append(synced, saved)
	}

	if category == "all" || category == "electricity" {
		elecAccount := ""
		if accObj, err := billhub.GetAccount(owner, "electricity"); err == nil && accObj != nil {
			elecAccount = accObj.Account
		}
		if elecAccount == "" {
			elecAccount = "000000000"
		}
		rawElec, err := billhub.ValidateReceipt(map[string]any{
			"id":         fmt.Sprintf("receipt_nesk_%s_%s", period, elecAccount),
			"period":     period,
			"category":   "electricity",
			"title":      "ОАО «НЭСК» · Счёт за электроэнергию",
			"account":    elecAccount,
			"amount":     "0.00",
			"paidAmount": "0.00",
			"status":     "unpaid",
			"dueDate":    period + "-30",
			"items": []any{
				map[string]any{
					"id":     "nesk_energy",
					"name":   "ОАО «НЭСК» — Электроэнергия (АСКУЭ)",
					"amount": "0.00",
					"unit":   "кВт·ч",
					"volume": "0",
					"tariff": "1.64",
				},
			},
			"fileName": fmt.Sprintf("nesk_%s_%s.svg", period, elecAccount),
			"fileData": "",
			"notes":    "Автоматический биллинг АСКУЭ Бишкекского энергосбыта.",
		}, billhub.Now())
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		rawElec.FileData = billhub.GenerateReceiptBillSvg(rawElec)

		existingElec, err := billhub.GetReceiptByKey(owner, period, "electricity", elecAccount)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		mergedElec := mergeReceiptWithExisting(rawElec, existingElec)
		savedElec, err := billhub.UpsertReceipt(owner, mergedElec, nowISO)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		synced = append(synced, savedElec)
	}

	var first any
	if len(synced) > 0 {
		first = synced[0]
	}
	billhub.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"message":  fmt.Sprintf("Синхронизировано квитанций: %d за период %s.", len(synced), period),
		"receipts": synced,
		"receipt":  first,
	})
}
