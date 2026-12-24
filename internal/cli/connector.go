package cli

import (
	"fmt"

	"github.com/eugeniofciuvasile/ssh-x-term/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/internal/ssh"
)

// ConnectDirect opens an interactive native shell for the selected profile.
func ConnectDirect(conn config.SSHConnection) error {
	if err := ssh.ConnectInteractive(conn); err != nil {
		return fmt.Errorf("SSH connection failed: %w", err)
	}
	return nil
}
