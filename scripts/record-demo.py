#!/usr/bin/env python3
"""Record the actual SXT executable in a private Linux desktop with disposable data."""

import argparse
import contextlib
import json
import os
import shlex
import socket
import subprocess as sp
import sys
import tempfile
import threading
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SIZE = "1536x864"
PHONE_SIZE = "1080x900"
PHONE_CHAPTERS = 7
CHAPTERS = 13


def run(*args, **kwargs):
    return sp.run(args, check=True, **kwargs)


@contextlib.contextmanager
def process(*args, **kwargs):
    child = sp.Popen(args, **kwargs)
    try:
        yield child
    finally:
        if child.poll() is None:
            child.terminate()
            try:
                child.wait(timeout=4)
            except sp.TimeoutExpired:
                child.kill()
                child.wait()


class Tour:
    def __init__(self, base, quick, tunnels, mobile):
        self.mobile = mobile
        self.tunnels = tunnels
        self.base = base
        self.quick = quick
        self.socket = str(base / "tour.sock")
        self.started = None
        self.chapters = []
        self.previews = []

    def tmux(self, *args):
        return sp.check_output(["tmux", "-S", self.socket, *args], text=True)

    def wait(self, label, timeout=7, pane="tour:"):
        deadline = time.monotonic() + timeout
        while True:
            screen = self.tmux("capture-pane", "-p", "-t", pane)
            if label in screen:
                return
            if time.monotonic() > deadline:
                raise RuntimeError(f"Expected {label!r} in demo screen\n{screen}")
            time.sleep(0.06)

    def check_cli(self):
        """Check legacy and v3 entry points against the loopback fixture only."""
        binary = str(self.base / "sxt")
        config = self.base / "lab/.ssh/config"
        original = config.read_bytes()
        for flags, expected in (
            (["-v"], "ssh-x-term version"),
            (["--version"], "ssh-x-term version"),
            (["-h"], "Usage"),
            (["--help"], "Usage"),
            (["-i"], "Found 20 connection(s)"),
            (["-G", "reader@atlas"], "user reader"),
            (["-F", str(config), "-G", "atlas"], "hostname 127.0.0.1"),
        ):
            output = sp.check_output([binary, *flags], text=True, timeout=5)
            if expected not in output:
                raise RuntimeError(f"Unexpected result for {flags}: {output}")
        for flags, user in (
            (["-l"], "atlas"),
            (["-c", "demo-00"], "atlas"),
            (["atlas"], "atlas"),
            (["reader@atlas"], "reader"),
            (["-as", "reader", "-ssh", "atlas"], "reader"),
        ):
            pane = self.tmux(
                "new-window", "-d", "-P", "-F", "#{pane_id}", "--", binary, *flags,
            ).strip()
            if flags == ["-l"]:
                self.wait("Quick connect", pane=pane)
                self.tmux("send-keys", "-t", pane, "atlas", "Enter")
            self.wait(f"{user}  /  demo cluster", pane=pane)
            self.tmux("send-keys", "-t", pane, "status", "Enter")
            self.wait("edge-router", pane=pane)
            self.tmux("kill-pane", "-t", pane)
        if config.read_bytes() != original:
            raise RuntimeError("The SSH configuration changed during CLI checks")
        print("Verified CLI entry points and read-only import", flush=True)

    def pause(self, seconds):
        time.sleep(min(seconds, 0.18) if self.quick else seconds)

    def keys(self, *args):
        # Escape followed immediately by another key is an Alt sequence.
        if len(args) > 1 and "Escape" in args:
            for key in args:
                self.keys(key)
            return
        self.tmux("send-keys", *args)
        time.sleep(0.14)

    def type(self, text):
        for char in text:
            self.tmux("send-keys", "-l", char)
            time.sleep(0.03 if self.quick else 0.095)

    def elapsed(self):
        return 0.0 if self.started is None else time.monotonic() - self.started

    def preview(self, seconds):
        """Keep the last few seconds of this scene for the short README loop."""
        if self.quick:
            return
        end = self.elapsed()
        start = max(self.chapters[-1][0], end - seconds)
        self.previews.append((start, end))

    def chapter(self, title, keys):
        count = PHONE_CHAPTERS if self.mobile else 3 if self.tunnels else CHAPTERS
        self.chapters.append((self.elapsed(), title))
        number = len(self.chapters)
        print(f"{number:02}  {title}", flush=True)
        width = int(self.tmux("display-message", "-p", "#{pane_width}"))
        split = int(width * number / count)
        progress = "#[fg=#55e6c1]" + "━" * split + "#[fg=#294357]" + "━" * (width - split)
        label = (
            f"#[bg=#55e6c1,fg=#0e1822,bold]  {number:02} / {count:02}  "
            f"#[bg=#192b3b,fg=#f4f8fc]  {title}"
            f"#[align=right,fg=#88d9fe] {keys}   "
            "#[fg=#91aabc,nobold]   DEMO DATA  "
        )
        self.tmux("set", "-g", "status-format[0]", progress)
        self.tmux("set", "-g", "status-format[1]", label)
        self.tmux("refresh-client", "-S")

    def proxy_scene(self):
        """Exercise a second independent SSH transport with two loopback clients."""
        profiles = self.base / "lab/.config/ssh-x-term/profiles.json"
        saved = json.loads(profiles.read_text())["profiles"]
        port = next(
            rule["bind_port"]
            for host in saved
            for rule in host.get("tunnels", [])
            if rule["id"] == "demo-proxy"
        )
        self.keys("3")
        self.wait("Studio relay")
        self.keys("Space")
        self.wait("Accepting")
        with traffic(port, proxy=True), traffic(port, proxy=True):
            self.wait("#2")
            self.pause(2.4)
            self.keys("p")
            self.wait("Paused")
            self.pause(1.7)
            self.preview(2.3)
            self.keys("p")
            self.wait("Accepting")
            self.keys("1")
            self.wait("Metrics stream")
            self.pause(1.6)
            self.keys("4")
            self.wait("SSH endpoint")
            self.pause(1.6)
            self.keys("5")
            self.wait("Listener activity")
            self.pause(1.5)
            self.keys("3")
            self.wait("Studio relay")
        self.keys("Space")
        self.wait("Tunnel stopped")
        self.keys("1", "Home")
        self.wait("Live · LOCAL · Metrics stream")

    def routes(self, port):
        if not self.tunnels:
            self.chapter("Explore Network Center and two live proxy clients", "T    Tab    1–5    p")
        self.keys("T")
        self.wait("Saved tunnels")
        self.pause(1.0)
        self.keys("Space")
        self.wait("Live · LOCAL · Metrics stream")
        with traffic(port):
            self.pause(2)
            self.keys("Tab")
            self.wait("Selected route")
            self.pause(4)
            self.preview(3.2)
            self.proxy_scene()
            self.keys("Down")
            self.pause(1.25)
            self.keys("Up")
            self.pause(1)
            self.chapter("Follow a live route and inspect sample traffic", "g    [ ]    x    m")
            self.keys("g")
            self.wait("Connection path")
            self.pause(1.6)
            for _ in range(3):
                self.keys("]")
            self.pause(1.6)
            self.preview(1.8)
            self.keys("x")
            self.pause(0.5)
            self.keys("m")
            self.wait("ASCII")
            self.pause(1.5)
            self.keys("x")
            self.pause(0.95)
            self.keys("Escape")
        self.keys("Space")
        self.wait("Tunnel stopped")
        self.chapter("Plan a route from saved hosts", "r     Enter     /")
        self.keys("r")
        self.wait("Listen on")
        self.pause(1.3)
        self.keys("Down")
        self.pause(1)
        self.keys("Enter")
        self.wait("Forward through")
        self.pause(1.3)
        self.keys("Enter")
        self.wait("Reach service")
        self.pause(1.2)
        self.keys("/")
        self.type("Postgres")
        self.wait("Postgres Primary")
        self.pause(1.4)
        self.preview(2.0)
        self.keys("Enter")
        self.wait("Target port")
        self.type("Data preview")
        self.keys("Tab", "Tab", "Tab", "Tab")
        self.keys("C-e", "C-u")
        self.type("5432")
        self.wait("5432")
        self.pause(1.35)
        self.keys("Escape", "Escape")
        self.wait("Connections")

    def phone_tour(self, port):
        """Show whole screens on a narrower terminal, with stacked live shells."""
        self.pause(1.6)
        self.keys("Tab")
        self.wait("Atlas Gateway")
        self.pause(1.15)
        self.preview(2.5)
        self.keys("Tab", "Tab", "Home")

        self.chapter("Connect with SSH", "Enter")
        self.keys("Enter")
        self.wait("demo cluster")
        self.type("status")
        self.keys("Enter")
        self.wait("edge-router")
        self.pause(1.75)
        self.preview(2.6)

        self.chapter("Stack two live shells", "F12  s")
        self.keys("F12", "s")
        self.wait("Select host")
        self.keys("Home", "Down", "Enter")
        self.wait("beacon")
        self.type("releases")
        self.keys("Enter")
        self.wait("Dublin")
        self.wait("edge-router")
        self.pause(2.15)
        self.preview(3.0)
        self.keys("F12", "h")
        self.wait("Connections")
        self.keys("Home")

        self.chapter("Browse files with SFTP", "s    Tab")
        self.keys("s")
        self.wait("atlas-release")
        self.pause(0.9)
        self.keys("Tab")
        self.pause(1.5)
        self.preview(2.4)

        self.chapter("Pause and resume a copy", "g    Q    p")
        self.keys("g")
        self.keys("Q")
        self.wait("Running")
        self.pause(0.9)
        self.keys("p")
        self.wait("Paused")
        self.pause(0.95)
        self.keys("p")
        self.wait("Running")
        self.pause(0.8)
        self.preview(2.9)
        self.wait("Done", 14)
        self.keys("Escape", "Escape")
        self.wait("Connections")

        self.chapter("Monitor live tunnels", "T    Space    Tab")
        self.keys("T")
        self.wait("Saved tunnels")
        self.keys("Space")
        self.wait("Live · LOCAL")
        with traffic(port):
            self.pause(2)
            self.keys("Tab")
            self.wait("Selected route")
            self.pause(4.7)
            self.preview(4.0)
        self.keys("Space")
        self.wait("Tunnel stopped")
        self.keys("Escape")
        self.wait("Connections")

        self.chapter("Choose a theme", ",    arrows")
        self.keys(",")
        self.wait("Palettes")
        for _ in range(3):
            self.pause(0.9)
            self.keys("Right")
        self.pause(0.85)
        self.preview(2.6)
        self.keys("Escape")

    def show(self, port):
        if self.mobile:
            self.phone_tour(port)
            return
        if self.tunnels:
            self.pause(1.1)
            self.routes(port)
            return
        self.pause(2.4)
        self.preview(2.0)
        self.keys("Tab")
        self.wait("All 20")
        self.pause(1.0)
        self.keys("Tab")
        self.pause(0.85)
        self.keys("Tab", "Home")
        self.keys("-l", "#")
        self.wait("Save & back")
        self.pause(1.35)
        self.keys("Escape")
        self.wait("Atlas Gateway")
        self.chapter("Inspect SSH settings and save a login", "I     u     Ctrl+S")
        self.keys("I")
        self.wait("SSH · Destination")
        self.pause(2.1)
        self.keys("Escape", "u")
        self.wait("Connect once to atlas")
        self.type("reader")
        self.keys("C-s")
        self.wait("Saved reader")
        self.pause(1.25)
        self.preview(1.55)
        self.keys("Escape")
        self.wait("Connections")

        self.chapter("Search and open a native SSH session", "/     Enter")
        self.keys("/")
        self.type("Atlas")
        self.wait("results")
        self.pause(1.0)

        self.keys("Enter")
        self.wait("demo cluster")
        self.type("status")
        self.keys("Enter")
        self.wait("edge-router")
        self.pause(1.75)
        self.preview(2.2)

        self.chapter("Connect a second host side by side", "F12  v")
        self.keys("F12", "v")
        self.wait("Select host")
        if "results" in self.tmux("capture-pane", "-p"):
            self.keys("Escape")
        self.keys("Home", "Down")
        self.pause(0.75)
        self.keys("Enter")
        self.wait("beacon")
        self.pause(0.55)
        self.type("releases")
        self.keys("Enter")
        self.wait("Dublin")
        self.pause(1.6)
        self.preview(1.8)

        self.chapter("Move live panes with Vim keys", "F12  m     H     -     |")
        self.keys("F12", "m")
        self.wait("TILES")
        self.pause(0.8)
        self.keys("H")
        self.pause(1.2)
        self.keys("-")
        self.pause(1.25)
        self.keys("|")
        self.pause(0.9)
        self.preview(2.25)
        self.keys("p")
        self.wait("Open panes")
        self.pause(1.25)
        self.keys("Escape", "Escape")

        self.chapter("Save a workspace for later", "F12  w     n")
        self.keys("F12", "w")
        self.wait("Workspaces")
        self.keys("n")
        self.type("Morning checks")
        self.keys("Enter")
        self.wait("Morning checks")
        self.pause(0.7)
        self.preview(1.6)
        self.pause(1.3)
        self.keys("Escape", "F12", "h")
        self.wait("Connections")
        self.keys("Home")

        self.chapter("Transfer files in the background", "s   Tab   g   Q   p   Enter")
        self.keys("s")
        self.wait("atlas-release.tar.gz")
        self.pause(1.45)
        self.keys("Tab")
        self.pause(0.85)
        self.preview(2.2)
        self.keys("g")
        self.pause(0.5)
        self.keys("Q")
        self.wait("Running")
        self.pause(0.7)
        self.keys("p")
        self.wait("Paused")
        self.pause(1.1)
        self.preview(1.9)
        self.keys("p")
        self.wait("Done", 14)
        self.pause(0.8)
        self.keys("Enter")
        self.wait("Transferred")
        self.pause(1.6)
        self.keys("Escape")
        self.wait("Done")
        self.keys("Escape", "Escape")
        self.wait("Connections")
        self.keys("F8")
        self.wait("Notifications")
        self.pause(1.2)
        self.keys("Escape")

        self.routes(port)

        self.chapter("Find Bitwarden setup in the action palette", "Ctrl+K     Enter")
        self.keys("C-k")
        self.wait("Actions")
        self.type("reconfigure")
        self.wait("Reconfigure Bitwarden")
        self.pause(0.9)
        self.keys("Enter")
        self.wait("Use existing CLI")
        self.keys("-l", "https://vault.example.invalid")
        self.keys("Tab")
        self.type("demo@example.invalid")
        self.wait("demo@example.invalid")
        self.pause(1.5)
        self.preview(1.8)
        self.keys("Escape")
        self.wait("Connections")

        self.chapter("Choose a palette and review shortcuts", ",     arrows     Tab")
        self.keys(",")
        self.wait("Palettes")
        self.pause(0.9)
        for key in ["Right", "Right", "Right", "Right"]:
            self.keys(key)
            self.pause(0.8)
        self.preview(1.9)
        self.keys("Tab")
        self.wait("Rebind")
        self.pause(1.45)
        self.keys("Escape")

        self.chapter("Return to both live shells", "Space     F12  z")
        self.keys("Space")
        self.wait("edge-router")
        self.pause(0.85)
        self.keys("F12", "z")
        self.pause(0.95)
        self.keys("F12", "z")
        self.wait("Dublin")
        self.pause(2.6)
        self.preview(1.55)


