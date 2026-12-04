"""Writes the guessed listeners (guesses.tsv: key, whom in Korean, 상/하, note) into the story and stage files as
each line's Listener: character ids in the story, unit ids in a battle, or all / foe / self.

    python3 tools/addressee/apply.py            write
    python3 tools/addressee/apply.py -n         only say what would not resolve

A name resolves to the one character of that name; when several share it, to the one who speaks in the same file
(story) or stands in the same stage (battle). A name that resolves to no one leaves the line without a Listener.
"""
import collections
import os
import sys

import lines as L

WORDS = {"모두": "all", "적": "foe", "혼잣말": "self"}
dry = "-n" in sys.argv
name = L.names()
by_name = collections.defaultdict(list)
for cid, n in name.items():
    by_name[n].append(cid)
guess = {}
for row in open(os.path.join(os.path.dirname(__file__), "guesses.tsv"), encoding="utf-8"):
    f = row.rstrip("\n").split("\t")
    if len(f) >= 2:
        guess[f[0]] = f[1].strip()
missed = collections.Counter()
done = 0


def resolve(whom, local, speakers):
    """local: ids at hand in this file or stage, by name."""
    if whom in WORDS:
        return WORDS[whom]
    ids = []
    for part in whom.split("·"):
        part = part.strip()
        c = [i for i in local.get(part, []) if i not in speakers]
        if len(c) != 1:
            c = [i for i in by_name.get(part, []) if i not in speakers] if not local.get(part) else c
        if len(c) != 1:
            missed[part] += 1
            return ""
        ids.append(c[0])
    return "·".join(ids)


def put(d, after, value):
    """Sets d["Listener"] right after key `after`, or drops it when value is empty."""
    d.pop("Listener", None)
    if not value:
        return
    items = list(d.items())
    d.clear()
    for k, v in items:
        d[k] = v
        if k == after:
            d["Listener"] = value
    d.setdefault("Listener", value)


for path in L.story_files():
    raw, doc = L.load(path)
    rows = list(L.story_lines(doc))
    local = collections.defaultdict(list)
    for _, _, n in rows:
        for sid in n["Speaker"].split("·"):
            if sid not in local[name.get(sid, sid)]:
                local[name.get(sid, sid)].append(sid)
    for _, _, n in rows:
        v = resolve(guess.get(n["ID"], ""), local, n["Speaker"].split("·")) if n["ID"] in guess else ""
        put(n, "Speaker", v)
        done += bool(v)
    if not dry:
        L.save(path, raw, doc)

for path in L.stage_files():
    raw, doc = L.load(path)
    local = collections.defaultdict(list)

    def unit(sp):
        uid = sp.get("ID") or sp.get("Character")
        n = name.get(sp.get("Character", ""), "")
        if uid and n and uid not in local[n]:
            local[n].append(uid)

    for side in ("Enemies", "Party"):
        for sp in doc.get(side) or []:
            unit(sp)
    for ev in doc.get("Events") or []:
        for act in ev.get("Do") or []:
            for sp in act.get("Spawns") or []:
                unit(sp)
    for key, _, speaker, ln in L.stage_lines(doc):
        v = resolve(guess.get(key, ""), local, [speaker]) if key in guess else ""
        put(ln, "Text", v)
        done += bool(v)
    if not dry:
        L.save(path, raw, doc)

print(done, "lines given a listener of", len(guess))
print("unresolved names:", dict(missed.most_common()))
