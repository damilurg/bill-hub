package billhub

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string {
	return e.Message
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func SameOrigin(r *http.Request) error {
	cfg, err := GetConfig()
	if err != nil {
		return err
	}
	if r.Header.Get("Origin") != cfg.Origin || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return &HTTPError{Status: http.StatusForbidden, Message: "Недопустимый источник запроса."}
	}
	ct := r.Header.Get("Content-Type")
	base := strings.TrimSpace(strings.Split(ct, ";")[0])
	if base != "application/json" {
		return &HTTPError{Status: http.StatusUnsupportedMediaType, Message: "Ожидается JSON."}
	}
	return nil
}

func Identity(r *http.Request, mutate bool) (string, error) {
	owner, ok := SessionFromRequest(r)
	if !ok {
		return "", &HTTPError{Status: http.StatusUnauthorized, Message: "Требуется вход."}
	}
	if mutate {
		if err := SameOrigin(r); err != nil {
			return "", err
		}
	}
	return owner, nil
}

func ReadJSON(r *http.Request, limit int64, dst any) error {
	if limit <= 0 {
		limit = 20000
	}
	if r.ContentLength > limit {
		return &ValidationError{Message: "Слишком большой запрос."}
	}
	if r.Body == nil {
		return &ValidationError{Message: "Ожидается JSON."}
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return &ValidationError{Message: "Некорректный JSON."}
	}
	if int64(len(data)) > limit {
		return &ValidationError{Message: "Слишком большой запрос."}
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return &ValidationError{Message: "Некорректный JSON."}
	}
	return nil
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, err error) {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(httpErr.Status)
		_, _ = w.Write([]byte(httpErr.Message))
		return
	}
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": valErr.Message})
		return
	}
	WriteJSON(w, http.StatusInternalServerError, map[string]string{
		"error": "Операция не завершена. Обновите историю перед повтором.",
	})
}
