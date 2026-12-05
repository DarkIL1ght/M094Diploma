"""Тесты генераторов seed (S-07): python -X utf8 -m unittest discover -s tools -p "test_*.py"."""
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS))

import seedgen  # noqa: E402

GENERATORS = {"english": "gen_english.py", "tgo": "gen_tgo.py"}
FILES = ("topics.json", "sections.json", "materials.json", "questions.json")


def generate(out):
    for script in GENERATORS.values():
        subprocess.run([sys.executable, "-X", "utf8", str(TOOLS / script), str(out)], check=True, capture_output=True)


def snapshot(out):
    return {p.relative_to(out).as_posix(): p.read_bytes() for p in sorted(out.rglob("*.json"))}


class MarkdownTest(unittest.TestCase):
    def test_blocks(self):
        body = seedgen.section("Т", "lesson", seedgen.H("Заголовок"), seedgen.L("a", "b"), seedgen.Q("x\ny"),
                               seedgen.T(["h1", "h2"], ["a|b", "c"]))["body_md"]
        self.assertEqual(body, "### Заголовок\n\n- a\n- b\n\n> x\n> y\n\n| h1 | h2 |\n|---|---|\n| a\\|b | c |")


class GeneratedSeedTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.out = Path(cls.tmp.name)
        generate(cls.out)
        cls.data = {s: {f: json.loads((cls.out / s / f).read_text(encoding="utf-8")) for f in FILES} for s in GENERATORS}

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def test_deterministic(self):
        with tempfile.TemporaryDirectory() as again:
            generate(Path(again))
            self.assertEqual(snapshot(self.out), snapshot(Path(again)))

    def test_unique_ext_ids(self):
        for f in FILES:
            ids = [r["ext_id"] for s in GENERATORS for r in self.data[s][f]]
            self.assertEqual(len(ids), len(set(ids)), f)
        for s in GENERATORS:
            for qn in self.data[s]["questions.json"]:
                opts = [o["ext_id"] for o in qn["options"]]
                self.assertEqual(len(opts), len(set(opts)), qn["ext_id"])

    def test_single_has_one_correct(self):
        for s in GENERATORS:
            for qn in self.data[s]["questions.json"]:
                self.assertEqual(qn["kind"], "single")
                self.assertGreaterEqual(len(qn["options"]), 2, qn["ext_id"])
                self.assertEqual(sum(o["is_correct"] for o in qn["options"]), 1, qn["ext_id"])

    def test_references_exist(self):
        for s in GENERATORS:
            d = self.data[s]
            topics = {t["ext_id"] for t in d["topics.json"]}
            sections = {x["ext_id"]: x["topic"] for x in d["sections.json"]}
            materials = {m["ext_id"] for m in d["materials.json"]}
            self.assertTrue(set(sections.values()) <= topics, s)
            self.assertTrue(d["questions.json"], s)
            for qn in d["questions.json"]:
                self.assertIn(qn["topic"], topics, qn["ext_id"])
                self.assertEqual(sections[qn["section"]], qn["topic"], qn["ext_id"])
                if "shared_material" in qn:
                    self.assertIn(qn["shared_material"], materials, qn["ext_id"])

    def test_positions_unique(self):
        for s in GENERATORS:
            d = self.data[s]
            pos = [t["position"] for t in d["topics.json"]]
            self.assertEqual(len(pos), len(set(pos)), s)
            per_topic = {}
            for x in d["sections.json"]:
                per_topic.setdefault(x["topic"], []).append(x["position"])
            for t, p in per_topic.items():
                self.assertEqual(len(p), len(set(p)), t)
                self.assertGreaterEqual(min(p), 1)


if __name__ == "__main__":
    unittest.main()
