#!/usr/bin/env python3
"""Boot a RAM-only Linux guest with its own OpenSSH server for opt-in SXT tests."""

import os
import platform
import re
import shutil
import signal
import socket
import subprocess as sp
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
GUEST = ROOT / "scripts/qemu"
SYSTEM = "/usr/sbin:/usr/bin:/sbin:/bin"


def run(*args, **kwargs):
    return sp.run(args, check=True, **kwargs)


def copy_binary(root, binary, dest):
    """Include just the specified system executable and its shared libraries."""
    shutil.copyfile(binary, root / dest)
    (root / dest).chmod(0o755)
    libs = sp.check_output(["ldd", binary], text=True)
    for lib in re.findall(r"(/[^\s]+) \(0x", libs):
        path = root / lib.lstrip("/")
        if not path.exists():
            path.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(lib, path)
            path.chmod(0o755)


def guest_image(work, kernel):
    root = work / "root"
    for folder in (
        "bin",
        "usr/sbin",
        "usr/share/empty.sshd",
        "var/empty/sshd",
        "var/run",
        "run/sshd",
        "etc/ssh",
        "home/sxt",
        "dev",
        "proc",
        "sys",
        "tmp",
        "modules",
    ):
        (root / folder).mkdir(parents=True, exist_ok=True)
    shutil.copyfile(work / "sxt", root / "bin/sxt")
    (root / "bin/sxt").chmod(0o755)
    for name in ("bash", "mount", "ip", "insmod", "mkdir", "chmod", "chown", "cat"):
        copy_binary(root, shutil.which(name, path=SYSTEM), f"bin/{name}")
    copy_binary(root, "/usr/sbin/sshd", "usr/sbin/sshd")
    for folder in ("usr/libexec/openssh", "usr/lib/openssh"):
        for name in ("sshd-session", "sshd-auth"):
            path = Path("/") / folder / name
            if path.exists():
                (root / folder).mkdir(parents=True, exist_ok=True)
                copy_binary(root, path, f"{folder}/{name}")

    deps = sp.check_output(["modprobe", "-S", kernel, "--show-depends", "virtio_net"], text=True)
    for i, module in enumerate(re.findall(r"^insmod (\S+)", deps, re.MULTILINE)):
        path = root / f"modules/{i:03}.ko"
        if module.endswith(".ko"):
            shutil.copyfile(module, path)
        else:
            tool = {".xz": "xz", ".zst": "zstd", ".gz": "gzip"}[Path(module).suffix]
            with path.open("wb") as out:
                run(tool, "-dc", module, stdout=out)
    (root / "etc/passwd").write_text(
        "root:*:0:0::/:/bin/bash\nsshd:*:74:74::/:/bin/bash\nsxt:*:1000:1000::/home/sxt:/bin/bash\n"
    )
    (root / "etc/group").write_text("root:x:0:\nsshd:x:74:\nsxt:x:1000:\n")
    (root / "etc/hosts").write_text("127.0.0.1 localhost echo.vm.test\n")
    (root / "etc/nsswitch.conf").write_text("hosts: files\npasswd: files\ngroup: files\n")
    (root / "home/sxt/guest-marker").write_text("qemu-ready\n")
    shutil.copyfile(GUEST / "init", root / "init")
    (root / "init").chmod(0o755)
    shutil.copyfile(GUEST / "sshd_config", root / "etc/ssh/sshd_config")
    shutil.copyfile(work / ".ssh/client.pub", root / "etc/ssh/authorized_keys")
    (root / "etc/ssh/authorized_keys").chmod(0o644)
    shutil.copyfile(work / "host", root / "etc/ssh/host")
    (root / "etc/ssh/host").chmod(0o600)
    names = [str(p.relative_to(root)) for p in sorted(root.rglob("*"))]
    with (work / "guest.cpio").open("wb") as out:
        run(
            "cpio",
            "--quiet",
            "-o",
            "-H",
            "newc",
            "--owner=0:0",
            cwd=root,
            input="".join(f"{n}\n" for n in names).encode(),
            stdout=out,
        )


