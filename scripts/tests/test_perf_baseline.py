"""Unit tests for the R1 HTTP performance baseline tool.

No external network access: the HTTP client tests use a loopback stub server.
"""

from __future__ import annotations

import json
import pathlib
import threading
import sys
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))

import perf_baseline as pb  # noqa: E402


class PercentileTests(unittest.TestCase):
    def test_linear_interpolation_percentiles(self) -> None:
        values = [10, 20, 30, 40]
        self.assertEqual(pb.percentile(values, 0), 10)
        self.assertEqual(pb.percentile(values, 50), 25)
        self.assertAlmostEqual(pb.percentile(values, 95), 38.5)
        self.assertAlmostEqual(pb.percentile(values, 99), 39.7)
        self.assertEqual(pb.percentile(values, 100), 40)

    def test_single_value_and_unsorted_input(self) -> None:
        self.assertEqual(pb.percentile([42], 99), 42)
        self.assertEqual(pb.percentile([40, 10, 30, 20], 50), 25)

    def test_invalid_input_is_rejected(self) -> None:
        with self.assertRaises(ValueError):
            pb.percentile([], 50)
        with self.assertRaises(ValueError):
            pb.percentile([1, 2], 101)


class SummaryTests(unittest.TestCase):
    def test_summarizes_successes_and_errors(self) -> None:
        scenario = pb.Scenario("example", "/example", True)
        summary = pb.summarize_scenario(
            scenario,
            durations_ms=[10, 20, 30, 40],
            statuses=[200, 200, 500, 0],
            response_bytes=[100, 100, 100, 0],
            error_messages=["HTTP 500", "TimeoutError: timed out"],
        )
        self.assertEqual(summary["samples"], 4)
        self.assertEqual(summary["ok"], 2)
        self.assertEqual(summary["errors"], 2)
        self.assertEqual(summary["errorRatePct"], 50.0)
        self.assertEqual(summary["p50Ms"], 25)
        self.assertAlmostEqual(summary["p95Ms"], 38.5)
        self.assertEqual(summary["minMs"], 10)
        self.assertEqual(summary["maxMs"], 40)
        self.assertEqual(summary["averageMs"], 25)
        self.assertEqual(summary["avgResponseBytes"], 75.0)
        self.assertEqual(summary["statusCounts"], {"0": 1, "200": 2, "500": 1})
        self.assertEqual(summary["errorMessages"], ["HTTP 500", "TimeoutError: timed out"])

    def test_all_success_is_zero_error_rate(self) -> None:
        scenario = pb.Scenario("healthz", "/healthz", False)
        summary = pb.summarize_scenario(scenario, [1.5, 2.5], [200, 200], [12, 12])
        self.assertEqual(summary["errors"], 0)
        self.assertEqual(summary["errorRatePct"], 0.0)
        self.assertEqual(summary["statusCounts"], {"200": 2})
        self.assertEqual(summary["errorMessages"], [])

    def test_empty_or_mismatched_samples_are_rejected(self) -> None:
        scenario = pb.Scenario("example", "/example", False)
        with self.assertRaises(ValueError):
            pb.summarize_scenario(scenario, [], [], [])
        with self.assertRaises(ValueError):
            pb.summarize_scenario(scenario, [1, 2], [200], [10, 10])


class ReportTests(unittest.TestCase):
    def test_default_scenarios_are_unique_and_include_health_and_admin_paths(self) -> None:
        names = [scenario.name for scenario in pb.DEFAULT_SCENARIOS]
        paths = [scenario.path for scenario in pb.DEFAULT_SCENARIOS]
        self.assertEqual(len(names), len(set(names)))
        self.assertEqual(len(paths), len(set(paths)))
        self.assertIn("/healthz", paths)
        self.assertTrue(any(path.startswith("/api/v1/admin/") for path in paths))
        self.assertTrue(all(path.startswith("/") for path in paths))

    def test_markdown_contains_scenarios_and_limitations(self) -> None:
        report = {
            "schema": pb.SCHEMA,
            "generatedAt": "2026-12-31T00:00:00Z",
            "loginMs": 12.345,
            "environment": {
                "baseUrl": "http://127.0.0.1:18081",
                "label": "unit",
                "count": 2,
                "warmup": 1,
                "authMode": "test auth",
                "requestMode": "test mode",
                "percentileMethod": "test method",
            },
            "scenarios": [
                {
                    "name": "healthz",
                    "path": "/healthz",
                    "auth": False,
                    "samples": 2,
                    "ok": 2,
                    "errors": 0,
                    "errorRatePct": 0.0,
                    "p50Ms": 1.0,
                    "p95Ms": 1.1,
                    "p99Ms": 1.1,
                    "minMs": 1.0,
                    "maxMs": 1.1,
                    "averageMs": 1.05,
                    "avgResponseBytes": 12.0,
                    "statusCounts": {"200": 2},
                    "errorMessages": [],
                }
            ],
            "limitations": ["not an SLO"],
        }
        markdown = pb.render_markdown(report)
        self.assertIn("| healthz | no | 2 | 0 | 0.0% | 1.0 | 1.1 | 1.1 | 1.1 | 1.05 | 12.0 |", markdown)
        self.assertIn("`healthz`: `/healthz` (HTTP 200×2)", markdown)
        self.assertIn("- not an SLO", markdown)
        self.assertIn("Admin login setup: 12.345 ms", markdown)


