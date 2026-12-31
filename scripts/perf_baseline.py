#!/usr/bin/env python3
"""R1 HTTP read-latency baseline (D-09 measurement method; not an SLO).

Measures a fixed set of read-only API scenarios against a running stack and
prints a Markdown table with p50/p95/p99 latency and error rate. Results are a
local engineering snapshot only: numeric SLO/RPO/RTO targets and deployment
sizing remain unsigned D-09 decisions and must not be inferred from this tool.
"""

from __future__ import annotations

import argparse
import http.client
import json
import math
import os
import platform
import sys
import time
import urllib.parse
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Sequence

SCHEMA = "mingli-perf-baseline-v1"
DEFAULT_BASE_URL = "http://127.0.0.1:18081"
LOGIN_PATH = "/api/v1/admin/auth/login"


@dataclass(frozen=True)
class Scenario:
    name: str
    path: str
    auth: bool


DEFAULT_SCENARIOS: tuple[Scenario, ...] = (
    Scenario("healthz", "/healthz", False),
    Scenario("readyz", "/readyz", False),
    Scenario("admin_overview", "/api/v1/admin/overview", True),
    Scenario("admin_audit_logs", "/api/v1/admin/audit-logs?limit=50&offset=0", True),
    Scenario(
        "admin_audit_logs_filtered",
        "/api/v1/admin/audit-logs?limit=50&offset=0&action=rule.&resourceType=rule_version&result=success",
        True,
    ),
    Scenario("admin_rules_list", "/api/v1/admin/rules?limit=20&offset=0", True),
    Scenario("admin_validation_runs", "/api/v1/admin/rules/validations/runs?limit=20&offset=0", True),
    Scenario("admin_data_records", "/api/v1/admin/data/records?dataset=hanzi&limit=20&offset=0", True),
    Scenario("admin_datasets", "/api/v1/admin/data/datasets", True),
    Scenario("admin_imports", "/api/v1/admin/data/imports?limit=20&offset=0", True),
    Scenario("admin_users", "/api/v1/admin/users?limit=20&offset=0", True),
)

LIMITATIONS = (
    "Local engineering measurement, not an SLO and not a production capacity claim.",
    "Sequential single-client requests over loopback; no concurrency, browser assets, or write-load scenario.",
    "Latency is end-to-end HTTP request time from the Python client over a reused keep-alive connection; server/DB resource usage is not captured.",
    "Percentiles use linear interpolation between ordered samples (R-7); small sample counts make p99 indicative only.",
    "Admin login is measured once for session setup (bcrypt cost applies) and excluded from scenario samples; login writes one identity.login_succeeded audit row.",
    "Data volume is whatever the running stack contains (e.g. after the local compose smoke run); results do not represent production dataset sizes.",
)


def percentile(values: Sequence[float], p: float) -> float:
    """Linear-interpolated percentile (R-7) for 0 <= p <= 100."""
    if not values:
        raise ValueError("percentile requires at least one value")
    if not 0.0 <= p <= 100.0:
        raise ValueError("p must be between 0 and 100")
    ordered = sorted(float(value) for value in values)
    if len(ordered) == 1:
        return ordered[0]
    rank = (len(ordered) - 1) * (p / 100.0)
    lower = math.floor(rank)
    upper = math.ceil(rank)
    if lower == upper:
        return ordered[lower]
    fraction = rank - lower
    return ordered[lower] + (ordered[upper] - ordered[lower]) * fraction


def summarize_scenario(
    scenario: Scenario,
    durations_ms: Sequence[float],
    statuses: Sequence[int],
    response_bytes: Sequence[int],
    error_messages: Sequence[str] = (),
) -> dict[str, Any]:
    if not durations_ms:
        raise ValueError("at least one sample is required")
    if not (len(durations_ms) == len(statuses) == len(response_bytes)):
        raise ValueError("sample sequences must have the same length")
    total = len(durations_ms)
    errors = sum(1 for status in statuses if status != 200)
    status_counts: dict[str, int] = {}
    for status in statuses:
        key = str(status)
        status_counts[key] = status_counts.get(key, 0) + 1
    return {
        "name": scenario.name,
        "path": scenario.path,
        "auth": scenario.auth,
        "samples": total,
        "ok": total - errors,
        "errors": errors,
        "errorRatePct": round(errors / total * 100.0, 3),
        "p50Ms": round(percentile(durations_ms, 50), 3),
        "p95Ms": round(percentile(durations_ms, 95), 3),
        "p99Ms": round(percentile(durations_ms, 99), 3),
        "minMs": round(min(durations_ms), 3),
        "maxMs": round(max(durations_ms), 3),
        "averageMs": round(sum(durations_ms) / total, 3),
        "avgResponseBytes": round(sum(response_bytes) / total, 1),
        "statusCounts": dict(sorted(status_counts.items())),
        "errorMessages": sorted(set(error_messages))[:5],
    }


