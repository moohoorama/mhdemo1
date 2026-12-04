"""Writes the lines of each chapter and each stage as plain text for guessing who each line is said to:
only the place, the speaker and the line.

    python3 tools/addressee/dump.py <out dir>
"""
import os
import sys

import lines as L

out = sys.argv[1]
os.makedirs(out, exist_ok=True)
name = L.names()


def who(ids):
    return "·".join(name.get(i, i) for i in ids.split("·"))


total = 0
for path in L.story_files():
    _, doc = L.load(path)
    rows, last = [], None
    for part, place, n in L.story_lines(doc):
        if (part, place) != last:
            rows.append(f"\n## 장소: {place or '(없음)'}")
            last = (part, place)
        rows.append(f"{n['ID']} | {who(n['Speaker'])} | {n['Text']}")
        total += 1
    base = os.path.basename(path).replace(".json", ".txt")
    open(os.path.join(out, base), "w", encoding="utf-8").write("\n".join(rows) + "\n")
for path in L.stage_files():
    _, doc = L.load(path)
    rows, last = [], None
    for key, ev, speaker, ln in L.stage_lines(doc):
        if ev != last:
            rows.append(f"\n## 장소: {doc['Name']} 싸움터 (사건 {ev})")
            last = ev
        rows.append(f"{key} | {who(speaker)} | {ln['Text']}")
        total += 1
    if rows:
        base = os.path.basename(path).replace(".json", ".txt")
        open(os.path.join(out, base), "w", encoding="utf-8").write("\n".join(rows) + "\n")
print(total, "lines")
