package handler

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
)

// NotificationHub is a per-user Server-Sent-Events fan-out: each connected
// client subscribes under its own user id and receives a tick whenever a new
// notification lands for that user. It replaces per-client unread-count polling,
// so an idle signed-in user costs one held connection instead of a COUNT(*)
// every minute.
//
// The store calls Publish(userID) from the fan-out workers (see
// NotificationStore.SetPublish). Sends are non-blocking, so a slow client can
// never stall the publisher. For a future multi-instance deployment, Publish is
// the single seam to also fan out over Postgres LISTEN/NOTIFY.
type NotificationHub struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

func NewNotificationHub() *NotificationHub {
	return &NotificationHub{subs: make(map[string]map[chan struct{}]struct{})}
}

func (h *NotificationHub) subscribe(userID string) chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	if h.subs[userID] == nil {
		h.subs[userID] = make(map[chan struct{}]struct{})
	}
	h.subs[userID][ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *NotificationHub) unsubscribe(userID string, ch chan struct{}) {
	h.mu.Lock()
	if subs := h.subs[userID]; subs != nil {
		if _, ok := subs[ch]; ok {
			delete(subs, ch)
			close(ch)
		}
		if len(subs) == 0 {
			delete(h.subs, userID)
		}
	}
	h.mu.Unlock()
}

// Publish wakes every stream this user has open. Non-blocking: a subscriber
// whose buffer is already full simply keeps its pending tick.
func (h *NotificationHub) Publish(userID string) {
	h.mu.Lock()
	for ch := range h.subs[userID] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	h.mu.Unlock()
}

// SetNotificationHub wires the SSE hub into the engagement handler. Call once at
// startup. With no hub, GET /notifications/stream returns 501 and clients fall
// back to polling.
func (h *EngagementHandler) SetNotificationHub(hub *NotificationHub) { h.hub = hub }

// notifStreamHeartbeat keeps intermediaries (nginx, load balancers) from closing
// an idle SSE connection, and lets the client detect a dead link.
const notifStreamHeartbeat = 25 * time.Second

// NotificationStream holds an SSE connection and emits the live unread count
// whenever the user gets a new notification. (GET /notifications/stream)
func (h *EngagementHandler) NotificationStream(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if h.hub == nil {
		httputil.WriteError(w, http.StatusNotImplemented, "streaming unavailable")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		httputil.WriteError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := h.hub.subscribe(claims.UserID)
	defer h.hub.unsubscribe(claims.UserID, ch)

	// Send the current count immediately so a reconnecting client is correct
	// without waiting for the next event.
	h.sendUnread(w, flusher, r, claims.UserID)

	beat := time.NewTicker(notifStreamHeartbeat)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			h.sendUnread(w, flusher, r, claims.UserID)
		case <-beat.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (h *EngagementHandler) sendUnread(w http.ResponseWriter, flusher http.Flusher, r *http.Request, userID string) {
	count, err := h.notifications.UnreadCount(r.Context(), userID)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: unread\ndata: {\"count\":%d}\n\n", count)
	flusher.Flush()
}