def unused_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def fixture(work, port, proxy_port):
    ssh = work / ".ssh"
    ssh.mkdir(mode=0o700)
    for path in (ssh / "client", work / "host"):
        run("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "sxt-test", "-f", path)
    pub = (work / "host.pub").read_text()
    (ssh / "known_hosts").write_text(f"[127.0.0.1]:{port} {pub}echo.vm.test {pub}")
    (ssh / "config").write_text(
        f"#sxt:id=vm-test\nHost vm\n  HostName 127.0.0.1\n  Port {port}\n"
        f"  DynamicForward 127.0.0.1:{proxy_port}\n"
        "Host nested\n  HostName echo.vm.test\n  ProxyJump vm\n"
        "Host *\n  User sxt\n  IdentityFile ~/.ssh/client\n  IdentitiesOnly yes\n"
        "  IdentityAgent none\n  BatchMode yes\n  StrictHostKeyChecking yes\n"
    )


def boot(work, kernel, port):
    return sp.Popen(
        [
            "qemu-system-x86_64",
            "-no-user-config",
            "-nodefaults",
            "-no-reboot",
            "-display",
            "none",
            "-monitor",
            "none",
            "-serial",
            f"file:{work}/boot.log",
            "-machine",
            "accel=kvm:tcg",
            "-m",
            "512M",
            "-kernel",
            f"/boot/vmlinuz-{kernel}",
            "-initrd",
            "guest.cpio",
            "-append",
            "console=ttyS0 quiet panic=1 net.ifnames=0",
            "-sandbox",
            "on,obsolete=deny,elevateprivileges=deny,spawn=deny,resourcecontrol=deny",
            "-netdev",
            f"user,id=lab,restrict=on,hostfwd=tcp:127.0.0.1:{port}-:22",
            "-device",
            "virtio-net-pci,netdev=lab",
        ],
        cwd=work,
    )


def wait_for_ssh(vm, port):
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline and vm.poll() is None:
        try:
            with socket.create_connection(("127.0.0.1", port), timeout=1) as sock:
                if sock.recv(256).startswith(b"SSH-2.0-OpenSSH"):
                    return
        except OSError:
            pass
        time.sleep(0.25)
    raise RuntimeError("guest SSH server did not start")


def check_cli(work):
    """Check that the fixture is discoverable before starting the guest."""
    for args, expected in (
        (["--version"], "ssh-x-term version"),
        (["--help"], "-G"),
        (["-i"], "Found 2 connection(s)"),
        (["-G", "vm"], "hostname 127.0.0.1"),
        (["-G", "nested"], "via vm"),
    ):
        output = sp.check_output(
            [work / "sxt", *args],
            cwd=work,
            text=True,
            timeout=5,
            stderr=sp.STDOUT,
        )
        if expected not in output:
            raise RuntimeError(f"Unexpected result from sxt {args!r}: {output}")
    for args in (["-test"], ["-test", "-G", "vm"], ["-test", "-i"]):
        result = sp.run(
            [work / "sxt", *args], check=False, cwd=work, capture_output=True, timeout=5
        )
        if result.returncode != 2:
            raise RuntimeError(f"Expected usage error for {args!r}")
    print("PASS  CLI help, inventory and offline SSH resolution", flush=True)


def terminal_checks(work, proxy_port):
    """Drive the built executable through a private tmux server and a real PTY."""

    def tmux(*args):
        return sp.check_output(
            ["tmux", "-S", str(work / "tmux.sock"), "-f", "/dev/null", *args],
            cwd=work,
            timeout=5,
            text=True,
        )

    def wait(label):
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            screen = tmux("capture-pane", "-p")
            if label in screen:
                return screen
            time.sleep(0.08)
        raise RuntimeError(f"Missing {label!r} in the test terminal\n{screen}")

    def press(key, label):
        tmux("send-keys", key)
        return wait(label)

    def read_exact(sock, size):
        data = bytearray()
        while len(data) < size:
            part = sock.recv(size - len(data))
            if not part:
                raise RuntimeError("Proxy closed during negotiation")
            data.extend(part)
        return data

    def request():
        sock = socket.create_connection(("127.0.0.1", proxy_port), timeout=4)
        sock.sendall(bytes([5, 1, 0]))
        if read_exact(sock, 2) != bytes([5, 0]):
            raise RuntimeError("SOCKS negotiation failed")
        sock.sendall(bytes([5, 1, 0, 3, 12]) + b"echo.vm.test" + bytes([0, 22]))
        if read_exact(sock, 10) != bytes([5, 0, 0, 1]) + bytes(6):
            raise RuntimeError("SOCKS connection failed")
        return sock

    try:
        tmux("new-session", "-d", "-x", "108", "-y", "27", "./sxt vm")
        wait("$")
        tmux("send-keys", "-l", "printf 'guest-%s\\n' \"$USER\"")
        press("Enter", "guest-sxt")
        tmux("send-keys", "-l", "/bin/sxt --version")
        press("Enter", "ssh-x-term version")
        print("PASS  CLI shell and SXT executable inside guest", flush=True)
        tmux("new-window", "./sxt")
        wait("Connections")
        press("C-g", "Test SSH connection")
        press("Enter", "Connection test · Passed")
        wait("Host key")
        wait("SSH login")
        press("Escape", "Connections")
        print("PASS  TUI login diagnostic and return to Hosts", flush=True)
        press("s", "guest-marker")
        press("Escape", "Connections")
        print("PASS  TUI SFTP directory", flush=True)
        press("T", "Saved tunnels")
        press("Space", "Live · DYNAMIC")
        press("Tab", "Selected route")
        wait("SSH RTT")
        wait(" ms")
        press("Tab", "All SXT traffic")
        print("PASS  TUI route charts and gateway RTT", flush=True)
        press("4", "SSH endpoint")
        press("5", "Listener activity")
        press("3", "SOCKS5 proxy")
        press("R", "Restart listener?")
        press("Escape", "Accepting")
        with request() as first, request() as second:
            if "echo.vm.test" in wait("#2"):
                raise RuntimeError("proxy dashboard leaked a destination")
            press("p", "Paused")
            press("p", "Accepting")
            press("C-l", "Clients · 2")
            if "echo.vm.test" in wait("Clients · 2"):
                raise RuntimeError("destination shown without consent")
            press("v", "echo.vm.test:22")
            press("v", "Hidden")
            press("p", "Paused")
            with socket.create_connection(("127.0.0.1", proxy_port), timeout=3) as denied:
                try:
                    denied.sendall(bytes([5, 1, 0]))
                    if denied.recv(2):
                        raise RuntimeError("Paused proxy admitted another client")
                except ConnectionResetError:
                    pass
            press("x", "Disconnect client #1?")
            press("y", "Clients · 1")
            if read_exact(second, len(b"SSH-2.0-OpenSSH")) != b"SSH-2.0-OpenSSH":
                raise RuntimeError("sibling stream interrupted")
            while first.recv(256):
                pass
            press("p", "Accepting")
        press("Space", "Stop SOCKS5 listener?")
        press("y", "Stopped")
        print("PASS  TUI proxy, privacy, pause, disconnect, resume and stop", flush=True)
    finally:
        if (work / "tmux.sock").exists():
            tmux("kill-server")


def terminate(_signum, _frame):
    raise SystemExit("VM test interrupted")


def main():
    if platform.system() != "Linux" or platform.machine() != "x86_64" or os.getuid() == 0:
        raise SystemExit("Run as a regular user on x86-64 Linux")
    signal.signal(signal.SIGTERM, terminate)
    kernel = platform.release()
    kernel_path = Path(f"/boot/vmlinuz-{kernel}")
    if not os.access(kernel_path, os.R_OK):
        raise SystemExit(f"Cannot read the running kernel at {kernel_path}")
    tools = (
        "qemu-system-x86_64",
        "ssh-keygen",
        "sshd",
        "ldd",
        "modprobe",
        "cpio",
        "tmux",
        "bash",
        "mount",
        "ip",
        "insmod",
        "mkdir",
        "chmod",
        "chown",
        "cat",
    )
    missing = [name for name in tools if not shutil.which(name, path=SYSTEM)]
    if missing:
        raise SystemExit("Missing VM test tools: " + ", ".join(missing))
    with tempfile.TemporaryDirectory(prefix="sxt-vm-", dir="/tmp") as directory:
        work = Path(directory)
        run(
            "go",
            "build",
            "-trimpath",
            "-o",
            work / "sxt",
            "./cmd/sxt",
            cwd=ROOT,
            env=dict(os.environ, CGO_ENABLED="0"),
        )
        run(
            "go",
            "test",
            "-c",
            "-race",
            "-tags=sxtvm",
            "-o",
            work / "vm.test",
            "./internal/tunnel",
            cwd=ROOT,
        )
        # Only the test executables and fixtures see this synthetic login environment.
        os.umask(0o022)
        os.environ.clear()
        os.environ.update(HOME=directory, PATH=SYSTEM, LANG="C", TERM="xterm-256color")
        os.environ["SXT_TEST_VM"] = directory
        port = unused_port()
        proxy_port = unused_port()
        while proxy_port == port:
            proxy_port = unused_port()
        fixture(work, port, proxy_port)
        original = (work / ".ssh/config").read_bytes()
        check_cli(work)
        guest_image(work, kernel)
        vm = boot(work, kernel, port)
        try:
            wait_for_ssh(vm, port)
            print("Guest SSH ready", flush=True)
            for args in (["vm"], ["nested"], ["-c", "vm-test"]):
                report = sp.check_output(
                    [work / "sxt", "-test", *args],
                    cwd=work,
                    text=True,
                    timeout=15,
                    stdin=sp.DEVNULL,
                )
                if "Connection test Passed" not in report or "SSH login" not in report:
                    raise RuntimeError("Missing connection test outcome")
                if args == ["nested"] and "Jump 1" not in report:
                    raise RuntimeError("Missing diagnostic for jump host")
                if "127.0.0.1" in report or "echo.vm.test" in report:
                    raise RuntimeError("Diagnostic disclosed an address")
            untrusted = work / "untrusted.conf"
            untrusted.write_text(
                f"Host probe\n  HostName 127.0.0.1\n  Port {port}\n"
                "  User sxt\n  HostKeyAlias untrusted.invalid\n  StrictHostKeyChecking yes\n"
            )
            rejected = sp.run(
                [work / "sxt", "-test", "-F", untrusted, "probe"],
                check=False,
                cwd=work,
                text=True,
                timeout=15,
                stdin=sp.DEVNULL,
                capture_output=True,
            )
            if rejected.returncode != 1 or "Host key" not in rejected.stdout:
                raise RuntimeError("Missing negative host verification result")
            if "SSH login" in rejected.stdout or "127.0.0.1" in rejected.stdout:
                raise RuntimeError("Diagnostic crossed the verification boundary")
            print("PASS  CLI direct, ID, jump and host rejection diagnostics", flush=True)
            run(
                work / "vm.test",
                "-test.v",
                "-test.run=^TestQEMU$",
                "-test.timeout=45s",
                cwd=work,
                timeout=50,
            )
            terminal_checks(work, proxy_port)
            if (work / ".ssh/config").read_bytes() != original:
                raise RuntimeError("The test unexpectedly modified the SSH config")
            print("PASS  SSH config unchanged", flush=True)
        except BaseException:
            if (work / "boot.log").exists():
                print((work / "boot.log").read_text(errors="replace")[-2000:])
            raise
        finally:
            vm.terminate()
            try:
                vm.wait(timeout=5)
            except sp.TimeoutExpired:
                vm.kill()
                vm.wait()


if __name__ == "__main__":
    main()
