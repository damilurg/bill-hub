package route

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/damilurg/bill-hub/internal/billhub"
)

const MaxDuration = 20

func boolPtr(v bool) *bool { return &v }

func POST(w http.ResponseWriter, r *http.Request) {
	owner, err := billhub.Identity(r, true)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}

	var input billhub.ParsePDFRequest
	if err := billhub.ReadJSON(r, billhub.MaxPDFPayloadJSONBytes, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}

	rawData := strings.TrimSpace(input.FileData)
	if !strings.HasPrefix(rawData, "data:application/pdf;base64,") {
		billhub.WriteProblem(w, http.StatusBadRequest, "Загрузите файл квитанции в формате PDF.")
		return
	}
	b64 := strings.TrimPrefix(rawData, "data:application/pdf;base64,")
	pdfBytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(pdfBytes) < billhub.PDFMinValidBytes || !strings.HasPrefix(string(pdfBytes[:8]), "%PDF-") {
		billhub.WriteProblem(w, http.StatusBadRequest, "Файл повреждён или не является PDF-документом.")
		return
	}
	if len(pdfBytes) > billhub.MaxPDFFileBytes {
		billhub.WriteProblem(w, http.StatusRequestEntityTooLarge, "PDF-файл не должен превышать 5 МБ.")
		return
	}

	fileName := strings.TrimSpace(input.FileName)
	if fileName == "" {
		fileName = "receipt.pdf"
	}

	ctx := r.Context()

	// 1. Detect bank/wallet payment confirmation receipt (e.g. О!Деньги, MBANK, MegaPay).
	extractedText := billhub.ExtractPDFText(pdfBytes)
	payReceipt := billhub.ParsePaymentReceiptText(extractedText, fileName)
	if payReceipt.IsPaymentReceipt && payReceipt.Amount != "0.00" {
		if !input.Save {
			billhub.WriteJSON(w, http.StatusOK, billhub.ParsePDFResponse{
				OK:      true,
				Kind:    "payment_receipt",
				Payment: &payReceipt,
			})
			return
		}
		nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
		saved, alreadyApplied, err := billhub.ApplyPaymentToMatchingReceiptTx(ctx, owner, payReceipt, fileName, rawData, nowISO)
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		if saved == nil {
			billhub.WriteJSON(w, http.StatusOK, billhub.ParsePDFResponse{
				OK:      true,
				Kind:    "payment_receipt",
				Matched: boolPtr(false),
				Payment: &payReceipt,
				Message: fmt.Sprintf("Распознан чек оплаты %s (%s сом), но подходящая неоплаченная квитанция не найдена — отметьте оплату вручную.", payReceipt.PaymentMethod, payReceipt.Amount),
			})
			return
		}
		msg := fmt.Sprintf("Чек %s (%s сом) привязан — квитанция «%s» отмечена как ОПЛАЧЕННАЯ.", payReceipt.PaymentMethod, payReceipt.Amount, saved.Title)
		if alreadyApplied {
			msg = fmt.Sprintf("Чек %s уже был привязан к квитанции «%s».", payReceipt.TransactionID, saved.Title)
		}
		billhub.WriteJSON(w, http.StatusOK, billhub.ParsePDFResponse{
			OK:       true,
			Kind:     "payment_receipt",
			Matched:  boolPtr(true),
			Payment:  &payReceipt,
			Receipt:  saved,
			Receipts: []billhub.Receipt{*saved},
			Message:  msg,
		})
		return
	}

	// 2. Parse incoming utility bill bundle (e.g. 2-page Moy Dom + NESK PDF).
	bundle := billhub.ParseUtilityReceiptBundleText(extractedText, fileName, strings.TrimSpace(input.Period))
	if len(bundle) == 0 {
		billhub.WriteProblem(w, http.StatusBadRequest, "Не удалось извлечь данные квитанции из PDF.")
		return
	}
	primary := bundle[0]

	if !input.Save {
		billhub.WriteJSON(w, http.StatusOK, billhub.ParsePDFResponse{
			OK:       true,
			Parsed:   &primary,
			Receipts: bundle,
		})
		return
	}

	existingAll, err := billhub.ListReceiptsMeta(ctx, owner)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	nowISO := billhub.Now().UTC().Format(time.RFC3339Nano)
	writes := make([]billhub.PDFReceiptWrite, 0, len(bundle))

	for _, parsed := range bundle {
		var existingMatch *billhub.Receipt
		for i := range existingAll {
			ex := &existingAll[i]
			if ex.Period == parsed.Period && ex.Category == parsed.Category {
				existingMatch = ex
				break
			}
		}

		acc := parsed.Account
		if acc == "" && existingMatch != nil && existingMatch.Account != "" {
			acc = existingMatch.Account
		}
		if acc == "" {
			if parsed.Category == "electricity" {
				if a, aErr := billhub.GetAccount(ctx, owner, "electricity"); aErr == nil && a != nil {
					acc = a.Account
				}
			} else if parsed.Category == "mydom" {
				if rec, iErr := billhub.GetIntegration(ctx, owner, "mydom"); iErr == nil && rec != nil {
					if a, ok := rec.Config["account"].(string); ok {
						acc = strings.TrimSpace(a)
					}
				}
			}
		}
		itemsAny := make([]any, len(parsed.Items))
		for i, it := range parsed.Items {
			itemsAny[i] = map[string]any{
				"id":     it.ID,
				"name":   it.Name,
				"amount": it.Amount,
				"unit":   it.Unit,
				"volume": it.Volume,
				"tariff": it.Tariff,
			}
		}
		recID := "pdf_" + parsed.Category + "_" + parsed.Period + "_" + acc
		if existingMatch != nil {
			recID = existingMatch.ID
		} else if acc == "" {
			recID = billhub.NewUUID()
		}

		paidAmount := "0.00"
		status := "unpaid"
		paidDate := ""
		payMethod := ""
		txnID := ""
		paidFileName := ""
		paidFileData := ""
		if existingMatch != nil {
			// Load full row only if we need to preserve an attached bank receipt blob.
			if existingMatch.PaidFileName != "" {
				if full, fErr := billhub.GetReceiptByKey(ctx, owner, existingMatch.Period, existingMatch.Category, existingMatch.Account); fErr == nil && full != nil {
					existingMatch = full
				}
			}
			paidAmount = existingMatch.PaidAmount
			status = existingMatch.Status
			paidDate = existingMatch.PaidDate
			payMethod = existingMatch.PaymentMethod
			txnID = existingMatch.TransactionID
			paidFileName = existingMatch.PaidFileName
			paidFileData = existingMatch.PaidFileData
		}

		validated, err := billhub.ValidateReceipt(map[string]any{
			"id":            recID,
			"period":        parsed.Period,
			"category":      parsed.Category,
			"title":         parsed.Title,
			"account":       acc,
			"amount":        parsed.Amount,
			"paidAmount":    paidAmount,
			"status":        status,
			"dueDate":       parsed.DueDate,
			"paidDate":      paidDate,
			"items":         itemsAny,
			"fileName":      fileName,
			"fileData":      rawData,
			"paymentMethod": payMethod,
			"transactionId": txnID,
			"paidFileName":  paidFileName,
			"paidFileData":  paidFileData,
			"notes":         parsed.Notes,
		}, billhub.Now())
		if err != nil {
			billhub.WriteError(w, err)
			return
		}
		replaceID := ""
		if existingMatch != nil && existingMatch.Account != validated.Account {
			replaceID = existingMatch.ID
		}
		writes = append(writes, billhub.PDFReceiptWrite{
			Receipt:     validated,
			ReplaceByID: replaceID,
		})
	}

	savedReceipts, err := billhub.SavePDFReceiptsTx(ctx, owner, writes, nowISO)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if len(savedReceipts) == 0 {
		billhub.WriteProblem(w, http.StatusInternalServerError, "Не удалось сохранить квитанции из PDF.")
		return
	}

	firstSaved := savedReceipts[0]
	billhub.WriteJSON(w, http.StatusOK, billhub.ParsePDFResponse{
		OK:       true,
		Parsed:   &primary,
		Receipt:  &firstSaved,
		Receipts: savedReceipts,
		Message:  fmt.Sprintf("PDF распознан: сохранено квитанций — %d.", len(savedReceipts)),
	})
}
