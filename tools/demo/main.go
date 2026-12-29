// Command demo creates disposable SSH fixtures for the README recording.
// Run it through scripts/record-demo.py. It requires a new directory, never
// executes commands, and never opens an outbound network connection.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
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
	proxy, err := net.Listen("tcp4", "127.0.0.1:0")
	check(err)
	seedProfiles(root, listener.Addr().(*net.TCPAddr).Port, port, proxy.Addr().(*net.TCPAddr).Port)
	check(proxy.Close())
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
