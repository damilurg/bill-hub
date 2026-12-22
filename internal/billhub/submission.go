package billhub

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

type ProviderResult struct {
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

var Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))

type loggingHTTPClient struct {
	base *http.Client
}

func (c *loggingHTTPClient) Do(req *http.Request) (*http.Response, error) {
	start := time.Now()
	res, err := c.base.Do(req)
	durMs := time.Since(start).Milliseconds()
	method := ""
	host := ""
	path := ""
	if req != nil {
		method = req.Method
		if req.URL != nil {
			host = req.URL.Host
			path = req.URL.Path
		}
	}
	if err != nil {
		Logger.Warn("provider_http",
			"method", method,
			"host", host,
			"path", path,
			"duration_ms", durMs,
			"error", err.Error(),
		)
		return nil, err
	}
	status := 0
	if res != nil {
		status = res.StatusCode
	}
	Logger.Info("provider_http",
		"method", method,
		"host", host,
		"path", path,
		"status", status,
		"duration_ms", durMs,
	)
	return res, nil
}

var (
	DefaultHTTPClient HTTPDoer = &loggingHTTPClient{
		base: &http.Client{
			Timeout: ProviderHTTPTimeout,
		},
	}
	NoRedirectHTTPClient HTTPDoer = &loggingHTTPClient{
		base: &http.Client{
			Timeout: ProviderHTTPTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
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
