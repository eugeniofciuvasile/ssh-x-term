package tunnel

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
)

// Separate request and reply buffers prevent a malformed request from
// accidentally reading its own reply. Supply one byte per read.
type socksExchange struct {
	net.Conn
	input    io.Reader
	reply    bytes.Buffer
	deadline time.Time
}

func newExchange(data []byte) *socksExchange {
	return &socksExchange{input: iotest.OneByteReader(bytes.NewReader(data))}
}

func (x *socksExchange) Read(p []byte) (int, error)    { return x.input.Read(p) }
func (x *socksExchange) Write(p []byte) (int, error)   { return x.reply.Write(p) }
func (x *socksExchange) SetDeadline(t time.Time) error { x.deadline = t; return nil }

func TestSOCKS5Negotiation(t *testing.T) {
	accepted := []byte{5, 0}
	reply := func(code byte) []byte {
		return []byte{5, 0, 5, code, 0, 1, 0, 0, 0, 0, 0, 0}
	}
	ipv4 := []byte{5, 1, 0, 1, 192, 0, 2, 1, 1, 187}
	ipv6 := []byte{5, 1, 0, 4, 32, 1, 13, 184, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 255, 255}
	for _, tc := range []struct {
		name                    string
		greeting, request, want []byte
		target                  string
	}{
		{"empty methods", []byte{5, 0}, ipv4, []byte{5, 255}, ""},
		{"password only", []byte{5, 1, 2}, ipv4, []byte{5, 255}, ""},
		{"unknown methods", []byte{5, 2, 1, 128}, ipv4, []byte{5, 255}, ""},
		{"bad greeting", []byte{4, 1, 0}, ipv4, nil, ""},
		{"short greeting", []byte{5, 3, 0}, nil, nil, ""},
		{"short header", nil, []byte{5, 1, 0}, accepted, ""},
		{"bad version", nil, []byte{4, 1, 0, 1}, reply(1), ""},
		{"reserved byte", nil, []byte{5, 1, 1, 1}, reply(1), ""},
		{"bind", nil, []byte{5, 2, 0, 1}, reply(7), ""},
		{"udp", nil, []byte{5, 3, 0, 1}, reply(7), ""},
		{"address type", nil, []byte{5, 1, 0, 2}, reply(8), ""},
		{"empty name", nil, []byte{5, 1, 0, 3, 0, 0, 80}, reply(8), ""},
		{"null in name", nil, []byte{5, 1, 0, 3, 2, 'a', 0, 0, 80}, reply(8), ""},
		{"short name", nil, []byte{5, 1, 0, 3, 3, 'a'}, reply(8), ""},
		{"short address", nil, []byte{5, 1, 0, 4, 0, 1}, reply(8), ""},
		{"short port", nil, ipv4[:9], accepted, ""},
		{"zero port", nil, []byte{5, 1, 0, 1, 192, 0, 2, 1, 0, 0}, reply(1), ""},
		{"ipv4", []byte{5, 3, 2, 0, 1}, ipv4, reply(0), "192.0.2.1:443"},
		{"domain", nil, []byte{5, 1, 0, 3, 3, 'a', 'p', 'p', 0, 80}, reply(0), "app:80"},
		{"ipv6", nil, ipv6, reply(0), "[2001:db8::1]:65535"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.greeting == nil {
				tc.greeting = []byte{5, 1, 0}
			}
			client := newExchange(append(tc.greeting, tc.request...))
			dials := 0
			dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
				dials++
				if network != "tcp" || addr != tc.target || tc.target == "" {
					t.Fatal("unexpected dial", addr)
				}
				if deadline, ok := ctx.Deadline(); !ok || deadline != client.deadline {
					t.Fatal("dial and socket must share the setup budget")
				}
				local, peer := net.Pipe()
				t.Cleanup(func() { peer.Close(); local.Close() })
				return local, nil
			}
			stream, err := openSOCKS5(t.Context(), client, dial, nil)
			if tc.target == "" {
				if err == nil || dials != 0 || stream != nil {
					t.Fatal("invalid request reached gateway")
				}
			} else if err != nil || dials != 1 || stream == nil || !client.deadline.IsZero() {
				t.Fatal("valid request failed or retained deadline", err)
			}
			if !bytes.Equal(client.reply.Bytes(), tc.want) {
				t.Fatalf("got %x, want %x", client.reply.Bytes(), tc.want)
			}
		})
	}
}

func TestSOCKS5GatewayFailureIsPrivate(t *testing.T) {
	data := append([]byte{5, 1, 0, 5, 1, 0, 3, 12}, []byte("private.test")...)
	client := newExchange(append(data, 0, 80))
	dial := func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("private.test: confidential detail")
	}
	_, err := openSOCKS5(t.Context(), client, dial, nil)
	if err == nil || strings.Contains(err.Error(), "private") ||
		strings.Contains(err.Error(), "detail") {
		t.Fatal("gateway failure was not sanitized")
	}
	if got := client.reply.Bytes(); len(got) != 12 || got[3] != 1 {
		t.Fatalf("missing failure reply %x", got)
	}
}

func TestSOCKS5SetupTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		start := time.Now()
		_, err := HandleSOCKS5Conn(server, nil)
		var timeout net.Error
		if !errors.As(err, &timeout) || !timeout.Timeout() || time.Since(start) != 15*time.Second {
			t.Fatal("incomplete greeting exceeded budget", err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		client := newExchange([]byte{5, 1, 0, 5, 1, 0, 1, 192, 0, 2, 1, 0, 80})
		dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
			time.Sleep(time.Second)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		_, err := openSOCKS5(t.Context(), client, dial, nil)
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 15*time.Second {
			t.Fatal("blocked dial exceeded budget", err)
		}
	})
}

func FuzzSOCKS5Request(f *testing.F) {
	f.Add([]byte{5, 1, 0, 5, 1, 0, 1, 192, 0, 2, 1, 0, 80})
	f.Add([]byte{5, 1, 0, 5, 1, 0, 3, 3, 'a', 'p', 'p', 0, 22})
	f.Add([]byte{5, 1, 2})
	f.Add([]byte{5, 1, 0, 5, 1, 0, 4})
	f.Fuzz(func(t *testing.T, input []byte) {
		client := newExchange(input)
		target, err := negotiateSOCKS5(client, nil)
		if err != nil {
			if target != "" {
				t.Fatal("invalid request produced a destination")
			}
			return
		}
		host, port, err := net.SplitHostPort(target)
		if err != nil || host == "" || port == "0" ||
			!bytes.Equal(client.reply.Bytes(), []byte{5, 0}) {
			t.Fatal("invalid accepted destination")
		}
	})
}

func TestSOCKS5EstablishedStreamOutlivesSetup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		ready := make(chan error, 1)
		go func() {
			dial := func(context.Context, string, string) (net.Conn, error) {
				a, b := net.Pipe()
				b.Close()
				return a, nil
			}
			target, err := openSOCKS5(t.Context(), server, dial, nil)
			if target != nil {
				target.Close()
			}
			ready <- err
		}()
		if _, err := client.Write([]byte{5, 1, 0}); err != nil {
			t.Fatal(err)
		}
		readReply(t, client, []byte{5, 0})
		if _, err := client.Write([]byte{5, 1, 0, 1, 192, 0, 2, 1, 0, 80}); err != nil {
			t.Fatal(err)
		}
		readReply(t, client, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		if err := <-ready; err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Second)
		go client.Write([]byte("still open"))
		readReply(t, server, []byte("still open"))
	})
}
