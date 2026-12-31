#!/usr/bin/env python3
"""Build the read-only almanac preview seed from downloaded LunarData months.

The source is the MIT-licensed donma/LunarData dataset. This script selects
only the fields needed by the MVP and converts Traditional Chinese text via
OpenCC. It also normalizes the known year-boundary next-term metadata bug in
the upstream 2025/2026 files (see docs/r1-open03-lunardata-poc.md).

This seed is editorial/reference preview data, not domain-approved almanac
rules. Install ``opencc-python-reimplemented`` before running.
"""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
DEFAULT_SOURCE = ROOT / ".work" / "lunardata"
DEFAULT_OUT = ROOT / "internal" / "modules" / "almanac" / "data" / "almanac.json"
SOURCE_COMMIT = "100c604f237eaea1a307ba4b7244af6a3a7a6fa0"
YEARS = (2025, 2026)


def load_opencc():
    # The local build dependency lives under .work/pylibs; CI/dev machines may
    # also have the package installed globally.
    sys.path.insert(0, str(ROOT / ".work" / "pylibs"))
    try:
        from opencc import OpenCC  # type: ignore
    except ImportError as exc:  # pragma: no cover - depends on local env
        raise SystemExit(
            "opencc-python-reimplemented is required: "
            "python -m pip install --target .work/pylibs opencc-python-reimplemented"
        ) from exc
    return OpenCC("t2s")


def simplify(value: Any, cc) -> Any:
    if isinstance(value, str):
        return cc.convert(value)
    if isinstance(value, list):
        return [simplify(item, cc) for item in value]
    if isinstance(value, dict):
        return {simplify(key, cc): simplify(item, cc) for key, item in value.items()}
    return value


def build(source: Path, cc) -> dict[str, Any]:
    raw_days: list[dict[str, Any]] = []
    for year in YEARS:
        for month in range(1, 13):
            path = source / str(year) / f"{month:02d}.json"
            if not path.exists():
                raise SystemExit(f"missing LunarData month file: {path}")
            month_data = json.loads(path.read_text(encoding="utf-8"))
            if month_data.get("totalDays") != len(month_data.get("days", [])):
                raise SystemExit(f"inconsistent totalDays in {path}")
            raw_days.extend(month_data["days"])
    raw_days.sort(key=lambda item: item["gregorian"])
    dates = [item["gregorian"] for item in raw_days]
    if len(set(dates)) != len(dates):
        raise SystemExit("duplicate dates in LunarData source")

    # Recompute next-term boundaries from the daily transitions, fixing the
    # upstream Jan 1-4 year-boundary metadata. The last days of 2026 point to
    # 2027-01-05, which is outside this 2-year seed; keep the provider value.
    days: list[dict[str, Any]] = []
    for index, raw in enumerate(raw_days):
        current_term = raw["solarTerm"]
        next_name = current_term.get("nextName", "")
        next_date = current_term.get("nextDate", "")
        for look in range(index + 1, len(raw_days)):
            candidate = raw_days[look]["solarTerm"]
            if candidate["name"] != current_term["name"]:
                next_name = candidate["name"]
                next_date = raw_days[look]["gregorian"]
                break

        lunar = raw["lunar"]
        day = {
            "date": raw["gregorian"],
            "weekDay": raw["weekDay"],
            "lunar": {
                "year": lunar["year"],
                "yearGanzhi": lunar["yearGanzhi"],
                "zodiac": lunar["zodiac"],
                "month": lunar["month"],
                "day": lunar["day"],
                "isLeapMonth": lunar["isLeapMonth"],
                "monthName": lunar["monthName"],
                "dayName": lunar["dayName"],
            },
            "dayGanzhi": {"full": raw["dayGanzhi"]["full"], "nayin": raw["dayGanzhi"].get("nayin", "")},
            "monthGanzhi": {"full": raw["monthGanzhi"]["full"]},
            "solarTerm": {
                "name": current_term["name"],
                "nextName": next_name,
                "nextDate": next_date,
            },
            "season": raw.get("season", ""),
            "zodiacClash": raw.get("zodiacClash", ""),
            "clashDirection": raw.get("clashDirection", ""),
            "clashDetail": raw.get("clashDetail", ""),
            "clashYearGanzhi": raw.get("clashYearGanzhi", ""),
            "twelveOfficer": {
                "name": raw["twelveOfficer"].get("name", ""),
                "god": raw["twelveOfficer"].get("god", ""),
                "isYellowRoad": bool(raw["twelveOfficer"].get("isYellowRoad", False)),
            },
            "twentyEightMansion": raw.get("twentyEightMansion", ""),
            "nineStar": raw.get("nineStar", ""),
            "pengTaboo": raw.get("pengTaboo", ""),
            "auspicious": raw.get("auspicious", []),
            "inauspicious": raw.get("inauspicious", []),
            "goodGods": raw.get("goodGods", []),
            "badGods": raw.get("badGods", []),
            "auspiciousHours": raw.get("auspiciousHours", []),
            "inauspiciousHours": raw.get("inauspiciousHours", []),
            "hourGanzhi": raw.get("hourGanzhi", {}),
            "luckyDirection": raw.get("luckyDirection", {}),
            "fetalGod": raw.get("fetalGod", ""),
            "todayLevel": raw.get("todayLevel", 0),
            "todayLevelName": raw.get("todayLevelName", ""),
            "isYellowRoad": bool(raw.get("isYellowRoad", False)),
            "luckyColors": raw.get("luckyColors", []),
            "unluckyColors": raw.get("unluckyColors", []),
            "luckyNumbers": raw.get("luckyNumbers", []),
            "unluckyNumbers": raw.get("unluckyNumbers", []),
            "westernZodiac": raw.get("westernZodiac", ""),
            "moonPhase": {
                "name": raw.get("moonPhase", {}).get("name", ""),
                "desc": raw.get("moonPhase", {}).get("desc", ""),
            },
        }
        days.append(simplify(day, cc))

    return {
        "schemaVersion": "mingli-almanac-seed-v1",
        "source": {
            "name": "donma/LunarData",
            "url": "https://github.com/donma/LunarData",
            "license": "MIT",
            "commit": SOURCE_COMMIT,
            "conversion": "OpenCC t2s",
        },
        "range": {"from": dates[0], "to": dates[-1], "days": len(days)},
        "notice": (
            "内部功能预览：黄历参考数据来自 donma/LunarData（MIT），覆盖 2025–2026 共 730 天，"
            "文本经 OpenCC 转为简体；已修正上游每年 1 月 1–4 日的下一节气日期元数据。"
            "宜忌、神煞、冲煞、吉时等未经领域审核，不构成择日或吉凶保证；"
            "2025–2026 以外的日期仅显示 R1 历法基础。"
        ),
        "days": days,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=DEFAULT_SOURCE)
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT)
    args = parser.parse_args()
    payload = build(args.source, load_opencc())
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(payload, ensure_ascii=False, separators=(",", ":")) + "\n", encoding="utf-8")
    print(
        "almanac seed: days={days} range={from}..{to} bytes={bytes}".format(
            bytes=args.out.stat().st_size, **payload["range"]
        )
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
