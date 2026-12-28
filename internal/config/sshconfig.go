package config

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ValidAlias limits discovery to literal destinations. No option arguments,
// user prefixes, wildcard rules, negations or shell syntax.
func ValidAlias(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, ch := range s {
		if ch <= ' ' || strings.ContainsRune("!@*?\\/\"'`$;&|<>(){}#=,", ch) || ch == 127 {
			return false
		}
	}
	return true
}

// splitDirective handles optional '=' and quoted paths for the discovery
// subset. Semantic validation happens during resolution.
func splitDirective(line string) (string, []string) {
	i := strings.IndexAny(line, " \t=")
	if i < 0 {
		return strings.ToLower(line), nil
	}
	key := strings.ToLower(line[:i])
	value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line[i:]), "="))
	var fields []string
	var word strings.Builder
	var quote byte
	for i := 0; i < len(value); i++ {
		b := value[i]
		switch {
		case b == '\\' && i+1 < len(value) && strings.ContainsRune("\\\"' \t", rune(value[i+1])):
			i++
			word.WriteByte(value[i])
		case quote != 0:
			if b == quote {
				quote = 0
			} else {
				word.WriteByte(b)
			}
		case b == '"' || b == '\'':
			quote = b
		case b == '#' && word.Len() == 0:
			return key, fields
		case b == ' ' || b == '\t':
			if word.Len() > 0 {
				fields = append(fields, word.String())
				word.Reset()
			}
		default:
			word.WriteByte(b)
		}
	}
	if word.Len() > 0 {
		fields = append(fields, word.String())
	}
	return key, fields
}

func readMetadata(c *SSHConnection, key, value string) {
	switch key {
	case "id":
		c.ID = value
	case "name":
		c.Name = value
	case "notes":
		c.Notes = value
	case "public_key":
		c.PublicKey = value
	case "organization_id":
		c.OrganizationID = value
	case "scope_login":
		c.scopeLogin = value == "true"
	case "scope_key":
		c.scopeKey = value == "true"
	case "use_password":
		c.UsePassword = value == "true"
	case "pinned":
		c.Pinned = value == "true"
	case "order":
		c.Order, _ = strconv.Atoi(value)
	case "tunnel":
		var t TunnelConfig
		if json.Unmarshal([]byte(value), &t) == nil {
			c.Tunnels = append(c.Tunnels, t)
		}
	}
}

// Keep file order for first-value-wins while indexing literal Host blocks.
// A large list of unrelated aliases should not require quadratic work.
type sshRules struct {
	sources      map[string][sha256.Size]byte
	localUser    string
	files        int
	root, system *ruleFile
	aliases      []string
	metadata     map[string]SSHConnection
	authSet      map[string]bool
	repeated     map[string]bool
}

type ruleFile struct {
	general []*section
	literal map[string][]*section
}

type section struct {
	line      int
	condition directive
	fields    []directive
}

type directive struct {
	key      string
	args     []string
	includes []*ruleFile
}

// Include paths are relative to the root file of each source, even inside a
// nested include. Only the user source contributes aliases and SXT metadata.
type sshSource struct {
	candidate []byte
	dir       string
	system    bool
}

func (m *SSHConfigManager) parseRules() (*sshRules, error) {
	return m.parseCandidate(nil)
}

// parseCandidate runs the normal resolver against an in-memory personal config.
func (m *SSHConfigManager) parseCandidate(data []byte) (*sshRules, error) {
	r := &sshRules{
		sources:  make(map[string][sha256.Size]byte),
		metadata: make(map[string]SSHConnection),
		authSet:  make(map[string]bool),
		repeated: make(map[string]bool),
	}
	if u, err := user.Current(); err == nil {
		r.localUser = u.Username
	}
	source := sshSource{dir: filepath.Dir(m.ConfigPath), candidate: data}
	file, err := r.read(m.ConfigPath, 0, source)
	if err != nil {
		return nil, err
	}
	r.root = file
	if path := m.SystemConfigPath; path != "" {
		source := sshSource{dir: filepath.Dir(path), system: true}
		r.system, err = r.read(path, 0, source)
		if err != nil {
			return nil, fmt.Errorf("read system SSH configuration: %w", err)
		}
	}
	return r, nil
}

