package config

import (
	"fmt"
	"net"
	"path"
	"slices"
	"strconv"
	"strings"
)

// SSHOptions is an immutable snapshot of the native settings for one endpoint.
// It is resolved again for a different login and never written to profiles.json.
type SSHOptions struct {
	IdentityFiles, CertificateFiles                          []string
	IdentitiesOnly, BatchMode, StrictHostKeyChecking         bool
	IdentityAgent                                            string
	PublicKeyAuth, PasswordAuth, InteractiveAuth             bool
	Preferred                                                []string
	KnownHosts, GlobalKnownHosts                             []string
	Tag                                                      string
	HostKeyAlias                                             string
	ConnectionAttempts                                       int
	ConnectTimeout, ServerAliveInterval, ServerAliveCountMax int
	Network                                                  string
	Jumps                                                    []SSHConnection
	Blocked, Ignored                                         []string
}

type resolution struct {
	alias, localUser string
	c                SSHConnection
	o                *SSHOptions
	seen             map[string]bool
	jump             string
	matchedAlias     bool
}

// Resolve evaluates a literal destination and optional one-time user without starting a connection.
func (m *SSHConfigManager) Resolve(alias, username string) (SSHConnection, error) {
	if !ValidAlias(alias) && !(m.loaded && m.rules.metadata[strings.ToLower(alias)].ID != "") {
		return SSHConnection{}, fmt.Errorf("invalid SSH destination %q", alias)
	}
	if username != "" && (!ValidAlias(username) || strings.ContainsAny(username, ":%")) {
		return SSHConnection{}, fmt.Errorf("invalid SSH username")
	}
	// A direct alias needs no saved profiles, keyring lookup or full list.
	rules := m.rules
	if rules == nil || !m.loaded {
		var err error
		rules, err = m.parseRules()
		if err != nil {
			return SSHConnection{}, err
		}
	}
	c := rules.resolve(alias, username, 0, nil)
	if name := m.state.Overrides[c.ID].Name; name != "" {
		c.Name = name
	}
	return c, nil
}

func (r *sshRules) resolve(alias, username string, port int, stack []string) SSHConnection {
	name := strings.ToLower(alias)
	c := r.metadata[name]
	tagged := c.ID != ""
	if !tagged {
		c.ID = aliasID(alias)
	}
	if c.Name == "" {
		c.Name = alias
	}
	c.Imported = true
	c.HostPattern = alias
	c.Username, c.Port = username, port
	c.OneTime = username != "" || port != 0
	if c.OneTime {
		c.Tunnels = nil
	}
	o := &SSHOptions{
		PublicKeyAuth:       true,
		PasswordAuth:        true,
		InteractiveAuth:     true,
		Network:             "tcp",
		ConnectTimeout:      10,
		ConnectionAttempts:  1,
		ServerAliveCountMax: 3,
	}
	c.Options = o
	if slices.Contains(stack, name) || len(stack) >= 16 {
		o.Blocked = append(o.Blocked, "ProxyJump cycle or depth limit at "+alias)
		return c
	}
	s := resolution{
		alias:     alias,
		localUser: r.localUser,
		c:         c,
		o:         o,
		seen:      map[string]bool{"user": username != "", "port": port != 0},
	}
	r.root.apply(&s)
	if _, listed := r.metadata[name]; listed && !s.matchedAlias {
		o.Blocked = append(o.Blocked, "alias excluded by conditional rules")
	}
	if r.system != nil {
		r.system.apply(&s)
	}
	c = s.c
	if c.Host == "" {
		c.Host = alias
	}
	if c.Username == "" {
		c.Username = r.localUser
	}
	if c.Port == 0 {
		c.Port = 22
	}
	if !ValidAlias(c.Host) || c.Username == "" {
		o.Blocked = append(o.Blocked, "invalid endpoint")
	}
	if _, explicit := r.authSet[name]; explicit {
		if c.UsePassword {
			o.PublicKeyAuth = false
		} else {
			o.PasswordAuth = false
		}
	}
	keyHint := s.seen["identityfile"] || s.seen["certificatefile"] ||
		s.seen["pubkeyauthentication"] ||
		s.seen["identitiesonly"] ||
		s.seen["preferredauthentications"]
	c.UsePassword = o.PasswordAuth && (!o.PublicKeyAuth || !keyHint)
	if !o.PasswordAuth && !o.PublicKeyAuth && (!o.InteractiveAuth || o.BatchMode) {
		o.Blocked = append(o.Blocked, "no authentication methods enabled")
	}
	for _, paths := range [][]string{o.IdentityFiles, o.CertificateFiles, o.KnownHosts} {
		for i, path := range paths {
			paths[i] = expandPathTokens(path, alias, r.localUser, &c)
		}
	}
	o.IdentityAgent = expandPathTokens(o.IdentityAgent, alias, r.localUser, &c)
	if len(o.IdentityFiles) > 0 && o.IdentityFiles[0] != "none" {
		c.KeyFile = o.IdentityFiles[0]
	}
	if s.jump != "" && !strings.EqualFold(s.jump, "none") {
		for _, spec := range strings.Split(s.jump, ",") {
			host, login, p, err := parseJump(spec)
			if err != nil || len(o.Jumps) >= 16 {
				o.Blocked = append(o.Blocked, "invalid ProxyJump or too many hops")
				break
			}
			hop := r.resolve(host, login, p, append(stack, name))
			if len(hop.Options.Jumps) > 0 && len(o.Jumps) > 0 {
				o.Blocked = append(o.Blocked, "ambiguous nested ProxyJump at "+host)
				break
			}
			o.Jumps = append(o.Jumps, hop.Options.Jumps...)
			hop.Options.Jumps = nil
			o.Jumps = append(o.Jumps, hop)
			if len(o.Jumps) > 16 || len(hop.Options.Blocked) > 0 {
				o.Blocked = append(
					o.Blocked,
					"ProxyJump "+host+" "+strings.Join(hop.Options.Blocked, ", "),
				)
				break
			}
		}
	}
	return c
}

