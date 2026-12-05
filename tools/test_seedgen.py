"""Тесты генераторов seed (S-07): python -X utf8 -m unittest discover -s tools -p "test_*.py"."""
import json
import re
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS))

import seedgen  # noqa: E402

GENERATORS = seedgen.GENERATORS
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


def question(ext_id, text, opts, correct="a"):
    return {"ext_id": ext_id, "text_md": text,
            "options": [{"ext_id": k, "text_md": v, "is_correct": k == correct} for k, v in opts.items()]}


class LockTest(unittest.TestCase):
    def setUp(self):
        self.q1 = question("en-1-q1", "Pick", {"a": "x", "b": "y"})
        self.lock = seedgen.lock_entries([self.q1], {})

    def test_same_seed_passes(self):
        self.assertEqual(seedgen.lock_problems(self.lock, [self.q1]), [])

    def test_new_question_at_end_is_reported_as_new(self):
        problems = seedgen.lock_problems(self.lock, [self.q1, question("en-1-q2", "Next", {"a": "1", "b": "2"})])
        self.assertEqual(len(problems), 1)
        self.assertIn("--update-lock", problems[0])

    def test_changed_text_or_answer_fails(self):
        for changed in (question("en-1-q1", "Pick!", {"a": "x", "b": "y"}),
                        question("en-1-q1", "Pick", {"a": "x", "b": "y"}, correct="b")):
            problems = seedgen.lock_problems(self.lock, [changed])
            self.assertTrue(any("новый ext_id" in p for p in problems), problems)

    def test_option_letter_with_other_text_fails(self):
        problems = seedgen.lock_problems(self.lock, [question("en-1-q1", "Pick", {"a": "x", "b": "z"})])
        self.assertTrue(any("b" in p and "вариант" in p for p in problems), problems)

    def test_removed_question_fails_unless_retired(self):
        self.assertTrue(any("retired" in p for p in seedgen.lock_problems(self.lock, [])))
        retired = seedgen.lock_entries([], self.lock)
        self.assertEqual(retired["en-1-q1"], seedgen.RETIRED)
        self.assertEqual(seedgen.lock_problems(retired, []), [])
        self.assertTrue(seedgen.lock_problems(retired, [self.q1]), "выведенный ext_id не возвращают")

    def test_lock_roundtrip(self):
        lock = seedgen.lock_entries([self.q1], {"en-0-q9": seedgen.RETIRED})
        self.assertEqual(seedgen.parse_lock(seedgen.format_lock(lock)), lock)


class SeedTopicTest(unittest.TestCase):
    def test_retired_question_keeps_its_number_and_stub_explanation(self):
        s = seedgen.Seed("english", "en")
        s.topic(1, 1, "T", [seedgen.section("S", "lesson", "x")],
                [{"sub": 0, "prompt": "old", "options": ["a", "b"], "retired": True},
                 {"sub": 0, "prompt": "new", "options": ["c", "d"]}])
        self.assertEqual([q["ext_id"] for q in s.questions], ["en-1-q2"])
        self.assertEqual(s.questions[0]["explanation_md"], "Пояснение пока не написано. Верный ответ: **c**.")

    def test_code_goes_to_code_fields_and_condition_hash(self):
        s = seedgen.Seed("algorithms", "alg")
        s.topic(1, 1, "T", [seedgen.section("S", "lesson", "x")],
                [{"sub": 0, "prompt": "Что выведет?", "options": ["1", "2"], "code": "print(1)", "code_lang": "python"}])
        qn = s.questions[0]
        self.assertEqual((qn["code_lang"], qn["code_source"]), ("python", "print(1)"))
        other = dict(qn, code_source="print(2)")
        self.assertNotEqual(seedgen.lock_entry(qn).split()[0], seedgen.lock_entry(other).split()[0])

    def test_pick_keeps_right_first_and_distinct_wrong(self):
        self.assertEqual(seedgen.pick(3, [3, "4", 4, 5, 6, 7]), ["3", "4", "5", "6"])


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

    def test_lock_matches(self):
        lock = seedgen.parse_lock((TOOLS / "seed_ids.lock").read_text(encoding="utf-8"))
        questions = [qn for s in GENERATORS for qn in self.data[s]["questions.json"]]
        self.assertEqual(seedgen.lock_problems(lock, questions), [])

    def test_blanks_are_not_markdown_emphasis(self):
        risky = re.compile(r"(^|\n)\s*___|\*___|___\*|____")
        for s in GENERATORS:
            for qn in self.data[s]["questions.json"]:
                for t in [qn["text_md"]] + [o["text_md"] for o in qn["options"]]:
                    self.assertIsNone(risky.search(t), qn["ext_id"])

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
