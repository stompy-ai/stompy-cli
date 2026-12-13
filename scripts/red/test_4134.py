"""Run against the built CLI, or STOMPY_4134_BIN for a clean comparison build."""
import json
import os
import subprocess
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import pytest


@pytest.fixture(scope="module")
def binary(tmp_path_factory):
    if path := os.getenv("STOMPY_4134_BIN"):
        return Path(path).resolve()
    target = tmp_path_factory.mktemp("bin") / "stompy"
    subprocess.run(["go", "build", "-o", target, "./cmd/stompy"],
                   cwd=Path(__file__).resolve().parents[2], check=True)
    return target


def invoke(binary, home, payload, *args):
    class Response(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200 if self.command == "GET" else 201)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(payload).encode())

        do_POST = do_GET

    with ThreadingHTTPServer(("127.0.0.1", 0), Response) as server:
        worker = threading.Thread(target=server.serve_forever, args=(0.02,))
        worker.start()
        try:
            run = subprocess.run(
                [binary, "--api-url", f"http://127.0.0.1:{server.server_port}",
                 "--api-key", "test", "-p", "proj", "-o", "json", *args],
                env=dict(HOME=str(home), PATH=os.environ["PATH"]), cwd=home,
                capture_output=True, text=True, timeout=10)
        finally:
            server.shutdown()
            worker.join()
    assert run.returncode == 0, run.stderr
    return json.loads(run.stdout), run.stderr


def test_usage_read(binary, tmp_path):
    usage = {"tier": "pro", "units_used": 12.5, "cap": 300,
             "unit_weights": {"ticket": 0.5, "context": 1, "document": 1}}
    out, _ = invoke(binary, tmp_path, usage, "whoami")
    assert out["Units Used"] == "12.5 / 300"
    assert out["Unit Weights"] == "context 1, document 1, ticket 0.5"


def test_unavailable_control(binary, tmp_path):
    usage = {"tier": "pro", "units_used": None, "unavailable_reason": "owner_unavailable"}
    out, _ = invoke(binary, tmp_path, usage, "whoami")
    assert out["Units Used"] == "unavailable (owner_unavailable)"


@pytest.mark.parametrize("kind,text", [
    ("usage_warning", "240.5 of 300 units. A ticket counts as 0.5."),
    ("courtesy", "14.5 courtesy units left. A ticket counts as 0.5."),
])
def test_ticket_receipt(binary, tmp_path, kind, text):
    receipt = {"notice": text}
    receipt.update({"used": 240.5, "cap": 300} if kind == "usage_warning" else {"remaining": 14.5})
    out, stderr = invoke(binary, tmp_path, {"id": 42, kind: receipt},
                         "ticket", "create", "--title", "Test")
    assert out["id"] == 42
    assert stderr.splitlines() == [text]
