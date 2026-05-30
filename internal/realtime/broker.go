package realtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Event struct {
	Type     string `json:"type"`
	ActorID  int64  `json:"actor_id"`
	CoupleID int64  `json:"couple_id"`
	TaskID   int64  `json:"task_id,omitempty"`
}

type Broker struct {
	mu      sync.Mutex
	clients map[int64]map[chan Event]struct{}
}

func NewBroker() *Broker { return &Broker{clients: map[int64]map[chan Event]struct{}{}} }

func (b *Broker) Subscribe(coupleID int64) (chan Event, func()) {
	ch := make(chan Event, 16)
	b.mu.Lock()
	if b.clients[coupleID] == nil {
		b.clients[coupleID] = map[chan Event]struct{}{}
	}
	b.clients[coupleID][ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		delete(b.clients[coupleID], ch)
		if len(b.clients[coupleID]) == 0 {
			delete(b.clients, coupleID)
		}
		b.mu.Unlock()
		close(ch)
	}
}

func (b *Broker) Publish(e Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.clients[e.CoupleID] {
		select {
		case ch <- e:
		default:
		}
	}
}

func ServeSSE(w http.ResponseWriter, r *http.Request, ch <-chan Event) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)
	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(e)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Type, b)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}
