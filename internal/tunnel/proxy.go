package tunnel

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// ProxyClient is a point-in-time view of one SOCKS5 connection. Sent counts
// bytes from the client toward the gateway. Received counts the reverse path.
type ProxyClient struct {
	ID             uint64
	StartedAt      time.Time
	State          string
	Destination    string
	Sent, Received int64
}

// ProxySnapshot contains only live clients of one listener instance.
type ProxySnapshot struct {
	MaxClients       int
	PasswordRequired bool
	Address          string
	Paused           bool
	Clients          []ProxyClient
}

type proxyClient struct {
	id                 uint64
	started            time.Time
	ctx                context.Context
	cancel             context.CancelFunc
	state, destination string
	sent, received     atomic.Int64
}

// Proxy owns the clients of a single listener start. A handle never transfers
// to a replacement listener, even if the saved route and port are identical.
type Proxy struct {
	limit        int
	auth         *proxyAuth
	ctx          context.Context
	key, address string
	mu           sync.Mutex
	paused       bool
	next         uint64
	clients      map[uint64]*proxyClient
}

func newProxy(ctx context.Context, key, address string) *Proxy {
	return &Proxy{ctx: ctx, key: key, address: address, clients: make(map[uint64]*proxyClient)}
}

// Proxy returns the running SOCKS5 listener or nil for any other route.
func (e *Engine) Proxy(key string) *Proxy {
	e.mu.RLock()
	defer e.mu.RUnlock()
	at := e.tunnels[key]
	if at == nil {
		return nil
	}
	at.mu.RLock()
	defer at.mu.RUnlock()
	if at.status != StatusActive || at.ctx.Err() != nil {
		return nil
	}
	return at.proxy
}

// StopProxy stops only the listener that the operator reviewed.
func (e *Engine) StopProxy(p *Proxy) bool {
	if p == nil {
		return false
	}
	e.mu.Lock()
	at := e.tunnels[p.key]
	if at == nil || at.proxy != p {
		e.mu.Unlock()
		return false
	}
	delete(e.tunnels, p.key)
	e.mu.Unlock()
	at.stop()
	return true
}

// Snapshot omits destination names unless requested. No statistics depend
// on packet sampling and no disconnected clients are kept for history.
func (p *Proxy) Snapshot(reveal bool) (ProxySnapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctx.Err() != nil {
		return ProxySnapshot{}, false
	}
	s := ProxySnapshot{
		Address: p.address, Paused: p.paused,
		MaxClients: p.limit, PasswordRequired: p.auth != nil,
		Clients: make([]ProxyClient, 0, len(p.clients)),
	}
	for _, c := range p.clients {
		row := ProxyClient{
			ID: c.id, StartedAt: c.started, State: c.state,
			Sent: c.sent.Load(), Received: c.received.Load(),
		}
		if reveal {
			row.Destination = c.destination
		}
		s.Clients = append(s.Clients, row)
	}
	return s, true
}

// SetPaused refuses new admissions while keeping the listener bound. Clients
// that were already admitted may complete their handshake and continue.
func (p *Proxy) SetPaused(paused bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctx.Err() != nil {
		return false
	}
	p.paused = paused
	return true
}

func (p *Proxy) isPaused() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused
}

// Disconnect cancels just the selected request, including an incomplete handshake.
func (p *Proxy) Disconnect(id uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	c := p.clients[id]
	if c == nil || c.ctx.Err() != nil {
		return false
	}
	c.state = "Closing"
	c.cancel()
	return true
}

func (p *Proxy) admit() *proxyClient {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.paused || p.ctx.Err() != nil || (p.limit > 0 && len(p.clients) >= p.limit) {
		return nil
	}
	p.next++
	ctx, cancel := context.WithCancel(p.ctx)
	c := &proxyClient{id: p.next, started: time.Now(), ctx: ctx, cancel: cancel, state: "Handshake"}
	p.clients[c.id] = c
	return c
}

func (p *Proxy) remove(c *proxyClient) {
	c.cancel()
	p.mu.Lock()
	delete(p.clients, c.id)
	p.mu.Unlock()
}

func (e *Engine) runDynamicForward(at *activeTunnel) {
	for {
		client, err := at.listener.Accept()
		if err != nil {
			return
		}
		c := at.proxy.admit()
		if c == nil {
			client.Close()
			continue
		}
		atomic.AddInt64(&at.activeConns, 1)
		go e.serveDynamic(at, c, client)
	}
}

func (e *Engine) serveDynamic(at *activeTunnel, c *proxyClient, client net.Conn) {
	defer atomic.AddInt64(&at.activeConns, -1)
	defer at.proxy.remove(c)
	defer client.Close()
	defer context.AfterFunc(c.ctx, func() { client.Close() })()

	dial := func(ctx context.Context, network, target string) (net.Conn, error) {
		at.proxy.mu.Lock()
		if c.ctx.Err() == nil {
			c.state, c.destination = "Opening", target
		}
		at.proxy.mu.Unlock()
		return at.sshClient.SSHClient().DialContext(ctx, network, target)
	}
	stream, err := openSOCKS5(c.ctx, client, dial, at.proxy.auth)
	if err != nil {
		return
	}
	defer stream.Close()
	defer context.AfterFunc(c.ctx, func() { stream.Close() })()
	at.proxy.mu.Lock()
	if c.ctx.Err() == nil {
		c.state = "Active"
	}
	at.proxy.mu.Unlock()
	e.pipeBidirectional(client, stream, at, c)
}
