"""Общее для генераторов seed (S-07): блоки теории в Markdown и запись content/seed/<предмет>/*.json.

Формат seed — docs/seed.md. Вопросы пишутся с верным ответом первым; варианты перемешиваются генератором,
зерно которого — ext_id вопроса, поэтому новые вопросы не сдвигают старые, а правка текста варианта не меняет
ни порядок, ни ext_id вариантов (буквы по месту после перемешивания).
"""
import hashlib
import json
import random
from pathlib import Path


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
            self.questions.append(self._question(tid, f"{tid}-q{n}", x))
        return len(questions)

    def _question(self, tid, qid, x):
        opts = list(x["options"])
        assert len(set(opts)) == len(opts) and 2 <= len(opts) <= len(LETTERS), x["prompt"]
        right = opts[0]
        random.Random(qid).shuffle(opts)
        item = {"ext_id": qid, "topic": tid, "kind": "single", "text_md": x["prompt"]}
        if x.get("passage"):
            item["shared_material"] = self.material(x["passage"])
        if x.get("listen"):
            item["listen_text"], item["listen_lang"] = x["listen"], self.listen_lang
        item["explanation_md"] = x.get("explain") or f"Верный ответ: **{right}**."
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
