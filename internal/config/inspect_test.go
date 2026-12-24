package config

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSSHSettingsReportsPolicyOnly(t *testing.T) {
	const marker = "synthetic-credential"
	c := SSHConnection{
		HostPattern: "example", Host: "example.invalid", Username: "demo", Port: 22,
		Password: marker, LoginPassword: marker, Passphrase: marker,
		SudoPassword: marker, PrivateKey: []byte(marker), Notes: marker,
		Options: &SSHOptions{PublicKeyAuth: true, InteractiveAuth: true},
	}
	for _, enabled := range []bool{false, true} {
		c.Options.PasswordAuth = enabled
		report := c.SSHSettings()
		var flags []string
		for _, row := range report {
			if strings.Contains(row.Value, marker) {
				t.Fatalf("credential included in %q", row.Key)
			}
			if row.Key == "passwordauthentication" {
				flags = append(flags, row.Value)
			}
		}
		if !slices.Equal(flags, []string{strconv.FormatBool(enabled)}) {
			t.Fatalf("unexpected policy for %v", enabled)
		}
		clean := withoutSecrets(c)
		if !slices.Equal(report, clean.SSHSettings()) {
			t.Fatal("stored credentials changed the offline report")
		}
	}
}
