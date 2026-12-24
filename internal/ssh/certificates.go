package ssh

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// certificateSigners pairs user certificates with their existing private
// key signer. The destination sshd is responsible for trust and principals.
func certificateSigners(
	paths, identities []string,
	local, agent []ssh.Signer,
) ([]ssh.Signer, error) {
	explicit := len(paths) > 0
	if !explicit {
		for _, path := range identities {
			if path != "none" {
				paths = append(paths, path+"-cert.pub")
			}
		}
	}
	var result []ssh.Signer
	var firstErr error
	for _, path := range paths {
		if strings.EqualFold(path, "none") {
			continue
		}
		signer, err := loadUserCertificate(expandHome(path), local, agent)
		if err != nil {
			if explicit && firstErr == nil {
				firstErr = fmt.Errorf("CertificateFile %s: %w", path, err)
			}
			continue
		}
		result = append(result, signer)
	}
	if len(result) == 0 {
		return nil, firstErr
	}
	return result, nil
}

func loadUserCertificate(path string, groups ...[]ssh.Signer) (ssh.Signer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	key, _, _, _, err := ssh.ParseAuthorizedKey(data)
	cert, ok := key.(*ssh.Certificate)
	if err != nil || !ok || cert.CertType != ssh.UserCert {
		return nil, errors.New("expected an OpenSSH user certificate")
	}
	now := uint64(time.Now().Unix())
	if now < cert.ValidAfter || now >= cert.ValidBefore {
		return nil, errors.New("certificate is outside its validity period")
	}
	for _, signers := range groups {
		for _, signer := range signers {
			if bytes.Equal(signer.PublicKey().Marshal(), cert.Marshal()) {
				return signer, nil
			}
			if bytes.Equal(signer.PublicKey().Marshal(), cert.Key.Marshal()) {
				return ssh.NewCertSigner(cert, signer)
			}
		}
	}
	return nil, errors.New("no matching private key or SSH agent identity")
}
