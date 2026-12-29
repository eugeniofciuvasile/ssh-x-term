package ssh

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
)

var errProxyLogin = errors.New("upstream proxy login rejected")

// connectSOCKS offers only the selected method. A proxy cannot silently
// substitute anonymous access when the operator selected a login.
func connectSOCKS(rw io.ReadWriter, host string, port int, user, password string) error {
	method := byte(0)
	if user != "" {
		method = 2
	}
	if _, err := rw.Write([]byte{5, 1, method}); err != nil {
		return err
	}
	var answer [2]byte
	if _, err := io.ReadFull(rw, answer[:]); err != nil || answer != [2]byte{5, method} {
		return errors.New("SOCKS5 proxy rejected the configured method")
	}
	if method == 2 {
		frame := make([]byte, 0, len(user)+len(password)+3)
		frame = append(frame, 1, byte(len(user)))
		frame = append(frame, user...)
		frame = append(frame, byte(len(password)))
		frame = append(frame, password...)
		_, err := rw.Write(frame)
		clear(frame)
		if err != nil {
			return errors.New("cannot send SOCKS5 login")
		}
		if _, err := io.ReadFull(rw, answer[:]); err != nil || answer != [2]byte{1, 0} {
			return fmt.Errorf("SOCKS5: %w", errProxyLogin)
		}
	}
	request := []byte{5, 1, 0}
	if ip, err := netip.ParseAddr(host); err == nil {
		if ip.Is4() {
			request = append(request, 1)
		} else {
			request = append(request, 4)
		}
		request = append(request, ip.AsSlice()...)
	} else {
		if len(host) == 0 || len(host) > 255 {
			return errors.New("invalid SOCKS5 target name")
		}
		request = append(request, 3, byte(len(host)))
		request = append(request, host...)
	}
	request = binary.BigEndian.AppendUint16(request, uint16(port))
	if _, err := rw.Write(request); err != nil {
		return err
	}
	var header [4]byte
	if _, err := io.ReadFull(rw, header[:]); err != nil || header[0] != 5 || header[2] != 0 {
		return errors.New("invalid SOCKS5 reply")
	}
	if header[1] != 0 {
		return fmt.Errorf("SOCKS5 proxy refused connection (code %d)", header[1])
	}
	var size int64
	switch header[3] {
	case 1:
		size = 4
	case 4:
		size = 16
	case 3:
		if _, err := io.ReadFull(rw, answer[:1]); err != nil || answer[0] == 0 {
			return errors.New("invalid SOCKS5 bind address")
		}
		size = int64(answer[0])
	default:
		return errors.New("unsupported SOCKS5 reply address")
	}
	_, err := io.CopyN(io.Discard, rw, size+2)
	return err
}

type prefetchedConn struct {
	net.Conn
	reader io.Reader
}

func (c *prefetchedConn) Read(b []byte) (int, error) { return c.reader.Read(b) }

// connectHTTP never follows redirects or reports untrusted headers, reason
// phrases or bodies. The first SSH banner can arrive with the 2xx response.
func connectHTTP(conn net.Conn, host string, port int, user, password string) (net.Conn, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	req := &http.Request{
		Method: http.MethodConnect, URL: &url.URL{Opaque: addr}, Host: addr,
		Header: make(http.Header),
	}
	if user != "" {
		basic := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
		req.Header.Set("Proxy-Authorization", "Basic "+basic)
	}
	if err := req.Write(conn); err != nil {
		return nil, errors.New("could not write HTTP CONNECT request")
	}
	r := bufio.NewReader(io.LimitReader(conn, 32<<10))
	for {
		response, err := http.ReadResponse(r, req)
		if err != nil {
			return nil, errors.New("invalid or oversized HTTP CONNECT reply")
		}
		code := response.StatusCode
		if code >= 100 && code < 200 && code != 101 {
			continue
		}
		if code == http.StatusProxyAuthRequired {
			return nil, fmt.Errorf("HTTP CONNECT: %w", errProxyLogin)
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("HTTP CONNECT refused (status %d)", code)
		}
		break
	}
	if n := r.Buffered(); n > 0 {
		prefix, _ := r.Peek(n)
		return &prefetchedConn{conn, io.MultiReader(bytes.NewReader(prefix), conn)}, nil
	}
	return conn, nil
}
