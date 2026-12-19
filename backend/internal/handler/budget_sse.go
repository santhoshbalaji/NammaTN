package handler

import (
	"fmt"
	"net/http"
	"sync"

	"nammatn/backend/internal/httputil"
)

// budgetBroadcaster is a tiny fan-out for Server-Sent Events: subscribers receive
// a tick whenever the budget changes. Sends are non-blocking so a slow client can
// never stall a publisher.
type budgetBroadcaster struct {
	mu   sync.Mutex
	subs map[chan struct{}]bool
}

func newBudgetBroadcaster() *budgetBroadcaster {
	return &budgetBroadcaster{subs: make(map[chan struct{}]bool)}
}

func (b *budgetBroadcaster) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	b.subs[ch] = true
	b.mu.Unlock()
	return ch
}

func (b *budgetBroadcaster) unsubscribe(ch chan struct{}) {
	b.mu.Lock()
	if b.subs[ch] {
		delete(b.subs, ch)
		close(ch)
	}
	b.mu.Unlock()
}

func (b *budgetBroadcaster) publish() {
	b.mu.Lock()
	for ch := range b.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	b.mu.Unlock()
}

// Stream emits a Server-Sent Event whenever the budget changes, so the public
// dashboard updates live. (GET /budget/stream)
func (h *BudgetHandler) Stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httputil.WriteError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := h.bc.subscribe()
	defer h.bc.unsubscribe(ch)

	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "data: budget-updated\n\n")
			flusher.Flush()
		}
	}
}
