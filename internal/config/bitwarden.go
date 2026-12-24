package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// BitwardenConfig selects the account and optional self-hosted server for login.
type BitwardenConfig struct {
	ServerURL string `json:"server_url,omitempty"`
	Email     string `json:"email,omitempty"`
}

// BitwardenManager is the vault storage adapter. The UI serializes account
// changes. The mutex protects the most recently loaded display snapshots.
type BitwardenManager struct {
	ctx                context.Context
	cancel             context.CancelFunc
	cfg                BitwardenConfig
	identity           BitwardenConfig
	dataDir            string
	session            string
	requireUnlock      bool
	vaultMutex         sync.Mutex
	items              map[string]SSHConnection
	organizations      []Organization
	collections        []Collection
	personalVault      bool
	selectedCollection *Collection
}

// NewBitwardenManager creates a vault adapter without contacting the CLI.
func NewBitwardenManager(cfg *BitwardenConfig) (*BitwardenManager, error) {
	if cfg == nil {
		return nil, errors.New("missing Bitwarden configuration")
	}
	b := &BitwardenManager{cfg: *cfg, items: make(map[string]SSHConnection)}
	if !cfg.External() {
		account, err := BitwardenAccount(cfg.ServerURL, cfg.Email)
		if err != nil {
			return nil, err
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		b.cfg = account
		b.dataDir = filepath.Join(home, ".config", "ssh-x-term", "bw", account.scope())
	}
	b.identity = b.cfg
	b.ctx, b.cancel = context.WithCancel(context.Background())
	return b, nil
}

// runBW centralizes timeouts and secret handling. Keep stdout inside the
// adapter and discard raw subprocess diagnostics, which may contain secrets.
func (b *BitwardenManager) runBW(input []byte, env []string, args ...string) ([]byte, error) {
	sso := len(args) == 2 && args[0] == "login" && args[1] == "--sso"
	timeout := time.Minute
	if sso {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(b.ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bw", args...)
	if cmd.Err != nil {
		return nil, ErrVaultCLIUnavailable
	}
	cmd.Env = cmd.Environ()
	if b.dataDir != "" {
		if err := os.MkdirAll(b.dataDir, 0700); err != nil {
			return nil, errors.New("cannot create the SXT Bitwarden profile directory")
		}
		cmd.Env = slices.DeleteFunc(cmd.Env, func(entry string) bool {
			name, _, _ := strings.Cut(entry, "=")
			switch strings.ToUpper(name) {
			case "BW_SESSION",
				"BW_CLIENTID",
				"BW_CLIENTSECRET",
				"BW_PASSWORD",
				"SXT_BW_PASSWORD",
				"BITWARDENCLI_APPDATA_DIR":
				return true
			}
			return false
		})
		cmd.Env = append(cmd.Env, "BITWARDENCLI_APPDATA_DIR="+b.dataDir)
	}
	if b.requireUnlock && b.cfg.External() {
		cmd.Env = slices.DeleteFunc(cmd.Env, func(entry string) bool {
			name, _, _ := strings.Cut(entry, "=")
			return strings.EqualFold(name, "BW_SESSION")
		})
	}
	cmd.Env = append(cmd.Env, env...)
	cmd.Stdin = bytes.NewReader(input)
	var out bytes.Buffer
	// Browser sign-in needs no CLI output. Never capture the browser URL.
	if !sso {
		cmd.Stdout = &out
	}
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("run bw %s: %w", args[0], ctx.Err())
		}
		return nil, fmt.Errorf("run bw %s: %w", args[0], err)
	}
	return out.Bytes(), nil
}

func (b *BitwardenManager) run(input []byte, args ...string) ([]byte, error) {
	session, err := b.SessionKey()
	if err != nil {
		return nil, err
	}
	return b.runBW(input, []string{"BW_SESSION=" + session}, args...)
}

func (b *BitwardenManager) authenticate(password, otp string, args ...string) error {
	if password == "" {
		return errors.New("master password required")
	}
	var input []byte
	if otp != "" {
		// bw reads its authenticator challenge from stdin and renders prompts
		// on stderr. Do not retry with the one-time code in the argument list.
		if len(otp) != 6 || strings.Trim(otp, "0123456789") != "" {
			return errors.New("expected a six-digit authenticator code")
		}
		args = append(args, "--method", "0")
		input = append([]byte(otp), '\n')
		defer clear(input)
	}
	args = append(args, "--passwordenv", "SXT_BW_PASSWORD", "--raw")
	out, err := b.runBW(input, []string{"SXT_BW_PASSWORD=" + password}, args...)
	if err != nil {
		return err
	}
	defer clear(out)
	session := strings.TrimSpace(string(out))
	if session == "" || strings.IndexFunc(session, unicode.IsSpace) >= 0 {
		return errors.New("no session returned by Bitwarden")
	}
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return err
	}
	b.session = session
	return nil
}

