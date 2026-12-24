// Command demo creates disposable SSH fixtures for the README recording.
// Run it through scripts/record-demo.py. It requires a new directory, never
// executes commands, and never opens an outbound network connection.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func newKey() (ssh.Signer, ed25519.PrivateKey) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	check(err)
	key, err := ssh.NewSignerFromKey(private)
	check(err)
	return key, private
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected a new demo directory")
	}
	root := os.Args[1]
	check(os.Mkdir(root, 0700))
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	check(err)
	defer listener.Close()
	serverKey, _ := newKey()
	login, private := newKey()
	server := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), login.PublicKey().Marshal()) {
				return nil, nil
			}
			return nil, errors.New("demo key required")
		},
	}
	server.AddHostKey(serverKey)
	block, err := ssh.MarshalPrivateKey(private, "temporary demo")
	check(err)
	check(os.Mkdir(filepath.Join(root, ".ssh"), 0700))
	check(os.WriteFile(filepath.Join(root, ".ssh", "id_ed25519"), pem.EncodeToMemory(block), 0600))
	trust := knownhosts.Line([]string{listener.Addr().String()}, serverKey.PublicKey())
	check(os.WriteFile(filepath.Join(root, ".ssh", "known_hosts"), []byte(trust+"\n"), 0600))
	reserve, err := net.Listen("tcp4", "127.0.0.1:0")
	check(err)
	port := reserve.Addr().(*net.TCPAddr).Port
	seedProfiles(root, listener.Addr().(*net.TCPAddr).Port, port)
	files := remoteFiles()
	check(reserve.Close())
	fmt.Println(port)
	for {
		c, err := listener.Accept()
		check(err)
		go serve(c, server, files)
	}
}

func serve(c net.Conn, cfg *ssh.ServerConfig, files sftp.Handlers) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Minute))
	conn, channels, requests, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(requests)
	for next := range channels {
		switch next.ChannelType() {
		case "session", "direct-tcpip":
			ch, reqs, err := next.Accept()
			if err != nil {
				return
			}
			if next.ChannelType() == "direct-tcpip" {
				// Echo synthetic traffic in this channel, regardless of target.
				go ssh.DiscardRequests(reqs)
				go func() { defer ch.Close(); io.Copy(ch, ch) }()
			} else {
				go session(ch, reqs, conn.User(), files)
			}
		default:
			next.Reject(ssh.UnknownChannelType, "demo")
		}
	}
}

func session(ch ssh.Channel, reqs <-chan *ssh.Request, user string, files sftp.Handlers) {
	defer ch.Close()
	for req := range reqs {
		switch req.Type {
		case "pty-req", "window-change":
			req.Reply(true, nil)
		case "shell":
			req.Reply(true, nil)
			go ssh.DiscardRequests(reqs)
			console(ch, user)
			return
		case "subsystem":
			var sub struct{ Name string }
			if ssh.Unmarshal(req.Payload, &sub) != nil || sub.Name != "sftp" {
				req.Reply(false, nil)
				continue
			}
			req.Reply(true, nil)
			go ssh.DiscardRequests(reqs)
			fs := sftp.NewRequestServer(ch, files)
			defer fs.Close()
			fs.Serve()
			return
		default:
			req.Reply(false, nil)
		}
	}
}

func seedProfiles(root string, port, forward int) {
	dir := filepath.Join(root, ".config", "ssh-x-term")
	check(os.MkdirAll(dir, 0700))
	store := func(name string, v any) {
		data, err := json.MarshalIndent(v, "", "  ")
		check(err)
		check(os.WriteFile(filepath.Join(dir, name), data, 0600))
	}
	profiles := struct {
		Version  int                    `json:"version"`
		Profiles []config.SSHConnection `json:"profiles"`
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
		profiles.Profiles = append(profiles.Profiles, c)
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
