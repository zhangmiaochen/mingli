"""Integrity tests for the project-authored naming lexicon (data/naming)."""

from __future__ import annotations

import pathlib
import sys
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts"))

import naming_lexicon as nl  # noqa: E402


class NamingLexiconTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.errors, cls.summary = nl.validate(ROOT / "data" / "naming")

    def test_lexicon_files_are_structurally_valid(self) -> None:
        self.assertEqual(self.errors, [])

    def test_candidate_coverage_is_large_enough(self) -> None:
        self.assertGreaterEqual(self.summary["name_characters"], 2700)
        self.assertGreaterEqual(self.summary["all_characters"], 20000)
        self.assertGreaterEqual(self.summary["surnames"], 1100)
        self.assertGreater(self.summary["surname_compound"], 100)
        self.assertEqual(self.summary["tiers"].get("A"), 500)

    def test_authored_rows_are_marked_as_draft_not_approved(self) -> None:
        self.assertGreaterEqual(self.summary["name_drafts"], 240)
        self.assertGreaterEqual(self.summary["surname_drafts"], 20)
        self.assertEqual(self.summary["name_approved"], 0)
        self.assertEqual(self.summary["surname_approved"], 0)
        names = {row["char"]: row for row in nl.read_csv(ROOT / "data" / "naming" / "name_characters.csv")}
        self.assertEqual(names["文"]["status"], "draft")
        self.assertIn("文雅", names["文"]["name_meaning"])
        self.assertEqual(names["文"]["gender_hint"], "neutral")
        self.assertEqual(names["龙"]["gender_hint"], "male")
        self.assertEqual(names["兰"]["gender_hint"], "female")
        self.assertEqual(names["雅"]["status"], "draft")
        self.assertEqual(names["颖"]["pinyin"], "yǐng")
        self.assertEqual(names["颖"]["pinyin_status"], "draft")
        surnames = {row["surname"]: row for row in nl.read_csv(ROOT / "data" / "naming" / "surnames.csv")}
        self.assertEqual(surnames["王"]["status"], "draft")
        self.assertIn("姬姓", surnames["王"]["surname_note"])
        self.assertEqual(surnames["欧阳"]["type"], "compound")

    def test_candidate_rows_do_not_contain_authored_copy(self) -> None:
        names = nl.read_csv(ROOT / "data" / "naming" / "name_characters.csv")
        candidates = [row for row in names if row["status"] == "candidate"]
        self.assertGreater(len(candidates), 0)
        self.assertTrue(all(not row["name_meaning"].strip() for row in candidates))
        self.assertTrue(all(not row["author"].strip() for row in candidates))

    def test_auto_pinyin_is_explicitly_flagged(self) -> None:
        surnames = nl.read_csv(ROOT / "data" / "naming" / "surnames.csv")
        by_name = {row["surname"]: row for row in surnames}
        self.assertEqual(by_name["单"]["pinyin_auto"], "shàn")
        self.assertEqual(by_name["万俟"]["pinyin_auto"], "mò qí")
        self.assertEqual(by_name["澹台"]["pinyin_auto"], "tán tái")
        self.assertEqual(by_name["单于"]["pinyin_auto"], "chán yú")
        self.assertEqual(by_name["仲长"]["pinyin_auto"], "zhòng cháng")
        self.assertEqual(by_name["爱新觉罗"]["type"], "compound")
        self.assertEqual(by_name["仲长"]["sources"], "sinonym")
        self.assertEqual(by_name["王"]["pinyin_status"], "draft")


if __name__ == "__main__":
    unittest.main()
