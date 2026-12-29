# Contributing to SSH-X-Term

SXT is an interactive Go application. Start with the [user guide](README.md),
[package map](IMPLEMENTATION.md) and [event flow](FLOW.md). The [roadmap](docs/UX_ROADMAP.md)
records design work and the original baseline. Check the user guide and tests for shipped
behavior.

## Track behavior with OpenSpec

Start with the [capability index and change workflow](openspec/README.md).
For a behavior change, describe the affected requirements and scenarios, then track the
implementation, tests and guide updates in the same change. The project already contains
the OpenSpec configuration. Running or installing SXT requires no OpenSpec tooling.

```sh
openspec validate --all --strict --no-interactive
openspec validate --archived --strict --no-interactive
python3 scripts/check-spec-coverage.py
```

## Build and try a change

Use Go 1.26 or newer. The test suite uses temporary homes, in-memory keyrings, a loopback SSH
echo service and in-memory SFTP. No production host, Bitwarden account, SSH program, tmux
session or system credential store is needed for routine tests. The loopback tests need
permission to bind a local socket.

```sh
go mod download
go build -o sxt-review ./cmd/sxt
./sxt-review -F docs/review.sshconfig -G reader@app
go test ./...
go test -race ./...
go vet ./...
go mod verify
node --test scripts/installer.test.js
python3 scripts/check-release.py
python3 scripts/test-go-install.py
go run github.com/mgechev/revive@v1.15.0 -set_exit_status ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.7.0 ./...
```

Use Node 24 for installer tests. The [demo recorder](docs/RECORDING.md) can exercise the
workspace with isolated services. Use a race-enabled Go toolchain and a C compiler for the race
run. For interactive testing, use a temporary home and a disposable test account. Keep personal
profiles, keys, vault exports, captured data and binaries out of commits.

## SOCKS5 forwarding checks

The tunnel tests use synthetic requests and a loopback SSH gateway that echoes a fixed
service. They require no external network, DNS or saved credentials. The lifecycle test
covers an active stream, an incomplete request and a pending SSH channel at the same time.
Recovery checks exercise countdowns, cancellation, stale controls, trust and login failures,
proxy changes and locked vaults. The VM also checks actual forwarding after transport loss.

```sh
go test -race -count=5 ./internal/tunnel
go test -race -run Recovery ./internal/config ./internal/tunnel ./internal/ui/...
go test -race -run 'Route|Metrics|GatewayTiming|Inspection' ./internal/tunnel ./internal/ui/...
go test -race -run 'Network|Projected|ManagerMap' ./internal/tunnel ./internal/ui/...
go test ./internal/tunnel -run '^$' -fuzz '^FuzzSOCKS5Request$' -fuzztime=15s
go test ./internal/tunnel -run '^$' -fuzz '^FuzzSOCKS5Password$' -fuzztime=15s
```

