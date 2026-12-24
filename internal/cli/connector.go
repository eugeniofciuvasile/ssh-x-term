package cli

import (
	"fmt"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// ConnectDirect opens an interactive native shell for the selected profile.
func ConnectDirect(conn config.SSHConnection) error {
	if err := ssh.ConnectInteractive(conn); err != nil {
		return fmt.Errorf("SSH connection failed: %w", err)
	}
	return nil
}
