package config

import (
	"fmt"
	"strings"
)

// SSHSetting is one non-secret row of an offline SSH configuration report.
type SSHSetting struct {
	Key, Value string
}

// SSHSettings describes a resolved alias without loading keys, opening a vault
// or making a connection. Only explicitly listed fields belong in the report.
func (c SSHConnection) SSHSettings() []SSHSetting {
	o := c.Options
	if o == nil {
		return nil
	}
	var rows []SSHSetting
	add := func(key string, value any) {
		rows = append(rows, SSHSetting{Key: key, Value: fmt.Sprint(value)})
	}
	add("host", c.HostPattern)
	add("hostname", c.Host)
	add("user", c.Username)
	add("port", c.Port)
	for _, hop := range o.Jumps {
		add(
			"via",
			fmt.Sprintf("%s (%s@%s port %d)", hop.HostPattern, hop.Username, hop.Host, hop.Port),
		)
	}
	for _, reason := range o.Blocked {
		add("blocked", reason)
	}
	for _, key := range o.Ignored {
		add("ignored", key)
	}
	if o.Tag != "" {
		add("tag", o.Tag)
	}
	if o.HostKeyAlias != "" {
		add("hostkeyalias", o.HostKeyAlias)
	}
	for _, path := range o.KnownHosts {
		add("userknownhostsfile", path)
	}
	for _, path := range o.GlobalKnownHosts {
		add("globalknownhostsfile", path)
	}
	for _, key := range o.IdentityFiles {
		add("identityfile", key)
	}
	for _, cert := range o.CertificateFiles {
		add("certificatefile", cert)
	}
	if o.IdentityAgent != "" {
		add("identityagent", o.IdentityAgent)
	}
	add("identitiesonly", o.IdentitiesOnly)
	add("pubkeyauthentication", o.PublicKeyAuth)
	add("passwordauthentication", o.PasswordAuth)
	add("kbdinteractiveauthentication", o.InteractiveAuth)
	add("batchmode", o.BatchMode)
	if len(o.Preferred) > 0 {
		add("preferredauthentications", strings.Join(o.Preferred, ","))
	}
	switch o.Network {
	case "tcp4":
		add("addressfamily", "inet")
	case "tcp6":
		add("addressfamily", "inet6")
	default:
		add("addressfamily", "any")
	}
	add("connectionattempts", o.ConnectionAttempts)
	add("connecttimeout", o.ConnectTimeout)
	add("serveraliveinterval", o.ServerAliveInterval)
	add("serveralivecountmax", o.ServerAliveCountMax)
	for _, t := range c.Tunnels {
		add(
			"tunnel",
			fmt.Sprintf(
				"%s %s:%d %s:%d",
				t.Type,
				t.BindHost,
				t.BindPort,
				t.TargetHost,
				t.TargetPort,
			),
		)
	}
	return rows
}
