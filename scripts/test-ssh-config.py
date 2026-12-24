#!/usr/bin/env python3
"""Compare only fixed, inert SSH configuration fixtures offline with OpenSSH."""

import os
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
USER = """Host app app-alt
    HostName app.example.invalid
    Port 2200
    Tag deploy
    IdentityFile /example/personal
    UserKnownHostsFile /example/user_keys
    IdentityAgent none
    PreferredAuthentications publickey,keyboard-interactive
    IdentitiesOnly yes
    ChallengeResponseAuthentication yes
    ConnectionAttempts 3
Match tagged deploy user reader
    IdentityFile /example/team
    ServerAliveInterval 35
Host * !app-alt
    ServerAliveCountMax 4
    HostKeyAlias app-trust
    PasswordAuthentication no
"""
SHARED = """Host *
    Port 2222
    User operator
    IdentityFile /example/shared
    GlobalKnownHostsFile /example/system_keys
    KbdInteractiveAuthentication no
    PubkeyAuthentication yes
    AddressFamily inet
    ServerAliveCountMax 2
    ServerAliveInterval 15
    ConnectTimeout 8
    BatchMode no
Host app-alt
    HostKeyAlias alt-trust
"""
FIELDS = [
    "hostname",
    "user",
    "port",
    "addressfamily",
    "batchmode",
    "identitiesonly",
    "kbdinteractiveauthentication",
    "passwordauthentication",
    "pubkeyauthentication",
    "connectionattempts",
    "serveralivecountmax",
    "serveraliveinterval",
    "hostkeyalias",
    "identityagent",
    "preferredauthentications",
    "tag",
    "identityfile",
    "globalknownhostsfile",
    "userknownhostsfile",
    "connecttimeout",
]
BOOLEAN = {
    "batchmode",
    "identitiesonly",
    "kbdinteractiveauthentication",
    "passwordauthentication",
    "pubkeyauthentication",
}


def inspect(command, home):
    env = {"HOME": str(home), "PATH": os.environ["PATH"], "LC_ALL": "C"}
    output = subprocess.check_output(
        command, cwd=home, env=env, stdin=subprocess.DEVNULL, text=True, timeout=10
    )
    result = {}
    for line in output.splitlines():
        key, _, value = line.partition(" ")
        if key in BOOLEAN:
            value = {"yes": "true", "no": "false"}.get(value, value)
        if key in FIELDS:
            result.setdefault(key, []).append(value)
    return result


def compare(home):
    binary = home / "sxt"
    subprocess.run(["go", "build", "-o", binary, "./cmd/sxt"], cwd=ROOT, check=True)
    personal, shared, combined = (
        home / name for name in ("personal", "shared", "combined")
    )
    personal.write_text(USER)
    shared.write_text(SHARED)
    # The leading Host * in SHARED resets the conditional scope of the user file.
    combined.write_text(USER + SHARED)
    for target in ("reader@app", "app", "app-alt"):
        expected = inspect(["ssh", "-G", "-T", "-F", combined, target], home)
        actual = inspect(
            [binary, "-G", "-F", personal, "-system-config", shared, target], home
        )
        for key in FIELDS:
            if key not in actual or actual[key] != expected.get(key):
                raise SystemExit(
                    f"{target} {key} mismatch, SXT {actual.get(key)}, OpenSSH {expected.get(key)}"
                )
        print(f"Matched {len(FIELDS)} settings for {target}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as folder:
        compare(Path(folder))
