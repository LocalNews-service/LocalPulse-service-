package marketplacesvc

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/localpulse/service/internal/httpx"
)

const (
	notifyInterval = 15 * time.Minute
	notifyTimeout  = 2 * time.Minute
)

// StartSavedSearchNotifier runs the "powiadom mnie o nowych ofertach" routine
// inside the service, so a watched search notifies its owner without a
// separate worker process. It stops when ctx is done.
func StartSavedSearchNotifier(ctx context.Context, saved *SavedSearchesNotifier) {
	go func() {
		ticker := time.NewTicker(notifyInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run, cancel := context.WithTimeout(ctx, notifyTimeout)
				if err := saved.Run(run); err != nil {
					log.Printf("marketplace-service: powiadomienia zapisanych wyszukiwań: %v", err)
				}
				cancel()
			}
		}
	}()
}

// SavedSearchesNotifier is the routine itself, kept apart from the HTTP handler
// so it can be started from main and tested without a server.
type SavedSearchesNotifier struct {
	handlers *Handlers
}

func NewSavedSearchesNotifier(handlers *Handlers) *SavedSearchesNotifier {
	return &SavedSearchesNotifier{handlers: handlers}
}

// Run notifies every watched search once and reports how many were sent.
func (n *SavedSearchesNotifier) Run(ctx context.Context) (int, error) {
	return n.handlers.notifySavedSearches(ctx)
}

// NotifySavedSearches is the manual trigger used by an external scheduler.
func (h *Handlers) NotifySavedSearches(w http.ResponseWriter, r *http.Request) error {
	sent, err := h.notifySavedSearches(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"notified": sent})
	return nil
}
