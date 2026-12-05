package httpclient

import (
	"net/http"
	"time"
)

type ctxKey string

const RequestIDKey ctxKey = "request_id"

// headerRoundTripper автоматически добавляет заголовки ко всем исходящим запросам
type headerRoundTripper struct {
	next http.RoundTripper
}

func (rt *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Клонируем запрос, так как по спецификации RoundTripper не должен мутировать оригинал
	reqClone := req.Clone(req.Context())

	if reqID, ok := req.Context().Value(RequestIDKey).(string); ok && reqID != "" {
		reqClone.Header.Set("X-Request-ID", reqID)
	}

	return rt.next.RoundTrip(reqClone)
}

func New(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &headerRoundTripper{
			next: http.DefaultTransport,
		},
	}
}
