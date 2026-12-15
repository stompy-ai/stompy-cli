"""Run named real Cobra decisions against a local HTTP fixture, including controls."""

import json
import shutil
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
CASES = {"TestTicket4179/" + part for part in ("confirm", "preview", "history", "park")}
CASES.add("TestTicket4179Refusal")
CONTROL = "TestTicket3939_ControlMoveRefusalRemainsError"


def decisions(root):
    result = subprocess.run(
        ["go", "test", "./cmd", "-count=1", "-json", "-run", "Ticket4179|Ticket3939_ControlMoveRefusal"],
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


@pytest.mark.parametrize("old,new,failed", [
    ("strconv.FormatBool(confirm)", "strconv.FormatBool(false)", "confirm"),
    ('"/tickets/%d/history"', '"/tickets/%d"', "history"),
])
def test_decision(tmp_path, old, new, failed):
    tree = tmp_path / "cli"
    shutil.copytree(ROOT, tree, ignore=shutil.ignore_patterns(".git", "bin", ".env*", "__pycache__"))
    path = tree / "internal/api/ticket_audit.go"
    source = path.read_text()
    assert source.count(old) == 1
    path.write_text(source.replace(old, new))
    rc, verdicts = decisions(tree)
    assert rc == 1
    expected = {name: "pass" for name in CASES | {CONTROL}}
    expected["TestTicket4179/" + failed] = "fail"
    expected["TestTicket4179"] = "fail"
    assert verdicts == expected