class StubState:
    def __init__(self) -> None:
        self.client_ports: set[int] = set()
        self.lock = threading.Lock()


def make_handler(state: StubState) -> type[BaseHTTPRequestHandler]:
    class Handler(BaseHTTPRequestHandler):
        protocol_version = "HTTP/1.1"

        def log_message(self, format: str, *args: object) -> None:  # noqa: A002
            pass

        def _record_connection(self) -> None:
            with state.lock:
                state.client_ports.add(self.client_address[1])

        def _send(self, status: int, payload: str, headers: dict[str, str] | None = None) -> None:
            body = payload.encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            for name, value in (headers or {}).items():
                self.send_header(name, value)
            self.end_headers()
            self.wfile.write(body)

        def do_POST(self) -> None:  # noqa: N802
            self._record_connection()
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length)
            try:
                credentials = json.loads(raw.decode("utf-8"))
            except (UnicodeDecodeError, json.JSONDecodeError):
                credentials = {}
            if self.path == pb.LOGIN_PATH and credentials.get("password") == "correct":
                self._send(
                    200,
                    json.dumps({"user": {"email": "admin@example.test"}}),
                    {"Set-Cookie": "mingli_admin_session=stub; Path=/; HttpOnly"},
                )
            else:
                self._send(401, json.dumps({"error": {"code": "invalid_credentials"}}))

        def do_GET(self) -> None:  # noqa: N802
            self._record_connection()
            if self.path == "/healthz":
                self._send(200, json.dumps({"status": "ok"}))
            elif self.path == "/api/v1/admin/overview":
                cookie = self.headers.get("Cookie") or ""
                if "mingli_admin_session=stub" in cookie:
                    self._send(200, json.dumps({"counts": {}}))
                else:
                    self._send(401, json.dumps({"error": {"code": "unauthenticated"}}))
            else:
                self._send(404, json.dumps({"error": {"code": "not_found"}}))

    return Handler


class HttpClientStubTests(unittest.TestCase):
    def setUp(self) -> None:
        self.state = StubState()
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), make_handler(self.state))
        self.server.daemon_threads = True
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.base_url = f"http://127.0.0.1:{self.server.server_address[1]}"

    def tearDown(self) -> None:
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=2)

    def test_login_then_authorized_scenario_reuses_one_connection(self) -> None:
        client = pb.HttpClient(self.base_url, 5.0)
        self.addCleanup(client.close)
        login_ms = pb.login(client, "admin@example.test", "correct")
        self.assertGreaterEqual(login_ms, 0.0)
        self.assertEqual(client.cookies.get("mingli_admin_session"), "stub")

        scenario = pb.Scenario("admin_overview", "/api/v1/admin/overview", True)
        summary = pb.run_scenario(client, scenario, count=3, warmup=1)

        self.assertEqual(summary["samples"], 3)
        self.assertEqual(summary["errors"], 0)
        self.assertEqual(summary["statusCounts"], {"200": 3})
        self.assertEqual(len(self.state.client_ports), 1)

    def test_protected_scenario_without_login_records_401_errors(self) -> None:
        client = pb.HttpClient(self.base_url, 5.0)
        self.addCleanup(client.close)
        scenario = pb.Scenario("admin_overview", "/api/v1/admin/overview", True)

        summary = pb.run_scenario(client, scenario, count=2, warmup=0)

        self.assertEqual(summary["samples"], 2)
        self.assertEqual(summary["ok"], 0)
        self.assertEqual(summary["errors"], 2)
        self.assertEqual(summary["errorRatePct"], 100.0)
        self.assertEqual(summary["statusCounts"], {"401": 2})

    def test_login_failure_raises_without_echoing_credentials(self) -> None:
        client = pb.HttpClient(self.base_url, 5.0)
        self.addCleanup(client.close)

        with self.assertRaises(RuntimeError) as raised:
            pb.login(client, "admin@example.test", "wrong-password")

        message = str(raised.exception)
        self.assertIn("HTTP 401", message)
        self.assertNotIn("wrong-password", message)


if __name__ == "__main__":
    unittest.main()
