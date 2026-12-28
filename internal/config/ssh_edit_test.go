package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func editFixture(t *testing.T, data string) (*SSHConfigManager, SSHConnection) {
	t.Helper()
	m := nativeFixture(t, data)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	return m, m.ListConnections()[0]
}

func requireContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s changed unexpectedly (%v)\n%s", path, err, got)
	}
}

func TestImportedProfileEdits(t *testing.T) {
	const label = "#sxt:id=stable\r\n#sxt:name=App\r\n"
	const header = "Host app  # personal\r\n"
	const rest = "    ForwardAgent no\r\n\r\nHost other\r\n  User ops"
	const original = label + "#sxt:use_password=true\r\n" + header +
		"  HostName = old.test # address\r\n\tUser login\r\n" + rest
	m, c := editFixture(t, original)
	c.Password = "previous-secret"
	c.SudoPassword = "previous-sudo"
	if edit, err := m.ReviewSSHConfig(c); err != nil || edit != nil {
		t.Fatal("unneeded config review", err)
	}
	if err := m.EditConnection(c); err != nil {
		t.Fatal(err)
	}
	requireContents(t, m.ConfigPath, original)
	c = m.ListConnections()[0]
	c.Host, c.Username, c.Port = "new.test", "deploy", 2222
	c.Name = "Local display name"
	c.UsePassword, c.KeyFile, c.Password = false, "~/.ssh/new key", "key-secret"
	if err := m.EditConnection(c); err == nil {
		t.Fatal("bypassed review")
	}
	edit, err := m.ReviewSSHConfig(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(edit.Preview(), " "), "key-secret") {
		t.Fatal("exposed credential")
	}
	requireContents(t, m.ConfigPath, original)
	backup, err := edit.Apply()
	if err != nil {
		t.Fatal(err)
	}
	requireContents(t, backup, original)
	const want = label + "#sxt:use_password=false\r\n#sxt:scope_key=true\r\n" +
		"#sxt:scope_login=true\r\n" + header +
		"    IdentityFile \"~/.ssh/new key\"\r\n    Port 2222\r\n" +
		"  HostName = new.test # address\r\n\tUser deploy\r\n" + rest
	requireContents(t, m.ConfigPath, want)
	if runtime.GOOS != "windows" {
		for _, p := range []string{backup, m.ConfigPath} {
			info, err := os.Stat(p)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatal("unsafe permissions", err)
			}
		}
	}
	got, ok := m.GetConnection("stable")
	if !ok || needsSourceEdit(got, c) || got.Name != c.Name || got.Password != "key-secret" ||
		got.SudoPassword != "" || got.Options.PasswordAuth {
		t.Fatal("incorrect login after reload")
	}
	if _, err := keyring.Get(
		keyringService,
		got.CredentialKey(""),
	); !errors.Is(
		err,
		keyring.ErrNotFound,
	) {
		t.Fatal("old login credentials followed new endpoint")
	}
	if _, err := edit.Apply(); err == nil {
		t.Fatal("accepted replay")
	}
	state, err := os.ReadFile(m.statePath)
	if err != nil || strings.Contains(string(state), "secret") {
		t.Fatal("unsafe local state", err)
	}
}

func TestEditIdentityFile(t *testing.T) {
	const head = "Host app\n  User deploy\n  IdentityFile = "
	const tail = "   # keep\nHost *\n  ServerAliveInterval 15\n"
	m, c := editFixture(t, head+"\"~/.ssh/old file\""+tail)
	c.Password = "old passphrase"
	if err := m.EditConnection(c); err != nil {
		t.Fatal(err)
	}
	c = m.ListConnections()[0]
	c.KeyFile = "~/.ssh/other"
	edit, err := m.ReviewSSHConfig(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := edit.Apply(); err != nil {
		t.Fatal(err)
	}
	requireContents(t, m.ConfigPath, "#sxt:scope_key=true\n"+head+"\"~/.ssh/other\""+tail)
	got, _ := m.GetConnection(c.ID)
	if got.Password != "" || got.Options.IdentityFiles[0] != c.KeyFile {
		t.Fatal("wrong new identity")
	}
}

func TestRejectUnsafeEdits(t *testing.T) {
	for _, data := range []string{
		"Host app shared\n",
		"Host app\nHost app\n",
		"Host app\n User a\n User b\n",
		"Host *\n User default\nHost app\n",
	} {
		m, c := editFixture(t, data)
		c.Username = "other"
		if _, err := m.ReviewSSHConfig(c); err == nil {
			t.Fatal("accepted ambiguous block", data)
		}
		requireContents(t, m.ConfigPath, data)
	}
	for _, path := range []string{"a\nHost *", "a\rUser root", "a\"b", "a\x00b", "none"} {
		m, c := editFixture(t, "Host app\n")
		c.UsePassword, c.KeyFile = false, path
		if _, err := m.ReviewSSHConfig(c); err == nil {
			t.Fatal("accepted unsafe path")
		}
	}
	m, c := editFixture(t, "Host app\n  PasswordAuthentication no\n  IdentityFile ~/.ssh/a\n")
	c.UsePassword = true
	if _, err := m.ReviewSSHConfig(c); err == nil {
		t.Fatal("enabled a disabled method")
	}
}

func TestEditFailurePreservesConfig(t *testing.T) {
	for _, failure := range []string{"config", "include", "backup", "keyring", "metadata"} {
		t.Run(failure, func(t *testing.T) {
			const source = "Host app\n  User old\nInclude defaults*\n"
			m, c := editFixture(t, source)
			c.Username, c.Password, c.Name = "new", "secret", "new name"
			edit, err := m.ReviewSSHConfig(c)
			if err != nil {
				t.Fatal(err)
			}
			want := source
			write := func(path, s string) {
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch failure {
			case "config":
				want += "# external edit"
				write(m.ConfigPath, want)
			case "include":
				write(filepath.Join(filepath.Dir(m.ConfigPath), "defaults"), "Host other")
			case "backup":
				write(filepath.Join(filepath.Dir(m.statePath), "backups"), "occupied")
			case "keyring":
				keyring.MockInitWithError(errors.New("locked"))
				defer keyring.MockInit()
			case "metadata":
				write(m.statePath, "changed")
			}
			if _, err := edit.Apply(); err == nil {
				t.Fatal("expected failure")
			}
			requireContents(t, m.ConfigPath, want)
			if _, err := keyring.Get(keyringService, secretID(edit.next)); err == nil {
				t.Fatal("credential persisted after failure")
			}
		})
	}
}
