package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// DiagnosticStatus is the outcome of an explicit connection test.
type DiagnosticStatus string

// Only the last step can be running, failed or canceled.
const (
	TestRunning  DiagnosticStatus = "Running"
	TestPassed   DiagnosticStatus = "Passed"
	TestFailed   DiagnosticStatus = "Failed"
	TestCanceled DiagnosticStatus = "Canceled"
)

// DiagnosticStep identifies a phase with a fixed description and a hop
// position. It never contains an address, a server response or a credential.
type DiagnosticStep struct {
	Endpoint, Stage string
	Elapsed         time.Duration
}

// Timing keeps very short steps distinct from whole seconds in compact reports.
func (s DiagnosticStep) Timing() string {
	if s.Elapsed < time.Microsecond {
		return "<1µs"
	}
	return s.Elapsed.Round(time.Microsecond).String()
}

// DiagnosticReport is an independent snapshot of one attempt.
type DiagnosticReport struct {
	Status  DiagnosticStatus
	Steps   []DiagnosticStep
	Elapsed time.Duration
	Advice  string
}

// Diagnostic observes one real connection. The zero value is ready to run.
// It retains no SSH client, connection options or authentication callbacks.
type Diagnostic struct {
	once           sync.Once
	mu             sync.Mutex
	report         DiagnosticReport
	start, changed time.Time
	endpoint, hint string
}

type diagnosticKey struct{}

func diagnosticFrom(ctx context.Context) *Diagnostic {
	d, _ := ctx.Value(diagnosticKey{}).(*Diagnostic)
	return d
}

// Run verifies and authenticates once, then closes the transport without
// requesting a shell, subsystem or forward. Use WithPrompt for interactive MFA.
func (d *Diagnostic) Run(ctx context.Context, c config.SSHConnection) DiagnosticReport {
	d.once.Do(func() {
		d.begin("Route", "Settings")
		ctx = context.WithValue(ctx, diagnosticKey{}, d)
		client, err := NewClientContext(ctx, c)
		if client != nil {
			client.Close()
		}
		d.finish(ctx, err)
	})
	return d.Snapshot()
}

// Snapshot returns measured wall times, including any interactive prompts.
func (d *Diagnostic) Snapshot() DiagnosticReport {
	d.mu.Lock()
	defer d.mu.Unlock()
	r := d.report
	r.Steps = slices.Clone(r.Steps)
	if r.Status == TestRunning {
		now := time.Now()
		r.Elapsed = now.Sub(d.start)
		r.Steps[len(r.Steps)-1].Elapsed = now.Sub(d.changed)
	}
	return r
}

func (d *Diagnostic) begin(endpoint, stage string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	if d.start.IsZero() {
		d.start = now
		d.report.Status = TestRunning
	} else if d.report.Status != TestRunning {
		return
	} else {
		d.report.Steps[len(d.report.Steps)-1].Elapsed = now.Sub(d.changed)
	}
	if endpoint != "" {
		d.endpoint = endpoint
	}
	d.changed = now
	d.report.Steps = append(d.report.Steps, DiagnosticStep{Endpoint: d.endpoint, Stage: stage})
}

func (d *Diagnostic) stage(name string) { d.begin("", name) }

func (d *Diagnostic) finish(ctx context.Context, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	r := &d.report
	r.Elapsed = now.Sub(d.start)
	last := &r.Steps[len(r.Steps)-1]
	last.Elapsed = now.Sub(d.changed)
	switch {
	case errors.Is(ctx.Err(), context.Canceled) || errors.Is(err, context.Canceled):
		r.Status = TestCanceled
	case err != nil:
		r.Status = TestFailed
		r.Advice = d.hint
		if r.Advice == "" {
			r.Advice = diagnosticAdvice(last.Stage, err)
		}
	default:
		r.Status = TestPassed
	}
}

// Preserve the diagnostic category before the normal jump error deliberately
// removes credential errors from the error chain.
func (d *Diagnostic) jumpFailure(err error) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.hint == "" {
		d.hint = diagnosticAdvice(d.report.Steps[len(d.report.Steps)-1].Stage, err)
	}
}

