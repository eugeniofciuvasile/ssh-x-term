package ssh

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pkg/sftp"
)

// Introduce latency on replies so the client sees distinct I/O boundaries.
// Both endpoints use real files in separate temporary directories.
type delayedReplies struct{ net.Conn }

func (d delayedReplies) Write(data []byte) (int, error) {
	time.Sleep(time.Millisecond)
	return d.Conn.Write(data)
}

func diskClient(t *testing.T, root string) (*SFTPClient, net.Conn) {
	t.Helper()
	local, remote := net.Pipe()
	t.Cleanup(func() { local.Close(); remote.Close() })
	if err := local.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatal(err)
	}
	server, err := sftp.NewServer(delayedReplies{remote}, sftp.WithServerWorkingDirectory(root))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		server.Serve()
	}()
	t.Cleanup(func() {
		local.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("disk service did not stop")
		}
	})
	client, err := sftp.NewClientPipe(local, local)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return &SFTPClient{sftpClient: client}, remote
}

func TestDiskTransferRecovery(t *testing.T) {
	for _, direction := range []string{"upload", "download"} {
		for _, scenario := range []string{"cancel", "disconnect", "conflict", "complete"} {
			t.Run(direction+"/"+scenario, func(t *testing.T) {
				testDiskTransfer(t, direction == "upload", scenario)
			})
		}
	}
}

func testDiskTransfer(t *testing.T, upload bool, scenario string) {
	localDir, remoteDir := t.TempDir(), t.TempDir()
	client, wire := diskClient(t, remoteDir)
	const name = "sample.bin"
	local, remote := filepath.Join(localDir, name), filepath.Join(remoteDir, name)
	src, dst := remote, local
	if upload {
		src, dst = local, remote
	}
	data := bytes.Repeat([]byte("transfer"), 32768)
	if err := os.WriteFile(src, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var copied int64
	err := client.Transfer(ctx, upload, local, name, func(n int64) {
		copied += n
		if copied != n {
			return
		}
		switch scenario {
		case "cancel":
			cancel()
		case "disconnect":
			wire.Close()
		case "conflict":
			if err := os.WriteFile(dst, []byte("other writer"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	})
	if copied == 0 {
		t.Fatal("transfer never started", err)
	}
	entries, listErr := os.ReadDir(filepath.Dir(dst))
	if listErr != nil {
		t.Fatal(listErr)
	}
	contents, readErr := os.ReadFile(dst)
	switch scenario {
	case "complete":
		if err != nil || readErr != nil || !bytes.Equal(contents, data) || len(entries) != 1 {
			t.Fatal("wrong publication", err, readErr)
		}
	case "conflict":
		if !errors.Is(err, os.ErrExist) || string(contents) != "other writer" || len(entries) != 1 {
			t.Fatal("conflict lost or cleanup failed", err)
		}
	default:
		if !errors.Is(readErr, os.ErrNotExist) || err == nil {
			t.Fatal("interrupted copy published", err)
		}
		if scenario == "cancel" && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		var review *TransferReviewError
		if upload && scenario == "disconnect" {
			if !errors.As(err, &review) || len(entries) != 1 || review.Stage != entries[0].Name() {
				t.Fatal("lost staging path", err)
			}
		} else if errors.As(err, &review) || len(entries) > 0 {
			t.Fatal("unexpected staging file", err)
		}
		// Reconnect and explicitly retry. No cleanup of other jobs' paths.
		fresh, _ := diskClient(t, remoteDir)
		if err := fresh.Transfer(t.Context(), upload, local, name, nil); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(dst); err != nil || !bytes.Equal(got, data) {
			t.Fatal("retry failed", err)
		}
		if review != nil {
			if _, err := os.Stat(filepath.Join(remoteDir, review.Stage)); err != nil {
				t.Fatal("retry removed old stage")
			}
		}
	}
}
