#!/usr/bin/env python3
"""Check that each current OpenSpec requirement points to a guide and a real check."""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
REFERENCE = re.compile(r"^Guide `([^\x60]+)` · Check `([^\x60]+)`$", re.MULTILINE)


def headings():
    """Collect simple Markdown heading anchors used by the guides."""
    guides = [*ROOT.glob("*.md"), *(ROOT / "docs").glob("*.md")]
    for guide in guides:
        for title in re.findall(
            r"^#{1,6} (.+)$", guide.read_text(encoding="utf-8"), re.MULTILINE
        ):
            slug = re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-")
            yield f"{guide.relative_to(ROOT).as_posix()}#{slug}"


def checks():
    """Index Go test entry points and repository release checks without executing them."""
    for folder in ("internal", "cmd", "pkg", "tools"):
        for path in (ROOT / folder).rglob("*_test.go"):
            text = path.read_text(encoding="utf-8")
            yield from re.findall(r"^func (Test\w+)\(", text, re.MULTILINE)
    for name in ("installer.test.js", "test-go-install.py", "check-release.py", "scan-release.sh"):
        if (ROOT / "scripts" / name).is_file():
            yield f"scripts/{name}"


def main():
    guides, tests = set(headings()), set(checks())
    index = (ROOT / "openspec/README.md").read_text(encoding="utf-8")
    errors = []
    count = 0
    specs = sorted((ROOT / "openspec/specs").glob("*/spec.md"))
    for path in specs:
        name = path.parent.name
        if f"](specs/{name}/spec.md)" not in index:
            errors.append(f"{name} missing from the capability index")
        content = path.read_text(encoding="utf-8")
        parts = re.split(r"^### Requirement: ", content, flags=re.MULTILINE)
        if len(parts) == 1:
            errors.append(f"{name} has no requirements")
        for part in parts[1:]:
            count += 1
            label = f"{name} / {part.splitlines()[0]}"
            refs = REFERENCE.findall(part)
            if len(refs) != 1:
                errors.append(f"{label} needs one Guide and Check line")
                continue
            guide, test = refs[0]
            if guide not in guides:
                errors.append(f"{label} has an unknown guide section {guide}")
            if test.startswith("manual:"):
                if test.removeprefix("manual:") not in guides:
                    errors.append(f"{label} has an unknown manual procedure {test}")
            elif test not in tests:
                errors.append(f"{label} has an unknown check {test}")
    if not specs:
        errors.append("No current OpenSpec specifications found")
    if errors:
        sys.exit("\n".join(errors))
    print(
        f"Verified guide and check references for {count} requirements in {len(specs)} specs"
    )


if __name__ == "__main__":
    main()
