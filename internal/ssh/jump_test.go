package ssh

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// The second SSH server runs inside the first channel. It has no listening
// address, so a client cannot succeed by silently taking a direct route.
func TestNativeSFTPViaJump(t *testing.T) {
	t.Run("batch", func(t *testing.T) { exerciseJump(t, false) })
	t.Run("interactive", func(t *testing.T) { exerciseJump(t, true) })
}

func exerciseJump(t *testing.T, interactive bool) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	dir := filepath.Join(home, ".ssh")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	key := func() (ssh.Signer, ed25519.PrivateKey) {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		signer, err := ssh.NewSignerFromKey(priv)
		if err != nil {
			t.Fatal(err)
		}
		return signer, priv
	}
	gateway, _ := key()
	endpoint, _ := key()
	login, priv := key()
	ca, _ := key()
	block, err := ssh.MarshalPrivateKey(priv, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("second", pem.EncodeToMemory(block))
	issue := func(serial uint64) {
		cert := &ssh.Certificate{
			Serial:          serial,
			Key:             login.PublicKey(),
			CertType:        ssh.UserCert,
			ValidPrincipals: []string{"ops"},
			ValidBefore:     ssh.CertTimeInfinity,
		}
		if err := cert.SignCert(rand.Reader, ca); err != nil {
			t.Fatal(err)
		}
		write("ops-cert.pub", ssh.MarshalAuthorizedKey(cert))
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	write(
		"trusted",
		[]byte(
			knownhosts.Line(
				[]string{listener.Addr().String()},
				gateway.PublicKey(),
			)+"\n"+knownhosts.Line(
				[]string{"app-trust"},
				endpoint.PublicKey(),
			)+"\n",
		),
	)
	write("config", []byte(fmt.Sprintf(`Host app
  HostName app.invalid
  HostKeyAlias app-trust
  User ops
  CertificateFile ~/.ssh/%%r-cert.pub
  ProxyJump relay
Host relay
  HostName 127.0.0.1
  User gateway
  Port %d
Host *
  BatchMode yes
  ConnectTimeout 5
  UserKnownHostsFile ~/.ssh/trusted
  IdentitiesOnly yes
  IdentityFile ~/.ssh/missing
  IdentityFile ~/.ssh/second
`, port)))
	server := func(
		conn net.Conn, signer ssh.Signer, user string, serial uint64,
	) (ssh.Channel, <-chan *ssh.Request, string, error) {
		cfg := &ssh.ServerConfig{
			PublicKeyCallback: func(
				meta ssh.ConnMetadata, k ssh.PublicKey,
			) (*ssh.Permissions, error) {
				if meta.User() != user || !bytes.Equal(k.Marshal(), login.PublicKey().Marshal()) {
					return nil, fmt.Errorf("unexpected login")
				}
				return nil, nil
			},
		}
		if user == "ops" {
			checker := &ssh.CertChecker{
				IsUserAuthority: func(k ssh.PublicKey) bool {
					return bytes.Equal(k.Marshal(), ca.PublicKey().Marshal())
				},
			}
			cfg.PublicKeyCallback = func(
				meta ssh.ConnMetadata, key ssh.PublicKey,
			) (*ssh.Permissions, error) {
				cert, ok := key.(*ssh.Certificate)
				if !ok || cert.Serial != serial {
					return nil, fmt.Errorf("expected current user certificate")
				}
				return checker.Authenticate(meta, key)
			}
		}
		if interactive && user == "gateway" {
			cfg.PublicKeyCallback = nil
			cfg.PasswordCallback = func(
				meta ssh.ConnMetadata, password []byte,
			) (*ssh.Permissions, error) {
				if meta.User() != user || string(password) != "relay-test" {
					return nil, fmt.Errorf("wrong gateway login")
				}
				return nil, &ssh.PartialSuccessError{Next: ssh.ServerAuthCallbacks{
					KeyboardInteractiveCallback: verifyGatewayChallenge,
				}}
			}
		}
		if interactive && user == "ops" {
			verify := cfg.PublicKeyCallback
			cfg.PublicKeyCallback = func(
				meta ssh.ConnMetadata, key ssh.PublicKey,
			) (*ssh.Permissions, error) {
				if _, err := verify(meta, key); err != nil {
					return nil, err
				}
				return nil, &ssh.PartialSuccessError{Next: ssh.ServerAuthCallbacks{
					KeyboardInteractiveCallback: verifyChallenge,
				}}
			}
		}
		cfg.AddHostKey(signer)
		_, channels, requests, err := ssh.NewServerConn(conn, cfg)
		if err != nil {
			return nil, nil, "", err
		}
		go ssh.DiscardRequests(requests)
		ch, ok := <-channels
		if !ok {
			return nil, nil, "", io.EOF
		}
		stream, reqs, err := ch.Accept()
		return stream, reqs, ch.ChannelType(), err
	}
	manager, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	c, err := manager.Resolve("app", "")
	if err != nil {
		t.Fatal(err)
	}

	// Reuse the resolved profile to prove the next connection observes a
	// renewed certificate on disk without reloading the inventory.
	for _, serial := range []uint64{1, 2} {
		issue(serial)
		done := make(chan error, 1)
		go func(serial uint64) {
			raw, err := listener.Accept()
			if err != nil {
				done <- err
				return
			}
			defer raw.Close()
			raw.SetDeadline(time.Now().Add(10 * time.Second))
			channel, reqs, kind, err := server(raw, gateway, "gateway", serial)
			if err != nil || kind != "direct-tcpip" {
				done <- fmt.Errorf("jump %q: %v", kind, err)
				return
			}
			go ssh.DiscardRequests(reqs)
			left, right := net.Pipe()
			defer left.Close()
			defer right.Close()
			go func() { io.Copy(left, channel); left.Close() }()
			go func() { io.Copy(channel, left); channel.Close() }()
			stream, reqs, kind, err := server(right, endpoint, "ops", serial)
			if err != nil || kind != "session" {
				done <- fmt.Errorf("destination %q: %v", kind, err)
				return
			}
			req := <-reqs
			if req == nil || req.Type != "subsystem" {
				done <- fmt.Errorf("missing subsystem")
				return
			}
			req.Reply(true, nil)
			go ssh.DiscardRequests(reqs)
			files, err := sftp.NewServer(stream)
			if err != nil {
				done <- err
				return
			}
			err = files.Serve()
			files.Close()
			done <- err
		}(serial)
		checkJumpSession(t, c, interactive, done)
	}
}

func checkJumpSession(
	t *testing.T, c config.SSHConnection, interactive bool, done <-chan error,
) {
	t.Helper()
	ctx := t.Context()
	if interactive {
		c.Options.BatchMode = false
		c.Options.Jumps[0].Options.BatchMode = false
		c.Options.Jumps[0].OneTime = true
		c.LoginPassword = "target-test"
		round := 0
		ctx = WithPrompt(ctx, func(_ context.Context, req Challenge) ([]string, error) {
			round++
			switch round {
			case 1:
				if !req.Jump || !strings.HasPrefix(req.Endpoint, "gateway@127.0.0.1:") {
					t.Fatal("expected gateway")
				}
				return []string{"relay-test"}, nil
			case 2:
				if !req.Jump || !req.ServerPrompt ||
					!strings.HasPrefix(req.Endpoint, "gateway@127.0.0.1:") {
					t.Fatal("wrong gateway challenge owner")
				}
				return []string{"relay-factor"}, nil
			case 3, 4:
				if req.Jump || req.Endpoint != "ops@app.invalid:22" ||
					strings.ContainsAny(req.Instruction, "\x1b\r\n") {
					t.Fatal("incorrect destination prompt")
				}
				if round == 3 {
					return []string{"blue", "green"}, nil
				}
				return []string{"test-code"}, nil
			}
			return nil, fmt.Errorf("unexpected prompt")
		})
	}
	client, err := NewSFTPClientContext(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if path, err := client.GetWorkingDir(); err != nil || path == "" {
		t.Fatalf("working dir %q: %v", path, err)
	}
	client.Close()
	select {
	case err := <-done:
		if err != nil && err != io.EOF {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("jump did not close")
	}
}

func verifyGatewayChallenge(
	_ ssh.ConnMetadata, ask ssh.KeyboardInteractiveChallenge,
) (*ssh.Permissions, error) {
	reply, err := ask("Relay", "Verify gateway", []string{"Code"}, []bool{false})
	if err != nil || len(reply) != 1 || reply[0] != "relay-factor" {
		return nil, fmt.Errorf("gateway challenge failed")
	}
	return nil, nil
}

func verifyChallenge(
	_ ssh.ConnMetadata,
	ask ssh.KeyboardInteractiveChallenge,
) (*ssh.Permissions, error) {
	reply, err := ask(
		"Test",
		"Choose\x1b[2J\ncolors",
		[]string{"First", "Second"},
		[]bool{true, false},
	)
	if err != nil || len(reply) != 2 || reply[0] != "blue" || reply[1] != "green" {
		return nil, fmt.Errorf("first challenge failed")
	}
	reply, err = ask("Test", "Enter code", []string{"Code"}, []bool{false})
	if err != nil || len(reply) != 1 || reply[0] != "test-code" {
		return nil, fmt.Errorf("second challenge failed")
	}
	return nil, nil
}
