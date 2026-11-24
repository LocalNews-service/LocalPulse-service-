package modsvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

func (h *Handlers) Notifications(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	list, err := h.notifications.List(r.Context(), principal.UserID, httpx.QueryFlag(r, "unread"), notificationLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, list)
	return nil
}

func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	notification, err := h.notifications.MarkRead(r.Context(), principal.UserID, httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Powiadomienie nie znalezione")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, notification)
	return nil
}

func (h *Handlers) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	if err := h.notifications.MarkAllRead(r.Context(), principal.UserID); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (h *Handlers) record(r *http.Request, entity, action string, refs model.NotificationRefs) {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return
	}

	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity:            strings.ToUpper(entity),
		Action:            strings.ToUpper(action),
		EditorID:          &principal.UserID,
		SubmissionID:      refs.SubmissionID,
		ClassifiedID:      refs.ClassifiedID,
		BusinessListingID: refs.BusinessListingID,
		PostID:            refs.PostID,
	})
}
