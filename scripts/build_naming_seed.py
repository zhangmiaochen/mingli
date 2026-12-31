#!/usr/bin/env python3
"""Build the read-only naming MVP seed from data/naming (draft preview only).

This is a generated fixture for the naming feature preview. It deliberately
contains only the 240 A-tier characters with authored drafts plus the 1,131
surname candidates. Do not treat it as an approved or complete lexicon.
"""

from __future__ import annotations

import argparse
import csv
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DEFAULT_SOURCE = ROOT / "data" / "naming"
DEFAULT_OUT = ROOT / "internal" / "modules" / "naming" / "data" / "lexicon.json"


def read_csv(path: Path) -> list[dict[str, str]]:
    with path.open(encoding="utf-8", newline="") as handle:
        return list(csv.DictReader(handle))


def as_int(value: str) -> int | None:
    value = value.strip()
    return int(value) if value else None


def build(source: Path) -> dict:
    names = read_csv(source / "name_characters.csv")
    surnames = read_csv(source / "surnames.csv")
    universe = {row["char"]: as_int(row["kangxi_strokes"]) for row in read_csv(source / "all_characters.csv")}
    drafts = [row for row in names if row["status"] == "draft"]
    candidates = [row for row in names if row["status"] == "candidate"]
    if not drafts:
        raise SystemExit("no draft name characters found")
    drafts.sort(key=lambda row: (as_int(row.get("corpus_rank", "")) or 10**9, row["char"]))

    characters = []
    for row in drafts:
        characters.append(
            {
                "char": row["char"],
                "pinyin": row["pinyin"],
                "genderHint": row["gender_hint"],
                "tier": row["tier"],
                "status": row["status"],
                "meaningTags": [tag.strip() for tag in row["meaning_tags"].split(";") if tag.strip()],
                "nameMeaning": row["name_meaning"],
                "usageNote": row["usage_note"],
                "kangxiStrokes": as_int(row["kangxi_strokes"]),
                "simplifiedStrokes": as_int(row["simplified_strokes"]),
                "traditionalStrokes": as_int(row["traditional_strokes"]),
                "radical": row["radical"],
                "structure": row["structure"],
                "fiveElementRef": row["five_element_ref"],
                "fiveElementStatus": row["five_element_status"],
                "pinyinStatus": row["pinyin_status"],
                "sourceRefs": row["source_refs"],
            }
        )

    surname_rows = []
    for row in surnames:
        pinyin = row["pinyin_reviewed"].strip() or row["pinyin_auto"].strip()
        surname_rows.append(
            {
                "surname": row["surname"],
                "pinyin": pinyin,
                "type": row["type"],
                "status": row["status"],
                "pinyinStatus": row["pinyin_status"],
                "sources": [part.strip() for part in row["sources"].split(";") if part.strip()],
                "surnameNote": row["surname_note"].strip(),
                "kangxiStrokes": sum(universe.get(char) or 0 for char in row["surname"]) or None,
            }
        )

    return {
        "schemaVersion": "mingli-naming-lexicon-v1",
        "dataVersion": max((row.get("version") or "" for row in names), default="2026-12-31.v0.2"),
        "generatedAt": "2026-12-31",
        "status": "draft-preview",
        "notice": (
            "内部功能预览：仅含 240 个 A 档已写释义的姓名用字；释义为 AI 辅助初稿、待领域审核。"
            "姓氏为 1,131 个候选，读音未全部审校；五行参考来自上游数据，未审核。"
            "本模块不构成姓名吉凶判断，不是完整词库，也不代表相关数据已批准或导入。"
        ),
        "counts": {
            "draftCharacters": len(characters),
            "candidateCharacters": len(candidates),
            "surnames": len(surname_rows),
            "surnameDrafts": sum(1 for row in surnames if row["status"] == "draft"),
        },
        "characters": characters,
        "surnames": surname_rows,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=DEFAULT_SOURCE)
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT)
    args = parser.parse_args()
    payload = build(args.source)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(
        "naming seed: draftCharacters={draftCharacters} candidateCharacters={candidateCharacters} "
        "surnames={surnames} surnameDrafts={surnameDrafts}".format(**payload["counts"])
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