func parseJump(spec string) (string, string, int, error) {
	var login string
	if u, h, ok := strings.Cut(spec, "@"); ok {
		if !ValidAlias(u) {
			return "", "", 0, fmt.Errorf("invalid jump user")
		}
		login, spec = u, h
	}
	port := 0
	if strings.Contains(spec, ":") && !strings.HasSuffix(spec, "]") {
		h, p, err := net.SplitHostPort(spec)
		if err != nil {
			return "", "", 0, err
		}
		port, err = strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return "", "", 0, fmt.Errorf("invalid jump port")
		}
		spec = h
	}
	spec = strings.TrimSuffix(strings.TrimPrefix(spec, "["), "]")
	if !ValidAlias(spec) {
		return "", "", 0, fmt.Errorf("invalid jump host")
	}
	return spec, login, port, nil
}

func patterns(value string, list []string, fold bool) bool {
	matched := false
	if fold {
		value = strings.ToLower(value)
	}
	for _, p := range list {
		p, neg := strings.CutPrefix(p, "!")
		if fold {
			p = strings.ToLower(p)
		}
		ok := p == value
		if strings.ContainsAny(p, "*?") {
			ok, _ = path.Match(p, value)
		}
		if ok && neg {
			return false
		}
		matched = matched || ok
	}
	return matched
}

func (s *resolution) matches(d directive) bool {
	switch d.key {
	case "":
		return true
	case "host":
		if !patterns(s.alias, d.args, true) {
			return false
		}
		for _, p := range d.args {
			if strings.EqualFold(p, s.alias) {
				s.matchedAlias = true
			}
		}
		return true
	}
	for i := 0; i < len(d.args); i++ {
		k, neg := strings.CutPrefix(strings.ToLower(d.args[i]), "!")
		if k == "all" {
			return !neg
		}
		var value string
		switch k {
		case "host":
			value = s.c.Host
			if value == "" {
				value = s.alias
			}
		case "tagged":
			value = s.o.Tag
		case "originalhost":
			value = s.alias
		case "localuser":
			value = s.localUser
		case "user":
			value = s.c.Username
			if value == "" {
				value = s.localUser
			}
		default:
			s.o.Blocked = append(s.o.Blocked, "unsupported Match "+k)
			return false
		}
		i++
		if i >= len(d.args) {
			s.o.Blocked = append(s.o.Blocked, "incomplete Match")
			return false
		}
		matched := patterns(value, strings.Split(d.args[i], ","), strings.HasSuffix(k, "host"))
		if k == "tagged" && value == "" {
			matched = false
		}
		if matched == neg {
			return false
		}
	}
	return len(d.args) > 0
}

