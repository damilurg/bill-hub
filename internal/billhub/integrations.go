package billhub

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

const pgUndefinedTableCode = "42P01"

type IntegrationRecord struct {
	ID      string         `json:"id,omitempty"`
	Kind    string         `json:"kind"`
	Config  map[string]any `json:"config"`
	Updated string         `json:"updated"`
}

func isUndefinedTableErr(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUndefinedTableCode
}

func EnvIntegrationHints() map[string]bool {
	return map[string]bool{
		"mydomTokenEnv": strings.TrimSpace(os.Getenv("MYDOM_BEARER_TOKEN")) != "",
		"homelineCredsEnv": strings.TrimSpace(os.Getenv("HOMELINE_IDENTIFIER")) != "" &&
			strings.TrimSpace(os.Getenv("HOMELINE_PASSWORD")) != "",
	}
}

func SanitizeIntegrationConfig(kind string, raw map[string]any) map[string]any {
	out := make(map[string]any, len(raw)+2)
	for k, v := range raw {
		if k == "token" || k == "password" {
			continue
		}
		out[k] = v
	}
	hints := EnvIntegrationHints()
	switch kind {
	case "mydom":
		tok, _ := raw["token"].(string)
		out["hasToken"] = strings.TrimSpace(tok) != "" || hints["mydomTokenEnv"]
		out["tokenFromEnv"] = hints["mydomTokenEnv"]
	case "internet":
		pw, _ := raw["password"].(string)
		out["hasPassword"] = strings.TrimSpace(pw) != "" || hints["homelineCredsEnv"]
		out["credsFromEnv"] = hints["homelineCredsEnv"]
	}
	return out
}

func ValidateIntegrationConfig(kind string, input map[string]any, existing map[string]any) (map[string]any, error) {
	if input == nil {
		return nil, &ValidationError{Message: "Проверьте параметры интеграции."}
	}
	clean := make(map[string]any)
	switch kind {
	case "mydom":
		acc := strings.TrimSpace(stringField(input, "account"))
		if len(acc) > MaxIntegrationAccLen {
			return nil, &ValidationError{Message: "Лицевой счёт не должен превышать 40 символов."}
		}
		phone := strings.TrimSpace(stringField(input, "phone"))
		if len(phone) > MaxIntegrationPhoneLen {
			return nil, &ValidationError{Message: "Номер телефона не должен превышать 32 символа."}
		}
		clean["account"] = acc
		clean["phone"] = phone
		clean["autoSync"] = boolField(input, "autoSync", true)

		clearTok := boolField(input, "clearToken", false)
		newTok := strings.TrimSpace(stringField(input, "token"))
		if clearTok {
			clean["token"] = ""
		} else if newTok != "" {
			if len(newTok) > MaxIntegrationTokenLen {
				return nil, &ValidationError{Message: "Токен слишком длинный."}
			}
			clean["token"] = newTok
		} else if existing != nil {
			clean["token"] = strings.TrimSpace(stringField(existing, "token"))
		}
		return clean, nil

	case "internet":
		providerID := strings.TrimSpace(stringField(input, "providerId"))
		if providerID == "" {
			providerID = "homeline"
		}
		providerName := strings.TrimSpace(stringField(input, "providerName"))
		if providerName == "" {
			providerName = "Homeline (Хоумлайн)"
		}
		acc := strings.TrimSpace(stringField(input, "account"))
		if len(acc) > MaxIntegrationISPAcc {
			return nil, &ValidationError{Message: "Логин или лицевой счёт не должен превышать 60 символов."}
		}
		plan := truncateRunes(stringField(input, "plan"), MaxIntegrationPlanLen)
		rawTariff := input["tariff"]
		if rawTariff == nil || strings.TrimSpace(stringField(input, "tariff")) == "" {
			rawTariff = "0.00"
		}
		tariff, err := NormalizeMoney(rawTariff)
		if err != nil {
			return nil, err
		}
		billingDay := intField(input, "billingDay", MinBillingDay)
		if billingDay < MinBillingDay || billingDay > MaxBillingDay {
			return nil, &ValidationError{Message: "День выставления счёта должен быть от 1 до 28."}
		}
		clean["providerId"] = providerID
		clean["providerName"] = providerName
		clean["account"] = acc
		clean["plan"] = plan
		clean["tariff"] = tariff
		clean["billingDay"] = billingDay
		clean["syncWithMydom"] = boolField(input, "syncWithMydom", false)
		clean["autoGenerate"] = boolField(input, "autoGenerate", true)
		clean["liveMode"] = boolField(input, "liveMode", false)

		clearPw := boolField(input, "clearPassword", false)
		newPw := strings.TrimSpace(stringField(input, "password"))
		if clearPw {
			clean["password"] = ""
		} else if newPw != "" {
			if len(newPw) > MaxPasswordLength {
				return nil, &ValidationError{Message: "Пароль слишком длинный."}
			}
			clean["password"] = newPw
		} else if existing != nil {
			clean["password"] = strings.TrimSpace(stringField(existing, "password"))
		}

		// Preserve last live sync telemetry when updating settings.
		telemetryKeys := []string{"lastBalance", "lastStatus", "lastSync", "lastSpeed"}
		if existing != nil {
			for _, keep := range telemetryKeys {
				if v, ok := existing[keep]; ok && input[keep] == nil {
					clean[keep] = v
				}
			}
		}
		for _, upd := range telemetryKeys {
			if v, ok := input[upd]; ok && v != nil {
				clean[upd] = v
			}
		}
		return clean, nil

	default:
		return nil, &ValidationError{Message: "Неизвестный тип интеграции."}
	}
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := anyToString(m[key])
	return s
}

