package tunnel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	sshclient "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// Status represents current operational state.
type Status string

// Tunnel states track a listener from startup through shutdown or failure.
const (
	StatusStarting Status = "starting"
	StatusStopped  Status = "stopped"
	StatusActive   Status = "active"
	StatusError    Status = "error"
)

// RuntimeInfo contains real-time status and traffic statistics of a tunnel.
type RuntimeInfo struct {
	Config      config.TunnelConfig
	Status      Status
	ActiveConns int64
	BytesIn     int64
	BytesOut    int64
	StartedAt   time.Time
	LastError   string
}

// DataDirection indicates the direction of traffic flow.
type DataDirection string

// Traffic directions are relative to the machine running SXT.
const (
	DirLocalToRemote DataDirection = "LOCAL -> REMOTE"
	DirRemoteToLocal DataDirection = "REMOTE -> LOCAL"
)

// TrafficPacket stores a captured live packet sample for inspection.
type TrafficPacket struct {
	Timestamp time.Time
	Direction DataDirection
	Length    int
	Data      []byte
}

// activeTunnel holds runtime handles for a running tunnel
type activeTunnel struct {
	ctx         context.Context
	bind        Binding
	config      config.TunnelConfig
	status      Status
	sshClient   *sshclient.Client
	listener    net.Listener
	cancel      context.CancelFunc
	closeOnce   sync.Once
	activeConns int64
	bytesIn     int64
	bytesOut    int64
	startedAt   time.Time
	lastError   string
	packets     []TrafficPacket
	inspecting  bool
	packetMu    sync.RWMutex
	mu          sync.RWMutex
}

// Engine manages the lifecycle of all SSH tunnels.
type Engine struct {
	tunnels map[string]*activeTunnel
	mu      sync.RWMutex
}

var globalEngine *Engine
var once sync.Once

// GetEngine returns the singleton tunnel engine.
func GetEngine() *Engine {
	once.Do(func() {
		globalEngine = &Engine{
			tunnels: make(map[string]*activeTunnel),
		}
	})
	return globalEngine
}

// StartTunnel reserves a listener before connecting. Cancellation tears down
// both the transport and any clients waiting on forwarded streams.
func (e *Engine) StartTunnel(
	parent context.Context,
	connConfig config.SSHConnection,
	tun config.TunnelConfig,
	policy StartPolicy,
) error {
	return e.StartTunnelWithPrompt(parent, connConfig, tun, policy, nil)
}

// StartTunnelWithPrompt binds interactive input to the SSH handshake only.
// The long-lived listener context must not retain the originating screen.
func (e *Engine) StartTunnelWithPrompt(
	parent context.Context,
	connConfig config.SSHConnection,
	tun config.TunnelConfig,
	policy StartPolicy,
	prompt sshclient.Prompt,
) error {
	if tun.Type != config.TunnelTypeLocal && tun.Type != config.TunnelTypeRemote &&
		tun.Type != config.TunnelTypeDynamic {
		return errors.New("unknown tunnel type")
	}
	bind := ListenerFor(connConfig.Host, tun)
	at, err := e.reserve(parent, connConfig.TunnelKey(tun.ID), bind, tun, policy)
	if err != nil || at == nil {
		return err
	}
	ctx := at.ctx
	stopClient := context.AfterFunc(parent, at.stop)
	fail := func(err error) error {
		stopClient()
		at.mu.Lock()
		if ctx.Err() != nil {
			at.status = StatusStopped
			err = ctx.Err()
		} else {
			at.status, at.lastError = StatusError, err.Error()
		}
		at.cancel()
		at.mu.Unlock()
		return err
	}
	addr := bind.Address()
	if tun.Type != config.TunnelTypeRemote {
		if check := CheckLocalPort(bind.host, bind.port); !check.Available {
			return fail(fmt.Errorf("cannot bind %s: %w", addr, check.Error))
		}
	}
	client, err := sshclient.NewClientContext(sshclient.WithPrompt(ctx, prompt), connConfig)
	if err != nil {
		return fail(fmt.Errorf("SSH connection failed: %w", err))
	}
	if ctx.Err() != nil {
		client.Close()
		return fail(ctx.Err())
	}
	stop := context.AfterFunc(ctx, func() { client.Close() })
	var listener net.Listener
	if tun.Type == config.TunnelTypeRemote {
		listener, err = client.SSHClient().Listen("tcp", addr)
	} else {
		listener, err = net.Listen("tcp", addr)
	}
	stop()
	if err != nil {
		client.Close()
		return fail(fmt.Errorf("cannot bind %s: %w", addr, err))
	}
	at.mu.Lock()
	if ctx.Err() != nil {
		at.mu.Unlock()
		listener.Close()
		client.Close()
		return fail(ctx.Err())
	}
	at.listener, at.sshClient = listener, client
	at.status, at.startedAt = StatusActive, time.Now()
	at.mu.Unlock()
	// Local listeners otherwise survive a lost transport and appear usable.
	go func() {
		_ = client.SSHClient().Wait()
		if ctx.Err() == nil {
			_ = listener.Close()
		}
	}()
	go func() {
		defer stopClient()
		defer at.stopStreams()
		switch tun.Type {
		case config.TunnelTypeLocal:
			e.runLocalForward(ctx, at)
		case config.TunnelTypeRemote:
			e.runRemoteForward(ctx, at)
		case config.TunnelTypeDynamic:
			e.runDynamicForward(ctx, at)
		}
		if ctx.Err() == nil {
			fail(errors.New("SSH transport or listener closed unexpectedly"))
		}
	}()
	return nil
}