See the [manual checks](docs/TUNNELS.md#check-a-dynamic-listener) for the UI workflow.

## Disposable OpenSSH VM

For changes to SSH, SFTP or tunnels, run the opt-in VM check on x86-64 Linux after
the fast Go tests. Run from a trusted checkout as a normal user.

```sh
python3 scripts/test-qemu.py
```

The [VM test guide](docs/VM_TESTS.md) covers prerequisites, isolation, expected
output and limitations. The runner builds the CLI and the race-enabled Go integration
test itself. A normal `go test ./...` run never starts QEMU.

## Certificate renewal and optional Bitwarden CLI check

The loopback jump test issues two synthetic user certificates for the same profile.
The second connection must present the second certificate. Both gateway and destination
exercise independent factors in the interactive case.

```sh
go test -race -count=3 ./internal/ssh -run TestNativeSFTPViaJump
```

With `bw` installed, run the signed-out integration test in a separate process.

```sh
go test -tags=sxtpilot -count=1 ./internal/config -run '^TestBitwardenCLIStatus$'
```

This checks two status requests against a disposable configured profile and verifies the
installed login and unlock help options. It never submits a login or opens a browser.
Use the [pilot procedure](docs/RELEASE_CHECKLIST.md#before-broad-deployment) for
live SSO and authenticator checks.

## Native Linux desktop check

Run `scripts/test-linux-desktop.sh` on Linux with GNOME Keyring, D-Bus, gdbus, Xvfb,
xvfb-run, xauth and xclip available through `/usr/bin` or `/bin`. The script builds a
dedicated test process, creates a temporary home, and starts an isolated display and
session bus. It exercises password storage, alternate login removal, credential expiry,
clipboard replacement and local vault lock with synthetic data. The build tag keeps
desktop integration out of ordinary unit tests. Use the launcher for isolation.

## Compare native SSH resolution

The optional Linux compatibility check uses an installed OpenSSH client with `Tag` support.
Run `python3 scripts/test-ssh-config.py`. It builds a temporary SXT binary and compares
its offline report with `ssh -G` for fixed synthetic inputs. The script accepts no personal
configuration files or destinations. Linux CI runs it separately from Go tests.

## Disk-backed SFTP recovery

Use a private temporary directory on the filesystem you want to exercise. On Linux and
macOS, point `TMPDIR` at that directory and run the focused checks below. Each test
creates separate disposable source and destination trees. The SFTP fixture delays
replies on an in-process pipe and uses the actual filesystem. It never needs a remote
account. A synthetic write error covers disk exhaustion without filling the volume.

```sh
go test -race -count=5 ./internal/ssh -run 'DiskTransferRecovery|TransferWriteFailures'
go test -race -count=2 ./internal/config -run 'Stale|Damaged|LocalSecrets'
go test ./internal/ui -run TestTransferReviewDetails
```

## Inventory benchmarks

The benchmarks generate temporary SSH include files and host lists. Run them on the same
machine with the same Go version for before-and-after comparisons.

```sh
go test ./internal/config ./internal/ui/components -run '^$' \
  -bench 'InventoryLoad|HostWorkspace' -benchmem -count=5
```

The navigation benchmark includes drawing the visible host table. Search measures a
complete query over an already loaded inventory. Neither measures SSH connection time.

## Find the right module

| Change | Entry point | Focused checks |
| --- | --- | --- |
| SSH configuration | [Parsing](internal/config/sshconfig.go) and [resolution](internal/config/resolve.go) | `go test ./internal/config` |
| Session lifecycle or transfer cancellation | [SSH client](internal/ssh/client.go) and [session routing](internal/ui/sessions.go) | `go test -race ./internal/ssh ./internal/ui` |
| Actions and pointer navigation | [Bindings](internal/ui/shortcuts.go), [pointer handling](internal/ui/mouse.go), [hints](internal/ui/hints.go) | `go test ./internal/ui/...` |
| Layout and terminal rendering | [Theme](internal/ui/theme), [components](internal/ui/components) | `go test ./internal/ui/components ./internal/ui/theme` |
| Tunnel lifecycle and inspection | [Engine](internal/tunnel/engine.go) and [inspection](internal/tunnel/inspection.go) | `go test -race ./internal/tunnel` |

Read package documentation locally with `go doc ./internal/ui`, `go doc -all ./internal/config`
or `go doc ./internal/ssh.NewClientContext`.

## Source conventions

Use four-cell tabs in the editor and format Go with `gofmt`. Keep Go source lines within
100 columns. Prefer descriptive local variables and small helpers to deeply nested expressions.
Keep shortcut labels beside their keys and align related values in multiline literals.
Document exported names and package behavior in Go doc comments. Explain ownership,
cancellation and side effects where callers rely on them. Review a package with
`go doc -all ./internal/ssh` and follow the
[Go documentation guide](https://go.dev/doc/comment).

## Review checklist

1. Reproduce the behavior using fictional aliases. Add a regression test covering the failing
   case and the expected result.
2. Keep views read-only. Move filesystem, SSH and provider work into commands. Capture the
   target before launching a worker and handle cancellation, stale replies and resource
   ownership.
3. For interactive changes, test keyboard-only operation, mouse disabled, reduced motion, narrow
   and wide layouts, Unicode labels and cancellation. Keep destructive operations deliberate.
4. For storage changes, test first run, legacy IDs, unknown data versions and concurrent edits.
   The original SSH config and includes must stay byte-identical.
5. Format with `gofmt -w cmd internal pkg tools`. Run `go mod tidy -diff`, `go vet ./...`,
   `go test ./...` and `go test -race ./...`. Update GoDoc, the controls guide and compatibility
   notes when relevant.

## Submit a pull request

Fork the repository, branch from main and send a focused pull request with motivation,
before/after behavior, tests run and any compatibility impact. Include sanitized screenshots for
UI changes. Pushes to main run validation. Publication requires an explicit workflow dispatch.
See the [maintainer guide](PUBLISHING.md) before touching release workflows.

Use [GitHub Issues](https://github.com/eugeniofciuvasile/ssh-x-term/issues) for ordinary bugs
and suggestions. Share sensitive reports privately with maintainers. Avoid posting raw logs,
terminal recordings, server addresses or clipboard contents. Follow the
[Contributor Covenant](https://www.contributor-covenant.org/).

By contributing you agree that the submission is your own work and does not create liability for
maintainers regarding credential or password safety.
