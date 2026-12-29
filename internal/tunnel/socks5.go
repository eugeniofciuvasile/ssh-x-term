package tunnel

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/ssh"
)

const (
	socks5SetupTimeout = 15 * time.Second
	socks5Version      = 5
	socks5AuthNone     = 0
	socks5NoMethod     = 0xff
	socks5CmdConnect   = 1

	socks5IPv4   = 1
	socks5Domain = 3
	socks5IPv6   = 4

	socks5Success            = 0
	socks5Failure            = 1
	socks5UnsupportedCommand = 7
	socks5UnsupportedAddress = 8
)

// HandleSOCKS5Conn negotiates TCP CONNECT through an established SSH gateway.
// The caller owns both the accepted socket and any returned stream.
func HandleSOCKS5Conn(client net.Conn, gateway *ssh.Client) (net.Conn, error) {
	return openSOCKS5(context.Background(), client, gateway.DialContext, nil)
}

type socksDial func(context.Context, string, string) (net.Conn, error)

// openSOCKS5 shares one setup budget across every read, reply and channel open.
// The tunnel owns the client socket and closes it on shutdown, including mid-read.
func openSOCKS5(
	parent context.Context, client net.Conn, dial socksDial, auth *proxyAuth,
) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(parent, socks5SetupTimeout)
	defer cancel()
	deadline, _ := ctx.Deadline()
	if err := client.SetDeadline(deadline); err != nil {
		return nil, err
	}
	target, err := negotiateSOCKS5(client, auth)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stream, err := dial(ctx, "tcp", target)
	if err != nil {
		_ = socksReply(client, socks5Failure)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// The gateway's error may include a private hostname or arbitrary text.
		return nil, errors.New("SOCKS5 gateway could not open the requested connection")
	}
	if err := socksReply(client, socks5Success); err != nil {
		stream.Close()
		return nil, err
	}
	if err := client.SetDeadline(time.Time{}); err != nil {
		stream.Close()
		return nil, err
	}
	return stream, nil
}

// Read only the greeting and request. A client may already have sent data
// for the destination in the same TCP segment.
func negotiateSOCKS5(client io.ReadWriter, auth *proxyAuth) (string, error) {
	var greeting [2]byte
	if _, err := io.ReadFull(client, greeting[:]); err != nil {
		return "", err
	}
	if greeting[0] != socks5Version {
		return "", errors.New("invalid SOCKS5 greeting")
	}
	methods := make([]byte, int(greeting[1]))
	if _, err := io.ReadFull(client, methods); err != nil {
		return "", err
	}
	method := auth.method()
	if bytes.IndexByte(methods, method) < 0 {
		_, _ = client.Write([]byte{socks5Version, socks5NoMethod})
		return "", errors.New("no compatible SOCKS5 authentication method")
	}
	if _, err := client.Write([]byte{socks5Version, method}); err != nil {
		return "", err
	}

	if err := auth.authenticate(client); err != nil {
		return "", err
	}

	var request [4]byte
	if _, err := io.ReadFull(client, request[:]); err != nil {
		return "", err
	}
	if request[0] != socks5Version || request[2] != 0 {
		_ = socksReply(client, socks5Failure)
		return "", errors.New("invalid SOCKS5 request header")
	}
	if request[1] != socks5CmdConnect {
		_ = socksReply(client, socks5UnsupportedCommand)
		return "", errors.New("SOCKS5 supports TCP CONNECT only")
	}
	host, err := socksHost(client, request[3])
	if err != nil {
		_ = socksReply(client, socks5UnsupportedAddress)
		return "", err
	}
	var port [2]byte
	if _, err := io.ReadFull(client, port[:]); err != nil {
		return "", err
	}
	number := binary.BigEndian.Uint16(port[:])
	if number == 0 {
		_ = socksReply(client, socks5Failure)
		return "", errors.New("invalid SOCKS5 destination port")
	}
	return net.JoinHostPort(host, strconv.Itoa(int(number))), nil
}

func socksHost(r io.Reader, kind byte) (string, error) {
	switch kind {
	case socks5IPv4:
		var ip [4]byte
		if _, err := io.ReadFull(r, ip[:]); err != nil {
			return "", err
		}
		return netip.AddrFrom4(ip).String(), nil
	case socks5IPv6:
		var ip [16]byte
		if _, err := io.ReadFull(r, ip[:]); err != nil {
			return "", err
		}
		return netip.AddrFrom16(ip).String(), nil
	case socks5Domain:
		var size [1]byte
		if _, err := io.ReadFull(r, size[:]); err != nil {
			return "", err
		}
		name := make([]byte, int(size[0]))
		if _, err := io.ReadFull(r, name); err != nil {
			return "", err
		}
		host := string(name)
		if !validSOCKSHost(host) {
			return "", errors.New("invalid SOCKS5 hostname")
		}
		return host, nil
	default:
		return "", errors.New("unsupported SOCKS5 address type")
	}
}

// Keep single-label intranet names and a final DNS root dot intact. The
// gateway resolves the name, so validation must not consult the local resolver.
func validSOCKSHost(host string) bool {
	name := strings.TrimSuffix(host, ".")
	if !utf8.ValidString(name) || len(name) > 253 || strings.ContainsAny(name, ":/\\[]@?#") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
	}
	return true
}

// SSH direct-tcpip does not report the gateway's outbound bind address.
func socksReply(w io.Writer, code byte) error {
	_, err := w.Write([]byte{socks5Version, code, 0, socks5IPv4, 0, 0, 0, 0, 0, 0})
	return err
}