// StopTunnel terminates an active tunnel.
func (e *Engine) StopTunnel(tunnelID string) error {
	e.mu.Lock()
	at := e.tunnels[tunnelID]
	delete(e.tunnels, tunnelID)
	e.mu.Unlock()
	if at != nil {
		at.stop()
	}
	return nil
}

func (at *activeTunnel) stop() {
	at.mu.Lock()
	at.cancel()
	at.status = StatusStopped
	at.mu.Unlock()
	at.stopStreams()
}

func (at *activeTunnel) stopStreams() {
	at.closeOnce.Do(func() {
		at.mu.RLock()
		listener, client := at.listener, at.sshClient
		at.mu.RUnlock()
		// Interrupt any outstanding SSH request before closing the listener.
		if client != nil {
			client.Close()
		}
		if listener != nil {
			listener.Close()
		}
	})
}

// GetRuntimeInfo retrieves status and metrics for a given tunnel.
func (e *Engine) GetRuntimeInfo(tunnelID string) RuntimeInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()

	at, exists := e.tunnels[tunnelID]
	if !exists {
		return RuntimeInfo{
			Status: StatusStopped,
		}
	}

	at.mu.RLock()
	defer at.mu.RUnlock()

	return RuntimeInfo{
		Config:      at.config,
		Status:      at.status,
		ActiveConns: atomic.LoadInt64(&at.activeConns),
		BytesIn:     atomic.LoadInt64(&at.bytesIn),
		BytesOut:    atomic.LoadInt64(&at.bytesOut),
		StartedAt:   at.startedAt,
		LastError:   at.lastError,
	}
}

// ListAllRuntimes returns runtime info for all tracked tunnels.
func (e *Engine) ListAllRuntimes() map[string]RuntimeInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()

	res := make(map[string]RuntimeInfo)
	for id, at := range e.tunnels {
		at.mu.RLock()
		res[id] = RuntimeInfo{
			Config:      at.config,
			Status:      at.status,
			ActiveConns: atomic.LoadInt64(&at.activeConns),
			BytesIn:     atomic.LoadInt64(&at.bytesIn),
			BytesOut:    atomic.LoadInt64(&at.bytesOut),
			StartedAt:   at.startedAt,
			LastError:   at.lastError,
		}
		at.mu.RUnlock()
	}
	return res
}

// StopAll terminates all active tunnels.
func (e *Engine) StopAll() {
	e.mu.Lock()
	running := e.tunnels
	e.tunnels = make(map[string]*activeTunnel)
	e.mu.Unlock()
	for _, at := range running {
		at.stop()
	}
}

