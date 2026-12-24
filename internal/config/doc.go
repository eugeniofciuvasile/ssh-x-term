// Package config resolves SSH destinations and manages SXT-owned storage.
//
// SSHConfigManager imports user SSH files without writing them. It combines
// legacy IDs with versioned profile overrides and looks up local credentials
// only on request. BitwardenManager is an optional CLI-backed Storage.
// Settings and Workspaces use independent snapshots and reject stale writes.
// Treat SSHConnection and all vault results as sensitive in memory.
package config
