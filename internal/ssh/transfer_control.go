package ssh

import (
	"context"
	"sync"
)

// TransferControl pauses a single copy without closing the browser's SFTP
// transport. Its zero value permits copying. A paused worker waits on a
// channel instead of polling, and cancellation wakes it even without Resume.
type TransferControl struct {
	mu     sync.Mutex
	resume chan struct{}
}

// SetPaused requests a pause or resume at the next I/O boundary.
func (c *TransferControl) SetPaused(paused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if paused && c.resume == nil {
		c.resume = make(chan struct{})
	} else if !paused && c.resume != nil {
		close(c.resume)
		c.resume = nil
	}
}

func (c *TransferControl) checkpoint(ctx context.Context) error {
	if c == nil {
		return ctx.Err()
	}
	for {
		c.mu.Lock()
		resume := c.resume
		c.mu.Unlock()
		if resume == nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-resume:
		}
	}
}
