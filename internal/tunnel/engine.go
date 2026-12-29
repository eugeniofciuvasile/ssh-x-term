package tunnel

import (
	"context"
	"io"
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
	StatusRetrying Status = "retrying"
	StatusStopped  Status = "stopped"
	StatusActive   Status = "active"
	StatusError    Status = "error"
)

// RuntimeInfo contains real-time status and traffic statistics of a tunnel.
type RuntimeInfo struct {
	Rate          RateSample
	GatewayRTT    time.Duration
	HasGatewayRTT bool
	Config        config.TunnelConfig
	Status        Status
	ActiveConns   int64
	Paused        bool
	BytesIn       int64
	BytesOut      int64
	StartedAt     time.Time
	LastError     string
	RetryAt       time.Time
	Attempt       int
}

// Recovering reports whether a listener is waiting for or making a retry.
func (rt RuntimeInfo) Recovering() bool {
	return rt.Status == StatusRetrying || rt.Status == StatusStarting && rt.Attempt > 0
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
	key         string
	log         *activityLog
	metrics     routeMetrics
	proxy       *Proxy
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
	retryAt     time.Time
	attempt     int
	retryNow    chan struct{}
	packets     []TrafficPacket
	inspecting  bool
	packetMu    sync.RWMutex
	mu          sync.RWMutex
}

// Engine manages the lifecycle of all SSH tunnels.
type Engine struct {
	activity  activityLog
	retention time.Duration
	timing    bool
	tunnels   map[string]*activeTunnel
	mu        sync.RWMutex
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
	if at.status != StatusStopped {
		at.status = StatusStopped
		at.record()
	}
	at.mu.Unlock()
	at.stopStreams()
}

func (at *activeTunnel) stopStreams() {
	at.closeOnce.Do(func() {
		at.mu.Lock()
		at.metrics = routeMetrics{}
		at.inspect(false)
		listener, client := at.listener, at.sshClient
		at.mu.Unlock()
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

	return at.runtimeInfo()
}

func (at *activeTunnel) runtimeInfo() RuntimeInfo {
	at.mu.RLock()
	defer at.mu.RUnlock()
	rtt, ok := at.metrics.gateway.latency(time.Now())
	return RuntimeInfo{
		Rate:          at.metrics.latest,
		GatewayRTT:    rtt,
		HasGatewayRTT: ok,
		Config:        at.config,
		Status:        at.status,
		ActiveConns:   atomic.LoadInt64(&at.activeConns),
		Paused:        at.proxy.isPaused(),
		BytesIn:       atomic.LoadInt64(&at.bytesIn),
		BytesOut:      atomic.LoadInt64(&at.bytesOut),
		StartedAt:     at.startedAt,
		LastError:     at.lastError,
		RetryAt:       at.retryAt,
		Attempt:       at.attempt,
	}
}

// ListAllRuntimes returns runtime info for all tracked tunnels.
func (e *Engine) ListAllRuntimes() map[string]RuntimeInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()

	res := make(map[string]RuntimeInfo)
	for id, at := range e.tunnels {
		res[id] = at.runtimeInfo()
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

// Keep the target and any untrusted server response out of the dashboard.
func (at *activeTunnel) serviceFailure() {
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.status == StatusActive && at.ctx.Err() == nil {
		at.lastError = "Service unavailable. Check the target and forwarding policy."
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
			return
		}

		go func(c net.Conn) {
			atomic.AddInt64(&at.activeConns, 1)
			defer atomic.AddInt64(&at.activeConns, -1)
			defer c.Close()
			defer context.AfterFunc(ctx, func() { c.Close() })()

			remoteConn, err := at.sshClient.SSHClient().DialContext(ctx, "tcp", targetAddr)
			if err != nil {
				at.serviceFailure()
				return
			}
			defer remoteConn.Close()

			e.pipeBidirectional(c, remoteConn, at, nil)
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
			return
		}

		go func(rc net.Conn) {
			atomic.AddInt64(&at.activeConns, 1)
			defer atomic.AddInt64(&at.activeConns, -1)
			defer rc.Close()
			defer context.AfterFunc(ctx, func() { rc.Close() })()

			localConn, err := (&net.Dialer{}).DialContext(ctx, "tcp", targetAddr)
			if err != nil {
				at.serviceFailure()
				return
			}
			defer localConn.Close()
			defer context.AfterFunc(ctx, func() { localConn.Close() })()

			e.pipeBidirectional(rc, localConn, at, nil)
		}(remoteConn)
	}
}

// copyStream transfers data from src to dst, increments counter, and records samples
func (e *Engine) copyStream(
	src io.Reader,
	dst io.Writer,
	counter *int64,
	clientBytes *atomic.Int64,
	dir DataDirection,
	at *activeTunnel,
) {
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			atomic.AddInt64(counter, int64(n))
			if clientBytes != nil {
				clientBytes.Add(int64(n))
			}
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
func (e *Engine) pipeBidirectional(
	connA, connB net.Conn, at *activeTunnel, client *proxyClient,
) {
	var sent, received *atomic.Int64
	if client != nil {
		sent, received = &client.sent, &client.received
	}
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
		e.copyStream(connA, connB, &at.bytesIn, sent, request, at)
		if tc, ok := connB.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		} else if sc, ok := connB.(ssh.Channel); ok {
			_ = sc.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()
		e.copyStream(connB, connA, &at.bytesOut, received, reply, at)
		if tc, ok := connA.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	wg.Wait()
}
