package ssh

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/pkg/sftp"
)

type faultWriter struct {
	writeErr, closeErr error
	short, closed      bool
}

func (w *faultWriter) Write(p []byte) (int, error) {
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	if w.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}

func (w *faultWriter) Close() error {
	w.closed = true
	return w.closeErr
}

func TestTransferWriteFailures(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  faultWriter
		want error
	}{
		{"disk full", faultWriter{writeErr: syscall.ENOSPC}, syscall.ENOSPC},
		{"short write", faultWriter{short: true}, io.ErrShortWrite},
		{"flush", faultWriter{closeErr: syscall.ENOSPC}, syscall.ENOSPC},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := bytes.NewReader([]byte("data"))
			err := copyTransfer(t.Context(), &test.dst, src, 4, nil, nil)
			if !errors.Is(err, test.want) || !test.dst.closed {
				t.Fatal("lost write failure", err)
			}
		})
	}
}

func transferFixture(t *testing.T) (*SFTPClient, net.Conn) {
	t.Helper()
	peer, remote := net.Pipe()
	fs := sftp.NewRequestServer(remote, sftp.InMemHandler())
	go func() { defer fs.Close(); fs.Serve() }()
	client, err := sftp.NewClientPipe(peer, peer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close(); remote.Close() })
	file, err := client.Create("/sample")
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.Truncate("/sample", 256*1024); err != nil {
		t.Fatal(err)
	}
	return &SFTPClient{sftpClient: client}, remote
}

func TestInterruptedDownloadAndConcurrentDestination(t *testing.T) {
	for _, scenario := range []string{"disconnect", "concurrent write"} {
		t.Run(scenario, func(t *testing.T) {
			s, remote := transferFixture(t)
			dir := t.TempDir()
			dest := filepath.Join(dir, "sample")
			triggered := false
			err := s.Transfer(t.Context(), false, dest, "/sample", func(_ int64) {
				if triggered {
					return
				}
				triggered = true
				if scenario == "disconnect" {
					remote.Close()
					return
				}
				if err := os.WriteFile(dest, []byte("other writer"), 0600); err != nil {
					t.Fatal(err)
				}
			})
			if err == nil || !triggered {
				t.Fatal("failure not observed")
			}
			partials, err := filepath.Glob(filepath.Join(dir, ".sxt-*.part"))
			if err != nil || len(partials) != 0 {
				t.Fatal("staging files left behind", partials, err)
			}
			data, err := os.ReadFile(dest)
			if scenario == "disconnect" {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatal("partial download published", err)
				}
			} else if err != nil || string(data) != "other writer" {
				t.Fatal("existing data lost", err)
			}
		})
	}
}

func TestCleanupFailurePreservesCause(t *testing.T) {
	const stage = ".sxt-test.part"
	denied := func(path string) error {
		if path != stage {
			t.Fatalf("cleanup targeted %q", path)
		}
		return os.ErrPermission
	}
	for _, cause := range []error{nil, context.Canceled, os.ErrExist} {
		err := removeStage(stage, denied, cause)
		var review *TransferReviewError
		if !errors.As(err, &review) || review.Stage != stage || !errors.Is(err, os.ErrPermission) {
			t.Fatal("cleanup failure lost", err)
		}
		if cause != nil && !errors.Is(err, cause) {
			t.Fatal("transfer cause lost", err)
		}
	}
}
