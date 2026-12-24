#!/usr/bin/env python3
"""Record the actual SXT executable in a private Linux desktop with disposable data."""

import argparse
import contextlib
import os
import shlex
import shutil
import socket
import subprocess as sp
import sys
import tempfile
import threading
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SIZE = "1536x864"
CHAPTERS = 12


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
    def __init__(self, base, quick, tunnels):
        self.tunnels = tunnels
        self.base = base
        self.quick = quick
        self.socket = str(base / "tour.sock")

    def tmux(self, *args):
        return sp.check_output(["tmux", "-S", self.socket, *args], text=True)

    def wait(self, label, timeout=7):
        deadline = time.monotonic() + timeout
        while True:
            screen = self.tmux("capture-pane", "-p")
            if label in screen:
                return
            if time.monotonic() > deadline:
                raise RuntimeError(f"Expected {label!r} in demo screen\n{screen}")
            time.sleep(0.06)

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

    def chapter(self, number, title, keys):
        count = 3 if self.tunnels else CHAPTERS
        if self.tunnels:
            number -= 6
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

    def routes(self, port):
        self.chapter(7, "Monitor tunnels across the workspace", "T     Space")
        self.keys("T")
        self.wait("Saved tunnels")
        self.pause(1.0)
        self.keys("Space")
        self.wait("Live · LOCAL · Metrics stream")
        with traffic(port):
            self.pause(6)
            self.keys("Down")
            self.pause(1.25)
            self.keys("Up")
            self.pause(1)
            self.chapter(8, "Follow a live route and inspect sample traffic", "g     x     m")
            self.keys("g")
            self.wait("Connection path")
            self.pause(3.2)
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
        self.chapter(9, "Plan a route from saved hosts", "r     Enter     /")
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
        self.keys("Enter")
        self.wait("Target port")
        self.type("Data preview")
        self.pause(1.2)
        self.keys("Escape", "Escape")
        self.wait("Connections")

    def show(self, port):
        if self.tunnels:
            self.pause(1.1)
            self.routes(port)
            return
        self.pause(2.4)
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
        self.keys("/")
        self.type("Atlas")
        self.wait("results")
        self.pause(1.0)

        self.chapter(2, "Open a native SSH session", "Enter")
        self.keys("Enter")
        self.wait("demo cluster")
        self.type("status")
        self.keys("Enter")
        self.wait("edge-router")
        self.pause(1.75)

        self.chapter(3, "Connect a second host side by side", "F12  v")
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
        self.pause(1.4)

        self.chapter(4, "Move live panes with Vim keys", "F12  m     H     -     |")
        self.keys("F12", "m")
        self.wait("TILES")
        self.pause(0.8)
        self.keys("H")
        self.pause(1.2)
        self.keys("-")
        self.pause(1.25)
        self.keys("|")
        self.pause(0.9)
        self.keys("p")
        self.wait("Open panes")
        self.pause(1.25)
        self.keys("Escape", "Escape")

        self.chapter(5, "Save a workspace for later", "F12  w     n")
        self.keys("F12", "w")
        self.wait("Workspaces")
        self.keys("n")
        self.type("Morning checks")
        self.keys("Enter")
        self.wait("Morning checks")
        self.pause(2.0)
        self.keys("Escape", "F12", "h")
        self.wait("Connections")
        self.keys("Home")

        self.chapter(6, "Download over SFTP and control the queue", "s     Tab     g     Q")
        self.keys("s")
        self.wait("atlas-release.tar.gz")
        self.pause(1.45)
        self.keys("Tab")
        self.pause(0.85)
        self.keys("g")
        self.pause(0.5)
        self.keys("Q")
        self.wait("Running")
        self.pause(0.7)
        self.keys("p")
        self.wait("Paused")
        self.pause(1.1)
        self.keys("p")
        self.wait("Done", 14)
        if self.quick:
            self.keys("Enter")
            self.wait("Transferred")
            self.keys("Escape")
            self.wait("Done")
        self.pause(1.15)
        self.keys("Escape", "Escape")
        self.wait("Connections")
        self.keys("F8")
        self.wait("Notifications")
        self.pause(1.2)
        self.keys("Escape")

        self.routes(port)

        self.chapter(10, "Find Bitwarden setup in the action palette", "Ctrl+K     Enter")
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
        self.keys("Escape")
        self.wait("Connections")

        self.chapter(11, "Choose a palette and review shortcuts", ",     arrows     Tab")
        self.keys(",")
        self.wait("Palettes")
        self.pause(0.9)
        for key in ["Right", "Right", "Right", "Right"]:
            self.keys(key)
            self.pause(0.8)
        self.keys("Tab")
        self.wait("Rebind")
        self.pause(1.45)
        self.keys("Escape")

        self.chapter(12, "Return to both live shells", "Space     F12  z")
        self.keys("Space")
        self.wait("edge-router")
        self.pause(0.85)
        self.keys("F12", "z")
        self.pause(0.95)
        self.keys("F12", "z")
        self.wait("Dublin")
        self.pause(2.6)