func boolField(m map[string]any, key string, fallback bool) bool {
	if m == nil {
		return fallback
	}
	if b, ok := m[key].(bool); ok {
		return b
	}
	return fallback
}

func intField(m map[string]any, key string, fallback int) int {
	if m == nil {
		return fallback
	}
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}

func ListIntegrations(ctx context.Context, owner string, sanitize bool) (map[string]map[string]any, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(
		ctx,
		`SELECT kind, config FROM utility_integrations WHERE owner = $1 ORDER BY kind`,
		owner,
	)
	if err != nil {
		if isUndefinedTableErr(err) {
			return map[string]map[string]any{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]map[string]any)
	for rows.Next() {
		var kind, cfgJSON string
		if err := rows.Scan(&kind, &cfgJSON); err != nil {
			return nil, err
		}
		var cfg map[string]any
		if err := json.Unmarshal([]byte(cfgJSON), &cfg); err != nil || cfg == nil {
			cfg = map[string]any{}
		}
		if sanitize {
			out[kind] = SanitizeIntegrationConfig(kind, cfg)
		} else {
			out[kind] = cfg
		}
	}
	return out, rows.Err()
}

func getIntegrationWith(ctx context.Context, q queryExecutor, owner, kind string, forUpdate bool) (*IntegrationRecord, error) {
	suffix := ""
	if forUpdate {
		suffix = " FOR UPDATE"
	}
	var id, cfgJSON, updated string
	err := q.QueryRowContext(
		ctx,
		`SELECT id, config, updated FROM utility_integrations WHERE owner = $1 AND kind = $2`+suffix,
		owner, kind,
	).Scan(&id, &cfgJSON, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		if isUndefinedTableErr(err) {
			return nil, nil
		}
		return nil, err
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(cfgJSON), &cfg); err != nil || cfg == nil {
		cfg = map[string]any{}
	}
	return &IntegrationRecord{
		ID:      id,
		Kind:    kind,
		Config:  cfg,
		Updated: updated,
	}, nil
}

func GetIntegration(ctx context.Context, owner, kind string) (*IntegrationRecord, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	return getIntegrationWith(ctx, db, owner, kind, false)
}

func upsertIntegrationWith(ctx context.Context, q queryExecutor, owner, kind string, config map[string]any, updatedISO string) (IntegrationRecord, error) {
	cfgBytes, err := json.Marshal(config)
	if err != nil {
		return IntegrationRecord{}, err
	}
	id := "int_" + kind + "_" + owner
	var outID, outKind, outCfgJSON, outUpdated string
	err = q.QueryRowContext(
		ctx,
		`INSERT INTO utility_integrations (id, owner, kind, config, updated)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (owner, kind) DO UPDATE SET
		   config = EXCLUDED.config,
		   updated = EXCLUDED.updated
		 RETURNING id, kind, config, updated`,
		id, owner, kind, string(cfgBytes), updatedISO,
	).Scan(&outID, &outKind, &outCfgJSON, &outUpdated)
	if err != nil {
		return IntegrationRecord{}, err
	}
	var parsed map[string]any
	_ = json.Unmarshal([]byte(outCfgJSON), &parsed)
	return IntegrationRecord{
		ID:      outID,
		Kind:    outKind,
		Config:  parsed,
		Updated: outUpdated,
	}, nil
}

func UpsertIntegration(ctx context.Context, owner, kind string, config map[string]any, updatedISO string) (IntegrationRecord, error) {
	db, err := GetDB()
	if err != nil {
		return IntegrationRecord{}, err
	}
	return upsertIntegrationWith(ctx, db, owner, kind, config, updatedISO)
}

// SaveIntegrationValidatedTx atomically locks, merges existing secrets/telemetry, validates, and upserts.
func SaveIntegrationValidatedTx(ctx context.Context, owner, kind string, input map[string]any, updatedISO string) (IntegrationRecord, error) {
	var saved IntegrationRecord
	err := WithTx(ctx, nil, func(tx *sql.Tx) error {
		existingRec, err := getIntegrationWith(ctx, tx, owner, kind, true)
		if err != nil {
			return err
		}
		var existingCfg map[string]any
		if existingRec != nil {
			existingCfg = existingRec.Config
		}
		cleanCfg, err := ValidateIntegrationConfig(kind, input, existingCfg)
		if err != nil {
			return err
		}
		saved, err = upsertIntegrationWith(ctx, tx, owner, kind, cleanCfg, updatedISO)
		return err
	})
	return saved, err
}

// PatchIntegrationFieldsTx atomically merges telemetry fields (e.g. lastBalance) without clobbering concurrent credential edits.
func PatchIntegrationFieldsTx(ctx context.Context, owner, kind string, patch map[string]any, updatedISO string) error {
	return WithTx(ctx, nil, func(tx *sql.Tx) error {
		existingRec, err := getIntegrationWith(ctx, tx, owner, kind, true)
		if err != nil || existingRec == nil {
			return err
		}
		for k, v := range patch {
			existingRec.Config[k] = v
		}
		_, err = upsertIntegrationWith(ctx, tx, owner, kind, existingRec.Config, updatedISO)
		return err
	})
}
