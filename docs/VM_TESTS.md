# Disposable OpenSSH integration tests

The fast Go suite uses in-process SSH services. Run this additional check to exercise
the built SXT executable and the native Go transport against a separate Linux kernel
and OpenSSH server.

## Run locally

From a trusted checkout, as an unprivileged user on x86-64 Linux, run

```sh
go test ./...
python3 scripts/test-qemu.py
```

The script exits nonzero if a prerequisite, build, boot, test or terminal assertion
fails. It does not install packages. The first build may fetch Go dependencies.
For an offline run, populate the module cache first and set `GOPROXY=off`.

The reference environment is Fedora 43 with QEMU 10.1.5 and OpenSSH 10.0p2.
Other distributions may use different kernel or sshd paths. The runner expects

- Go 1.26 or newer, a C compiler for the race detector and Python 3.10 or newer.
- A readable `/boot/vmlinuz-$(uname -r)` and the matching modules for VirtIO networking.
- QEMU system x86-64 with user networking and sandbox support. It tries KVM, then
  software emulation. The guest uses 512 MiB of memory.
- A dynamically linked OpenSSH server at `/usr/sbin/sshd`, ssh-keygen, tmux, Bash,
  iproute2, kmod, GNU cpio, ldd, mount and coreutils. Compressed modules require
  the corresponding xz, zstd or gzip command.
- An executable temporary directory under `/tmp`. The process must be able to bind
  ephemeral loopback ports.

If a kernel is unreadable or a tool is missing, use a suitable test host. Keep the
runner unprivileged. The [guest init script](../scripts/qemu/init) runs only as PID 1
in the test image.

## What runs

1. The [runner](../scripts/test-qemu.py) builds a static SXT executable and a
   race-enabled [Go test binary](../internal/tunnel/qemu_test.go) with the
   `sxtvm` build tag. It checks version, help, inventory and offline alias resolution.
2. It assembles a temporary initramfs from the local kernel modules, selected system
   programs, shared libraries and synthetic account files. No guest image download,
   disk installation, host filesystem share or bridge is needed.
3. The VM boots [OpenSSH](../scripts/qemu/sshd_config) with a newly generated host key.
   The client trusts that key before the first connection. A separate negative test
   verifies rejection of a different key. The server accepts public keys for the
   disposable `sxt` user only. Root login and password authentication are disabled.
4. The Go tests run direct and jump-host commands, verify a binary SFTP round trip
   and check that upload refuses an existing file. They send data in both directions
   through a local forward connected to a reverse listener on the guest. The recovery
   test closes both SSH transports, waits for the real retry timers and repeats the
   round trip through the replacement listeners. Both routes must report a gateway
   round trip and count the exact request and reply lengths, excluding SSH probes.
5. The SOCKS5 check uses a name defined only in the guest's hosts file. It exercises
   a denied destination and two allowed destinations. After pausing admission, it
   disconnects one client, verifies the other still works, interrupts the transport
   and confirms recovery preserves the pause and clears the clients. A protected listener
   recovers after transport loss, rejects anonymous access and a wrong password,
   accepts the test login and enforces a one-client limit.
   The Go test uses a mock keyring. The [Linux desktop check](../CONTRIBUTING.md#native-linux-desktop-check)
   separately exercises saving and removing a password with a disposable system keyring.
6. The upstream checks route a shell, SFTP and both forwarding directions through a
   jump host with two different loopback proxies. One uses the authenticated SXT SOCKS5
   listener with a guest-only name. The other accepts HTTP CONNECT over TLS only for
   this guest's forwarded SSH port. A temporary certificate is trusted only in the
   test process. The CLI inspection output must match its baseline plus the proxy summary.
7. The CLI tests direct, profile ID and jump logins and rejects an unknown host.
   The upstream fixtures check diagnostic stages for both proxy protocols and TLS.
8. A private tmux server drives the real CLI and workspace. It checks the remote login,
   runs the SXT version command inside the guest, confirms a login diagnostic,
   returns to Hosts, browses SFTP and starts a SOCKS5 route. It switches between
   aggregate and selected charts and waits for an SSH round-trip measurement.
   It opens Gateways, Activity and Proxies and cancels a restart review.
   With two clients connected, it checks masking and admission controls in the
   proxy dashboard and client list, reveals and masks destinations,
   verifies a third connection is refused, disconnects one client, reads from the other,
   resumes and stops. It compares the SSH config with the original fixture.

Look for all Go subtests to pass and the final `PASS  SSH config unchanged` line.
The QEMU termination message during teardown is expected.

## Isolation and limits

The runner uses a private temporary home, clears inherited runtime environment variables
and leaves the user's SSH agent, credentials and tmux server alone. The client private key
stays outside the VM. The host forwards one loopback port to guest SSH. QEMU user
networking runs in restricted mode. The guest has no default route and resolves names
from its own hosts file. OpenSSH restricts forward destinations and reverse binds.

Use a dedicated development machine for this check. Other processes on the same host
can reach loopback sockets, including the temporary unauthenticated SOCKS5 listener.
Normal exit, failure and handled interrupts tear down tmux and QEMU and remove the
temporary directory. An uncatchable process kill can require manual cleanup.

The jump test reaches the same guest through a second SSH handshake. The file test uses
a RAM-backed filesystem. This check does not cover a third-party production proxy, a
multi-machine DNS deployment, real vault accounts, physical disks, macOS or Windows.
See [deployment checks](RELEASE_CHECKLIST.md#before-broad-deployment) for those trials.
