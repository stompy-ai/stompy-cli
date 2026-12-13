"""STOMPY-2010. Set STOMPY_2010_BIN to replay against a clean main build."""
import json
import os
import subprocess
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

import pytest

URL = "https://www.stompy.ai/@alice/proj/c/topic@1.0"
# Captured Python TOON encoder output, including a nested object and empty arrays.
BATCH = r'''results:
  rule:
    content: "line\nnext"
    version: "1.0"
    tags[0]:
    priority: reference
found[1]: rule
not_found[0]:'''


@pytest.fixture(scope="module")
def binary(tmp_path_factory):
    if path := os.getenv("STOMPY_2010_BIN"):
        return Path(path).resolve()
    path = tmp_path_factory.mktemp("bin") / "stompy"
    subprocess.run(["go", "build", "-o", path, "./cmd/stompy"],
                   cwd=Path(__file__).resolve().parents[2], check=True)
    return path


@pytest.fixture
def cli(binary, tmp_path):
    class Handler(BaseHTTPRequestHandler):
        def reply(self, body, status=200):
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(body).encode())

        def do_PUT(self):
            self.reply(dict(topic="topic", version="2.0"))

        def do_POST(self):
            if self.path.endswith("/contexts"):
                self.reply(dict(topic="topic", version="1.0", url=URL), 201)
            elif urlsplit(self.path).path.endswith("/resolve"):
                self.reply(dict(id="1", status="resolved"))
            else:
                self.reply(dict(jsonrpc="2.0", id=1, result=dict(
                    content=[dict(type="text", text=BATCH)])))

        def do_GET(self):
            url = urlsplit(self.path)
            if url.path.endswith("/typo"):
                self.reply(dict(detail="not found", did_you_mean=[
                    dict(topic="topic", similarity=0.93)]), 404)
            elif (url.path == "/projects/proj/contexts/topic" and
                  parse_qs(url.query).get("version") == ["1.0"]):
                self.reply(dict(topic="topic", content="value", version="1.0"))
            else:
                self.reply(dict(detail="wrong address"), 400)

    with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server:
        thread = threading.Thread(target=server.serve_forever, args=(0.02,))
        thread.start()

        def run(*args):
            return subprocess.run(
                [binary, "--api-url", f"http://127.0.0.1:{server.server_port}",
                 "--api-key", "test", "-o", "json", "-p", "proj", *args],
                cwd=tmp_path, env=dict(HOME=str(tmp_path), PATH=os.environ["PATH"]),
                capture_output=True, text=True, timeout=10)
        try:
            yield run
        finally:
            server.shutdown()
            thread.join()


def test_lock_then_recall_printed_url(cli):
    lock = cli("context", "lock", "topic", "--content", "value")
    assert lock.returncode == 0 and json.loads(lock.stdout)["url"] == URL
    read = cli("context", "recall", json.loads(lock.stdout)["url"])
    assert read.returncode == 0, read.stderr
    assert json.loads(read.stdout)["Content"] == "value"
    assert "overrides" not in read.stderr


def test_plain_version_control(cli):
    read = cli("context", "recall", "topic@1.0")
    assert read.returncode == 0 and json.loads(read.stdout)["Content"] == "value"


def test_recall_404_keeps_suggestions(cli):
    read = cli("context", "recall", "typo")
    assert read.returncode == 1 and "topic" in read.stderr
    assert json.loads(read.stdout)["did_you_mean"][0]["similarity"] == 0.93


def test_batch_structured_json(cli):
    read = cli("context", "batch", "rule")
    assert read.returncode == 0, read.stderr
    body = json.loads(read.stdout)
    assert body["found"] == ["rule"] and body["not_found"] == []
    assert body["results"]["rule"]["content"] == "line\nnext"


def test_updated_context_json(cli):
    updated = cli("context", "update", "topic", "--content", "changed")
    assert updated.returncode == 0
    assert json.loads(updated.stdout)["version"] == "2.0"


def test_resolved_conflict_json(cli):
    resolved = cli("conflict", "resolve", "1", "--resolution", "dismiss")
    assert resolved.returncode == 0
    assert json.loads(resolved.stdout)["status"] == "resolved"
