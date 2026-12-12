package billhub

import (
	"net/http"
	"time"
)

type ProviderResult struct {
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

var (
	DefaultHTTPClient HTTPDoer = &http.Client{
		Timeout: 15 * time.Second,
	}
	NoRedirectHTTPClient HTTPDoer = &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
)

type SubmissionStore interface {
	Claim(key string) (bool, error)
	Finish(key string, res ProviderResult) error
}

func DispatchOnce(key string, store SubmissionStore, send func() (ProviderResult, error)) (ProviderResult, error) {
	claimed, err := store.Claim(key)
	if err != nil {
		return ProviderResult{}, err
	}
	if !claimed {
		return ProviderResult{
			Status: "duplicate",
			Detail: "Эта отправка уже обрабатывается или завершена.",
		}, nil
	}
	res, err := send()
	if err != nil {
		res = ProviderResult{
			Status: "unknown",
			Detail: "Результат неизвестен. Нужна проверка поставщика.",
		}
	}
	if finErr := store.Finish(key, res); finErr != nil {
		return res, finErr
	}
	return res, nil
}
