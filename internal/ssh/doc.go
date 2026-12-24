// Package ssh provides native SSH connections, terminal sessions and SFTP.
//
// NewClient verifies each hop before authentication. The returned Client owns
// the entire chain. Call Close when the last consumer exits. Transfers accept
// a context and report incremental byte counts through a callback.
package ssh
