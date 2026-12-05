"""Общее для генераторов seed (S-07): блоки теории в Markdown и запись content/seed/<предмет>/*.json.

Формат seed — docs/seed.md. Вопросы пишутся с верным ответом первым; варианты перемешиваются генератором,
зерно которого — ext_id вопроса, поэтому новые вопросы не сдвигают старые, а правка текста варианта при том же наборе
вариантов не меняет ни порядок, ни ext_id вариантов (буквы по месту после перемешивания).
"""
import hashlib
import json
import random
import subprocess
import sys
import tempfile
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
GENERATORS = {"english": "gen_english.py", "tgo": "gen_tgo.py",
              "algorithms": "gen_algorithms.py", "databases": "gen_databases.py"}
LOCK = TOOLS / "seed_ids.lock"
RETIRED = "retired"
UPDATE = "python -X utf8 tools/seedgen.py --update-lock"


def H(t):
    return "### " + t


def P(t):
    return t


def L(*items):
    return "\n".join("- " + t for t in items)


def N(*items):
    return "\n".join(f"{i}. {t}" for i, t in enumerate(items, 1))


def Q(t):
    return "\n".join("> " + line if line else ">" for line in t.split("\n"))


def cell(x):
    return str(x).replace("|", "\\|").replace("\n", " ")


def T(*rows):
    head, *body = rows
    out = ["| " + " | ".join(cell(x) for x in head) + " |", "|" + "---|" * len(head)]
    out += ["| " + " | ".join(cell(x) for x in r) + " |" for r in body]
    return "\n".join(out)


def flat(*parts):
    out = []
    for p in parts:
        out.extend(p if isinstance(p, list) else [p])
    return out


def section(title, kind, *parts):
    """Раздел темы. kind (lesson/cheatsheet) остался от старого формата: в seed его нет."""
    return {"title": title, "body_md": "\n\n".join(flat(*parts))}


LETTERS = "abcdefghij"


def pick(right, wrong, n=4):
    """Варианты для q(): верный первым, затем до n-1 различных неверных (по тексту, в порядке списка)."""
    out = [str(right)]
    for w in map(str, wrong):
        if w not in out and len(out) < n:
            out.append(w)
    return out


class Seed:
    """Темы, разделы, общие тексты и вопросы одного предмета."""

    def __init__(self, subject, prefix, listen_lang=""):
        self.subject, self.prefix, self.listen_lang = subject, prefix, listen_lang
        self.topics, self.sections, self.questions, self.materials = [], [], [], {}

    def material(self, body):
        """Общий текст к группе вопросов; ext_id — от содержания, одинаковые тексты сливаются."""
        mid = f"{self.prefix}-mat-" + hashlib.sha256(body.encode("utf-8")).hexdigest()[:12]
        self.materials.setdefault(mid, {"ext_id": mid, "body_md": body})
        return mid

    def topic(self, index, position, title, sections, questions):
        tid = f"{self.prefix}-{index}"
        self.topics.append({"ext_id": tid, "title": title, "position": position})
        for i, s in enumerate(sections, 1):
            self.sections.append({"ext_id": f"{tid}-s{i}", "topic": tid, "title": s["title"], "position": i,
                                  "body_md": s["body_md"]})
        for n, x in enumerate(questions, 1):
            if x.get("retired"):  # выведен: номер остаётся за ним, иначе сдвинутся ext_id следующих
                continue
            self.questions.append(self._question(tid, f"{tid}-q{n}", x))
        return len(questions)

    def _question(self, tid, qid, x):
        opts = list(x["options"])
        assert len(set(opts)) == len(opts) and 2 <= len(opts) <= len(LETTERS), x["prompt"]
        right = opts[0]
        random.Random(qid).shuffle(opts)
        item = {"ext_id": qid, "topic": tid, "kind": "single", "text_md": x["prompt"]}
        if x.get("code"):
            item["code_lang"], item["code_source"] = x["code_lang"], x["code"]
        if x.get("passage"):
            item["shared_material"] = self.material(x["passage"])
        if x.get("listen"):
            item["listen_text"], item["listen_lang"] = x["listen"], self.listen_lang
        item["explanation_md"] = x.get("explain") or f"Пояснение пока не написано. Верный ответ: **{right}**."
        item["section"] = f"{tid}-s{x['sub'] + 1}"
        item["options"] = [{"ext_id": LETTERS[i], "text_md": o, "is_correct": o == right} for i, o in enumerate(opts)]
        return item

    def write(self, root):
        out = Path(root) / self.subject
        out.mkdir(parents=True, exist_ok=True)
        for name, rows in (("topics", self.topics), ("sections", self.sections),
                           ("materials", list(self.materials.values())), ("questions", self.questions)):
            text = json.dumps(rows, ensure_ascii=False, indent=2) + "\n"
            (out / f"{name}.json").write_bytes(text.encode("utf-8"))


