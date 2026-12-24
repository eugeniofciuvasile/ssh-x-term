package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/term"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Challenge describes one round on a verified connection. Endpoint and Jump
// come from the client. Instructions and questions may come from the server.
type Challenge struct {
	Endpoint, Instruction string
	Jump, ServerPrompt    bool
	Questions             []string
}

// Prompt answers one round in order. All input is masked, including answers
// to questions for which the remote server requested echo.
type Prompt func(context.Context, Challenge) ([]string, error)

type promptKey struct{}

// WithPrompt enables interactive authentication only for the current operation.
// Background connections without a prompt never ask for keyboard input.
func WithPrompt(ctx context.Context, prompt Prompt) context.Context {
	if prompt == nil {
		return ctx
	}
	return context.WithValue(ctx, promptKey{}, prompt)
}

func printable(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s)), " ")
}

// Each dial has its own timer, prompt budget and endpoint. Stop the network
// timeout while the operator types. Parent cancellation still closes the socket.
func endpointPrompt(
	ctx context.Context,
	c config.SSHConnection,
	jump bool,
	timer *time.Timer,
	timeout time.Duration,
	abort context.CancelCauseFunc,
) Prompt {
	prompt, _ := ctx.Value(promptKey{}).(Prompt)
	if prompt == nil || c.Options != nil && c.Options.BatchMode {
		return nil
	}
	endpoint := printable(
		c.Username + "@" + net.JoinHostPort(strings.Trim(c.Host, "[]"), strconv.Itoa(c.Port)),
	)
	rounds := 0
	return func(_ context.Context, req Challenge) ([]string, error) {
		rounds++
		req.Endpoint, req.Jump = endpoint, jump
		size := len(req.Instruction)
		for _, q := range req.Questions {
			size += len(q)
		}
		if rounds > 16 || len(req.Questions) > 16 || size > 8192 {
			err := errors.New("SSH challenge exceeds limits")
			abort(err)
			return nil, err
		}
		if timer != nil && !timer.Stop() {
			return nil, context.DeadlineExceeded
		}
		req.Instruction = printable(req.Instruction)
		for i, q := range req.Questions {
			req.Questions[i] = printable(q)
		}
		answers, err := prompt(ctx, req)
		if err == nil && len(answers) != len(req.Questions) {
			err = errors.New("incomplete SSH response")
		}
		if err != nil {
			// Prevent fallback to another credential after cancellation.
			abort(err)
			return nil, err
		}
		if timer != nil {
			timer.Reset(timeout)
		}
		return answers, ctx.Err()
	}
}

func interactiveClient(c config.SSHConnection) (*Client, error) {
	ctx := context.Background()
	if term.IsTerminal(int(os.Stdin.Fd())) {
		ctx = WithPrompt(ctx, consolePrompt)
	}
	return NewClientContext(ctx, c)
}

func consolePrompt(ctx context.Context, req Challenge) ([]string, error) {
	role := "Destination"
	if req.Jump {
		role = "Jump host"
	}
	if req.ServerPrompt {
		role += " · Server challenge"
	}
	fmt.Fprintf(os.Stderr, "%s · %s\n", role, req.Endpoint)
	if req.Instruction != "" {
		fmt.Fprintln(os.Stderr, req.Instruction)
	}
	answers := make([]string, len(req.Questions))
	for i, q := range req.Questions {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fmt.Fprintf(os.Stderr, "%s > ", q)
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return nil, err
		}
		answers[i] = string(value)
		clear(value)
	}
	return answers, nil
}
