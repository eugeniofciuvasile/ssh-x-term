package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Only replace a single, unambiguous argument. Preserve the spelling, equals
// sign, whitespace, inline comment and line ending of the original directive.
var singleArgument = regexp.MustCompile(
	`^([ \t]*[a-zA-Z]+(?:[ \t]*=[ \t]*|[ \t]+))` +
		`(?:"[^"]*"|'[^']*'|[^ \t\r\n"']+)([ \t]*(?:#.*)?\r?\n?)$`,
)

type hostBlock struct {
	lines                       []string
	start, end, metadata        int
	eol                         string
	additions, markers, preview []string
}

func findHostBlock(data []byte, alias string) (*hostBlock, error) {
	b := &hostBlock{lines: strings.SplitAfter(string(data), "\n"), start: -1, eol: "\n"}
	if strings.Contains(string(data), "\r\n") {
		b.eol = "\r\n"
	}
	previous := 0
	for i, line := range b.lines {
		key, args := splitDirective(strings.TrimSpace(line))
		if key != "host" && key != "match" {
			continue
		}
		if b.start >= 0 && b.end == 0 {
			b.end = i
		}
		if key == "host" && slices.ContainsFunc(args, func(v string) bool {
			return strings.EqualFold(v, alias)
		}) {
			if len(args) != 1 || b.start >= 0 || !ValidAlias(alias) {
				return nil, errors.New("shared or repeated Host rule, edit it in the source file")
			}
			b.start, b.metadata = i, previous
		}
		previous = i + 1
	}
	if b.start < 0 {
		return nil, errors.New("edit included or multi-word Host rules in their source file")
	}
	if b.end == 0 {
		b.end = len(b.lines)
	}
	return b, nil
}

func (b *hostBlock) set(key, value string) error {
	found := -1
	for i := b.start + 1; i < b.end; i++ {
		k, args := splitDirective(strings.TrimSpace(b.lines[i]))
		if !strings.EqualFold(k, key) {
			continue
		}
		if found >= 0 || len(args) != 1 {
			return fmt.Errorf("ambiguous %s, edit it in the source file", key)
		}
		found = i
	}
	if found < 0 {
		b.additions = append(b.additions, "    "+key+" "+value)
		return nil
	}
	parts := singleArgument.FindStringSubmatch(b.lines[found])
	if parts == nil {
		return fmt.Errorf("complex %s syntax, edit it in the source file", key)
	}
	b.lines[found] = parts[1] + value + parts[2]
	return nil
}

// SXT markers are comments immediately before the Host line. They never
// enable a method disabled by PasswordAuthentication or PubkeyAuthentication.
func (b *hostBlock) mark(key string, on bool) {
	marker := "#sxt:" + key + "=" + strconv.FormatBool(on)
	for i := b.metadata; i < b.start; i++ {
		name, _, ok := strings.Cut(strings.TrimSpace(b.lines[i]), "=")
		if ok && strings.TrimSpace(name) == "#sxt:"+key {
			b.lines[i] = marker + b.eol
			return
		}
	}
	b.markers = append(b.markers, marker)
}

func (b *hostBlock) bytes() []byte {
	var out strings.Builder
	for i, line := range b.lines {
		if i == b.start {
			for _, marker := range b.markers {
				out.WriteString(marker + b.eol)
			}
		}
		out.WriteString(line)
		if i == b.start && len(b.additions) > 0 {
			if !strings.HasSuffix(line, "\n") {
				out.WriteString(b.eol)
			}
			out.WriteString(strings.Join(b.additions, b.eol) + b.eol)
		}
	}
	return []byte(out.String())
}

func changedLogin(a, b SSHConnection) bool {
	return a.Host != b.Host || a.Username != b.Username || a.Port != b.Port
}

func needsSourceEdit(a, b SSHConnection) bool {
	return changedLogin(a, b) || a.UsePassword != b.UsePassword || a.KeyFile != b.KeyFile
}

func (b *hostBlock) patch(old, next SSHConnection) error {
	if !ValidAlias(next.Host) || strings.Contains(next.Host, "%") ||
		!ValidAlias(next.Username) || strings.ContainsAny(next.Username, ":%") ||
		next.Port < 1 || next.Port > 65535 {
		return errors.New("invalid host, username or port")
	}
	if old.KeyFile != next.KeyFile {
		path := next.KeyFile
		if path == "" || path == "none" || strings.ContainsAny(path, "\"\\$%") ||
			strings.IndexFunc(path, unicode.IsControl) >= 0 {
			return errors.New("enter a literal identity file path")
		}
		if len(old.Options.IdentityFiles) > 1 {
			return errors.New("multiple identity files, edit the SSH config directly")
		}
		if err := b.set("IdentityFile", `"`+path+`"`); err != nil {
			return err
		}
		b.preview = append(b.preview, "IdentityFile   "+old.KeyFile+" → "+path)
		if !old.scopeKey {
			b.mark("scope_key", true)
		}
	}
	for _, field := range []struct{ key, before, after string }{
		{"HostName", old.Host, next.Host},
		{"User", old.Username, next.Username},
		{"Port", strconv.Itoa(old.Port), strconv.Itoa(next.Port)},
	} {
		if field.before == field.after {
			continue
		}
		if err := b.set(field.key, field.after); err != nil {
			return err
		}
		b.preview = append(b.preview, field.key+"   "+field.before+" → "+field.after)
	}
	if changedLogin(old, next) && !old.scopeLogin {
		b.mark("scope_login", true)
	}
	if old.UsePassword != next.UsePassword {
		b.mark("use_password", next.UsePassword)
		mode := "Password → Key file"
		if next.UsePassword {
			mode = "Key file → Password"
		}
		b.preview = append(b.preview, "SXT authentication   "+mode)
	}
	return nil
}
