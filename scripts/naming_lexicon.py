#!/usr/bin/env python3
"""Validate the project-authored naming lexicon data files.

The lexicon lives in ``data/naming``.  This script checks structural
invariants only: it cannot judge editorial accuracy.  Domain sign-off is
still required before any row becomes ``approved`` or is imported.
"""

from __future__ import annotations

import argparse
import csv
import json
import sys
from collections import Counter
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
DEFAULT_DATA_DIR = ROOT / "data" / "naming"

NAME_COLUMNS = (
    "char",
    "pinyin",
    "pinyin_status",
    "kangxi_strokes",
    "simplified_strokes",
    "traditional_strokes",
    "radical",
    "structure",
    "five_element_ref",
    "five_element_status",
    "corpus_count",
    "corpus_ppm",
    "corpus_rank",
    "sinonym_ppm",
    "sinonym_rank",
    "coverage_sources",
    "tier",
    "status",
    "name_meaning",
    "meaning_tags",
    "gender_hint",
    "usage_note",
    "author",
    "reviewer",
    "reviewed_at",
    "version",
    "source_refs",
)

SURNAME_COLUMNS = (
    "surname",
    "pinyin_auto",
    "pinyin_auto_status",
    "pinyin_reviewed",
    "pinyin_status",
    "type",
    "family_frequency_tf",
    "family_rank",
    "sinonym_ppm",
    "sinonym_rank",
    "sources",
    "status",
    "surname_note",
    "author",
    "reviewer",
    "reviewed_at",
    "version",
    "source_refs",
)

ALL_CHARACTER_COLUMNS = (
    "char",
    "pinyin",
    "kangxi_strokes",
    "simplified_strokes",
    "traditional_strokes",
    "radical",
    "structure",
    "five_element_ref",
    "five_element_status",
    "status",
    "source_refs",
    "version",
)

NAME_DRAFT_COLUMNS = (
    "char",
    "pinyin",
    "gender_hint",
    "meaning_tags",
    "name_meaning",
    "usage_note",
    "author",
    "review_status",
    "reviewer",
    "reviewed_at",
    "version",
)

SURNAME_DRAFT_COLUMNS = (
    "surname",
    "pinyin",
    "surname_note",
    "author",
    "review_status",
    "reviewer",
    "reviewed_at",
    "version",
)

EDITORIAL_STATUSES = {"candidate", "draft", "approved"}
GENDERS = {"male", "female", "neutral"}
TIERS = {"A", "B", "C"}
NAME_PINYIN_STATUSES = {"draft", "source_auto", "manual_unreviewed", "missing"}
SURNAME_PINYIN_STATUSES = {"draft", "source_auto", "manual_surname_override", "missing"}
SURNAME_AUTO_PINYIN_STATUSES = {"source_auto", "manual_surname_override", "missing"}


def read_csv(path: Path) -> list[dict[str, str]]:
    with path.open(encoding="utf-8", newline="") as handle:
        return list(csv.DictReader(handle))


