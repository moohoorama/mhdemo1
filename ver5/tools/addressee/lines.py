"""The spoken lines of the story (storyNN.json Nodes and Events) and of the battle events (stageNN.json), with a
stable key for each, and how to write a value back beside each line.

A story line's key is its node ID. A battle line's key is "<stage ID>#<event ID>#<n>": the n-th spoken line of that
event, counting through its actions in order (a say action's Lines, a cutscene's say steps).
"""
import glob
import json
import os

ROOT = os.path.join(os.path.dirname(__file__), "..", "..", "assets")
HERO = os.path.join(ROOT, "scenario", "hero")


def names():
    out = {}
    for f in ("characters.json", "characters_story.json"):
        for cid, c in json.load(open(os.path.join(ROOT, "data", f)))["Characters"].items():
            out[cid] = c.get("Name", cid)
    return out


def load(path):
    raw = open(path, encoding="utf-8").read()
    return raw, json.loads(raw)


def save(path, raw, doc):
    """Writes doc the way the file was written: one-space indent, Go's \\u003e escapes kept where it had them."""
    out = json.dumps(doc, ensure_ascii=False, indent=1)
    for ch, esc in ((">", "\\u003e"), ("<", "\\u003c"), ("&", "\\u0026")):
        if esc in raw:
            out = out.replace(ch, esc)
    if raw.endswith("\n"):
        out += "\n"
    open(path, "w", encoding="utf-8").write(out)


def story_files():
    return sorted(glob.glob(os.path.join(HERO, "story*.json")))


def stage_files():
    return sorted(glob.glob(os.path.join(HERO, "stage*.json")))


def story_lines(doc):
    """Yields (list name, place, node) for every say node; place is the last scene node's Place before it."""
    for part in ("Nodes", "Events"):
        place = ""
        for n in doc.get(part) or []:
            if n["Kind"] == "scene":
                place = n.get("Place", "")
            if n["Kind"] == "say":
                yield part, place, n


def stage_lines(doc):
    """Yields (key, event ID, speaker, line dict) for every spoken line of a stage's events."""
    for ev in doc.get("Events") or []:
        i = 0
        for act in ev.get("Do") or []:
            if act["Kind"] == "say":
                for ln in act.get("Lines") or []:
                    yield f"{doc['ID']}#{ev['ID']}#{i}", ev["ID"], ln.get("Actor", ""), ln
                    i += 1
            if act["Kind"] == "cutscene":
                for group in act.get("Steps") or []:
                    for st in group:
                        if st.get("Kind") == "say":
                            yield f"{doc['ID']}#{ev['ID']}#{i}", ev["ID"], st.get("Unit", ""), st
                            i += 1
