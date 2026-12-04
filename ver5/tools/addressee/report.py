"""Builds the review page of the listener check: story-findings.tsv (TestSceneListeners' report) and
battle-findings.tsv (cmd/_balance -listen) of a result folder, with the guesses, into report.html there.

    python3 tools/addressee/report.py <result folder>
"""
import collections
import html
import os
import sys

import lines as L

out = sys.argv[1]
name = L.names()
guess = {}
for row in open(os.path.join(os.path.dirname(__file__), "guesses.tsv"), encoding="utf-8"):
    f = (row.rstrip("\n").split("\t") + ["", "", ""])[:4]
    guess[f[0]] = f

KIND = {
    "speaker-off": ("화자가 무대에 없음", "bad", "말하는 사람이 장면에 서 있지 않다. 무대 밖 목소리면 Mute에 넣고, 엑스트라가 말하는 것이면 배역 이름을 화자와 맞춘다."),
    "listener-off": ("듣는 이가 무대에 없음", "bad", "아직 들어오지 않았거나 이미 나간 사람에게 하는 말이다."),
    "speaker-back": ("화자가 듣는 이에게 등을 돌림", "bad", "이 노드의 비트가 방향을 정해 두어 저절로 돌아보지 못한 경우다."),
    "walk-away": ("멀어지며 말함", "bad", "대사 직전 비트가 화자를 듣는 이에게서 멀어지게 했다."),
    "listener-back": ("듣는 이가 화자에게 등을 돌림", "warn", "듣는 이가 Hold이거나 비트로 방향이 고정됐다. 외면하는 연출이면 그대로 둔다."),
    "far": ("8칸 넘게 떨어져 말함", "warn", "성 위아래로 외치는 장면, 달려오는 전령이면 그대로 둔다."),
    "speaker-side": ("화자가 듣는 이를 비껴 봄", "note", "90도 비껴 서 있다. 나란히 서서 같은 곳을 보는 장면이면 정상이다."),
    "unchecked": ("확인 못 함", "note", "조건부 배역이거나 탐험 무대의 사람이라 시험에서는 세워 보지 못했다."),
}
ORDER = list(KIND)


def who(ids):
    return "·".join({"all": "모두", "foe": "적", "self": "혼잣말"}.get(i, name.get(i, i)) for i in ids.split("·")) if ids else ""


def esc(s):
    return html.escape(s)


def table(rows, battle):
    by = collections.defaultdict(list)
    for r in rows:
        by[r[0]].append(r)
    parts = []
    for k in ORDER:
        if k not in by:
            continue
        label, sev, hint = KIND[k]
        parts.append(f'<details {"open" if sev == "bad" else ""}><summary><span class="pill {sev}">{label}</span> <b>{len(by[k])}</b>건 <span class="hint">{hint}</span></summary>')
        parts.append('<div class="scroll"><table><thead><tr><th>장면</th><th>줄</th><th>화자 → 듣는 이</th><th>위치·방향</th><th>대사</th></tr></thead><tbody>')
        for r in by[k]:
            if battle:
                _, stage, sp, to, where, text = (r + [""] * 6)[:6]
                scene, node = stage, ""
                for n, v in name.items():
                    pass
                sp, to = who(sp), who(to)
            else:
                _, scene, node, sp, to, where, text = (r + [""] * 7)[:7]
                to = who(to) if to and to.isascii() else to
            g = guess.get(node, ["", "", "", ""])
            low = ' <span class="low">추측 확신 낮음</span>' if g[2] == "하" else ""
            parts.append(f"<tr><td>{esc(scene)}</td><td class='mono'>{esc(node)}</td><td>{esc(sp)} → {esc(to)}{low}</td><td class='mono'>{esc(where)}</td><td>{esc(text)}</td></tr>")
        parts.append("</tbody></table></div></details>")
    return "\n".join(parts)


def read(fn):
    p = os.path.join(out, fn)
    return [ln.rstrip("\n").split("\t") for ln in open(p, encoding="utf-8") if ln.strip()] if os.path.exists(p) else []


story, battle = read("story-findings.tsv"), read("battle-findings.tsv")
conf = collections.Counter(g[2] for g in guess.values())
body = open(os.path.join(os.path.dirname(__file__), "report_head.html"), encoding="utf-8").read()
body = body.replace("{{TOTAL}}", str(len(guess))).replace("{{LOW}}", str(conf["하"]))
body = body.replace("{{STORY_N}}", str(len(story))).replace("{{BATTLE_N}}", str(len(battle)))
body = body.replace("{{STORY}}", table(story, False)).replace("{{BATTLE}}", table(battle, True))
open(os.path.join(out, "report.html"), "w", encoding="utf-8").write(body)
print(len(story), len(battle))
