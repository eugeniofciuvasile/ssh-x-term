#!/usr/bin/env python3
"""Check v3 distribution metadata and the repository's terminal-width budget."""

import json
import re
import subprocess
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def verify(requested=None):
    pkg = json.loads((ROOT / "package.json").read_text())
    version = pkg["version"]
    if not re.fullmatch(r"3\.(0|[1-9]\d*)\.(0|[1-9]\d*)", version):
        raise SystemExit("Expected a stable v3 package version")
    tag = "v" + version
    if requested is not None and tag != requested:
        raise SystemExit(f"Expected {tag}, got {requested!r}")
    go_mod = (ROOT / "go.mod").read_text()
    module = go_mod.splitlines()[0]
    minimum = re.search(r"^go (\d+\.\d+(?:\.\d+)?)$", go_mod, re.MULTILINE)
    if not minimum:
        raise SystemExit("Expected a minimum Go version in go.mod")
    go_version = minimum.group(1).removesuffix(".0")
    for guide in ("README.md", "CONTRIBUTING.md"):
        versions = re.findall(r"Go ([\d.]+) or newer", (ROOT / guide).read_text())
        if set(versions) != {go_version}:
            raise SystemExit(f"{guide} must specify Go {go_version} or newer")
    spec = ET.parse(ROOT / "chocolatey/ssh-x-term.nuspec")
    checks = {
        "go.mod": module == "module github.com/eugeniofciuvasile/ssh-x-term/v3",
        "cmd/sxt": f'"{tag}-dev"' in (ROOT / "cmd/sxt/main.go").read_text(),
        "Chocolatey metadata": spec.findtext(".//{*}version") == version,
        "Chocolatey installer": f"$version = '{version}'"
        in (ROOT / "chocolatey/tools/chocolateyinstall.ps1").read_text(),
        "release notes": (ROOT / "CHANGELOG.md")
        .read_text()
        .startswith(f"# SSH-X-Term {version}"),
        "npm files": sorted(pkg["files"])
        == ["README.md", "SHA256SUMS", "index.js", "install.js"],
    }
    for source, valid in checks.items():
        if not valid:
            raise SystemExit(f"{source} is inconsistent with {tag}")
    print(f"Distribution metadata agrees on {tag}")


def check_local_artifacts():
    """Reject accidental staging, including files added with git add --force."""
    if not (ROOT / ".git").exists():
        return
    tracked = subprocess.check_output(["git", "ls-files", "-z", "--", "dist"], cwd=ROOT)
    if tracked:
        raise SystemExit("Local dist artifacts must be removed from the Git index")
    ignored = subprocess.run(
        ["git", "check-ignore", "-q", "--no-index", "dist/private-review"],
        check=False,
        cwd=ROOT,
    )
    if ignored.returncode:
        raise SystemExit("Keep the root dist directory ignored")


def check_width():
    errors = []
    for folder in ("cmd", "internal", "pkg", "tools"):
        for path in sorted((ROOT / folder).rglob("*.go")):
            for n, line in enumerate(path.read_text().splitlines(), 1):
                if len(line.expandtabs(4)) > 100:
                    errors.append(f"{path.relative_to(ROOT)}:{n}")
    if errors:
        raise SystemExit("Go lines over 100 columns\n" + "\n".join(errors))


if __name__ == "__main__":
    verify(*sys.argv[1:])
    check_local_artifacts()
    check_width()
