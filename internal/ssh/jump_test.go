package ssh

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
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
	cert := &ssh.Certificate{
		Key:             login.PublicKey(),
		CertType:        ssh.UserCert,
		ValidPrincipals: []string{"ops"},
		ValidBefore:     ssh.CertTimeInfinity,
	}
	if err := cert.SignCert(rand.Reader, ca); err != nil {
		t.Fatal(err)
	}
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
	write("ops-cert.pub", ssh.MarshalAuthorizedKey(cert))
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
		conn net.Conn, signer ssh.Signer, user string,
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
			cfg.PublicKeyCallback = checker.Authenticate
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
	done := make(chan error, 1)
	go func() {
		raw, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer raw.Close()
		raw.SetDeadline(time.Now().Add(10 * time.Second))
		channel, reqs, kind, err := server(raw, gateway, "gateway")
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
		stream, reqs, kind, err := server(right, endpoint, "ops")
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
	}()
	manager, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	c, err := manager.Resolve("app", "")
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewSFTPClient(c)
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
