package billhub

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	dbMu      sync.Mutex
	cachedDB  *sql.DB
	cachedURL string
)

func resolveDatabaseURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if raw == "" {
		return "", errors.New("DATABASE_URL is not configured")
	}
	return raw, nil
}

func GetDB() (*sql.DB, error) {
	connStr, err := resolveDatabaseURL()
	if err != nil {
		return nil, err
	}
	dbMu.Lock()
	defer dbMu.Unlock()
	if cachedDB != nil && cachedURL == connStr {
		return cachedDB, nil
	}
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(DBMaxOpenConns)
	db.SetMaxIdleConns(DBMaxIdleConns)
	db.SetConnMaxLifetime(DBConnMaxLifetime)
	db.SetConnMaxIdleTime(DBConnMaxIdleTime)
	// Avoid closing an older pool abruptly while concurrent requests may still hold it;
	// explicit cleanup happens via ResetDBForTests or process shutdown.
	cachedDB = db
	cachedURL = connStr
	return db, nil
}

// ResetDBForTests closes the cached DB pool (used in unit/integration tests).
func ResetDBForTests() {
	dbMu.Lock()
	defer dbMu.Unlock()
	if cachedDB != nil {
		_ = cachedDB.Close()
		cachedDB = nil
		cachedURL = ""
	}
}

