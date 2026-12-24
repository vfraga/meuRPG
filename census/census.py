#!/usr/bin/env python3
"""The count behind census/reminders.tsv. Reads the app's content and the SRD's text; changes neither.

  census.py population    the features and traits with no shown reminder, one row each
  census.py check         checks reminders.tsv against the content, the SRD's text and the closed lists
  census.py counts        the tables of README.md, from reminders.tsv
  census.py chunks DIR    the helpers' chunks: each row with the SRD's words and what the app has for it

Run it from the repository's root. The SRD's text comes from `git show origin/sweep/rules-text:srd51.txt`.
"""
import collections
import glob
import json
import os
import re
import subprocess
import sys
import unicodedata

BASE = "backend/internal/rules/srd51/"
TSV = "census/reminders.tsv"
COLUMNS = ["key", "class_or_race", "level", "srd_sentence", "label", "field_or_call", "sentence_pt", "moment", "who", "note"]
LABELS = {"number", "acted", "needs-word", "story", "choice"}
MOMENTS = {"check", "save", "attack", "damage", "cast", "turn", "initiative", "rest", "downtime", "always"}
CUT = " [...] "  # between two sentences of the SRD that do not follow each other
WHO = {"player", "master", "both"}
# The content cuts or rewords these: their deciding sentence is the SRD's own, checked against the SRD's text only.
SRD_ONLY = {"feature:aura-improvements"} | {"feature:spellcasting-" + c for c in ("cleric", "druid", "paladin", "wizard")}
# Reminders that code writes, not the effects (rules/choiceeffects.go, elementalAffinityHints).
SHOWN_BY_CODE = {"feature:elemental-affinity"}


def load(name):
    with open(BASE + name, encoding="utf8") as f:
        return json.load(f)


def all_effects():
    out = {}
    for path in sorted(glob.glob(BASE + "effects/*.json")):
        with open(path, encoding="utf8") as f:
            d = json.load(f)
        effects = d.get("effects") if isinstance(d, dict) else None
        if isinstance(effects, dict):
            out.update({k: v for k, v in effects.items() if k.startswith(("feature:", "trait:")) and isinstance(v, list)})
    return out


def shows(e):
    """The rule of effectHint (rules/choices.go): which effects write a line under "Lembretes"."""
    t = e["type"]
    if t == "note":
        return bool(e.get("text_pt"))
    if t == "modifier":
        return bool(e.get("tags"))
    if t == "proficiency":
        return bool(e.get("tags")) and e.get("proficiency", "").startswith("skill:")
    return t in ("roll_mode", "resistance", "condition_immunity")


def kind(key, effects):
    es = effects.get(key)
    if key in SHOWN_BY_CODE or (es and any(shows(e) for e in es)):
        return "shown"
    if es is None:
        return "no-entry"
    return "blank-note" if all(e["type"] == "note" for e in es) else "effects"


def population():
    effects = all_effects()
    features, traits = load("data/features.json"), load("data/traits.json")
    level = {f["key"]: f["level"] for f in features}
    needs = {p["invocation"]: p for p in load("effects/choices.json")["invocation_prerequisites"]}
    rows = []
    for f in features:
        p = needs.get(f["key"], {})
        lv = max(f["level"], level.get(f.get("parent"), 1), p.get("level", 1), level.get(p.get("feature"), 1))
        owner = f["class"].split(":")[1] + ("/" + f["subclass"].split(":")[1] if f.get("subclass") else "")
        rows.append({"key": f["key"], "owner": owner, "level": lv, "desc": f["desc"], "kind": kind(f["key"], effects)})
    for t in traits:
        owner = ",".join(x.split(":")[1] for x in t["races"] + t["subraces"])
        if not owner:  # an option of another trait: the dragonborn's ancestries
            owner = "dragonborn"
        rows.append({"key": t["key"], "owner": owner, "level": 1, "desc": t["desc"], "kind": kind(t["key"], effects)})
    return rows, effects


def norm(s):
    s = unicodedata.normalize("NFKD", s).lower()
    return re.sub(r"[^a-z0-9]", "", re.sub(r"[*_]", "", s))


def srd_text():
    """The SRD's text as one normalized string: words joined back into lines, the two columns of a page one after the other."""
    raw = subprocess.run(["git", "show", "origin/sweep/rules-text:srd51.txt"], capture_output=True, check=True).stdout.decode("utf8")
    raw = re.sub(r"\t? *\n \u00a0", " ", raw).replace("\u00a0", " ").replace("\t", "")
    out = []
    for page in raw.split("\f"):
        left, right = [], []
        for line in page.split("\n"):
            parts = [(m.start(), m[0]) for m in re.finditer(r"\S+(?: {1,4}\S+)*", line)]
            if len(parts) > 2:  # a table's row
                left.append(" ".join(x for _, x in parts))
                continue
            for i, (start, words) in enumerate(parts):
                (right if start >= 50 or i == 1 else left).append(words)
        out += left + right
    return norm(" ".join(out))


def in_srd(sentence, text):
    """How the sentence is found: "exact"; or the share of its 16-letter windows found (a page break or a column cuts it)."""
    n = norm(sentence)
    if n in text:
        return 1.0
    windows = [n[i:i + 16] for i in range(0, max(1, len(n) - 15), 4)]
    return sum(w in text for w in windows) / len(windows)


