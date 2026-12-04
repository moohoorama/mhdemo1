#!/usr/bin/env python3
"""Spreads the themes over scenes, explore areas and battles so each plays about 20-35 times.

Scenes and explore areas that already name a theme (or keep a map-bound one that fits) stay; the rest get a theme
from a mood pool, greedily the least used, the same one for a chapter's same kind of place so the music does not
jump. Battles are set by hand below. Dry run by default; --write edits assets/scenes/ch*.json (scene "Music"),
explore*.json (area "Music") and music.json (Stages).
Usage: python3 tools/music/assign.py [--write]
"""
import argparse
import glob
import json
import os
import re
from collections import Counter

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "assets")
HERO = os.path.join(ROOT, "scenario", "hero")
CAP = {"default": 35, "echoes-empire": 12, "mystical-china": 25, "mountains-rivers": 28, "painted-pavilion": 12,
       "azure-cloud": 8, "sad-melody": 6, "forbidden-city": 6}

OFFICE = ["empty-mountain", "suno-story", "mystical-china", "echoes-empire"]
POOL = {  # map -> themes, best fit first
    "S_council": OFFICE, "S_xiaopei_office": OFFICE, "S_xuzhou_hall": OFFICE, "S_mansion": OFFICE,
    "S_ye_hall": OFFICE, "S_zhuo_office": OFFICE, "S_shouchun_hall": OFFICE,
    "S_road": ["suno-journey", "mountains-rivers", "suno-story"],
    "S_field_road": ["suno-journey", "mountains-rivers", "suno-story"],
    "S_zhuo": ["golden-bamboo", "quiet-water", "mountains-rivers"],
    "S_xindu": ["golden-bamboo", "quiet-water", "mountains-rivers"],
    "S_pingyuan": ["golden-bamboo", "quiet-water", "mountains-rivers"],
    "S_xuzhou_town": ["golden-bamboo", "quiet-water", "mountains-rivers"],
    "S_liu_house": ["emerald-peaks", "suno-story", "golden-bamboo"],
    "S_peach_grove": ["emerald-peaks", "suno-story", "golden-bamboo"],
    "S_tavern": ["quiet-water", "golden-bamboo", "painted-pavilion", "suno-story", "emerald-peaks"],
    "S_tool_shop": ["quiet-water", "golden-bamboo", "painted-pavilion", "suno-story", "emerald-peaks"],
    "S_weapon_shop": ["quiet-water", "golden-bamboo", "painted-pavilion", "suno-story", "emerald-peaks"],
}
KEEP = {"S_xiaopei", "S_road_town", "S_beihai", "S_luoyang_hall", "S_xudu", "S_luoyang"}  # map-bound moods that fit
STORY = ["suno-story", "mountains-rivers", "emerald-peaks", "suno-journey", "empty-mountain", "mystical-china"]
CAMP = ["mountains-rivers", "suno-journey", "golden-bamboo", "suno-story", "emerald-peaks"]
PLACE = ["golden-bamboo", "mountains-rivers", "quiet-water", "suno-story"]

STAGES = {
    "traditional": ["B01", "B03", "B04", "B09", "B13", "B22", "B23"],
    "dynasty": ["B05", "B07", "B10", "B12", "B15", "B17", "B25"],
    "empress-joy": ["B02", "B08", "B20", "B24", "B27R"],
    "suno-boss-battle": ["B06", "B16", "B27V"],
    "suno-last-stand": ["B11", "B14", "B18", "B19", "B21", "B25V", "B26", "B26V"],
}
STAGES = {sid: {"traditional": "chinese-traditional", "dynasty": "chinese-dynasty"}.get(t, t)
          for t, ids in STAGES.items() for sid in ids}


def load(p):
    with open(p, encoding="utf-8") as f:
        return json.load(f)


def chapter_of(p):
    return re.match(r"[a-z_]*?(\d+[a-z]*)", os.path.basename(p)).group(1)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--write", action="store_true")
    args = ap.parse_args()
    m = load(os.path.join(ROOT, "music", "music.json"))
    maps = m["Maps"]
    count = Counter()
    todo = []  # (kind, file, key, chapter, map, pool)

    for f in sorted(glob.glob(os.path.join(ROOT, "scenes", "ch*.json"))):
        ch = chapter_of(f)
        for k, s in load(f)["Scenes"].items():
            mp = s.get("Map")
            if s.get("Music"):
                count[s["Music"]] += 1
            elif mp in KEEP or (mp in maps and mp not in POOL):
                count[maps[mp]] += 1
            else:
                todo.append(("scene", f, k, ch, mp, POOL.get(mp, STORY)))
    for f in sorted(glob.glob(os.path.join(HERO, "explore*.json"))):
        ch = chapter_of(f)
        for k, a in load(f)["Areas"].items():
            mp = a["Map"]
            if a.get("Music"):
                count[a["Music"]] += 1
            elif mp in KEEP or (mp in maps and mp not in POOL):
                count[maps[mp]] += 1
            elif mp in POOL:
                todo.append(("explore", f, k, ch, mp, POOL[mp]))
            else:
                camp = "tent" in mp or "camp" in mp
                todo.append(("explore", f, k, ch, mp, CAMP if camp else PLACE))

    chosen, picks = {}, {}
    for kind, f, k, ch, mp, pool in todo:
        key = (ch, kind, mp)
        t = chosen.get(key)
        if t is None or count[t] >= CAP.get(t, CAP["default"]):
            ok = [x for x in pool if count[x] < CAP.get(x, CAP["default"])] or pool
            t = min(ok, key=lambda x: (count[x], pool.index(x)))
            chosen[key] = t
        count[t] += 1
        picks.setdefault(f, {})[k] = (kind, t)

    battle = Counter(STAGES.values())
    print("== 탐험·시나리오 예상 ==")
    for t, n in count.most_common():
        print(f"{n:4d}  {t}")
    print("== 전투 예상 ==")
    for t, n in battle.most_common():
        print(f"{n:4d}  {t}")
    if not args.write:
        return

    for f, ks in picks.items():
        text = open(f, encoding="utf-8").read()
        for k, (kind, t) in ks.items():
            if kind == "scene":
                pat = re.compile(r'(\n  "%s": \{\n(?:   "(?:Map|Time)": [^\n]*\n)+)' % re.escape(k))
                line = '   "Music": "%s",\n' % t
            else:
                pat = re.compile(r'(\n  "%s": \{\n   "Map": [^\n]*\n(?:   "Name": [^\n]*\n)?)' % re.escape(k))
                line = '   "Music": "%s",\n' % t
            text, n = pat.subn(lambda mo: mo.group(1) + line, text, count=1)
            assert n == 1, (f, k)
        with open(f, "w", encoding="utf-8") as fh:
            fh.write(text)
    mp = os.path.join(ROOT, "music", "music.json")
    text = open(mp, encoding="utf-8").read()
    st = ",\n".join('  "%s": "%s"' % (sid, STAGES[sid]) for sid in sorted(STAGES))
    text = re.sub(r'"Stages": \{.*?\n \}', '"Stages": {\n%s\n }' % st, text, flags=re.S)
    with open(mp, "w", encoding="utf-8") as fh:
        fh.write(text)


if __name__ == "__main__":
    main()
