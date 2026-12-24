# Recording the workspace tour

[Watch the MP4](../media/tour.mp4) or [open the looping preview](../media/tour.gif). Both show
the source build with fictional hosts. The 12-chapter recording includes chapter titles
and keyboard shortcuts.

## Reproduce locally

The recorder runs on Linux with Go, Python 3.10 or later, tmux, Kitty, Xvfb, xvfb-run, xauth,
JetBrains Mono and FFmpeg. FFmpeg needs X11 capture, an H.264 encoder (libx264 or libopenh264),
GIF and the palette filters. Build dependencies are the same as for SXT. Run from the repository
root.

```sh
python3 scripts/record-demo.py --check
python3 scripts/record-demo.py --out /tmp/sxt-preview
```

The check goes through every screen without encoding. The second command writes `tour.mp4` and
`tour.gif` to the chosen directory. Omit `--out` to replace the two README assets in `media/`.
Inspect both outputs after changing terminal fonts or rendering code.

## Tunnel review

To record only the dashboard, topology and route planning scenes, run

```sh
python3 scripts/record-demo.py --tunnels-only --out dist/review-v3
```

This writes `tunnels.mp4` and `tunnels.gif` without touching the README assets.
The full sequence also includes those chapters. The README tour includes the reviewed tunnel
sequence alongside SSH, SFTP, Bitwarden and settings.

## How it works

The [recorder](../scripts/record-demo.py) builds the real application and a
[fixture server](../tools/demo/main.go) in a temporary directory. It starts an isolated tmux
server and Kitty on a private Xvfb display. The capture contains that display alone. The process
receives a temporary home, a separate local profile catalog, generated host and user keys and no
agent or Bitwarden session. It does not import the current user's SSH configuration or read
their terminal history.

The first three catalog entries reach a loopback-only SSH server. Its
[simulated shell](../tools/demo/fixtures.go) responds to a small list of display commands. It
cannot run programs. SFTP reads synthetic files from memory. The demo tunnel carries sample
messages to an echo channel without opening a connection to the fictional target. The remaining
catalog entries use documentation addresses for display. There is no production service behind
any of the demo data.

## Change the sequence

Edit the chapters in `Tour.show` and keep a screen assertion after each transition. Use `keys`
for terminal keys, `type` for text and `wait` for asynchronous results. Keep keyboard hints in
sync with the current bindings. The terminal dimensions, font and chapter bar are configured in
`record`. The output is a 1536 × 864 video with a smaller animated GIF for the README.
