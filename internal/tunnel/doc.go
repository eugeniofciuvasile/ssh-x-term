// Package tunnel manages local, remote and dynamic SSH forwarding.
//
// Engine tracks runtime state by tunnel ID. A listener becomes active only
// after binding succeeds. UI callers consume snapshots instead of retaining
// runtime handles. Payload sampling requires an explicit inspection request.
package tunnel
