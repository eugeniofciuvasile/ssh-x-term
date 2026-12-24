package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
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
				"SERVICE          HEALTH     P95       REQUESTS / MIN",
				"edge-router      ready       8 ms     ▂▃▃▅▆▄▃▆▆▅▄▄▆▃▅▅",
				"gateway          ready      12 ms     ▂▃▄▆▄▄▃▅▅▆▆▄▃▅▆▃",
				"auth-service     ready      16 ms     ▃▃▂▄▃▅▆▃▆▂▃▄▅▅▃▅",
				"metrics          ready       4 ms     ▂▃▅▆▄▃▂▅▆▄▅▅▃▄▆▅",
				"cache            ready       2 ms     ▃▄▆▅▆▄▂▃▄▃▃▂▅▄▃▆",
				"",
				"  5 healthy    0 degraded    99.99% uptime",
			}
		case "releases":
			lines = []string{
				"BUILD          REGION       STATE       ROLLOUT",
				"api-418        Dublin       online      ▰▰▰▰▰▰▰▰▰▰  100%",
				"api-418        Paris        online      ▰▰▰▰▰▰▰▰▰▰  100%",
				"api-418        Milan        online      ▰▰▰▰▰▰▰▰▰▰  100%",
				"api-418        London       canary      ▰▰▰▰▰▰▰▱▱▱   70%",
				"api-418        Lisbon       canary      ▰▰▰▰▰▱▱▱▱▱   50%",
				"",
				"  3 online    2 canary    0 failures",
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
			color := "38;2;211;225;239"
			switch {
			case i == 0:
				color = "1;38;2;141;190;255"
			case strings.Contains(line, "canary") && i != len(lines)-1:
				color = "38;2;255;204;122"
			case i == len(lines)-1:
				color = "1;38;2;85;230;193"
			}
			// The first non-ASCII glyph starts a trend line or a rollout bar.
			if pos := strings.IndexFunc(line, func(r rune) bool { return r > 127 }); pos >= 0 {
				graph := "38;2;85;230;193"
				if strings.Contains(line, "canary") {
					graph = "38;2;255;204;122"
				}
				line = line[:pos] + "\033[" + graph + "m" + line[pos:]
			}
			fmt.Fprintf(ch, "  \033[%sm%s\033[0m\r\n", color, line)
		}
		fmt.Fprint(ch, "\r\n")
	}
}

// Pace the in-memory file server so progress, pause and resume can be seen.
type pacedFiles struct{ sftp.FileReader }
type pacedRead struct{ io.ReaderAt }

// Fileread wraps an in-memory file to make transfer progress visible.
func (p pacedFiles) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	reader, err := p.FileReader.Fileread(r)
	if err != nil {
		return nil, err
	}
	return pacedRead{reader}, nil
}

// ReadAt introduces a small delay before serving each block.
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
