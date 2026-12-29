package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/cli"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func runAlias(alias, user, file, system string, inspect, test bool) error {
	m, err := config.NewSSHConfigManager()
	if err != nil {
		return err
	}
	m.SystemConfigPath = system
	if file != "" {
		if _, err := os.Stat(file); err != nil {
			return err
		}
		m.ConfigPath = file
	}
	c, err := m.Resolve(alias, user)
	if err != nil {
		return err
	}
	if test {
		return runDiagnostic(c)
	}
	if inspect {
		proxy, err := config.UpstreamFor(c)
		if err != nil {
			return err
		}
		if proxy != nil {
			fmt.Println("upstream", theme.Clean(proxy.Summary()))
		}
		o := c.Options
		for _, row := range c.SSHSettings() {
			if row.Key != "blocked" {
				fmt.Println(row.Key, theme.Clean(row.Value))
			}
		}
		if len(o.Blocked) > 0 {
			return fmt.Errorf("blocked: %s", theme.Clean(strings.Join(o.Blocked, ", ")))
		}
		return nil
	}
	return cli.ConnectDirect(c)
}
