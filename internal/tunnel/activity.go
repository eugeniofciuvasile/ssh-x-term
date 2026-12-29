package tunnel

import (
	"slices"
	"sync"
	"time"
)

// Transition identifies a listener state change without retaining its
// profile, endpoint, credentials, provider error or any client data.
type Transition struct {
	At      time.Time
	Key     string
	Status  Status
	Attempt int
}

type activityLog struct {
	mu      sync.Mutex
	entries []Transition
}

// record runs under the listener lock or before the listener is published.
// Never acquire engine or listener locks while holding the log lock.
func (at *activeTunnel) record() {
	log := at.log
	if log == nil {
		return
	}
	log.mu.Lock()
	defer log.mu.Unlock()
	if len(log.entries) == 64 {
		log.entries = slices.Delete(log.entries, 0, 1)
	}
	log.entries = append(log.entries, Transition{
		At: time.Now(), Key: at.key, Status: at.status, Attempt: at.attempt,
	})
}

// Activity returns up to 64 recent listener transitions, oldest first.
// Views resolve keys against their currently loaded source.
func (e *Engine) Activity() []Transition {
	e.activity.mu.Lock()
	defer e.activity.mu.Unlock()
	return slices.Clone(e.activity.entries)
}
