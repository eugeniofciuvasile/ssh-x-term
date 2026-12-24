package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/cli"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func runAlias(alias, user, file string, inspect bool) error {
	m, err := config.NewSSHConfigManager()
	if err != nil {
		return err
	}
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
	if inspect {
		o := c.Options
		fmt.Printf(
			"host %s\nhostname %s\nuser %s\nport %d\n",
			c.HostPattern,
			c.Host,
			c.Username,
			c.Port,
		)
		for _, hop := range o.Jumps {
			fmt.Printf(
				"via %s (%s@%s port %d)\n",
				hop.HostPattern,
				hop.Username,
				hop.Host,
				hop.Port,
			)
		}
		for _, key := range o.IdentityFiles {
			fmt.Println("identityfile", key)
		}
		for _, cert := range o.CertificateFiles {
			fmt.Println("certificatefile", cert)
		}
		fmt.Println("identitiesonly", o.IdentitiesOnly)
		fmt.Println("pubkeyauthentication", o.PublicKeyAuth)
		fmt.Println("passwordauthentication", o.PasswordAuth)
		fmt.Println("kbdinteractiveauthentication", o.InteractiveAuth)
		fmt.Println("batchmode", o.BatchMode)
		if len(o.Preferred) > 0 {
			fmt.Println("preferredauthentications", strings.Join(o.Preferred, ","))
		}
		if o.HostKeyAlias != "" {
			fmt.Println("hostkeyalias", o.HostKeyAlias)
		}
		for _, path := range o.KnownHosts {
			fmt.Println("userknownhostsfile", path)
		}
		fmt.Println("connectionattempts", o.ConnectionAttempts)
		fmt.Println("connecttimeout", o.ConnectTimeout)
		fmt.Println("serveraliveinterval", o.ServerAliveInterval)
		fmt.Println("serveralivecountmax", o.ServerAliveCountMax)
		for _, t := range c.Tunnels {
			fmt.Printf(
				"tunnel %s %s:%d %s:%d\n",
				t.Type,
				t.BindHost,
				t.BindPort,
				t.TargetHost,
				t.TargetPort,
			)
		}
		for _, key := range o.Ignored {
			fmt.Println("ignored", key)
		}
		if len(o.Blocked) > 0 {
			return fmt.Errorf("blocked: %s", strings.Join(o.Blocked, ", "))
		}
		return nil
	}
	return cli.ConnectDirect(c)
}
