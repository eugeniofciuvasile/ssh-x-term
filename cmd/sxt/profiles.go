package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/cli"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func openLog() (io.Closer, error) {
	path := os.Getenv("SSH_X_TERM_LOG")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir := filepath.Join(home, ".config", "ssh-x-term")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
		path = filepath.Join(dir, "sxt.log")
	}
	return tea.LogToFile(path, "")
}

// localProfiles defers all credential lookups until SSH verifies the host.
func localProfiles(system string) ([]config.SSHConnection, error) {
	manager, err := config.NewSSHConfigManager()
	if err != nil {
		return nil, err
	}
	manager.SystemConfigPath = system
	if err := manager.Load(); err != nil {
		return nil, fmt.Errorf("read profiles: %w", err)
	}
	return manager.ListConnections(), nil
}

func runInitialization(system string) error {
	profiles, err := localProfiles(system)
	if err != nil {
		return err
	}
	fmt.Printf("Found %d connection(s). No migration performed.\n", len(profiles))
	fmt.Println("Run sxt for the workspace or sxt -l for quick connect.")
	return nil
}

func runQuickConnect(system string) error {
	profiles, err := localProfiles(system)
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		fmt.Println("No saved connections. Run sxt to add one.")
		return nil
	}
	selector := cli.NewSelector(profiles)
	if _, err := tea.NewProgram(selector).Run(); err != nil {
		return err
	}
	if choice := selector.Choice(); choice != nil {
		return connect(*choice)
	}
	return nil
}

func runDirectConnect(id, system string, test bool) error {
	profiles, err := localProfiles(system)
	if err != nil {
		return err
	}
	for _, c := range profiles {
		if c.ID == id {
			if test {
				return runDiagnostic(c)
			}
			return connect(c)
		}
	}
	if test {
		return fmt.Errorf("unknown connection ID")
	}
	for _, c := range profiles {
		fmt.Fprintf(os.Stderr, "  %s  (%s)\n", theme.Label(c.Name), theme.Label(c.ID))
	}
	return fmt.Errorf("unknown connection ID %q", id)
}

func connect(c config.SSHConnection) error {
	fmt.Printf("Connecting to %s...\n", theme.Label(c.Name))
	return cli.ConnectDirect(c)
}