// Login authenticates with the configured server using an optional authenticator code.
func (b *BitwardenManager) Login(password, otp string) error {
	if b.cfg.External() {
		return errors.New("select an SXT Bitwarden profile before signing in")
	}
	if _, err := b.runBW(nil, nil, "config", "server", b.cfg.ServerURL); err != nil {
		return err
	}
	return b.authenticate(password, otp, "login", b.cfg.Email)
}

// LoginSSO delegates browser sign-in to the CLI in the configured account's
// private directory. Verify the resulting identity before offering vault unlock.
func (b *BitwardenManager) LoginSSO() error {
	if b.cfg.External() {
		return errors.New("select an SXT profile for browser sign-in")
	}
	if _, err := b.runBW(nil, nil, "config", "server", b.cfg.ServerURL); err != nil {
		return err
	}
	if _, err := b.runBW(nil, nil, "login", "--sso"); err != nil {
		return err
	}
	loggedIn, _, err := b.Status()
	if err != nil {
		return err
	}
	if !loggedIn {
		return errors.New("incomplete Bitwarden browser sign-in")
	}
	return nil
}

// Unlock creates an in-memory CLI session for an already signed-in account.
func (b *BitwardenManager) Unlock(password string) error {
	return b.authenticate(password, "", "unlock")
}

// RequireUnlock suppresses an inherited CLI session after a local vault lock.
// Call it before the first status request on a new adapter.
func (b *BitwardenManager) RequireUnlock() { b.requireUnlock = true }

// SessionKey returns the current secret for authenticated CLI operations.
func (b *BitwardenManager) SessionKey() (string, error) {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return "", err
	}
	if b.session == "" {
		return "", errors.New("no active Bitwarden session")
	}
	return b.session, nil
}

// Status checks both the CLI lock state and availability of a usable session.
func (b *BitwardenManager) Status() (loggedIn, unlocked bool, err error) {
	var env []string
	if session, err := b.SessionKey(); err == nil {
		env = []string{"BW_SESSION=" + session}
	}
	out, err := b.runBW(nil, env, "status")
	if err != nil {
		return false, false, err
	}
	var status struct{ Status, ServerURL, UserEmail string }
	if err := json.Unmarshal(out, &status); err != nil {
		return false, false, err
	}
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return false, false, err
	}
	if status.ServerURL == "" {
		status.ServerURL = BitwardenCloud
	}
	if b.cfg.External() {
		b.identity = BitwardenConfig{ServerURL: status.ServerURL, Email: status.UserEmail}
	} else if status.Status == "locked" || status.Status == "unlocked" {
		actual, err := BitwardenAccount(status.ServerURL, status.UserEmail)
		if err != nil || actual.ServerURL != b.cfg.ServerURL ||
			!strings.EqualFold(actual.Email, b.cfg.Email) {
			return false, false, ErrVaultIdentity
		}
	}
	switch status.Status {
	case "unauthenticated", "locked":
		b.session = ""
		return status.Status == "locked", false, nil
	case "unlocked":
		if b.session == "" && b.cfg.External() && !b.requireUnlock {
			b.session = os.Getenv("BW_SESSION")
		}
		return true, b.session != "", nil
	}
	return false, false, errors.New("unknown Bitwarden status")
}

// Sync refreshes the Bitwarden CLI's local vault.
func (b *BitwardenManager) Sync() error { _, err := b.run(nil, "sync"); return err }

// Close cancels pending CLI calls. This only releases SXT's adapter. It does
// not lock or log out other applications using the user's vault.
func (b *BitwardenManager) Close() {
	b.cancel()
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	b.session = ""
	clear(b.items)
	b.organizations = nil
	b.collections = nil
}

// ErrVaultCLIUnavailable indicates that the configured CLI could not be located.
var ErrVaultCLIUnavailable = errors.New("cannot find Bitwarden CLI (bw) on PATH")

// ErrVaultIdentity indicates an unexpected account or server in isolated CLI state.
var ErrVaultIdentity = errors.New("unexpected Bitwarden server or account")

// Account returns the display identity from the most recent status check.
func (b *BitwardenManager) Account() BitwardenConfig {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	return b.identity
}

// External reports whether the adapter uses the existing CLI context.
func (b *BitwardenManager) External() bool { return b.cfg.External() }