@contextlib.contextmanager
def traffic(port, proxy=False):
    """Send only synthetic messages to the fixture's loopback echo channel."""
    stop = threading.Event()
    live = threading.Event()

    def feed():
        with socket.create_connection(("127.0.0.1", port), timeout=2) as conn:
            if proxy:
                conn.sendall(bytes([5, 1, 0]))
                if conn.recv(2, socket.MSG_WAITALL) != bytes([5, 0]):
                    raise RuntimeError("Demo SOCKS5 negotiation failed")
                conn.sendall(bytes([5, 1, 0, 3, 12]) + b"echo.invalid" + bytes([0, 80]))
                reply = conn.recv(10, socket.MSG_WAITALL)
                if len(reply) != 10 or reply[:2] != bytes([5, 0]):
                    raise RuntimeError("Demo proxy did not open its synthetic echo channel")
            n = 0
            while not stop.is_set():
                n += 1
                msg = f"atlas.metrics   sample={n:04d}   latency=12ms   healthy=true\n".encode()
                conn.sendall(msg)
                if conn.recv(512):
                    live.set()
                stop.wait(0.07 + (n % 5) * 0.018)

    thread = threading.Thread(target=feed, daemon=True)
    thread.start()
    try:
        if not live.wait(3):
            raise RuntimeError("The demo tunnel did not echo data")
        yield
    finally:
        stop.set()
        thread.join(3)