func aliasID(alias string) string {
	sum := sha256.Sum256([]byte("openssh\x00" + strings.ToLower(alias)))
	return fmt.Sprintf("ssh-%x", sum[:16])
}

func (r *sshRules) read(path string, depth int, source sshSource) (*ruleFile, error) {
	if depth > 16 || r.files >= 4096 {
		return nil, fmt.Errorf("SSH Include limit exceeded at %s", path)
	}
	file := &ruleFile{literal: make(map[string][]*section)}
	info, err := os.Stat(path)
	if depth == 0 && !source.system && errors.Is(err, os.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular SSH configuration file at %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r.files++
	var input io.Reader = f
	if depth == 0 && source.candidate != nil {
		input = bytes.NewReader(source.candidate)
	}
	digest := sha256.New()
	scanner := bufio.NewScanner(io.TeeReader(input, digest))
	scanner.Buffer(nil, 1024*1024)
	current := &section{}
	file.general = append(file.general, current)
	var meta SSHConnection
	var authSet bool
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if field, ok := strings.CutPrefix(line, "#sxt:"); ok && !source.system {
			if k, v, ok := strings.Cut(field, "="); ok {
				readMetadata(&meta, strings.TrimSpace(k), strings.TrimSpace(v))
				if strings.TrimSpace(k) == "use_password" {
					authSet = true
				}
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, args := splitDirective(line)
		// Older SXT writers used the display name verbatim as the Host
		// argument. Only collapse words when both pieces of SXT metadata
		// identify the same label. Untagged "Host a b" remains two aliases.
		legacy := key == "host" && meta.ID != "" && strings.Contains(meta.Name, " ") &&
			strings.Join(args, " ") == strings.Join(strings.Fields(meta.Name), " ")
		if legacy {
			args = []string{meta.Name}
		}
		d := directive{key: key, args: args}
		switch key {
		case "host", "match":
			current = &section{line: lineNo, condition: d}
			if key == "host" && !source.system {
				for _, alias := range args {
					if !legacy && !ValidAlias(alias) {
						continue
					}
					lower := strings.ToLower(alias)
					if _, ok := r.metadata[lower]; ok {
						r.repeated[lower] = true
					} else {
						r.aliases = append(r.aliases, alias)
						r.metadata[lower] = meta
						if authSet {
							r.authSet[lower] = true
						}
					}
					meta, authSet = SSHConnection{}, false
				}
			}
			meta, authSet = SSHConnection{}, false
			if key == "host" && len(args) == 1 && (legacy || ValidAlias(args[0])) {
				lower := strings.ToLower(args[0])
				file.literal[lower] = append(file.literal[lower], current)
			} else {
				file.general = append(file.general, current)
			}
			continue
		case "include":
			for _, pattern := range args {
				if strings.ContainsAny(pattern, "%$") ||
					(strings.HasPrefix(pattern, "~") && !strings.HasPrefix(pattern, "~/")) {
					d.key = "dynamic-include"
					continue
				}
				if strings.HasPrefix(pattern, "~/") {
					home, err := os.UserHomeDir()
					if err != nil {
						return nil, err
					}
					pattern = filepath.Join(home, pattern[2:])
				} else if !filepath.IsAbs(pattern) {
					pattern = filepath.Join(source.dir, pattern)
				}
				paths, err := filepath.Glob(pattern)
				if err != nil {
					return nil, fmt.Errorf("invalid Include in %s:%d: %w", path, lineNo, err)
				}
				for _, child := range paths {
					nested, err := r.read(child, depth+1, source)
					if err != nil {
						return nil, err
					}
					d.includes = append(d.includes, nested)
				}
			}
		}
		current.fields = append(current.fields, d)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	r.sources[path] = [sha256.Size]byte(digest.Sum(nil))
	return file, nil
}

func (f *ruleFile) apply(s *resolution) {
	sections := slices.Concat(f.general, f.literal[strings.ToLower(s.alias)])
	slices.SortFunc(sections, func(a, b *section) int { return cmp.Compare(a.line, b.line) })
	for _, block := range sections {
		if !s.matches(block.condition) {
			continue
		}
		for _, d := range block.fields {
			if d.key == "include" {
				for _, child := range d.includes {
					child.apply(s)
				}
			} else {
				s.set(d)
			}
		}
	}
}
