package ssh

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type memoryWriter struct{ bytes.Buffer }

func (w *memoryWriter) Close() error { return nil }

func TestPausedCopyResumesOrCancels(t *testing.T) {
	for _, abort := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		var control TransferControl
		dst := &memoryWriter{}
		data := strings.Repeat("abcdef", 40000)
		progress := make(chan int, 8)
		done := make(chan error, 1)
		go func() {
			first := true
			report := func(n int64) {
				if first {
					control.SetPaused(true)
					first = false
				}
				progress <- int(n)
			}
			src := strings.NewReader(data)
			done <- copyTransfer(ctx, dst, src, int64(len(data)), report, &control)
		}()
		var count int
		select {
		case count = <-progress:
		case <-ctx.Done():
			cancel()
			t.Fatal("copy did not start")
		}
		select {
		case <-progress:
			cancel()
			t.Fatal("another write occurred during pause")
		case err := <-done:
			cancel()
			t.Fatal("paused worker ended", err)
		case <-time.After(25 * time.Millisecond):
		}
		if abort {
			cancel()
		} else {
			control.SetPaused(false)
		}
		select {
		case err := <-done:
			cancel()
			if abort {
				if !errors.Is(err, context.Canceled) || dst.Len() != count {
					t.Fatal("canceled work advanced", err)
				}
			} else if err != nil || dst.String() != data {
				t.Fatal("resume lost or repeated data", err)
			}
		case <-time.After(time.Second):
			cancel()
			t.Fatal("paused worker did not wake")
		}
	}
}