@contextlib.contextmanager
def traffic(port):
    """Send only synthetic messages to the fixture's loopback echo channel."""
    stop = threading.Event()
    live = threading.Event()

    def feed():
        with socket.create_connection(("127.0.0.1", port), timeout=2) as conn:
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


def record(base, port, quick, tunnels):
    # This function is called only inside xvfb-run. Never capture the user's display.
    tour = Tour(base, quick, tunnels)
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
            "initial_window_width=1536",
            "-o",
            "initial_window_height=864",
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
            if tunnels:
                tour.chapter(7, "Monitor tunnels across the workspace", "T     Space")
            else:
                tour.chapter(1, "Find hosts by tag, favorite or name", "Tab     Tags     /")
            time.sleep(0.7)
            if quick:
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
                SIZE,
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
                tour.show(port)
                video.communicate(input=b"q\n", timeout=15)
                if video.returncode:
                    raise RuntimeError("Video encoding failed")
    finally:
        sp.run(["tmux", "-S", tour.socket, "kill-server"], stderr=sp.DEVNULL, check=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check", action="store_true", help="Exercise demo screens without encoding"
    )
    parser.add_argument("--tunnels-only", action="store_true", help="Export the tunnel preview")
    parser.add_argument("--out", type=Path, default=ROOT / "media")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="sxt-tour-") as tmp:
        base = Path(tmp)
        for src, name in [("./cmd/sxt", "sxt"), ("./tools/demo", "fixtures")]:
            run("go", "build", "-trimpath", "-buildvcs=false", "-o", base / name, src, cwd=ROOT)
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
                "sys.argv[4]=='1', sys.argv[5]=='1')"
            )
            run(
                "xvfb-run",
                "-a",
                "-s",
                f"-screen 0 {SIZE}x24 -nolisten tcp",
                sys.executable,
                "-c",
                child,
                Path(__file__).resolve(),
                base,
                str(port),
                str(int(args.check)),
                str(int(args.tunnels_only)),
                env=env,
            )
        if args.check:
            return
        src = base / "tour.mp4"
        filters = "fps=7,scale=960:-2:flags=lanczos"
        run(
            "ffmpeg",
            "-v",
            "error",
            "-i",
            src,
            "-vf",
            filters + ",palettegen",
            "-frames:v",
            "1",
            base / "palette.png",
        )
        run(
            "ffmpeg",
            "-v",
            "error",
            "-i",
            src,
            "-i",
            base / "palette.png",
            "-lavfi",
            filters + "[scaled];[scaled][1:v]paletteuse=dither=none:diff_mode=rectangle",
            "-loop",
            "0",
            base / "tour.gif",
        )
        args.out.mkdir(exist_ok=True, parents=True)
        for name in ("tour.gif", "tour.mp4"):
            destination = name.replace("tour", "tunnels") if args.tunnels_only else name
            shutil.copyfile(base / name, args.out / destination)


if __name__ == "__main__":
    main()
