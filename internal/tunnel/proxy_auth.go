package tunnel

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
)

// A fresh per-listener MAC lets clients authenticate without a keyring lookup
// on every handshake. Neither the MAC nor its random key is persisted.
type proxyAuth struct {
	key      [32]byte
	expected []byte
}

func newProxyAuth(user, password string) *proxyAuth {
	auth := &proxyAuth{}
	rand.Read(auth.key[:])
	secret := []byte(password)
	defer clear(secret)
	auth.expected = auth.tag([]byte(user), secret)
	return auth
}

func (a *proxyAuth) tag(user, password []byte) []byte {
	mac := hmac.New(sha256.New, a.key[:])
	mac.Write([]byte{byte(len(user))})
	mac.Write(user)
	mac.Write(password)
	return mac.Sum(nil)
}

func (a *proxyAuth) method() byte {
	if a == nil {
		return socks5AuthNone
	}
	return 2 // Username/password, RFC 1929
}

var errProxyLogin = errors.New("SOCKS5 authentication failed")

// authenticate handles RFC 1929 before any CONNECT request or payload sampling.
// Report the same refusal for invalid credentials and malformed login frames.
func (a *proxyAuth) authenticate(client io.ReadWriter) error {
	if a == nil {
		return nil
	}
	if !a.check(client) {
		_, _ = client.Write([]byte{1, 1})
		return errProxyLogin
	}
	_, err := client.Write([]byte{1, 0})
	return err
}

func (a *proxyAuth) check(r io.Reader) bool {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil || header[0] != 1 || header[1] == 0 {
		return false
	}
	user := make([]byte, int(header[1]))
	if _, err := io.ReadFull(r, user); err != nil {
		return false
	}
	var length [1]byte
	if _, err := io.ReadFull(r, length[:]); err != nil || length[0] == 0 {
		return false
	}
	secret := make([]byte, int(length[0]))
	defer clear(secret)
	if _, err := io.ReadFull(r, secret); err != nil {
		return false
	}
	return hmac.Equal(a.expected, a.tag(user, secret))
}
