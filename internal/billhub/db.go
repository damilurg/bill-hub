package billhub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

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
	if cachedDB != nil {
		_ = cachedDB.Close()
		cachedDB = nil
		cachedURL = ""
	}
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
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

func HealthCheck() error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	rows, err := db.Query(`SELECT id FROM utility_accounts LIMIT 1`)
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

func ListAccounts(owner string, includeID bool) ([]Account, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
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

func GetAccount(owner, provider string) (*Account, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var id, accNum, metersJSON, updated string
	err = db.QueryRow(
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

func UpsertAccount(owner string, a Account, updated string) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	metersJSON, err := json.Marshal(a.Meters)
	if err != nil {
		return err
	}
	_, err = db.Exec(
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

func ListReadings(owner string) ([]Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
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

func GetLastConfirmedReading(owner, provider, account, period string) (*Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var r Reading
	var valuesJSON string
	err = db.QueryRow(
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

func UpsertReadingDraft(owner, provider, account, period string, values []ReadingValue, created string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return false, err
	}
	var returnedID string
	err = db.QueryRow(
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

func GetReadingByID(owner, id string) (*Reading, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	var r Reading
	var valuesJSON string
	err = db.QueryRow(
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

func ClaimReadingSubmission(owner, id, version string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	var returnedID string
	err = db.QueryRow(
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

func FinishReadingSubmission(owner, id string, res ProviderResult) error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(
		`UPDATE utility_readings
		 SET status = $1, detail = $2
		 WHERE id = $3 AND owner = $4 AND status = 'sending'`,
		res.Status, res.Detail, id, owner,
	)
	return err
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

func ListReceipts(owner string) ([]Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
		`SELECT id, period, category, title, account, amount, paid_amount, status,
		        due_date, paid_date, items, file_name, file_data,
		        payment_method, transaction_id, paid_file_name, paid_file_data,
		        notes, created, updated
		 FROM utility_receipts
		 WHERE owner = $1`,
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

func GetReceiptByKey(owner, period, category, account string) (*Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	row := db.QueryRow(
		`SELECT id, period, category, title, account, amount, paid_amount, status,
		        due_date, paid_date, items, file_name, file_data,
		        payment_method, transaction_id, paid_file_name, paid_file_data,
		        notes, created, updated
		 FROM utility_receipts
		 WHERE owner = $1 AND period = $2 AND category = $3 AND account = $4`,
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

func UpsertReceipt(owner string, r Receipt, nowISO string) (Receipt, error) {
	db, err := GetDB()
	if err != nil {
		return Receipt{}, err
	}
	itemsJSON, err := json.Marshal(r.Items)
	if err != nil {
		return Receipt{}, err
	}
	created := r.Created
	if created == "" {
		created = nowISO
	}
	row := db.QueryRow(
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
		 RETURNING id, period, category, title, account, amount, paid_amount, status,
		           due_date, paid_date, items, file_name, file_data,
		           payment_method, transaction_id, paid_file_name, paid_file_data,
		           notes, created, updated`,
		r.ID, owner, r.Period, r.Category, r.Title, r.Account, r.Amount, r.PaidAmount, r.Status,
		r.DueDate, r.PaidDate, string(itemsJSON), r.FileName, r.FileData,
		r.PaymentMethod, r.TransactionID, r.PaidFileName, r.PaidFileData,
		r.Notes, created, nowISO,
	)
	return scanReceipt(row)
}

func DeleteReceipt(owner, id string) (bool, error) {
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	var deletedID string
	err = db.QueryRow(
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
