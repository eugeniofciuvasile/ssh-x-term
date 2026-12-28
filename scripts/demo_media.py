"""Export a seekable recording, responsive previews and a full GIF for the README."""

import json
import subprocess as sp
import tempfile
from pathlib import Path


def ffmpeg(*args):
    sp.run(["ffmpeg", "-v", "error", "-xerror", *args], check=True)


def probe(path):
    return json.loads(
        sp.check_output(
            [
                "ffprobe",
                "-v",
                "error",
                "-show_streams",
                "-show_chapters",
                "-show_format",
                "-of",
                "json",
                path,
            ]
        )
    )


def chapter_video(source, output, chapters, duration):
    """Use actual scene boundaries so slow machines still produce accurate chapters."""
    metadata = source.with_suffix(".ffmeta")
    marks = [round(start * 1000) for start, _ in chapters] + [round(duration * 1000)]
    with metadata.open("w", encoding="utf-8") as file:
        file.write(";FFMETADATA1\ntitle=SSH-X-Term · Workspace tour\n")
        for i, (_, title) in enumerate(chapters):
            if marks[i] >= marks[i + 1]:
                raise ValueError(f"Invalid chapter duration for {title}")
            file.write("[CHAPTER]\nTIMEBASE=1/1000\n")
            file.write(f"START={marks[i]}\nEND={marks[i + 1]}\ntitle={title}\n")
    ffmpeg(
        "-i",
        source,
        "-f",
        "ffmetadata",
        "-i",
        metadata,
        "-map",
        "0:v:0",
        "-map_chapters",
        "1",
        "-map_metadata",
        "1",
        "-c:v",
        "copy",
        "-movflags",
        "+faststart",
        output,
    )


def looping_preview(source, output, clips, width=1024):
    """Sample short highlights at natural speed using one palette across the loop."""
    selection = "+".join(f"between(t,{start:.3f},{end:.3f})" for start, end in clips)
    filters = f"fps=10,select='{selection}',setpts=N/10/TB,scale={width}:-2:flags=lanczos"
    encode_gif(source, output, filters)


def encode_gif(source, output, filters):
    palette = output.with_suffix(".png")
    ffmpeg(
        "-i",
        source,
        "-vf",
        filters + ",palettegen",
        "-frames:v",
        "1",
        palette,
    )
    ffmpeg(
        "-i",
        source,
        "-i",
        palette,
        "-lavfi",
        filters + "[scene];[scene][1:v]paletteuse=dither=none:diff_mode=rectangle",
        "-loop",
        "0",
        output,
    )
    palette.unlink()


def verify_mobile(directory):
    duration = verify_file(directory / "tour-mobile.gif", "gif", 900, 750)
    if abs(duration - 20) > 0.5:
        raise ValueError("Expected a 20-second phone preview")


def export_mobile(base, directory, count):
    """Scale the entire dedicated phone recording without cropping its terminal."""
    timeline = json.loads((base / "timeline.json").read_text())
    if len(timeline["chapters"]) != count or len(timeline["clips"]) != count:
        raise ValueError("Incomplete mobile recording")
    directory.mkdir(exist_ok=True, parents=True)
    with tempfile.TemporaryDirectory(dir=directory) as tmp:
        target = Path(tmp) / "tour-mobile.gif"
        looping_preview(base / "tour.mp4", target, timeline["clips"], width=900)
        verify_mobile(target.parent)
        target.replace(directory / target.name)


def verify_file(path, codec, width, height):
    """Check the format, frame size and full playback, including GIF loop metadata."""
    info = probe(path)
    streams = [s for s in info["streams"] if s["codec_type"] != "data"]
    if len(streams) != 1 or streams[0]["codec_name"] != codec:
        raise ValueError(f"Unexpected media streams in {path}")
    if (streams[0]["width"], streams[0]["height"]) != (width, height):
        raise ValueError(f"Unexpected dimensions in {path}")
    if codec == "gif":
        with path.open("rb") as file:
            if b"NETSCAPE2.0\x03\x01\x00\x00" not in file.read(4096):
                raise ValueError(f"Missing infinite loop in {path}")
    ffmpeg("-i", path, "-map", "0:v:0", "-f", "null", "-")
    duration = float(info["format"]["duration"])
    print(f"{path.name}  {duration:.1f}s  {path.stat().st_size / 2**20:.1f} MiB")
    return duration


