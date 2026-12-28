package ssh

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

func TestCertificateAgentAndDiscovery(t *testing.T) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keys := agent.NewKeyring()
	if err := keys.Add(agent.AddedKey{PrivateKey: private}); err != nil {
		t.Fatal(err)
	}
	signers, err := keys.Signers()
	if err != nil {
		t.Fatal(err)
	}
	_, authority, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := ssh.NewSignerFromKey(authority)
	if err != nil {
		t.Fatal(err)
	}
	identity := filepath.Join(t.TempDir(), "example")
	path := identity + "-cert.pub"
	write := func(kind uint32, principal string, until uint64) *ssh.Certificate {
		t.Helper()
		cert := &ssh.Certificate{
			Key:             signers[0].PublicKey(),
			CertType:        kind,
			ValidPrincipals: []string{principal},
			ValidBefore:     until,
		}
		if err := cert.SignCert(rand.Reader, ca); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, ssh.MarshalAuthorizedKey(cert), 0600); err != nil {
			t.Fatal(err)
		}
		return cert
	}
	cert := write(ssh.UserCert, "reader", ssh.CertTimeInfinity)
	for _, files := range [][]string{nil, {path + ".missing", path}} {
		got, err := certificateSigners(files, []string{identity}, nil, signers)
		if err != nil || len(got) != 1 ||
			!bytes.Equal(got[0].PublicKey().Marshal(), cert.Marshal()) {
			t.Fatalf("missing paired cert: %v", err)
		}
	}
	if got, err := certificateSigners(
		[]string{"none"},
		[]string{identity},
		nil,
		signers,
	); err != nil ||
		len(got) > 0 {
		t.Fatal("none did not suppress discovery")
	}
	if _, err := loadUserCertificate(path, []ssh.Signer{ca}); err == nil {
		t.Fatal("mismatched signer")
	}
	write(ssh.HostCert, "app.example.invalid", ssh.CertTimeInfinity)
	if _, err := loadUserCertificate(path, signers); err == nil {
		t.Fatal("host certificate used for login")
	}
	write(ssh.UserCert, "reader", 1)
	if _, err := loadUserCertificate(path, signers); err == nil {
		t.Fatal("expired certificate")
	}
}