# ---------------- защита ext_id: tools/seed_ids.lock ----------------
# Строка на вопрос: «ext_id хэш-условия a=хэш b=хэш …» или «ext_id retired». Хэш условия — от текста, общего
# текста, озвучки и верного ответа; хэш варианта — от его текста. Генераторы lock не трогают: его обновляют явно.


def _h(*parts):
    return hashlib.sha256("\x00".join(parts).encode("utf-8")).hexdigest()[:16]


def lock_entry(q):
    right = next(o["text_md"] for o in q["options"] if o["is_correct"])
    parts = [q["text_md"], q.get("shared_material", ""), q.get("listen_text", ""), right]
    if q.get("code_source"):  # у старых вопросов кода нет — их хэш не меняется
        parts.append(q["code_source"])
    cond = _h(*parts)
    return " ".join([cond] + [f"{o['ext_id']}={_h(o['text_md'])}" for o in q["options"]])


def lock_entries(questions, old):
    """Новый lock: прежние строки по порядку (пропавшие вопросы — retired), новые — в конец."""
    current = {q["ext_id"]: lock_entry(q) for q in questions}
    out = {k: current.pop(k, RETIRED) for k in old}
    out.update(current)
    return out


def lock_problems(lock, questions):
    problems, seen = [], set()
    for q in questions:
        qid, entry = q["ext_id"], lock_entry(q)
        seen.add(qid)
        was = lock.get(qid)
        if was is None:
            problems.append(f"{qid}: новый вопрос — проверь, что он в конце списка темы, и обнови lock: {UPDATE}")
        elif was == RETIRED:
            problems.append(f"{qid}: ext_id выведен из оборота (retired), его не возвращают — добавь вопрос в конец темы")
        elif was != entry:
            old_cond, *old_opts = was.split()
            new_cond, *new_opts = entry.split()
            if old_cond != new_cond:
                problems.append(f"{qid}: изменились условие или верный ответ — существенная правка: пометь старый "
                                f"вопрос retired=True, новый добавь в конец темы (новый ext_id); опечатку — {UPDATE}")
            old_o, new_o = dict(x.split("=") for x in old_opts), dict(x.split("=") for x in new_opts)
            for letter in sorted(old_o.keys() | new_o.keys()):
                if old_o.get(letter) != new_o.get(letter):
                    problems.append(f"{qid}: вариант {letter} теперь означает другой текст или пропал/добавлен — "
                                    f"нужен новый ext_id вопроса; правка опечатки — {UPDATE}")
    for qid, was in lock.items():
        if was != RETIRED and qid not in seen:
            problems.append(f"{qid}: вопрос пропал из seed — пометь его retired=True в генераторе и обнови lock: {UPDATE}")
    return problems


def format_lock(lock):
    return "".join(f"{k} {v}\n" for k, v in lock.items())


def parse_lock(text):
    return dict(line.split(" ", 1) for line in text.splitlines() if line.strip())


def generated_questions():
    """Запускает генераторы во временный каталог и возвращает их вопросы."""
    with tempfile.TemporaryDirectory() as out:
        questions = []
        for subject, script in GENERATORS.items():
            subprocess.run([sys.executable, "-X", "utf8", str(TOOLS / script), out], check=True, capture_output=True)
            questions += json.loads((Path(out) / subject / "questions.json").read_text(encoding="utf-8"))
        return questions


if __name__ == "__main__":
    if sys.argv[1:] != ["--update-lock"]:
        sys.exit("использование: python -X utf8 tools/seedgen.py --update-lock")
    old = parse_lock(LOCK.read_text(encoding="utf-8")) if LOCK.exists() else {}
    LOCK.write_bytes(format_lock(lock_entries(generated_questions(), old)).encode("utf-8"))
    print("lock обновлён:", LOCK)
