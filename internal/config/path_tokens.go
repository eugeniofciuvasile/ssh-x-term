package config

import (
	"strconv"
	"strings"
)

// expandPathTokens expands the supported OpenSSH tokens once. Keep unknown
// tokens literal. A replacement can itself contain a percent character.
func expandPathTokens(path, alias, localUser string, c *SSHConnection) string {
	if !strings.Contains(path, "%") {
		return path
	}
	var out strings.Builder
	out.Grow(len(path))
	for {
		head, tail, found := strings.Cut(path, "%")
		out.WriteString(head)
		if !found {
			break
		}
		if tail == "" {
			out.WriteByte('%')
			break
		}
		switch tail[0] {
		case '%':
			out.WriteByte('%')
		case 'h':
			out.WriteString(c.Host)
		case 'n':
			out.WriteString(alias)
		case 'p':
			out.WriteString(strconv.Itoa(c.Port))
		case 'r':
			out.WriteString(c.Username)
		case 'u':
			out.WriteString(localUser)
		default:
			out.WriteByte('%')
			out.WriteByte(tail[0])
		}
		path = tail[1:]
	}
	return out.String()
}