// runLocalForward handles Local Port Forwarding (-L)
func (e *Engine) runLocalForward(ctx context.Context, at *activeTunnel) {
	listener := at.listener
	targetHost := at.config.TargetHost
	if targetHost == "" {
		targetHost = "127.0.0.1"
	}
	targetAddr := net.JoinHostPort(targetHost, strconv.Itoa(at.config.TargetPort))

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				log.Printf("[Tunnel %s] Accept error: %v", at.config.Name, err)
				return
			}
		}

		go func(c net.Conn) {
			atomic.AddInt64(&at.activeConns, 1)
			defer atomic.AddInt64(&at.activeConns, -1)
			defer c.Close()
			defer context.AfterFunc(ctx, func() { c.Close() })()

			remoteConn, err := at.sshClient.SSHClient().DialContext(ctx, "tcp", targetAddr)
			if err != nil {
				log.Printf("[Tunnel %s] Dial to %s failed: %v", at.config.Name, targetAddr, err)
				at.mu.Lock()
				at.lastError = fmt.Sprintf("Dial to %s failed: %v", targetAddr, err)
				at.mu.Unlock()
				return
			}
			defer remoteConn.Close()

			e.pipeBidirectional(c, remoteConn, at)
		}(clientConn)
	}
}

// runRemoteForward handles Remote Port Forwarding (-R)
func (e *Engine) runRemoteForward(ctx context.Context, at *activeTunnel) {
	listener := at.listener
	targetHost := at.config.TargetHost
	if targetHost == "" {
		targetHost = "127.0.0.1"
	}
	targetAddr := net.JoinHostPort(targetHost, strconv.Itoa(at.config.TargetPort))

	for {
		remoteConn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				log.Printf("[Remote Tunnel %s] Accept error: %v", at.config.Name, err)
				return
			}
		}

		go func(rc net.Conn) {
			atomic.AddInt64(&at.activeConns, 1)
			defer atomic.AddInt64(&at.activeConns, -1)
			defer rc.Close()
			defer context.AfterFunc(ctx, func() { rc.Close() })()

			localConn, err := (&net.Dialer{}).DialContext(ctx, "tcp", targetAddr)
			if err != nil {
				log.Printf(
					"[Remote Tunnel %s] Local dial to %s failed: %v",
					at.config.Name,
					targetAddr,
					err,
				)
				return
			}
			defer localConn.Close()
			defer context.AfterFunc(ctx, func() { localConn.Close() })()

			e.pipeBidirectional(rc, localConn, at)
		}(remoteConn)
	}
}

// runDynamicForward handles Dynamic SOCKS5 Forwarding (-D)
func (e *Engine) runDynamicForward(ctx context.Context, at *activeTunnel) {
	listener := at.listener

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				log.Printf("[Dynamic Tunnel %s] Accept error: %v", at.config.Name, err)
				return
			}
		}

		go func(c net.Conn) {
			atomic.AddInt64(&at.activeConns, 1)
			defer atomic.AddInt64(&at.activeConns, -1)
			defer c.Close()
			defer context.AfterFunc(ctx, func() { c.Close() })()

			targetConn, err := HandleSOCKS5Conn(c, at.sshClient.SSHClient())
			if err != nil {
				log.Printf("[Dynamic Tunnel %s] SOCKS5 handshake error: %v", at.config.Name, err)
				return
			}
			defer targetConn.Close()

			e.pipeBidirectional(c, targetConn, at)
		}(clientConn)
	}
}

// copyStream transfers data from src to dst, increments counter, and records samples
func (e *Engine) copyStream(
	src io.Reader,
	dst io.Writer,
	counter *int64,
	dir DataDirection,
	at *activeTunnel,
) {
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			atomic.AddInt64(counter, int64(n))
			if at != nil {
				at.RecordPacket(dir, buf[:n])
			}
			if _, werr := dst.Write(buf[:n]); werr != nil {
				break
			}
		}
		if err != nil {
			break
		}
	}
}

// pipeBidirectional proxies data between two connections and tracks byte metrics
func (e *Engine) pipeBidirectional(connA, connB net.Conn, at *activeTunnel) {
	var wg sync.WaitGroup
	wg.Add(2)

	// connA is the accepted connection. Its location depends on which
	// end is listening. Byte counters always follow request and reply order.
	request, reply := DirLocalToRemote, DirRemoteToLocal
	if at.config.Type == config.TunnelTypeRemote {
		request, reply = DirRemoteToLocal, DirLocalToRemote
	}
	go func() {
		defer wg.Done()
		e.copyStream(connA, connB, &at.bytesIn, request, at)
		if tc, ok := connB.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		} else if sc, ok := connB.(ssh.Channel); ok {
			_ = sc.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()
		e.copyStream(connB, connA, &at.bytesOut, reply, at)
		if tc, ok := connA.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	wg.Wait()
}
