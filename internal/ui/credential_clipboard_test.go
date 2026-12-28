package ui

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestClipboardVerifierLifetime(t *testing.T) {
	var value string
	c := &credentialClipboard{
		read:  func() (string, error) { return value, nil },
		write: func(s string) error { value = s; return nil },
	}
	copyValue := func() {
		t.Helper()
		if _, err := c.copy("fixture", time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	copyValue()
	firstSalt, firstVerifier, firstID := c.salt, c.verifier, c.generation
	snapshot := bytes.Clone(firstVerifier)
	copyValue()
	if c.salt == firstSalt || bytes.Equal(c.verifier, snapshot) {
		t.Fatal("reused comparison data")
	}
	if !bytes.Equal(firstVerifier, make([]byte, len(firstVerifier))) {
		t.Fatal("previous verifier retained")
	}
	if err := c.clear(firstID); err != nil || value != "fixture" || c.verifier == nil {
		t.Fatal("stale timer affected the current copy")
	}
	if err := c.clear(0); err != nil || value != "" || c.verifier != nil || c.salt != [16]byte{} {
		t.Fatal("lock did not release the current copy")
	}
	copyValue()
	cmd, err := c.copy("disabled", 0)
	if err != nil || cmd != nil || c.verifier != nil || c.salt != [16]byte{} {
		t.Fatal("disabled timer retained comparison data")
	}
}

func TestClipboardRecheck(t *testing.T) {
	for _, scenario := range []string{"changed", "read error", "write error"} {
		t.Run(scenario, func(t *testing.T) {
			var value string
			reads := 0
			failure := errors.New("clipboard unavailable")
			c := &credentialClipboard{
				read: func() (string, error) {
					reads++
					if reads == 2 {
						switch scenario {
						case "changed":
							value = "newer"
						case "read error":
							return "", failure
						}
					}
					return value, nil
				},
				write: func(s string) error {
					if s == "" && scenario == "write error" {
						return failure
					}
					value = s
					return nil
				},
			}
			if _, err := c.copy("fixture", time.Second); err != nil {
				t.Fatal(err)
			}
			err := c.clear(c.generation)
			if scenario == "changed" {
				if err != nil || value != "newer" {
					t.Fatal("newer clipboard was overwritten")
				}
			} else if !errors.Is(err, failure) || value != "fixture" {
				t.Fatal("provider failure lost")
			}
			if reads != 2 || c.verifier != nil || c.salt != [16]byte{} {
				t.Fatal("comparison state survived expiry")
			}
		})
	}
}
