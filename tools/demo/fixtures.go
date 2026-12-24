package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/pkg/sftp"
)

// Recorded output is a fixed, fictional service dashboard. No input is passed
// to an operating system shell, even when running the fixture interactively.
func console(ch io.ReadWriter, user string) {
	r := bufio.NewReader(ch)
	fmt.Fprintf(
		ch,
		"\r\n  \033[1;36m%s\033[0m  /  demo cluster    \033[32mconnected\033[0m\r\n\r\n",
		user,
	)
	for {
		fmt.Fprintf(ch, "  \033[1;32m%s\033[0m \033[34m~/services\033[0m  $ ", user)
		var cmd []byte
		for {
			b, err := r.ReadByte()
			if err != nil {
				return
			}
			if b == '\r' || b == '\n' {
				break
			}
			if b >= 32 && b < 127 && len(cmd) < 100 {
				cmd = append(cmd, b)
				ch.Write([]byte{b})
			}
		}
		fmt.Fprint(ch, "\r\n")
		var lines []string
		switch string(cmd) {
		case "status":
			lines = []string{
				"SERVICE           HEALTH     LATENCY",
				"edge-router       ready         8 ms",
				"gateway           ready        12 ms",
				"auth-service      ready        16 ms",
				"metrics           ready         4 ms",
				"cache             ready         2 ms",
			}
		case "releases":
			lines = []string{
				"BUILD           REGION       STATE",
				"api-418         Dublin       online",
				"api-418         Paris        online",
				"api-418         Milan        online",
				"api-417         London       standby",
				"api-417         Lisbon       standby",
			}
		case "jobs":
			lines = []string{
				"QUEUE          DONE      WAITING",
				"images          483            0",
				"archives        221            2",
				"reports          54            0",
			}
		default:
			lines = []string{"DEMO COMMANDS", "status    releases    jobs"}
		}
		for i, line := range lines {
			color := 37
			if i == 0 {
				color = 36
			}
			fmt.Fprintf(ch, "  \033[%dm%s\033[0m\r\n", color, line)
		}
		fmt.Fprint(ch, "\r\n")
	}
}

// Pace the in-memory file server so progress, pause and resume can be seen.
type pacedFiles struct{ sftp.FileReader }
type pacedRead struct{ io.ReaderAt }

func (p pacedFiles) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	reader, err := p.FileReader.Fileread(r)
	if err != nil {
		return nil, err
	}
	return pacedRead{reader}, nil
}

func (p pacedRead) ReadAt(buf []byte, off int64) (int, error) {
	time.Sleep(12 * time.Millisecond)
	return p.ReaderAt.ReadAt(buf, off)
}

func remoteFiles() sftp.Handlers {
	h := sftp.InMemHandler()
	left, right := net.Pipe()
	fs := sftp.NewRequestServer(left, h)
	go func() { fs.Serve(); fs.Close() }()
	client, err := sftp.NewClientPipe(right, right)
	check(err)
	for i, name := range []string{
		"atlas-release.tar.gz", "build-manifest.json", "cache-index.bin", "deploy.log",
		"edge.conf", "health.json", "metrics.csv", "nginx.conf",
		"release-notes.md", "routes.yaml", "service.log", "snapshot.csv",
		"status.json", "version.txt",
	} {
		f, err := client.Create("/" + name)
		check(err)
		size := (15 - i) * 327
		if i == 0 {
			size = 12 << 20
		}
		check(f.Close())
		check(client.Truncate("/"+name, int64(size)))
	}
	check(client.Close())
	h.FileGet = pacedFiles{h.FileGet}
	return h
}