def validate(data_dir: Path = DEFAULT_DATA_DIR) -> tuple[list[str], dict[str, Any]]:
    """Return (errors, summary).  An empty error list means valid."""
    errors: list[str] = []
    required_files = {
        "name_characters.csv": NAME_COLUMNS,
        "surnames.csv": SURNAME_COLUMNS,
        "all_characters.csv": ALL_CHARACTER_COLUMNS,
        "name_meaning_drafts.csv": NAME_DRAFT_COLUMNS,
        "surname_notes_drafts.csv": SURNAME_DRAFT_COLUMNS,
    }
    loaded: dict[str, list[dict[str, str]]] = {}
    for filename, columns in required_files.items():
        path = data_dir / filename
        if not path.exists():
            errors.append(f"missing file: {filename}")
            continue
        rows = read_csv(path)
        loaded[filename] = rows
        if rows:
            absent = [column for column in columns if column not in rows[0]]
            if absent:
                errors.append(f"{filename}: missing columns {absent}")
    if errors:
        return errors, {}

    names = loaded["name_characters.csv"]
    surnames = loaded["surnames.csv"]
    universe = loaded["all_characters.csv"]
    name_drafts = loaded["name_meaning_drafts.csv"]
    surname_drafts = loaded["surname_notes_drafts.csv"]

    def check_unique(rows: list[dict[str, str]], key: str, label: str) -> None:
        seen: set[str] = set()
        duplicates: set[str] = set()
        for row in rows:
            value = row.get(key, "")
            if value in seen:
                duplicates.add(value)
            seen.add(value)
        if duplicates:
            errors.append(f"{label}: duplicate {key} values: {sorted(duplicates)[:10]}")

    check_unique(names, "char", "name_characters.csv")
    check_unique(surnames, "surname", "surnames.csv")
    check_unique(universe, "char", "all_characters.csv")
    check_unique(name_drafts, "char", "name_meaning_drafts.csv")
    check_unique(surname_drafts, "surname", "surname_notes_drafts.csv")

    universe_chars = {row["char"] for row in universe if row.get("char")}
    if len(universe_chars) < 20000:
        errors.append(f"all_characters.csv: expected >= 20000 characters, got {len(universe_chars)}")

    for row in names:
        char = row.get("char", "")
        prefix = f"name_characters[{char or '?'}]"
        if len(char) != 1:
            errors.append(f"{prefix}: char must be one character")
        if char not in universe_chars:
            errors.append(f"{prefix}: not present in all_characters.csv")
        if row.get("tier") not in TIERS:
            errors.append(f"{prefix}: invalid tier {row.get('tier')!r}")
        status = row.get("status")
        if status not in EDITORIAL_STATUSES:
            errors.append(f"{prefix}: invalid status {status!r}")
        pinyin_status = row.get("pinyin_status")
        if pinyin_status not in NAME_PINYIN_STATUSES:
            errors.append(f"{prefix}: invalid pinyin_status {pinyin_status!r}")
        if bool(row.get("pinyin", "").strip()) == (pinyin_status == "missing"):
            errors.append(f"{prefix}: pinyin and pinyin_status='missing' disagree")
        if status in {"draft", "approved"}:
            for field in ("pinyin", "name_meaning", "meaning_tags", "gender_hint", "author"):
                if not row.get(field, "").strip():
                    errors.append(f"{prefix}: status {status} requires {field}")
            if row.get("gender_hint") not in GENDERS:
                errors.append(f"{prefix}: invalid gender_hint {row.get('gender_hint')!r}")
            for tag in row.get("meaning_tags", "").split(";"):
                if not tag.strip():
                    errors.append(f"{prefix}: empty meaning tag")
            if status == "approved":
                for field in ("reviewer", "reviewed_at"):
                    if not row.get(field, "").strip():
                        errors.append(f"{prefix}: approved row requires {field}")
        elif row.get("name_meaning", "").strip():
            errors.append(f"{prefix}: candidate rows must not contain name_meaning")

    for row in surnames:
        surname = row.get("surname", "")
        prefix = f"surnames[{surname or '?'}]"
        if not 1 <= len(surname) <= 5:
            errors.append(f"{prefix}: surname must be 1 to 5 characters")
        expected_type = "compound" if len(surname) >= 2 else "single"
        if row.get("type") != expected_type:
            errors.append(f"{prefix}: type should be {expected_type}")
        status = row.get("status")
        if status not in EDITORIAL_STATUSES:
            errors.append(f"{prefix}: invalid status {status!r}")
        if row.get("pinyin_status") not in SURNAME_PINYIN_STATUSES:
            errors.append(f"{prefix}: invalid pinyin_status {row.get('pinyin_status')!r}")
        if row.get("pinyin_auto_status") not in SURNAME_AUTO_PINYIN_STATUSES:
            errors.append(f"{prefix}: invalid pinyin_auto_status {row.get('pinyin_auto_status')!r}")
        if not row.get("pinyin_auto", "").strip() and row.get("pinyin_auto_status") != "missing":
            errors.append(f"{prefix}: empty pinyin_auto requires pinyin_auto_status='missing'")
        if status in {"draft", "approved"}:
            for field in ("pinyin_reviewed", "surname_note", "author"):
                if not row.get(field, "").strip():
                    errors.append(f"{prefix}: status {status} requires {field}")
            if status == "approved":
                for field in ("reviewer", "reviewed_at"):
                    if not row.get(field, "").strip():
                        errors.append(f"{prefix}: approved row requires {field}")
        elif row.get("surname_note", "").strip():
            errors.append(f"{prefix}: candidate rows must not contain surname_note")

    for row in universe:
        if row.get("status") != "reference":
            errors.append(f"all_characters[{row.get('char', '?')}]: status must be 'reference'")

    name_by_char = {row["char"]: row for row in names}
    surname_by_name = {row["surname"]: row for row in surnames}
    name_draft_chars: set[str] = set()
    for row in name_drafts:
        char = row.get("char", "")
        prefix = f"name_meaning_drafts[{char or '?'}]"
        if char in name_draft_chars:
            continue
        name_draft_chars.add(char)
        main = name_by_char.get(char)
        if main is None:
            errors.append(f"{prefix}: char not present in name_characters.csv")
            continue
        if main.get("status") != "draft":
            errors.append(f"{prefix}: main row must have status='draft'")
        if row.get("review_status") != "draft":
            errors.append(f"{prefix}: review_status must be 'draft'")
        if row.get("reviewer", "").strip() or row.get("reviewed_at", "").strip():
            errors.append(f"{prefix}: draft must not have reviewer/reviewed_at")
        for draft_field, main_field in (
            ("pinyin", "pinyin"),
            ("gender_hint", "gender_hint"),
            ("meaning_tags", "meaning_tags"),
            ("name_meaning", "name_meaning"),
            ("usage_note", "usage_note"),
            ("author", "author"),
            ("reviewer", "reviewer"),
            ("reviewed_at", "reviewed_at"),
            ("version", "version"),
        ):
            if row.get(draft_field, "") != main.get(main_field, ""):
                errors.append(f"{prefix}: {draft_field} differs from name_characters.csv")
    for char, main in name_by_char.items():
        if main.get("status") == "draft" and char not in name_draft_chars:
            errors.append(f"name_characters[{char}]: draft row missing from name_meaning_drafts.csv")

    surname_draft_names: set[str] = set()
    for row in surname_drafts:
        surname = row.get("surname", "")
        prefix = f"surname_notes_drafts[{surname or '?'}]"
        if surname in surname_draft_names:
            continue
        surname_draft_names.add(surname)
        main = surname_by_name.get(surname)
        if main is None:
            errors.append(f"{prefix}: surname not present in surnames.csv")
            continue
        if main.get("status") != "draft":
            errors.append(f"{prefix}: main row must have status='draft'")
        if row.get("review_status") != "draft":
            errors.append(f"{prefix}: review_status must be 'draft'")
        if row.get("reviewer", "").strip() or row.get("reviewed_at", "").strip():
            errors.append(f"{prefix}: draft must not have reviewer/reviewed_at")
        for draft_field, main_field in (
            ("pinyin", "pinyin_reviewed"),
            ("surname_note", "surname_note"),
            ("author", "author"),
            ("reviewer", "reviewer"),
            ("reviewed_at", "reviewed_at"),
            ("version", "version"),
        ):
            if row.get(draft_field, "") != main.get(main_field, ""):
                errors.append(f"{prefix}: {draft_field} differs from surnames.csv")
    for surname, main in surname_by_name.items():
        if main.get("status") == "draft" and surname not in surname_draft_names:
            errors.append(f"surnames[{surname}]: draft row missing from surname_notes_drafts.csv")

    summary = {
        "name_characters": len(names),
        "name_drafts": sum(1 for row in names if row.get("status") == "draft"),
        "name_approved": sum(1 for row in names if row.get("status") == "approved"),
        "tiers": dict(sorted(Counter(row.get("tier", "") for row in names).items())),
        "surnames": len(surnames),
        "surname_single": sum(1 for row in surnames if row.get("type") == "single"),
        "surname_compound": sum(1 for row in surnames if row.get("type") == "compound"),
        "surname_drafts": sum(1 for row in surnames if row.get("status") == "draft"),
        "surname_approved": sum(1 for row in surnames if row.get("status") == "approved"),
        "all_characters": len(universe),
        "missing_pinyin": sum(1 for row in names if not row.get("pinyin", "").strip()),
    }
    return errors, summary


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate data/naming lexicon CSV files.")
    parser.add_argument("--data-dir", type=Path, default=DEFAULT_DATA_DIR)
    parser.add_argument("--json", action="store_true", help="print the summary as JSON")
    args = parser.parse_args(argv)
    errors, summary = validate(args.data_dir)
    if args.json:
        print(json.dumps({"errors": errors, "summary": summary}, ensure_ascii=False, indent=2))
    else:
        print(
            "name_characters={name_characters} drafts={name_drafts} approved={name_approved} "
            "tiers={tiers}; surnames={surnames} (single={surname_single}, compound={surname_compound}) "
            "drafts={surname_drafts} approved={surname_approved}; all_characters={all_characters}; "
            "missing_pinyin={missing_pinyin}".format(**summary)
        )
        for error in errors:
            print(f"ERROR: {error}", file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
