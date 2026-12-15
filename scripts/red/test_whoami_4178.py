"""Run named real Cobra decisions against a local HTTP fixture, including controls."""

import json
import shutil
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
CASES = {"TestWhoami4178/" + part for part in ("key", "oauth", "legacy", "missing")}
CONTROL = "TestTicket3939_ControlMoveRefusalRemainsError"


def decisions(root):
    result = subprocess.run(
        ["go", "test", "./cmd", "-count=1", "-json", "-run", "Whoami4178|Ticket3939_ControlMoveRefusal"],
        cwd=root, text=True, capture_output=True, timeout=120,
    )
    verdicts = {}
    for line in result.stdout.splitlines():
        row = json.loads(line)
        if row.get("Test") and row["Action"] in ("pass", "fail", "skip"):
            verdicts[row["Test"]] = row["Action"]
    return result.returncode, verdicts


@pytest.fixture(scope="session")
def green():
    return decisions(ROOT)


@pytest.mark.parametrize("name", sorted(CASES | {CONTROL}))
def test_command(green, name):
    assert green[1].get(name) == "pass"


def test_omit_profile(tmp_path):
    tree = tmp_path / "cli"
    shutil.copytree(ROOT, tree, ignore=shutil.ignore_patterns(".git", "bin", ".env*", "__pycache__"))
    path = tree / "cmd/whoami_identity.go"
    source = path.read_text()
    assert source.count("me.InternalID > 0") == 1
    path.write_text(source.replace("me.InternalID > 0", "me.InternalID < 0"))
    rc, verdicts = decisions(tree)
    assert rc == 1
    expected = {name: "pass" for name in CASES | {CONTROL}}
    for name in ("TestWhoami4178", "TestWhoami4178/key", "TestWhoami4178/oauth"):
        expected[name] = "fail"
    assert verdicts == expected
