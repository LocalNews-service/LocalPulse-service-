package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client to prosty klient JSON dla komunikacji między usługami.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient tworzy klienta dla podanego adresu bazowego.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// InternalHeaders to nagłówki przekazywane między usługami.
type InternalHeaders struct {
	Authorization string
	UserID        string
	UserRole      string
}

// Do wykonuje żądanie JSON i dekoduje odpowiedź do target.
func (c *Client) Do(ctx context.Context, method, path string, headers InternalHeaders, body, target any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("httpx: nie udało się zakodować ciała: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("httpx: nie udało się utworzyć żądania: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	if headers.Authorization != "" {
		request.Header.Set("Authorization", headers.Authorization)
	}
	if headers.UserID != "" {
		request.Header.Set("X-User-Id", headers.UserID)
	}
	if headers.UserRole != "" {
		request.Header.Set("X-User-Role", headers.UserRole)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return NewError(http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Usługa jest chwilowo niedostępna")
	}
	defer func() { _ = response.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return NewError(http.StatusBadGateway, "UPSTREAM_ERROR", "Nie udało się odczytać odpowiedzi usługi")
	}

	if response.StatusCode >= http.StatusBadRequest {
		var apiErr ErrorBody
		if err := json.Unmarshal(raw, &apiErr); err == nil && apiErr.Code != "" {
			return &APIError{
				Status:  response.StatusCode,
				Code:    apiErr.Code,
				Message: apiErr.Error,
				Details: apiErr.Details,
			}
		}
		return NewError(response.StatusCode, "UPSTREAM_ERROR", "Błąd usługi wewnętrznej")
	}

	if target == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("httpx: nie udało się zdekodować odpowiedzi: %w", err)
	}
	return nil
}
