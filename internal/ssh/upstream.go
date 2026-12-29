package ssh

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// dialUpstream uses ConnectionAttempts for the TCP link only. The caller
// keeps the original SSH endpoint for host key verification and authentication.
func dialUpstream(
	ctx context.Context, p config.Upstream, o *config.SSHOptions, host string, port int,
) (net.Conn, error) {
	if o.ConnectTimeout == 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
	}
	d := diagnosticFrom(ctx)
	if _, err := netip.ParseAddr(host); err == nil {
		d.stage("Target IP")
	} else if p.LocalDNS {
		d.stage("Local DNS")
	} else {
		d.stage("Proxy DNS requested")
	}
	target, err := proxyTarget(ctx, host, o.Network, p.LocalDNS)
	if err != nil {
		return nil, err
	}
	if port < 1 || port > 65535 {
		return nil, errors.New("invalid SSH destination port")
	}
	link := *o
	link.Network = "tcp"
	d.stage("Proxy TCP")
	raw, err := dialTransport(ctx, (&net.Dialer{}).DialContext, &link, p.Address())
	if err != nil {
		return nil, fmt.Errorf("upstream TCP connection: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	conn, err := negotiateUpstream(ctx, raw, p, target, port)
	if !stop() || ctx.Err() != nil {
		raw.Close()
		return nil, context.Cause(ctx)
	}
	if err != nil {
		raw.Close()
		return nil, err
	}
	return conn, nil
}

func negotiateUpstream(
	ctx context.Context, conn net.Conn, p config.Upstream, target string, port int,
) (net.Conn, error) {
	d := diagnosticFrom(ctx)
	if p.TLS {
		d.stage("Proxy TLS")
		secured := tls.Client(conn, &tls.Config{ServerName: p.Host, MinVersion: tls.VersionTLS12})
		if err := secured.HandshakeContext(ctx); err != nil {
			return nil, errors.New("upstream TLS verification failed. Check proxy name and CA")
		}
		conn = secured
	}
	// Check the keyring only after verifying the proxy's TLS identity.
	if p.User != "" {
		d.stage("Proxy keyring")
	}
	password, err := p.Password()
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}
	switch p.Kind {
	case config.SOCKS5:
		d.stage("SOCKS5")
		if err := connectSOCKS(conn, target, port, p.User, password); err != nil {
			return nil, err
		}
		return conn, nil
	case config.HTTPConnect:
		d.stage("HTTP CONNECT")
		return connectHTTP(conn, target, port, p.User, password)
	default:
		return nil, errors.New("unsupported upstream protocol")
	}
}

func proxyTarget(ctx context.Context, host, network string, local bool) (string, error) {
	if !config.ValidProxyHost(host) {
		return "", errors.New("invalid upstream destination")
	}
	family := "ip"
	switch network {
	case "tcp4":
		family = "ip4"
	case "tcp6":
		family = "ip6"
	case "tcp":
	default:
		return "", errors.New("unsupported upstream network")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return proxyTargetIP(ip, family)
	}
	if !local {
		if family != "ip" {
			return "", errors.New("choose local DNS to enforce the configured SSH address family")
		}
		return host, nil
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, family, host)
	if err != nil || len(ips) == 0 {
		if ctx.Err() != nil {
			return "", context.Cause(ctx)
		}
		return "", errors.New("local lookup of the first SSH endpoint failed")
	}
	return proxyTargetIP(ips[0], family)
}

// The Go resolver can return IPv4-mapped IPv6 addresses. Normalize before
// checking AddressFamily and choosing the proxy's wire representation.
func proxyTargetIP(ip netip.Addr, family string) (string, error) {
	ip = ip.Unmap()
	if (family == "ip4" && !ip.Is4()) || (family == "ip6" && !ip.Is6()) {
		return "", errors.New("SSH address family mismatch")
	}
	return ip.String(), nil
}