def tour_poster(source, chapters, output):
    """Use one dashboard frame so README clients load no animation until a tap."""
    start = float(chapters[7]["start_time"]) + 5.8
    filters = [
        "trim=end_frame=1",
        "scale=1024:-2:flags=lanczos",
        "crop=1024:528:0:0",
        "pad=1024:616:0:0:color=0x192b3b",
        "drawbox=x=0:y=528:w=1024:h=4:color=0x55e6c1:t=fill",
        "drawtext=font='DejaVu Sans':text='▶':fontcolor=0x55e6c1:fontsize=42:x=32:y=555",
        "drawtext=font='JetBrains Mono':text='Play tour':fontcolor=0xf4f8fc:fontsize=40:x=100:y=554",
        "drawtext=font='JetBrains Mono':text='20 sec':fontcolor=0x88d9fe:fontsize=36:x=w-tw-34:y=559",
        "split[v][p];[p]palettegen=reserve_transparent=0[c];[v][c]paletteuse=dither=none",
    ]
    ffmpeg("-ss", str(start), "-i", source, "-vf", ",".join(filters), "-frames:v", "1", output)


def verify_readme_gifs(directory, duration):
    poster = probe(directory / "workspace.png")["streams"][0]
    if (poster["codec_name"], poster["width"], poster["height"]) != ("png", 1024, 616):
        raise ValueError("Invalid README poster")
    full = verify_file(directory / "tour-full.gif", "gif", 800, 450)
    if abs(full - duration) > 0.3:
        raise ValueError("Unexpected duration for the full tour")


def readme_gifs(directory):
    """Build the poster and complete animation from the chaptered video."""
    source = directory / "tour.mp4"
    info = probe(source)
    if len(info["chapters"]) != 13:
        raise ValueError("Expected the 13-chapter workspace recording")
    with tempfile.TemporaryDirectory(dir=directory) as tmp:
        work = Path(tmp)
        tour_poster(source, info["chapters"], work / "workspace.png")
        encode_gif(source, work / "tour-full.gif", "fps=5,scale=800:-2:flags=lanczos")
        verify_readme_gifs(work, float(info["format"]["duration"]))
        for name in ("tour-full.gif", "workspace.png"):
            (work / name).replace(directory / name)


def verify_tour(directory, name, count):
    video = directory / f"{name}.mp4"
    if len(probe(video)["chapters"]) != count:
        raise ValueError(f"Missing video chapter in {video}")
    duration = verify_file(video, "h264", 1536, 864)
    preview = verify_file(directory / f"{name}.gif", "gif", 1024, 576)
    if not 0 < preview < duration:
        raise ValueError("Expected a shortened GIF preview")
    if name == "tour":
        verify_readme_gifs(directory, duration)


def export_tour(base, directory, name, count):
    timeline = json.loads((base / "timeline.json").read_text())
    chapters, clips = timeline["chapters"], timeline["clips"]
    if len(chapters) != count or not clips:
        raise ValueError("Incomplete recording")
    source = base / "tour.mp4"
    duration = float(probe(source)["format"]["duration"])
    directory.mkdir(exist_ok=True, parents=True)
    with tempfile.TemporaryDirectory(dir=directory) as tmp:
        stage = Path(tmp)
        chapter_video(source, stage / f"{name}.mp4", chapters, duration)
        looping_preview(source, stage / f"{name}.gif", clips)
        if name == "tour":
            readme_gifs(stage)
        verify_tour(stage, name, count)
        for file in stage.iterdir():
            file.replace(directory / file.name)
