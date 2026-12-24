#!/usr/bin/env python3
"""Exercise a versioned Go install from local sources without publishing a tag."""

import json
import os
import subprocess as sp
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def check(directory):
    module = (ROOT / "go.mod").read_text().split()[1]
    version = "v" + json.loads((ROOT / "package.json").read_text())["version"]
    proxy = directory / "proxy"
    target = proxy / module / "@v"
    target.mkdir(parents=True)
    (target / "list").write_text(version + "\n")
    (target / f"{version}.info").write_text(
        json.dumps({"Version": version, "Time": "2026-01-01T00:00:00Z"})
    )
    (target / f"{version}.mod").write_bytes((ROOT / "go.mod").read_bytes())
    with zipfile.ZipFile(target / f"{version}.zip", "w", zipfile.ZIP_DEFLATED) as archive:
        for folder in ("cmd", "internal", "pkg", "tools"):
            for path in sorted((ROOT / folder).rglob("*.go")):
                archive.write(path, f"{module}@{version}/{path.relative_to(ROOT)}")
        for filename in ("go.mod", "go.sum", "LICENSE"):
            archive.write(ROOT / filename, f"{module}@{version}/{filename}")

    # Keep the synthetic version out of the developer's module cache. All
    # dependency content comes from the cache populated by go mod download.
    cache = Path(sp.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
    source = cache / "cache/download"
    env = dict(
        os.environ,
        GOBIN=str(directory / "bin"),
        GOPATH=str(directory / "go"),
        GOMODCACHE=str(directory / "cache"),
        GOPROXY=f"{proxy.as_uri()},{source.as_uri()}",
        GONOPROXY="none",
        GONOSUMDB=module,
        GOWORK="off",
    )
    sp.run(["go", "install", f"{module}/cmd/sxt@{version}"], env=env, cwd=directory, check=True)
    binary = directory / "bin/sxt"
    for flag in ("-v", "--version"):
        result = sp.check_output([binary, flag], cwd=directory, env=env, text=True)
        if result.strip() != f"ssh-x-term version {version}":
            raise SystemExit(f"Unexpected installed version: {result}")
    print(f"Verified go install {module}/cmd/sxt@{version}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        check(Path(tmp))