// Report the first key exchange only. Subsequent rekeys on an established
// jump must still verify the key without moving the test to the wrong hop.
func (d *Diagnostic) verification(check ssh.HostKeyCallback) ssh.HostKeyCallback {
	if d == nil {
		return check
	}
	var first atomic.Bool
	return func(endpoint string, addr net.Addr, key ssh.PublicKey) error {
		if !first.CompareAndSwap(false, true) {
			return check(endpoint, addr, key)
		}
		d.stage("Host key")
		err := check(endpoint, addr, key)
		if err == nil {
			d.stage("SSH login")
		} else {
			d.mu.Lock()
			d.hint = hostKeyAdvice(err)
			d.mu.Unlock()
		}
		return err
	}
}

func hostKeyAdvice(err error) string {
	var mismatch *knownhosts.KeyError
	var revoked *knownhosts.RevokedError
	switch {
	case errors.As(err, &revoked):
		return "The host key is revoked. Contact the server owner."
	case errors.As(err, &mismatch):
		if len(mismatch.Want) == 0 {
			return "Unknown key. Verify the fingerprint independently before connecting."
		}
		return "The host key changed. Verify it with the server owner before reconnecting."
	default:
		return "Check the approved fingerprint or certificate with the server owner."
	}
}

func diagnosticAdvice(stage string, err error) string {
	var lookup *net.DNSError
	var password *PasswordRequiredError
	var passphrase *PassphraseRequiredError
	switch {
	case errors.As(err, &password):
		return "Password required. Check the keyring or run the test from Hosts."
	case errors.As(err, &passphrase):
		return "Key passphrase required. Check the keyring or run the test from Hosts."
	case errors.Is(err, context.DeadlineExceeded):
		return "Timed out. Check reachability and the configured connection timeout."
	case errors.As(err, &lookup):
		return "Name lookup failed. Check the hostname, network and DNS settings."
	case errors.Is(err, errProxyLogin):
		return "Proxy login rejected. Check the upstream login and authentication method."
	}
	switch stage {
	case "Settings", "SSH policy":
		return "Check blocked SSH settings, jump hosts and upstream assignments."
	case "Trust files":
		return "Check known_hosts permissions and the profile fingerprint."
	case "Target IP", "Local DNS", "Proxy DNS requested":
		return "Check the target name, DNS choice and SSH address family."
	case "Proxy TCP":
		return "Check the proxy address, port and network access."
	case "Proxy TLS":
		return "Check the proxy TLS setting, certificate name and trusted CA."
	case "Proxy keyring":
		return "Unlock the system keyring or update the upstream password."
	case "SOCKS5", "HTTP CONNECT":
		return "Check the upstream protocol and permission to reach the first SSH server."
	case "Jump channel":
		return "Check forwarding policy and reachability from the previous jump host."
	case "SSH handshake":
		return "Check the SSH service and its supported algorithms."
	case "SSH login", "Login policy":
		return "Check the SSH user, keys, agent and required authentication factors."
	case "Host key":
		return "Verify the host key independently before reconnecting."
	default:
		return "Check the SSH hostname, port and network access."
	}
}

func (d *Diagnostic) endpointStart(jump int) {
	if d == nil {
		return
	}
	role := "Destination"
	if jump > 0 {
		role = fmt.Sprintf("Jump %d", jump)
	}
	d.begin(role, "SSH policy")
}

// StepStatus returns the outcome of an individual stage in execution order.
func (r DiagnosticReport) StepStatus(i int) DiagnosticStatus {
	if i == len(r.Steps)-1 {
		return r.Status
	}
	return TestPassed
}

// String renders only the redacted report. It is suitable for explicit copying.
func (r DiagnosticReport) String() string {
	var out strings.Builder
	for i, step := range r.Steps {
		fmt.Fprintf(&out, "%-9s %-13s %-22s %s\n", r.StepStatus(i), step.Endpoint,
			step.Stage, step.Timing())
	}
	fmt.Fprintf(&out, "Connection test %s · %s", r.Status, r.Elapsed.Round(time.Microsecond))
	if r.Advice != "" {
		out.WriteString("\n" + r.Advice)
	}
	return out.String()
}