class HttpClient:
    """Small HTTP/1.1 client with one reused connection and an in-memory cookie jar."""

    def __init__(self, base_url: str, timeout: float) -> None:
        parsed = urllib.parse.urlsplit(base_url)
        if parsed.scheme not in ("http", "https") or not parsed.hostname:
            raise ValueError("base URL must use http:// or https:// with a host")
        self.scheme = parsed.scheme
        self.host = parsed.hostname
        self.port = parsed.port or (443 if parsed.scheme == "https" else 80)
        self.path_prefix = parsed.path.rstrip("/")
        self.timeout = timeout
        self.connection: http.client.HTTPConnection | None = None
        self.cookies: dict[str, str] = {}

    def _connect(self) -> http.client.HTTPConnection:
        if self.connection is None:
            if self.scheme == "https":
                self.connection = http.client.HTTPSConnection(self.host, self.port, timeout=self.timeout)
            else:
                self.connection = http.client.HTTPConnection(self.host, self.port, timeout=self.timeout)
        return self.connection

    def close(self) -> None:
        if self.connection is not None:
            try:
                self.connection.close()
            finally:
                self.connection = None

    def _store_cookies(self, response: http.client.HTTPResponse) -> None:
        for key, value in response.getheaders():
            if key.lower() != "set-cookie":
                continue
            pair = value.split(";", 1)[0]
            if "=" not in pair:
                continue
            name, cookie_value = pair.split("=", 1)
            name = name.strip()
            if name:
                self.cookies[name] = cookie_value.strip()

    def request(
        self,
        method: str,
        path: str,
        body: bytes | None = None,
        extra_headers: dict[str, str] | None = None,
        include_body: bool = False,
    ) -> tuple[int, int, float, str | None, bytes]:
        headers = {"Accept": "application/json", "User-Agent": "mingli-perf-baseline/1.0", "Connection": "keep-alive"}
        if self.cookies:
            headers["Cookie"] = "; ".join(f"{name}={value}" for name, value in sorted(self.cookies.items()))
        if extra_headers:
            headers.update(extra_headers)
        started = time.perf_counter()
        try:
            connection = self._connect()
            connection.request(method, self.path_prefix + path, body=body, headers=headers)
            response = connection.getresponse()
            payload = response.read()
            status = response.status
            self._store_cookies(response)
            elapsed = (time.perf_counter() - started) * 1000.0
            if response.will_close:
                self.close()
            return status, len(payload), elapsed, None, payload if include_body else b""
        except Exception as exc:  # network/timeout failures become samples with status 0
            elapsed = (time.perf_counter() - started) * 1000.0
            self.close()
            return 0, 0, elapsed, f"{type(exc).__name__}: {exc}", b""


def _get(client: HttpClient, path: str) -> tuple[int, int, float, str | None]:
    status, size, elapsed, error, _ = client.request("GET", path)
    return status, size, elapsed, error


def login(client: HttpClient, email: str, password: str) -> float:
    payload = json.dumps({"email": email, "password": password}).encode("utf-8")
    status, _, elapsed, error, body = client.request(
        "POST",
        LOGIN_PATH,
        body=payload,
        extra_headers={"Content-Type": "application/json"},
        include_body=True,
    )
    if error is not None:
        raise RuntimeError(f"admin login failed: {error}")
    if status != 200:
        raise RuntimeError(
            f"admin login failed with HTTP {status}; check MINGLI_PERF_EMAIL / MINGLI_PERF_PASSWORD"
        )
    try:
        session = json.loads(body.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError) as exc:
        raise RuntimeError("admin login response was not JSON") from exc
    if not isinstance(session, dict) or not isinstance(session.get("user"), dict):
        raise RuntimeError("admin login response did not contain a user")
    return elapsed


def run_scenario(
    client: HttpClient,
    scenario: Scenario,
    count: int,
    warmup: int,
) -> dict[str, Any]:
    for _ in range(warmup):
        _get(client, scenario.path)
    durations: list[float] = []
    statuses: list[int] = []
    sizes: list[int] = []
    errors: list[str] = []
    for _ in range(count):
        status, size, elapsed, error = _get(client, scenario.path)
        statuses.append(status)
        sizes.append(size)
        durations.append(elapsed)
        if error is not None:
            errors.append(error)
    return summarize_scenario(scenario, durations, statuses, sizes, errors)