func (s *resolution) set(d directive) {
	k, o := d.key, s.o
	if k == "challengeresponseauthentication" {
		k = "kbdinteractiveauthentication"
	}
	if len(d.args) == 0 {
		o.Blocked = append(o.Blocked, "missing value for "+k)
		return
	}
	v := d.args[0]
	repeat := k == "identityfile" || k == "certificatefile" || strings.HasSuffix(k, "forward")
	if s.seen[k] && !repeat {
		return
	}
	s.seen[k] = true
	invalid := func() { o.Blocked = append(o.Blocked, "invalid "+k) }
	boolean := func() bool {
		switch strings.ToLower(v) {
		case "yes":
			return true
		case "no":
			return false
		}
		invalid()
		return false
	}
	number := func(limit int) int {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > limit {
			invalid()
			return 0
		}
		return n
	}
	switch k {
	case "hostname":
		s.c.Host = strings.ReplaceAll(v, "%h", s.alias)
	case "user":
		s.c.Username = v
	case "port":
		s.c.Port = number(65535)
		if s.c.Port == 0 {
			invalid()
		}
	case "identityfile":
		if !slices.Contains(o.IdentityFiles, v) {
			o.IdentityFiles = append(o.IdentityFiles, v)
		}
	case "certificatefile":
		if len(d.args) != 1 || v == "" || strings.Contains(v, "${") {
			invalid()
		} else if !slices.Contains(o.CertificateFiles, v) {
			o.CertificateFiles = append(o.CertificateFiles, v)
		}
	case "identityagent":
		o.IdentityAgent = v
	case "identitiesonly":
		o.IdentitiesOnly = boolean()
	case "batchmode":
		o.BatchMode = boolean()
	case "kbdinteractiveauthentication":
		o.InteractiveAuth = boolean()
	case "passwordauthentication":
		o.PasswordAuth = boolean()
	case "pubkeyauthentication":
		o.PublicKeyAuth = boolean()
	case "preferredauthentications":
		o.Preferred = strings.Split(strings.ToLower(v), ",")
	case "tag":
		if len(d.args) != 1 || v == "" {
			invalid()
		} else {
			o.Tag = v
		}
	case "hostkeyalias":
		o.HostKeyAlias = v
	case "globalknownhostsfile":
		for _, path := range d.args {
			if strings.Contains(path, "${") || strings.Contains(path, "%") ||
				(strings.EqualFold(path, "none") && len(d.args) > 1) {
				invalid()
				return
			}
		}
		o.GlobalKnownHosts = slices.Clone(d.args)
	case "userknownhostsfile":
		o.KnownHosts = slices.Clone(d.args)
	case "connectionattempts":
		o.ConnectionAttempts = number(100)
		if o.ConnectionAttempts == 0 {
			invalid()
		}
	case "connecttimeout":
		o.ConnectTimeout = number(86400)
	case "serveraliveinterval":
		o.ServerAliveInterval = number(86400)
	case "serveralivecountmax":
		o.ServerAliveCountMax = number(100000)
	case "addressfamily":
		switch strings.ToLower(v) {
		case "any":
		case "inet":
			o.Network = "tcp4"
		case "inet6":
			o.Network = "tcp6"
		default:
			invalid()
		}
	case "proxyjump", "proxycommand":
		if s.seen["proxy"] {
			return
		}
		s.seen["proxy"] = true
		if k == "proxyjump" {
			s.jump = v
		} else if !strings.EqualFold(v, "none") {
			o.Blocked = append(o.Blocked, "ProxyCommand is not executed")
		}
	case "stricthostkeychecking":
		o.StrictHostKeyChecking = strings.EqualFold(v, "yes") || strings.EqualFold(v, "true")
		if !o.StrictHostKeyChecking {
			o.Ignored = append(o.Ignored, k+" (strict verification enforced)")
		}
	case "localforward", "remoteforward", "dynamicforward":
		if err := s.forward(k, d.args); err != nil {
			invalid()
		}
	case "compression",
		"sendenv",
		"setenv",
		"loglevel",
		"addkeystoagent",
		"controlmaster",
		"controlpath",
		"controlpersist",
		"hashknownhosts",
		"forwardx11",
		"forwardx11trusted",
		"forwardagent",
		"tcpkeepalive",
		"updatehostkeys",
		"visualhostkey",
		"ignoreunknown",
		"requesttty",
		"gssapiauthentication":
		o.Ignored = append(o.Ignored, k)
	default:
		o.Blocked = append(o.Blocked, "unsupported "+k)
	}
}

// Import TCP forwards for explicit activation in the native tunnel manager.
// Legacy #sxt:tunnel entries can already describe the same forwarding rule.
func (s *resolution) forward(k string, args []string) error {
	kind := map[string]TunnelType{
		"localforward":   TunnelTypeLocal,
		"remoteforward":  TunnelTypeRemote,
		"dynamicforward": TunnelTypeDynamic,
	}[k]
	if kind == TunnelTypeDynamic && len(args) != 1 || kind != TunnelTypeDynamic && len(args) != 2 {
		return fmt.Errorf("invalid forward")
	}
	endpoint := func(spec string) (string, int, error) {
		h, p, err := net.SplitHostPort(spec)
		if err != nil {
			return "", 0, err
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", 0, fmt.Errorf("invalid port")
		}
		return h, n, nil
	}
	bind := args[0]
	if !strings.Contains(bind, ":") {
		bind = "127.0.0.1:" + bind
	}
	h, p, err := endpoint(bind)
	if err != nil {
		return err
	}
	if h == "*" || h == "" {
		h = "0.0.0.0"
	}
	t := TunnelConfig{
		ID:       aliasID(s.alias + " " + k + " " + strings.Join(args, " ")),
		Name:     k + " " + args[0],
		Type:     kind,
		BindHost: h,
		BindPort: p,
		Enabled:  true,
	}
	if kind != TunnelTypeDynamic {
		t.TargetHost, t.TargetPort, err = endpoint(args[1])
		if err != nil {
			return err
		}
	}
	for _, existing := range s.c.Tunnels {
		if existing.Type == kind && existing.BindHost == h && existing.BindPort == p {
			return nil
		}
	}
	s.c.Tunnels = append(s.c.Tunnels, t)
	return nil
}
