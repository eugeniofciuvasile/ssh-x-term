"""Export a seekable video and a short preview from the same private capture."""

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
        file.write(";FFMETADATA1\ntitle=SSH-X-Term 3.0.0 · Workspace tour\n")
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


def looping_preview(source, output, clips):
    """Sample short highlights at natural speed using one palette across the loop."""
    selection = "+".join(f"between(t,{start:.3f},{end:.3f})" for start, end in clips)
    filters = f"fps=10,select='{selection}',setpts=N/10/TB,scale=1024:-2:flags=lanczos"
    palette = source.with_suffix(".png")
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


def verify_tour(directory, name, count):
    """Reject missing chapters, unexpected streams and unreadable frames."""
    durations = {}
    for ext, codec, width in (("mp4", "h264", 1536), ("gif", "gif", 1024)):
        path = directory / f"{name}.{ext}"
        info = probe(path)
        streams = [s for s in info["streams"] if s["codec_type"] != "data"]
        if len(streams) != 1 or streams[0]["codec_name"] != codec:
            raise ValueError(f"Unexpected media streams in {path}")
        video = streams[0]
        if video["width"] != width or video["height"] != width * 9 // 16:
            raise ValueError(f"Unexpected dimensions in {path}")
        if ext == "mp4" and len(info["chapters"]) != count:
            raise ValueError(f"Missing video chapter in {path}")
        if ext == "gif" and b"NETSCAPE2.0\x03\x01\x00\x00" not in path.read_bytes():
            raise ValueError(f"Missing infinite loop in {path}")
        ffmpeg("-i", path, "-map", "0:v:0", "-f", "null", "-")
        durations[ext] = float(info["format"]["duration"])
        print(
            f"{path.name}  {durations[ext]:.1f}s  {path.stat().st_size / 2**20:.1f} MiB"
        )
    if not 0 < durations["gif"] < durations["mp4"]:
        raise ValueError("Expected a shortened GIF preview")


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
        verify_tour(stage, name, count)
        for file in stage.iterdir():
            file.replace(directory / file.name)