def render_markdown(report: dict[str, Any]) -> str:
    env = report["environment"]
    lines = [
        "# R1 HTTP performance baseline (generated)",
        "",
        f"- Generated: {report['generatedAt']}",
        f"- Base URL: `{env['baseUrl']}`",
        f"- Label: {env['label']}",
        f"- Samples per scenario: {env['count']} (warm-up {env['warmup']})",
        f"- Admin login setup: {report['loginMs']} ms (measured once; excluded from scenario samples)",
        f"- Schema: `{report['schema']}`",
        f"- Auth: {env['authMode']}",
        f"- Request mode: {env['requestMode']}",
        f"- Percentile method: {env['percentileMethod']}",
        "",
        "| Scenario | Auth | N | Errors | Error rate | p50 ms | p95 ms | p99 ms | max ms | avg ms | avg bytes |",
        "|---|---|---|---|---|---|---|---|---|---|---|",
    ]
    for row in report["scenarios"]:
        lines.append(
            "| {name} | {auth} | {samples} | {errors} | {rate}% | {p50} | {p95} | {p99} | {max} | {avg} | {bytes} |".format(
                name=row["name"],
                auth="yes" if row["auth"] else "no",
                samples=row["samples"],
                errors=row["errors"],
                rate=row["errorRatePct"],
                p50=row["p50Ms"],
                p95=row["p95Ms"],
                p99=row["p99Ms"],
                max=row["maxMs"],
                avg=row["averageMs"],
                bytes=row["avgResponseBytes"],
            )
        )
    lines.extend(["", "## Scenarios", ""])
    for row in report["scenarios"]:
        counts = ", ".join(f"{key}×{value}" for key, value in row["statusCounts"].items())
        lines.append(f"- `{row['name']}`: `{row['path']}` (HTTP {counts})")
    lines.extend(["", "## Limitations", ""])
    for item in report["limitations"]:
        lines.append(f"- {item}")
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Measure a local R1 HTTP read-latency baseline (D-09 measurement method; not an SLO)."
    )
    parser.add_argument("--base-url", default=os.environ.get("MINGLI_PERF_BASE_URL", DEFAULT_BASE_URL))
    parser.add_argument("--email", default=os.environ.get("MINGLI_PERF_EMAIL", ""))
    parser.add_argument("--password", default=os.environ.get("MINGLI_PERF_PASSWORD", ""))
    parser.add_argument("--count", type=int, default=50)
    parser.add_argument("--warmup", type=int, default=5)
    parser.add_argument("--timeout", type=float, default=15.0)
    parser.add_argument("--label", default="local")
    parser.add_argument("--json-out", default="")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    if not 1 <= args.count <= 1000:
        print("--count must be between 1 and 1000", file=sys.stderr)
        return 2
    if not 0 <= args.warmup <= 1000:
        print("--warmup must be between 0 and 1000", file=sys.stderr)
        return 2
    if args.timeout <= 0:
        print("--timeout must be positive", file=sys.stderr)
        return 2
    if not args.email or not args.password:
        print(
            "Admin credentials are required: pass --email/--password or set MINGLI_PERF_EMAIL/MINGLI_PERF_PASSWORD "
            "(credentials are never written to output).",
            file=sys.stderr,
        )
        return 2
    try:
        client = HttpClient(args.base_url.rstrip("/"), args.timeout)
    except ValueError as exc:
        print(str(exc), file=sys.stderr)
        return 2
    try:
        login_ms = login(client, args.email, args.password)
    except RuntimeError as exc:
        client.close()
        print(str(exc), file=sys.stderr)
        return 2
    rows = [run_scenario(client, scenario, args.count, args.warmup) for scenario in DEFAULT_SCENARIOS]
    client.close()
    report = {
        "schema": SCHEMA,
        "generatedAt": datetime.now(timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z"),
        "environment": {
            "baseUrl": args.base_url.rstrip("/"),
            "label": args.label,
            "platform": platform.platform(),
            "python": platform.python_version(),
            "count": args.count,
            "warmup": args.warmup,
            "timeoutSeconds": args.timeout,
            "authMode": "admin session cookie via POST /api/v1/admin/auth/login (credentials from env/CLI; not recorded); GET scenarios only",
            "requestMode": "sequential single client over a reused HTTP/1.1 keep-alive connection (reconnect only after failure/close); login outside samples",
            "percentileMethod": "linear interpolation between ordered samples (R-7), p in [0,100]",
        },
        "loginMs": round(login_ms, 3),
        "scenarios": rows,
        "limitations": list(LIMITATIONS),
    }
    print(render_markdown(report))
    if args.json_out:
        out = Path(args.json_out)
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"JSON: {out}")
    failed = [row for row in rows if row["errors"] > 0]
    if failed:
        print("Scenarios with errors: " + ", ".join(row["name"] for row in failed), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