def read_tsv():
    with open(TSV, encoding="utf8") as f:
        lines = f.read().rstrip("\n").split("\n")
    assert lines[0].split("\t") == COLUMNS, "header"
    return [dict(zip(COLUMNS, x.split("\t"), strict=True)) for x in lines[1:]]


def check():
    rows, _ = population()
    want = {r["key"]: r for r in rows if r["kind"] != "shown"}
    got = read_tsv()
    text, bad = srd_text(), []
    keys = [r["key"] for r in got]
    bad += ["repeated " + k for k, n in collections.Counter(keys).items() if n > 1]
    bad += ["missing " + k for k in want if k not in keys] + ["not in the population " + k for k in keys if k not in want]
    exact = 0
    for r in got:
        k, labels = r["key"], r["label"].split("+")
        if k not in want:
            continue
        if (r["class_or_race"], int(r["level"])) != (want[k]["owner"], want[k]["level"]):
            bad.append(f"{k}: class or level")
        if not set(labels) <= LABELS or len(set(labels)) != len(labels):
            bad.append(f"{k}: label {r['label']}")
        parts = r["srd_sentence"].split(CUT)
        if k not in SRD_ONLY and not all(norm(p) and norm(p) in norm(" ".join(want[k]["desc"])) for p in parts):
            bad.append(f"{k}: the sentence is not the feature's")
        share = min(in_srd(p, text) for p in parts)
        exact += share == 1.0
        if share < 0.6:
            bad.append(f"{k}: the sentence is not in the SRD's text ({share:.2f})")
        if ({"number", "acted"} & set(labels)) and not r["field_or_call"]:
            bad.append(f"{k}: no field or call")
        for path in re.findall(r"(?:backend|web|proto)/[\w./-]+\.\w+", r["field_or_call"]):
            if not os.path.exists(path):
                bad.append(f"{k}: no file {path}")
        word = "needs-word" in labels
        if word != bool(r["sentence_pt"]) or word != bool(r["moment"]) or word != bool(r["who"]):
            bad.append(f"{k}: sentence, moment and who go with needs-word, and only with it")
        if word and (not set(r["moment"].split(",")) <= MOMENTS or r["who"] not in WHO):
            bad.append(f"{k}: moment or who")
    print("\n".join(bad))
    print(f"{len(got)} rows, {exact} deciding sentences found word for word in the SRD's text, {len(bad)} problems")
    return 1 if bad else 0


def counts():
    rows, _ = population()
    print("population:", dict(collections.Counter(r["kind"] for r in rows)), "of", len(rows))
    got = read_tsv()
    combos = collections.Counter(r["label"] for r in got)
    print("\n| Label | Rows |\n| --- | --- |")
    for k, n in combos.most_common():
        print(f"| `{k}` | {n} |")
    names = ["number", "acted", "needs-word", "story", "choice"]
    table = collections.defaultdict(collections.Counter)
    for r in got:
        who = r["class_or_race"].split("/")[0] if r["key"].startswith("feature:") else "races"
        table[who]["rows"] += 1
        for x in r["label"].split("+"):
            table[who][x] += 1
    print("\n| Class | Rows | " + " | ".join(f"`{n}`" for n in names) + " |\n|" + " --- |" * 7)
    for who in sorted(table, key=lambda w: (w == "races", w)):
        print(f"| {who} | {table[who]['rows']} | " + " | ".join(str(table[who][n]) for n in names) + " |")
    print("| **all** | " + " | ".join(str(sum(t[n] for t in table.values())) for n in ["rows", *names]) + " |")


def chunks(folder):
    rows, effects = population()
    rows = [r for r in rows if r["kind"] != "shown"]
    rows.sort(key=lambda r: (r["key"].startswith("trait:"), r["owner"].split("/")[0], r["level"], r["key"]))
    said = load("effects/choices.json")["option_summaries"]
    manifest = {}
    for name in ("features", "traits"):
        with open(BASE + f"coverage/{name}.tsv", encoding="utf8") as f:
            manifest.update(line.rstrip("\n").split("\t", 1) for line in f)
    groups, size = [[]], 40
    for i, r in enumerate(rows):
        if len(groups[-1]) >= size and (len(rows) - i) > 5:
            groups.append([])
        groups[-1].append(r)
    for i, g in enumerate(groups, 1):
        with open(os.path.join(folder, f"chunk-{i:02}.md"), "w", encoding="utf8") as f:
            for r in g:
                f.write(f"### {r['key']}\nowner {r['owner']}, level {r['level']}\nSRD: " + "\n".join(r["desc"]) + "\n")
                f.write("effects: " + json.dumps(effects.get(r["key"], "no entry"), ensure_ascii=False) + "\n")
                if r["key"] in said:
                    f.write("option line (folded): " + said[r["key"]] + "\n")
                f.write("manifest (a lead, maybe old): " + manifest.get(r["key"], "").replace("\t", " ") + "\n\n")
        print(f"chunk-{i:02}: {len(g)} rows, {g[0]['key']} .. {g[-1]['key']}")


def main():
    what = sys.argv[1] if len(sys.argv) > 1 else ""
    if what == "population":
        rows, _ = population()
        for r in rows:
            if r["kind"] != "shown":
                print(r["key"], r["owner"], r["level"], r["kind"], sep="\t")
        print(dict(collections.Counter(r["kind"] for r in rows)), len(rows), file=sys.stderr)
    elif what == "check":
        return check()
    elif what == "counts":
        counts()
    elif what == "chunks":
        chunks(sys.argv[2])
    else:
        print(__doc__)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
