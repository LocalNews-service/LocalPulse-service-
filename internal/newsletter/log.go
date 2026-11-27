package newsletter

import (
	"fmt"
	"log"
	"sync"
)

// logSender records messages instead of sending them, so the double opt-in flow
// works on a developer machine without keys. It keeps the last confirmation
// link readable in the service log.
type logSender struct {
	options settings

	mu   sync.Mutex
	last map[string]string
}

func (s *logSender) Name() string {
	return "log"
}

func (s *logSender) Send(message Message) (string, error) {
	s.mu.Lock()
	if s.last == nil {
		s.last = make(map[string]string, 8)
	}
	s.last[message.To] = message.Text
	s.mu.Unlock()

	log.Printf("newsletter (bez klucza Resend/SMTP): %s → %s\n%s", message.Subject, message.To, message.Text)
	return fmt.Sprintf("log-%d", len(message.Text)), nil
}
