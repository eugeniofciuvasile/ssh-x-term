# Recording the workspace tour

The [README](../README.md#workspace-tour) displays a static dashboard frame with a
play label. Selecting the image opens the [compact 20-second GIF](../media/tour-mobile.gif?raw=true).
The [wide preview](../media/tour.gif?raw=true) and [full 100-second GIF](../media/tour-full.gif?raw=true)
also open on request. The README itself loads no animated tour or video.

[Watch the chaptered MP4](../media/tour.mp4) for higher resolution and seekable chapters.

## Chapters

The video contains these chapter markers. Timing may vary by a few seconds on a new recording.

| Start | Scene | Main keys |
| --- | --- | --- |
| 0:00 | Favorites, pins and tags | Tab, # |
| 0:06 | SSH settings and saved logins | I, u, Ctrl+S |
| 0:11 | Search and connect | /, Enter |
| 0:15 | Split shells | F12 then v |
| 0:20 | Move and stack panes | F12 then m, H, -, `\|` |
| 0:26 | Save a layout | F12 then w, n |
| 0:30 | Download, pause and inspect a transfer | s, Tab, g, Q, p, Enter |
| 0:41 | Network Center and live SOCKS5 clients | T, Space, Tab, 1–5, p |
| 1:03 | Route topology and sample traffic | g, x, m |
| 1:10 | Plan a reverse forward | r, Enter, / |
| 1:22 | Bitwarden setup | Ctrl+K, Enter |
| 1:28 | Palettes and shortcuts | comma, arrows, Tab |
| 1:35 | Return to the live shells | Space, F12 then z |

## Reproduce locally

The recorder runs on Linux with Go, Python 3.10 or later, tmux, Kitty, Xvfb, xvfb-run, xauth,
JetBrains Mono, ffprobe and FFmpeg. FFmpeg needs X11 capture, an H.264 encoder (libx264 or libopenh264),
GIF, the palette filters and the drawtext filter. Build dependencies are the same as
for SXT. Run from the repository root.

```sh
python3 scripts/record-demo.py --check
python3 scripts/record-demo.py --out /tmp/sxt-preview
python3 scripts/record-demo.py --mobile --out /tmp/sxt-preview
python3 scripts/record-demo.py --verify --out /tmp/sxt-preview
```

The full check exercises the CLI and walks through the tour without encoding.
The desktop recording produces `tour.mp4`, `tour.gif`, `tour-full.gif` and `workspace.png`.
The separate `--mobile` recording produces `tour-mobile.gif`. Omit `--out` to replace
the corresponding files in `media/`.

Run `python3 scripts/record-demo.py --readme-gifs` to refresh only the poster and
full GIF from the existing chaptered MP4. This does not start an SSH server or capture
the screen.

## Mobile recording

Run `python3 scripts/record-demo.py --mobile` to refresh the short tour. It captures
a dedicated 1080 × 900 terminal. The phone sequence stacks the shells vertically
and keeps the entire screen, including borders, shortcuts and chapter prompts. Each
of the seven scenes uses the responsive layout of the running application.
Use `--mobile --check` to rehearse or `--mobile --verify` to check just this GIF.

## Review the outputs

Run `python3 scripts/record-demo.py --verify` to check the README files without recording.
The [media exporter](../scripts/demo_media.py) checks full decoding, dimensions, video
codec, chapter count, looping and the shorter GIF duration.

Check the poster at phone and desktop widths. Follow its link and open the full GIF. In the MP4, seek to each
chapter. Check that the progress bar and keyboard labels stay visible. Look for misplaced
terminal borders, stale prompts, incomplete transfers and any identifying information.
Keep private previews under `dist/`. Only the reviewed tour assets belong in `media/`.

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

The [catalog](../tools/demo/profiles.go) includes one imported SSH alias. The first
three entries reach a loopback-only SSH server. Its
[simulated shell](../tools/demo/fixtures.go) responds to a small list of display commands. It
cannot run programs. SFTP reads synthetic files from memory. The demo tunnel carries sample
messages to an echo channel without opening a connection to the fictional target. The remaining
catalog entries use documentation addresses for display. There is no production service behind
any of the demo data.

## Change the sequence

Edit the chapters in `Tour.show` or `Tour.phone_tour` and keep a screen assertion after each transition. Use `keys`
for terminal keys, `type` for text and `wait` for asynchronous results. Keep keyboard hints in
sync with the current bindings. The terminal dimensions, font and chapter bar are configured in
`record`. The output is a 1536 × 864 H.264 video with fast start and a 1024 × 576 GIF
at 10 frames per second. Call `preview(seconds)` at the end of a scene to keep the
preceding interval in a preview. The phone preview uses 900 × 750 frames at
10 fps. The full GIF uses 800 × 450 frames at 5 fps to limit download size. All play
at their original speed.
