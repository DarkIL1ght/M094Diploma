"""Проверка процедурных ответов алгоритмов и БД (S-04): код вопроса исполняется заново, ответ сверяется с верным вариантом.

python -X utf8 -m unittest discover -s tools -p "test_*.py"
"""
import contextlib
import io
import re
import sqlite3
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import gen_algorithms  # noqa: E402
import gen_databases  # noqa: E402


def right(qn):
    return next(o["text_md"] for o in qn["options"] if o["is_correct"])


def unquote(t):
    return t[1:-1] if t.startswith("`") and t.endswith("`") else t


class AlgorithmsTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.questions = gen_algorithms.build().questions

    def test_trace_answers_match_python(self):
        traced = [qn for qn in self.questions if qn["text_md"].startswith("Что выведет")]
        self.assertGreater(len(traced), 60)
        for qn in traced:
            out = io.StringIO()
            with contextlib.redirect_stdout(out):
                exec(qn["code_source"], {})
            self.assertEqual(out.getvalue().strip(), unquote(right(qn)), qn["ext_id"])

    def test_volume_and_real_explanations(self):
        per_topic = {}
        for qn in self.questions:
            per_topic[qn["topic"]] = per_topic.get(qn["topic"], 0) + 1
            self.assertNotIn("пока не написано", qn["explanation_md"], qn["ext_id"])
            self.assertGreaterEqual(len(qn["options"]), 3, qn["ext_id"])
        self.assertEqual(len(per_topic), 10)
        self.assertTrue(all(n >= 25 for n in per_topic.values()), per_topic)

    def test_known_answers(self):
        self.assertEqual(gen_algorithms.bfs({1: [2, 3], 2: [4], 3: [4], 4: []}, 1), [1, 2, 3, 4])
        self.assertEqual(gen_algorithms.bubble_pass([3, 1, 2]), [1, 2, 3])
        self.assertEqual(gen_algorithms.probe_table([5, 15, 25], 10), {5: 5, 15: 6, 25: 7})


class DatabasesTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.seed, cls.scripts = gen_databases.build()

    def test_sql_answers_match_sqlite(self):
        sql = [qn for qn in self.seed.questions if qn.get("code_lang") == "sql"
               and qn["text_md"].startswith(("Что вернёт", "Сколько строк вернёт"))]
        self.assertGreater(len(sql), 150)
        for qn in sql:
            db = sqlite3.connect(":memory:", isolation_level=None)  # BEGIN/COMMIT в коде вопроса — явные
            db.execute("pragma foreign_keys = on")
            db.executescript(self.scripts.get(qn.get("shared_material"), ""))
            *before, last = [s for s in qn["code_source"].split(";") if s.strip()]
            for s in before:
                db.execute(s)
            rows = db.execute(last).fetchall()
            got = str(len(rows)) if qn["text_md"].startswith("Сколько") else gen_databases.fmt(rows)
            self.assertEqual(got, unquote(right(qn)), qn["ext_id"])

    def test_order_by_nullable_column_says_where_nulls_go(self):
        """SQLite и PostgreSQL ставят NULL в разные концы: место NULL в ответе задаётся явно (NULLS FIRST/LAST)."""
        for qn in self.seed.questions:
            if qn.get("code_lang") != "sql" or "order by" not in qn["code_source"]:
                continue
            db = sqlite3.connect(":memory:")
            db.executescript(self.scripts.get(qn.get("shared_material"), ""))
            nullable = {c[1] for (t,) in db.execute("select name from sqlite_master where type = 'table'")
                        for c in db.execute(f"pragma table_info({t})")
                        if db.execute(f"select count(*) from {t} where {c[1]} is null").fetchone()[0]}
            for clause in re.findall(r"order by (.+?)(?: limit|\)|$)", qn["code_source"]):
                for key in clause.split(","):
                    col = key.split()[0].split(".")[-1]
                    if col in nullable:
                        self.assertIn("nulls", key, qn["ext_id"])

    def test_volume_and_real_explanations(self):
        per_topic = {}
        for qn in self.seed.questions:
            per_topic[qn["topic"]] = per_topic.get(qn["topic"], 0) + 1
            self.assertNotIn("пока не написано", qn["explanation_md"], qn["ext_id"])
            self.assertGreaterEqual(len(qn["options"]), 3, qn["ext_id"])
        self.assertEqual(len(per_topic), 16)
        self.assertTrue(all(n >= 20 for n in per_topic.values()), per_topic)

    def test_normal_forms(self):
        nf = gen_databases.normal_form
        self.assertEqual(nf("ABC", [("A", "B"), ("B", "C")]), "2НФ")  # транзитивная
        self.assertEqual(nf("ABC", [("AB", "C"), ("A", "B")]), "НФБК")  # ключ — A, AB → C не частичная
        self.assertEqual(nf("ABCD", [("AB", "C"), ("A", "D")]), "1НФ")
        self.assertEqual(nf("ABC", [("AB", "C"), ("C", "B")]), "3НФ")
        self.assertEqual(nf("ABC", [("A", "BC")]), "НФБК")
        self.assertEqual(gen_databases.closure("A", [("A", "B"), ("B", "C")]), set("ABC"))


if __name__ == "__main__":
    unittest.main()
