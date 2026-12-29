package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// A scripted check never reads stdin, opens a shell or starts saved tunnels.
func runDiagnostic(c config.SSHConnection) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var test ssh.Diagnostic
	report := test.Run(ctx, c)
	fmt.Println(report.String())
	if report.Status == ssh.TestPassed {
		return nil
	}
	if report.Status == ssh.TestCanceled {
		return context.Canceled
	}
	return errors.New("connection test failed")
}