def record(base, port, quick, tunnels, mobile):
    # This function is called only inside xvfb-run. Never capture the user's display.
    tour = Tour(base, quick, tunnels, mobile)
    size = PHONE_SIZE if mobile else SIZE
    width, height = size.split("x")
    conf = base / "tmux.conf"
    conf.write_text("""set -g default-terminal tmux-256color
set -as terminal-features ',xterm*:RGB'
set -g status 2
set -g status-style 'bg=#192b3b,fg=#e6eef6'
set -g status-format[0] ''
set -g status-format[1] ''
set -g escape-time 10
set -g display-time 0
set -g allow-rename off
""")
    tour.tmux(
        "-f",
        str(conf),
        "new-session",
        "-d",
        "-x",
        "136",
        "-y",
        "33",
        "-s",
        "tour",
        "-c",
        str(base / "lab/studio"),
        "exec " + shlex.quote(str(base / "sxt")),
    )
    try:
        with process(
            "kitty",
            "--config",
            "NONE",
            "-o",
            "linux_display_server=x11",
            "-o",
            f"initial_window_width={width}",
            "-o",
            f"initial_window_height={height}",
            "-o",
            "remember_window_size=no",
            "-o",
            "font_family=JetBrains Mono",
            "-o",
            "font_size=14",
            "-o",
            "background=#0e1822",
            "-o",
            "window_padding_width=12",
            "tmux",
            "-S",
            tour.socket,
            "attach",
            "-t",
            "tour",
            stderr=sp.DEVNULL,
        ):
            tour.wait("Atlas Gateway")
            for _ in range(90):
                if tour.tmux("list-clients").strip():
                    break
                time.sleep(0.1)
            else:
                raise RuntimeError("The isolated display has no terminal client")
            if mobile:
                tour.chapter("Find favorite hosts", "Tab")
            elif tunnels:
                tour.chapter("Explore Network Center and two live proxy clients", "T    Tab    1–5    p")
            else:
                tour.chapter("Browse favorites, pins and tags", "Tab     Tags")
            time.sleep(0.7)
            if quick:
                if not tunnels and not mobile:
                    tour.check_cli()
                tour.show(port)
                return
            encoders = sp.check_output(["ffmpeg", "-hide_banner", "-encoders"], text=True)
            codec = (
                ["-c:v", "libx264", "-crf", "15", "-preset", "veryfast"]
                if "libx264 " in encoders
                else ["-c:v", "libopenh264", "-b:v", "4500k"]
            )
            cmd = [
                "ffmpeg",
                "-v",
                "error",
                "-f",
                "x11grab",
                "-framerate",
                "24",
                "-draw_mouse",
                "0",
                "-video_size",
                size,
                "-i",
                os.environ["DISPLAY"],
                "-an",
                *codec,
                "-g",
                "48",
                "-pix_fmt",
                "yuv420p",
                "-movflags",
                "+faststart",
                str(base / "tour.mp4"),
            ]
            with process(*cmd, stdin=sp.PIPE) as video:
                tour.started = time.monotonic()
                tour.show(port)
                video.communicate(input=b"q\n", timeout=15)
                if video.returncode:
                    raise RuntimeError("Video encoding failed")
            timeline = {"chapters": tour.chapters, "clips": tour.previews}
            (base / "timeline.json").write_text(json.dumps(timeline))
    finally:
        sp.run(["tmux", "-S", tour.socket, "kill-server"], stderr=sp.DEVNULL, check=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument(
        "--verify", action="store_true", help="Validate existing GIF and MP4 files"
    )
    actions.add_argument(
        "--readme-gifs", action="store_true", help="Refresh the poster and full GIF from the existing tour.mp4"
    )
    actions.add_argument(
        "--check", action="store_true", help="Exercise demo screens without encoding"
    )
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--tunnels-only", action="store_true", help="Export the tunnel preview")
    mode.add_argument("--mobile", action="store_true", help="Record a full-frame phone GIF")
    parser.add_argument("--out", type=Path, default=ROOT / "media")
    args = parser.parse_args()
    sys.dont_write_bytecode = True
    from demo_media import (
        export_mobile,
        export_tour,
        readme_gifs,
        verify_mobile,
        verify_tour,
    )

    name = "tunnels" if args.tunnels_only else "tour"
    count = 3 if args.tunnels_only else CHAPTERS
    if args.readme_gifs:
        if args.tunnels_only or args.mobile:
            parser.error("--readme-gifs requires the complete tour")
        readme_gifs(args.out)
        return
    if args.verify:
        if args.mobile:
            verify_mobile(args.out)
        else:
            verify_tour(args.out, name, count)
            if not args.tunnels_only:
                verify_mobile(args.out)
        return
    size = PHONE_SIZE if args.mobile else SIZE
    with tempfile.TemporaryDirectory(prefix="sxt-tour-") as tmp:
        base = Path(tmp)
        for src, binary in [("./cmd/sxt", "sxt"), ("./tools/demo", "fixtures")]:
            run("go", "build", "-trimpath", "-buildvcs=false", "-o", base / binary, src, cwd=ROOT)
        env = {
            "PATH": os.environ["PATH"],
            "HOME": str(base / "lab"),
            "USER": "demo",
            "LANG": "C.UTF-8",
            "TERM": "xterm-256color",
            "COLORTERM": "truecolor",
            "SHELL": "/bin/sh",
            "LIBGL_ALWAYS_SOFTWARE": "1",
            "XDG_RUNTIME_DIR": tmp,
            "DBUS_SESSION_BUS_ADDRESS": "unix:path=" + tmp + "/no-bus",
        }
        with process(base / "fixtures", base / "lab", stdout=sp.PIPE, env=env, text=True) as server:
            port = int(server.stdout.readline())
            child = (
                "import runpy, sys, pathlib\n"
                "record = runpy.run_path(sys.argv[1])['record']\n"
                "record(pathlib.Path(sys.argv[2]), int(sys.argv[3]), "
                "sys.argv[4]=='1', sys.argv[5]=='1', sys.argv[6]=='1')"
            )
            run(
                "xvfb-run",
                "-a",
                "-s",
                f"-screen 0 {size}x24 -nolisten tcp",
                sys.executable,
                "-c",
                child,
                Path(__file__).resolve(),
                base,
                str(port),
                str(int(args.check)),
                str(int(args.tunnels_only)),
                str(int(args.mobile)),
                env=env,
            )
        if args.check:
            return
        if args.mobile:
            export_mobile(base, args.out, PHONE_CHAPTERS)
        else:
            export_tour(base, args.out, name, count)


if __name__ == "__main__":
    main()
