package newsletter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	resendEndpoint = "https://api.resend.com/emails"
	resendTimeout  = 15 * time.Second
)

type resendSender struct {
	apiKey  string
	options settings
	client  *http.Client
}

func newHTTPClient() *http.Client {
	return &http.Client{Timeout: resendTimeout}
}

func (s *resendSender) Name() string {
	return "resend"
}

// Send posts one message to Resend and returns its message id.
func (s *resendSender) Send(message Message) (string, error) {
	payload, err := json.Marshal(map[string]any{
		"from":    fmt.Sprintf("%s <%s>", s.options.fromName, s.options.fromEmail),
		"to":      []string{message.To},
		"subject": message.Subject,
		"html":    message.HTML,
		"text":    message.Text,
	})
	if err != nil {
		return "", err
	}

	request, err := http.NewRequest(http.MethodPost, resendEndpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+s.apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := s.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("resend: %w", err)
	}
	defer response.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	if response.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("resend: %s: %s", response.Status, string(body))
	}

	var decoded struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(body, &decoded)
	return decoded.ID, nil
}
