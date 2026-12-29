package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// The first host is a real imported alias, so the inspector and alternate
// login picker exercise production resolution inside the disposable home.
func writeAlias(root string, c config.SSHConnection) {
	var file bytes.Buffer
	fmt.Fprintf(&file, "#sxt:id=%s\n#sxt:name=%s\n#sxt:pinned=true\n", c.ID, c.Name)
	for _, rule := range c.Tunnels {
		data, err := json.Marshal(rule)
		check(err)
		fmt.Fprintf(&file, "#sxt:tunnel=%s\n", data)
	}
	fmt.Fprintf(&file, `Host atlas
    HostName %s
    User %s
    Port %d
    Tag edge
    IdentityAgent none
    IdentityFile %s
    IdentitiesOnly yes
    PasswordAuthentication no
    ServerAliveInterval 30
`, c.Host, c.Username, c.Port, c.KeyFile)
	check(os.WriteFile(filepath.Join(root, ".ssh", "config"), file.Bytes(), 0600))
}

func seedProfiles(root string, port, forward, proxy int) {
	dir := filepath.Join(root, ".config", "ssh-x-term")
	check(os.MkdirAll(dir, 0700))
	store := func(name string, v any) {
		data, err := json.MarshalIndent(v, "", "  ")
		check(err)
		check(os.WriteFile(filepath.Join(dir, name), data, 0600))
	}
	profiles := struct {
		Version   int                        `json:"version"`
		Profiles  []config.SSHConnection     `json:"profiles"`
		Overrides map[string]map[string]bool `json:"overrides"`
	}{Version: 1}
	tags := config.HostTags{Version: 1, Order: config.TagNumberOrder,
		Labels:      []string{"Edge", "Compute", "Data", "Studio"},
		Assignments: map[string][]string{}}
	names := []string{
		"Atlas Gateway", "Beacon API", "Cobalt Worker", "Denver Relay",
		"Oslo Ingress", "Lisbon Router", "Atlas Scheduler", "Render Pool",
		"Quartz Indexer", "Metrics Stream", "Postgres Primary", "Postgres Replica",
		"Redis Cache", "Object Archive", "Analytics Store", "Build Runner",
		"Preview Server", "Release Mirror", "Design Sandbox", "Docs Preview",
	}
	for i, name := range names {
		c := config.SSHConnection{ID: fmt.Sprintf("demo-%02d", i), Name: name,
			Host:     fmt.Sprintf("192.0.2.%d", i+10),
			Username: []string{"ops", "deploy", "data", "studio"}[i/5], Port: 22, Order: i,
			Pinned: i < 2, Favorite: i < 3 || i == 10 || i == 15}
		if i < 3 {
			c.Host = "127.0.0.1"
			c.KeyFile = "~/.ssh/id_ed25519"
			c.Port = port
			c.Username = []string{"atlas", "beacon", "cobalt"}[i]
		}
		if i == 0 {
			c.Tunnels = []config.TunnelConfig{
				{ID: "demo-db", Name: "Metrics stream", Type: config.TunnelTypeLocal,
					BindHost: "127.0.0.1", BindPort: forward,
					TargetHost: "metrics.internal", TargetPort: 9090, Enabled: true},
				{ID: "demo-preview", Name: "Preview service", Type: config.TunnelTypeRemote,
					BindHost: "127.0.0.1", BindPort: 8080,
					TargetHost: "127.0.0.1", TargetPort: 3000, Enabled: true},
			}
		}
		if i == 1 || i == 2 {
			c.Tunnels = []config.TunnelConfig{{
				ID:   fmt.Sprintf("demo-extra-%d", i),
				Name: []string{"API preview", "Job monitor"}[i-1],
				Type: config.TunnelTypeLocal, BindHost: "127.0.0.1", BindPort: 8090 + i,
				TargetHost: "app.example.invalid", TargetPort: 8080, Enabled: true,
			}}
		}
		if i == 1 {
			c.Tunnels = append(c.Tunnels, config.TunnelConfig{
				ID: "demo-proxy", Name: "Studio relay", Type: config.TunnelTypeDynamic,
				BindHost: "127.0.0.1", BindPort: proxy, MaxClients: 8, Enabled: true,
			})
		}
		if i == 0 {
			writeAlias(root, c)
			profiles.Overrides = map[string]map[string]bool{c.ID: {"favorite": true}}
		} else {
			profiles.Profiles = append(profiles.Profiles, c)
		}
		tags.Set(c, []string{tags.Labels[i/5]})
	}
	store("profiles.json", profiles)
	store("tags-v1.json", tags)
	settings := config.DefaultSettings()
	settings.PopupSeconds = 3
	store("settings.json", settings)
	local := filepath.Join(root, "studio")
	check(os.Mkdir(local, 0700))
	for _, name := range []string{
		"assets",
		"builds",
		"charts",
		"config",
		"docs",
		"packages",
		"services",
		"tests",
	} {
		check(os.Mkdir(filepath.Join(local, name), 0700))
	}
	for i, name := range []string{
		"CHANGELOG.md", "Dockerfile", "Makefile", "README.md",
		"atlas.yml", "compose.yml", "go.mod", "go.sum",
		"pipeline.json", "release.toml", "routes.yaml",
	} {
		check(
			os.WriteFile(
				filepath.Join(local, name),
				bytes.Repeat([]byte("sample\n"), 41+i*i*3),
				0600,
			),
		)
	}
}
