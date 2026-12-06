package route

import (
	"net/http"
	"strconv"

	"github.com/damilurg/bill-hub/internal/billhub"
)

func POST(w http.ResponseWriter, r *http.Request) {
	if err := billhub.SameOrigin(r); err != nil {
		billhub.WriteError(w, err)
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := billhub.ReadJSON(r, 20000, &input); err != nil {
		billhub.WriteError(w, err)
		return
	}
	if wait := billhub.DefaultLoginLimiter.Reserve(billhub.Now()); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		billhub.WriteJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Слишком много попыток. Попробуйте через 15 минут.",
		})
		return
	}
	ok, err := billhub.VerifyPassword(input.Username, input.Password)
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	if !ok {
		billhub.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Неверный логин или пароль.",
		})
		return
	}
	billhub.DefaultLoginLimiter.Reset()
	token, err := billhub.CreateSession(billhub.Now())
	if err != nil {
		billhub.WriteError(w, err)
		return
	}
	w.Header().Set("Set-Cookie", billhub.SessionCookie(token, false))
	billhub.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