// WithTx executes fn inside a PostgreSQL transaction and guarantees rollback on error or panic.
func WithTx(ctx context.Context, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

type queryExecutor interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func HealthCheck(ctx context.Context) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	rows, err := db.QueryContext(ctx, `SELECT id FROM utility_accounts LIMIT 1`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

func listAccountsWith(ctx context.Context, q queryExecutor, owner string, includeID bool) ([]Account, error) {
	rows, err := q.QueryContext(
		ctx,
		`SELECT id, provider, account, meters, updated FROM utility_accounts WHERE owner = $1`,
		owner,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Account, 0)
	for rows.Next() {
		var id, provider, account, metersJSON, updated string
		if err := rows.Scan(&id, &provider, &account, &metersJSON, &updated); err != nil {
			return nil, err
		}
		var meters []Meter
		if err := json.Unmarshal([]byte(metersJSON), &meters); err != nil {
			meters = []Meter{}
		}
		acc := Account{
			Provider: provider,
			Account:  account,
			Meters:   meters,
			Updated:  updated,
		}
		if includeID {
			acc.ID = id
		}
		out = append(out, acc)
	}
	return out, rows.Err()
}

func ListAccounts(ctx context.Context, owner string, includeID bool) ([]Account, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return listAccountsWith(ctx, db, owner, includeID)
}

func GetAccount(ctx context.Context, owner, provider string) (*Account, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var id, accNum, metersJSON, updated string
	err = db.QueryRowContext(
		ctx,
		`SELECT id, account, meters, updated FROM utility_accounts WHERE owner = $1 AND provider = $2`,
		owner, provider,
	).Scan(&id, &accNum, &metersJSON, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var meters []Meter
	if err := json.Unmarshal([]byte(metersJSON), &meters); err != nil {
		meters = []Meter{}
	}
	return &Account{
		ID:       id,
		Provider: provider,
		Account:  accNum,
		Meters:   meters,
		Updated:  updated,
	}, nil
}

func UpsertAccount(ctx context.Context, owner string, a Account, updated string) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	metersJSON, err := json.Marshal(a.Meters)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO utility_accounts (id, owner, provider, account, meters, updated)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (owner, provider) DO UPDATE SET
		   account = EXCLUDED.account,
		   meters = EXCLUDED.meters,
		   updated = EXCLUDED.updated`,
		NewUUID(), owner, a.Provider, a.Account, string(metersJSON), updated,
	)
	return err
}

func listReadingsWith(ctx context.Context, q queryExecutor, owner string) ([]Reading, error) {
	rows, err := q.QueryContext(
		ctx,
		`SELECT id, provider, account, period, "values", status, detail, created FROM utility_readings WHERE owner = $1`,
		owner,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Reading, 0)
	for rows.Next() {
		var r Reading
		var valuesJSON string
		if err := rows.Scan(&r.ID, &r.Provider, &r.Account, &r.Period, &valuesJSON, &r.Status, &r.Detail, &r.Created); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(valuesJSON), &r.Values); err != nil {
			r.Values = []ReadingValue{}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func ListReadings(ctx context.Context, owner string) ([]Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return listReadingsWith(ctx, db, owner)
}

func GetLastConfirmedReading(ctx context.Context, owner, provider, account, period string) (*Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var r Reading
	var valuesJSON string
	err = db.QueryRowContext(
		ctx,
		`SELECT id, provider, account, period, "values", status, detail, created
		 FROM utility_readings
		 WHERE owner = $1 AND provider = $2 AND account = $3 AND status = 'confirmed' AND period <= $4
		 ORDER BY period DESC
		 LIMIT 1`,
		owner, provider, account, period,
	).Scan(&r.ID, &r.Provider, &r.Account, &r.Period, &valuesJSON, &r.Status, &r.Detail, &r.Created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(valuesJSON), &r.Values); err != nil {
		r.Values = []ReadingValue{}
	}
	return &r, nil
}

func UpsertReadingDraft(ctx context.Context, owner, provider, account, period string, values []ReadingValue, created string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return false, err
	}
	var returnedID string
	err = db.QueryRowContext(
		ctx,
		`INSERT INTO utility_readings (id, owner, provider, account, period, "values", status, detail, created)
		 VALUES ($1, $2, $3, $4, $5, $6, 'draft', 'Сохранено у вас. Поставщику не отправлено.', $7)
		 ON CONFLICT (owner, provider, period) DO UPDATE SET
		   "values" = EXCLUDED."values",
		   account = EXCLUDED.account,
		   status = 'draft',
		   detail = 'Сохранено у вас. Поставщику не отправлено.',
		   created = EXCLUDED.created
		 WHERE utility_readings.status IN ('draft', 'blocked', 'rejected')
		 RETURNING id`,
		NewUUID(), owner, provider, account, period, string(valuesJSON), created,
	).Scan(&returnedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return returnedID != "", nil
}

func GetReadingByID(ctx context.Context, owner, id string) (*Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var r Reading
	var valuesJSON string
	err = db.QueryRowContext(
		ctx,
		`SELECT id, provider, account, period, "values", status, detail, created
		 FROM utility_readings
		 WHERE owner = $1 AND id = $2`,
		owner, id,
	).Scan(&r.ID, &r.Provider, &r.Account, &r.Period, &valuesJSON, &r.Status, &r.Detail, &r.Created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(valuesJSON), &r.Values); err != nil {
		r.Values = []ReadingValue{}
	}
	return &r, nil
}

func ClaimReadingSubmission(ctx context.Context, owner, id, version string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	var returnedID string
	err = db.QueryRowContext(
		ctx,
		`UPDATE utility_readings
		 SET status = 'sending', detail = 'Запрос отправляется. Не повторяйте его до проверки результата.'
		 WHERE id = $1 AND owner = $2 AND created = $3 AND status IN ('draft', 'blocked', 'rejected')
		 RETURNING id`,
		id, owner, version,
	).Scan(&returnedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return returnedID != "", nil
}

func FinishReadingSubmission(ctx context.Context, owner, id string, res ProviderResult) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	execRes, err := db.ExecContext(
		ctx,
		`UPDATE utility_readings
		 SET status = $1, detail = $2
		 WHERE id = $3 AND owner = $4 AND status = 'sending'`,
		res.Status, res.Detail, id, owner,
	)
	if err != nil {
		return err
	}
	if rows, rErr := execRes.RowsAffected(); rErr == nil && rows == 0 {
		Logger.Warn("finish_submission_no_rows", "reading_id", id, "status", res.Status)
	}
	return nil
}

func scanReceipt(scanner interface {
	Scan(dest ...any) error
}) (Receipt, error) {
	var r Receipt
	var itemsJSON string
	err := scanner.Scan(
		&r.ID,
		&r.Period,
		&r.Category,
		&r.Title,
		&r.Account,
		&r.Amount,
		&r.PaidAmount,
		&r.Status,
		&r.DueDate,
		&r.PaidDate,
		&itemsJSON,
		&r.FileName,
		&r.FileData,
		&r.PaymentMethod,
		&r.TransactionID,
		&r.PaidFileName,
		&r.PaidFileData,
		&r.Notes,
		&r.Created,
		&r.Updated,
	)
	if err != nil {
		return Receipt{}, err
	}
	if err := json.Unmarshal([]byte(itemsJSON), &r.Items); err != nil {
		r.Items = []ReceiptItem{}
	}
	return r, nil
}

const receiptSelectCols = `id, period, category, title, account, amount, paid_amount, status,
	due_date, paid_date, items, file_name, file_data,
	payment_method, transaction_id, paid_file_name, paid_file_data,
	notes, created, updated`

// receiptMetaSelectCols omits heavy base64 PDF blobs for matching and deduplication queries.
const receiptMetaSelectCols = `id, period, category, title, account, amount, paid_amount, status,
	due_date, paid_date, items, file_name, '',
	payment_method, transaction_id, paid_file_name, '',
	notes, created, updated`

func listReceiptsWith(ctx context.Context, q queryExecutor, owner string, includeFiles bool) ([]Receipt, error) {
	cols := receiptMetaSelectCols
	if includeFiles {
		cols = receiptSelectCols
	}
	rows, err := q.QueryContext(
		ctx,
		`SELECT `+cols+` FROM utility_receipts WHERE owner = $1`,
		owner,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Receipt, 0)
	for rows.Next() {
		r, err := scanReceipt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func ListReceipts(ctx context.Context, owner string) ([]Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return listReceiptsWith(ctx, db, owner, true)
}

// ListReceiptsMeta returns receipt metadata without base64 file payloads to avoid excessive memory usage.
func ListReceiptsMeta(ctx context.Context, owner string) ([]Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return listReceiptsWith(ctx, db, owner, false)
}

func getReceiptByKeyWith(ctx context.Context, q queryExecutor, owner, period, category, account string, forUpdate bool) (*Receipt, error) {
	suffix := ""
	if forUpdate {
		suffix = " FOR UPDATE"
	}
	row := q.QueryRowContext(
		ctx,
		`SELECT `+receiptSelectCols+`
		 FROM utility_receipts
		 WHERE owner = $1 AND period = $2 AND category = $3 AND account = $4`+suffix,
		owner, period, category, account,
	)
	r, err := scanReceipt(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func GetReceiptByKey(ctx context.Context, owner, period, category, account string) (*Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return getReceiptByKeyWith(ctx, db, owner, period, category, account, false)
}

func upsertReceiptWith(ctx context.Context, q queryExecutor, owner string, r Receipt, nowISO string) (Receipt, error) {
	itemsJSON, err := json.Marshal(r.Items)
	if err != nil {
		return Receipt{}, err
	}
	created := r.Created
	if created == "" {
		created = nowISO
	}
	row := q.QueryRowContext(
		ctx,
		`INSERT INTO utility_receipts (
		   id, owner, period, category, title, account, amount, paid_amount, status,
		   due_date, paid_date, items, file_name, file_data,
		   payment_method, transaction_id, paid_file_name, paid_file_data,
		   notes, created, updated
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		 ON CONFLICT (owner, period, category, account) DO UPDATE SET
		   title = EXCLUDED.title,
		   amount = EXCLUDED.amount,
		   paid_amount = EXCLUDED.paid_amount,
		   status = EXCLUDED.status,
		   due_date = EXCLUDED.due_date,
		   paid_date = EXCLUDED.paid_date,
		   items = EXCLUDED.items,
		   file_name = EXCLUDED.file_name,
		   file_data = EXCLUDED.file_data,
		   payment_method = EXCLUDED.payment_method,
		   transaction_id = EXCLUDED.transaction_id,
		   paid_file_name = EXCLUDED.paid_file_name,
		   paid_file_data = EXCLUDED.paid_file_data,
		   notes = EXCLUDED.notes,
		   updated = EXCLUDED.updated
		 RETURNING `+receiptSelectCols,
		r.ID, owner, r.Period, r.Category, r.Title, r.Account, r.Amount, r.PaidAmount, r.Status,
		r.DueDate, r.PaidDate, string(itemsJSON), r.FileName, r.FileData,
		r.PaymentMethod, r.TransactionID, r.PaidFileName, r.PaidFileData,
		r.Notes, created, nowISO,
	)
	return scanReceipt(row)
}

func UpsertReceipt(ctx context.Context, owner string, r Receipt, nowISO string) (Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return Receipt{}, err
	}
	return upsertReceiptWith(ctx, db, owner, r, nowISO)
}

// UpsertMergedReceiptTx atomically reads the existing receipt with FOR UPDATE, merges, and upserts.
func UpsertMergedReceiptTx(ctx context.Context, owner string, incoming Receipt, nowISO string, merge func(incoming Receipt, existing *Receipt) Receipt) (Receipt, error) {
	var saved Receipt
	err := WithTx(ctx, nil, func(tx *sql.Tx) error {
		existing, err := getReceiptByKeyWith(ctx, tx, owner, incoming.Period, incoming.Category, incoming.Account, true)
		if err != nil {
			return err
		}
		merged := merge(incoming, existing)
		saved, err = upsertReceiptWith(ctx, tx, owner, merged, nowISO)
		return err
	})
	return saved, err
}

// PDFReceiptWrite describes a single receipt write in an atomic PDF import bundle.
type PDFReceiptWrite struct {
	Receipt     Receipt
	ReplaceByID string
}

// SavePDFReceiptsTx atomically replaces old account-mismatched rows and upserts all receipts from one PDF.
func SavePDFReceiptsTx(ctx context.Context, owner string, writes []PDFReceiptWrite, nowISO string) ([]Receipt, error) {
	saved := make([]Receipt, 0, len(writes))
	err := WithTx(ctx, nil, func(tx *sql.Tx) error {
		for _, w := range writes {
			if w.ReplaceByID != "" {
				if _, err := tx.ExecContext(ctx, `DELETE FROM utility_receipts WHERE owner = $1 AND id = $2`, owner, w.ReplaceByID); err != nil {
					return err
				}
			}
			rec, err := upsertReceiptWith(ctx, tx, owner, w.Receipt, nowISO)
			if err != nil {
				return err
			}
			saved = append(saved, rec)
		}
		return nil
	})
	return saved, err
}

// ApplyPaymentToMatchingReceiptTx locks the owner's receipts inside a transaction, enforces
// idempotency by transaction_id, matches the best open receipt, and persists the payment.
func ApplyPaymentToMatchingReceiptTx(ctx context.Context, owner string, pay ParsedPaymentReceipt, paidFileName, paidFileData, nowISO string) (*Receipt, bool, error) {
	var saved *Receipt
	var alreadyApplied bool

	err := WithTx(ctx, nil, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(
			ctx,
			`SELECT `+receiptSelectCols+` FROM utility_receipts WHERE owner = $1 FOR UPDATE`,
			owner,
		)
		if err != nil {
			return err
		}
		candidates := make([]Receipt, 0)
		for rows.Next() {
			r, scanErr := scanReceipt(rows)
			if scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
			candidates = append(candidates, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()

		// Idempotency guard: if a receipt already recorded this exact transaction ID, do not double-apply.
		if pay.TransactionID != "" {
			for i := range candidates {
				if strings.EqualFold(candidates[i].TransactionID, pay.TransactionID) {
					c := candidates[i]
					saved = &c
					alreadyApplied = true
					return nil
				}
			}
		}

		matched := MatchPaymentToReceipt(pay, candidates)
		if matched == nil {
			return nil
		}
		updated, err := ApplyPaymentToReceipt(*matched, pay, paidFileName, paidFileData)
		if err != nil {
			return err
		}
		res, err := upsertReceiptWith(ctx, tx, owner, updated, nowISO)
		if err != nil {
			return err
		}
		saved = &res
		return nil
	})
	return saved, alreadyApplied, err
}

// ExportSnapshot reads accounts, readings, and receipts from a single repeatable-read snapshot.
func ExportSnapshot(ctx context.Context, owner string) ([]Account, []Reading, []Receipt, error) {
	var (
		accounts []Account
		readings []Reading
		receipts []Receipt
	)
	err := WithTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	}, func(tx *sql.Tx) error {
		var txErr error
		accounts, txErr = listAccountsWith(ctx, tx, owner, true)
		if txErr != nil {
			return txErr
		}
		readings, txErr = listReadingsWith(ctx, tx, owner)
		if txErr != nil {
			return txErr
		}
		receipts, txErr = listReceiptsWith(ctx, tx, owner, true)
		return txErr
	})
	return accounts, readings, receipts, err
}

func DeleteReceipt(ctx context.Context, owner, id string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	var deletedID string
	err = db.QueryRowContext(
		ctx,
		`DELETE FROM utility_receipts WHERE owner = $1 AND id = $2 RETURNING id`,
		owner, id,
	).Scan(&deletedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return deletedID != "", nil
}
