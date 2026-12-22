"""Audit a simulator trace independently of its score and the renderer."""

import json
import sys
from pathlib import Path

import numpy as np


def separation(path: np.ndarray, state: np.ndarray) -> float:
    """Minimum simultaneous distance, including the interiors of each pair of steps."""
    best = float("inf")
    for tick, (start, end) in enumerate(zip(path, path[1:])):
        live = state[tick] == 0
        a, b = start[live], end[live]
        i, j = np.triu_indices(len(a), 1)
        # Each actor can travel at most sqrt(2) grid cells per tick.
        near = (np.abs(a[i, 0] - a[j, 0]) <= 7) & (np.abs(a[i, 1] - a[j, 1]) <= 7)
        i, j = i[near], j[near]
        if not len(i):
            continue
        delta = a[i] - a[j]
        velocity = b[i] - b[j] - delta
        t = np.clip(-(delta * velocity).sum(1) / np.maximum(1e-10, (velocity**2).sum(1)), 0, 1)
        nearest = np.linalg.norm(delta + velocity * t[:, None], axis=1).min()
        assert nearest >= 4 - 1e-8, (tick, nearest)
        best = min(best, nearest)
    return best


def check(trace: dict) -> None:
    units = trace["units"]
    frame = np.asarray(trace["frames"])
    team = np.array([u["team"] for u in units])
    names = [u["name"] for u in units]
    assert sorted(filter(bool, names)) == sorted(["장비", "유비", "조운"])
    path, hp, state = frame[:, :, :2], frame[:, :, 3], frame[:, :, 4]
    assert np.max(np.abs(np.diff(path, axis=0))) <= 1
    x, y = path.transpose(2, 0, 1)
    assert not np.any((y > 108) & (y < 122) & ((x < 54) | (x > 76)))
    assert (x[state == 2] >= trace["exit"]).all()
    assert np.array_equal(hp == 0, state == 1)
    print("minimum spacing", separation(path, state))
    damage = np.zeros_like(hp)
    first = {}
    contact = {}
    for tick, actor, victim, amount in trace["hits"]:
        assert team[actor] != "folk"
        assert (team[actor] == "shu") != (team[victim] in ("shu", "folk"))
        assert state[tick - 1, actor] == 0 and hp[tick - 1, victim] > 0
        assert not np.ptp(path[tick - 2 : tick + 4, actor], axis=0).any()
        reach = 6.5 if units[actor]["horse"] else 5.9
        assert np.linalg.norm(path[tick, actor] - path[tick, victim]) <= reach
        damage[tick, victim] += amount
        for i in (actor, victim):
            if team[i] in ("cao", "cai"):
                contact.setdefault(team[i], tick)
            if names[i]:
                first.setdefault(names[i], tick)
    assert np.array_equal(hp, np.maximum(0, hp[0] - damage.cumsum(0)))
    assert contact["cao"] < contact["cai"]
    print("hero contact ticks", first)
    shu, folk = team == "shu", team == "folk"
    # Nobody of the column falls before the garrison is met, and the host loses few before.
    pre = state[contact["cai"] - 1] == 1
    fallen, escaped = state[-1] == 1, state[-1] == 2
    assert not (pre & folk).any()
    assert pre[shu].mean() <= 0.20
    assert 0.20 <= fallen[shu].mean() <= 0.50
    assert escaped[folk].mean() >= 0.80
    assert all(escaped[i] for i, name in enumerate(names) if name)
    opening(trace, team, path, frame[:, :, 2])
    bands(trace, team, path, state, frame[:, :, 2])
    cavalry(trace, team, path, state)
    assert trace["score"]["pass"]


def opening(trace: dict, team: np.ndarray, path: np.ndarray, face: np.ndarray) -> None:
    """The sketch's opening: the host before the moat with 조운 and 장비 at 유비's sides and
    the refugees behind; at the order the refugees move off north-east while the host
    backs away rank by rank, facing the wall, until the escort order."""
    units = trace["units"]
    group = np.array([u["group"] for u in units])
    hero = {u["name"]: i for i, u in enumerate(units) if u["name"]}
    shu, folk = team == "shu", team == "folk"

    def tick(seconds):
        return round(seconds / trace["dt"])

    x, y = path[0].T
    liu, zhao, zhang = hero["유비"], hero["조운"], hero["장비"]
    assert x[zhao] < x[liu] < x[zhang] and abs(y[zhao] - y[liu]) <= 2 and abs(y[zhang] - y[liu]) <= 2
    assert max(x[zhang] - x[liu], x[liu] - x[zhao]) <= 15
    assert y[folk].max() < y[shu].min(), "the refugees stand behind the host"
    layout = trace.get("layout", "return")
    before = path[: tick(trace["gate"]), folk]
    # On the bank the refugees huddle beside the bridge, but never in its mouth.
    near_gate = (np.abs(before[..., 0] - 65) < (12 if layout == "bank" else 25)) & (before[..., 1] > 90)
    assert not near_gate.any(), "a refugee waits at the gate"
    ranks = ["rear", "bows", "heroes", "second", "front"]
    heroes = np.isin(np.arange(len(units)), list(hero.values()))
    member = {g: heroes if g == "heroes" else group == g for g in ranks}
    order, escort = tick(trace["events"]["withdraw"]), tick(trace["advance"])
    for k in range(0, escort, 5):
        rows = [path[k, member[g], 1].mean() for g in ranks]
        assert rows == sorted(rows), (k, rows)
        assert np.allclose(face[k, shu], np.pi / 2, atol=1e-3), f"the host turned from the wall at {k}"
    back = {g: path[order, member[g], 1].mean() - path[escort, member[g], 1].mean() for g in ranks}
    assert all(d >= 20 for d in back.values()), back
    move = path[escort, folk].mean(0) - path[order, folk].mean(0)
    # How far right on screen each refugee goes beyond where it is at the order to run east.
    start, east = tick(trace["events"]["order"]), tick(trace["eastOrder"])
    across = 6 * (path[start:east, folk, 0] - path[start:east, folk, 1])
    beyond = across.max(0) - across[-1]
    if layout == "return":
        assert move[0] >= 20 and move[1] <= -30, move
    else:
        # They make way east of the host, out of its ranks' path (checked above).
        assert move[0] >= 15, move
    if layout == "flank":
        # Beside the host they stay: nobody goes right and comes back.
        assert np.percentile(beyond, 90) <= 60, np.percentile(beyond, 90)
    print("opening: 조운/유비/장비 at x", x[zhao], x[liu], x[zhang], "y", y[liu], "| ranks backed",
          {g: round(float(d), 1) for g, d in back.items()}, "| refugees moved", np.round(move, 1),
          f"| {layout}: {int((beyond > 60).sum())} refugees went right on screen and came back"
          f" (90th percentile {np.percentile(beyond, 90):.0f} px)")


def bands(trace: dict, team: np.ndarray, path: np.ndarray, state: np.ndarray, face: np.ndarray) -> None:
    """The host splits into the bands of 장비, 조운 and 유비; 장비 and 조운 charge north and
    north-west, 유비 west a little later and nearer the gate, and the refugees huddle behind
    his band. Once the garrison is out it goes for Liu Bei's men, cutting down refugees near
    them on the way, while his band runs at it; the riders he held fall on his back and on
    the others' left, and at the order everyone falls back east still fighting."""
    units, events = trace["units"], trace["events"]
    band = np.array([u["band"] for u in units])
    names = [u["name"] for u in units]
    hero = {"zhangfei": names.index("장비"), "zhaoyun": names.index("조운"), "liubei": names.index("유비")}
    members = {b: np.flatnonzero(band == b) for b in hero}

    def tick(seconds):
        return round(seconds / trace["dt"])

    def centre(b, t):
        m = members[b][state[t, members[b]] == 0]
        return path[t, m].mean(0)

    split = tick(trace["advance"])
    assert len({len(m) for m in members.values()}) == 1
    assert sum(map(len, members.values())) == (team == "shu").sum()
    for b, m in members.items():
        c = path[split, m].mean(0)
        nearest = min(hero, key=lambda k: np.linalg.norm(path[split, hero[k]] - c))
        assert nearest == b, f"{b} gathers round {nearest}"
    moved, heading = {}, {}
    for b in hero:
        start = tick(events["sortie_" + b])
        c = centre(b, start)
        moved[b] = next(t for t in range(start, len(path)) if np.linalg.norm(centre(b, t) - c) >= 6)
        heading[b] = centre(b, start + tick(5)) - c
    assert max(moved["zhangfei"], moved["zhaoyun"]) + tick(.5) <= moved["liubei"], moved
    (fx, fy), (zx, zy), (lx, ly) = heading["zhangfei"], heading["zhaoyun"], heading["liubei"]
    assert zx <= -10 and zy <= -5, f"조운 goes north-west: {heading['zhaoyun']}"
    assert lx <= -15 and abs(ly) < abs(lx), f"유비 goes west: {heading['liubei']}"
    turn, retreat = tick(events["intercept_liubei"]), tick(trace["retreat"])
    # 장비 goes north and meets the riders to the right of 조운 on screen, not far beyond him.
    rel = np.mean([centre("zhangfei", t) - centre("zhaoyun", t)
                   for t in range(tick(events["sortie_zhangfei"]) + tick(8), turn)], axis=0)
    across, down = 6 * (rel[0] - rel[1]), 3 * (rel[0] + rel[1])
    assert fy <= -10 and across > 0 and down <= across / 2 and np.linalg.norm(rel) <= 40, (fx, fy, rel)
    gate = np.array([65, 101])
    reach = {b: float(np.linalg.norm(centre(b, turn - 1) - gate)) for b in hero}
    assert min(reach, key=reach.get) == "liubei", reach

    hits = trace["hits"]
    met = min(t for t, a, b, _ in hits if {team[a], team[b]} == {"shu", "cai"})
    shu, cai, folk = team == "shu", team == "cai", team == "folk"
    blows = sum(1 for t, a, b, _ in hits if turn <= t < retreat and band[a] == "liubei" and team[b] == "cai")
    assert blows >= 5, f"유비's band struck the garrison {blows} times"

    def live(mask, t):
        return path[t, mask & (state[t] == 0)]

    # The refugees huddle behind 유비's band, near the gate, until the order to run.
    huddle = np.mean([np.linalg.norm(live(folk, t).mean(0) - centre("liubei", t))
                      for t in range(turn, retreat)])
    from_gate = np.linalg.norm(live(folk, retreat).mean(0) - gate)
    layout = trace.get("layout", "return")
    # Beside the host the refugees are off to the east, out of the garrison's way.
    if layout == "flank":
        assert from_gate <= 85, from_gate
    else:
        # On the bank they keep beside the bridge, a little further from 유비's band.
        assert huddle <= (50 if layout == "bank" else 40) and from_gate <= (50 if layout == "bank" else 45), (
            huddle, from_gate)
    # They come straight down from where the opening left them, never off east first. (The
    # other layouts are still making their way at the sortie; the opening checks those.)
    order = tick(trace["eastOrder"])
    detour = max(live(folk, t).mean(0)[0] for t in range(split, order)) - live(folk, split).mean(0)[0]
    assert layout != "return" or detour <= 3, f"the refugees went {detour:.0f} cells east before the order"
    # The garrison makes for Liu Bei's men, not for the refugees.
    aim = []
    for t in range(tick(events["out"]) + tick(1), retreat):
        for i in np.flatnonzero(cai & (state[t] == 0)):
            step = path[t, i] - path[t - tick(1), i]
            if np.linalg.norm(step) < 3:
                continue
            to = live(shu, t) - path[t, i]
            to = to[np.linalg.norm(to, axis=1).argmin()]
            aim.append(step @ to / np.linalg.norm(step) / max(1e-9, np.linalg.norm(to)))
    assert np.mean(aim) >= 0.3, f"the garrison heads for Liu Bei's men only {np.mean(aim):.2f}"
    # It cuts down refugees on the way, beside the men it is fighting.
    cut = [(t, a) for t, a, b, _ in hits if team[a] == "cai" and team[b] == "folk"]
    beside = [np.linalg.norm(live(shu, t) - path[t, a], axis=1).min() <= 20 for t, a in cut]
    early = sum(t < retreat for t, _ in cut)
    # Beside the host the refugees are too far off for the garrison to reach.
    # On the bank they huddle by the bridge, so the garrison meets some as it comes off it.
    if layout != "flank":
        assert early >= 1 and len(cut) >= 2 and np.mean(beside) >= (0.6 if layout == "bank" else 0.8), (
            early, len(cut), np.mean(beside))

    def back(t, a, b):
        return np.cos(face[t, b] - np.arctan2(*(path[t, a] - path[t, b])[::-1])) < 0

    def left(t, b):
        if band[b] not in ("zhangfei", "zhaoyun"):
            return False
        v = path[t, b] - centre(band[b], t)
        return v[1] > v[0]

    # The riders 유비 held fall on the left of 장비 and 조운 and on the back of his band.
    def exposed(t, a, b):
        return left(t, b) or (band[b] == "liubei" and back(t, a, b))

    rides = [(t, a, b) for t, a, b, _ in hits if team[a] == "cao" and team[b] == "shu"]
    before = sum(1 for t, a, b in rides if turn - tick(4) <= t < turn and exposed(t, a, b)) / 4
    after = sum(1 for t, a, b in rides if turn <= t < retreat and exposed(t, a, b))
    after /= (retreat - turn) * trace["dt"]
    rear = sum(1 for t, a, b in rides if turn <= t < retreat and band[b] == "liubei" and back(t, a, b))
    assert after > before and rear >= 4, (before, after, rear)

    # Zealots: a soldier with an enemy at hand keeps moving or striking.
    struck = {}
    for t, a, _, _ in hits:
        struck.setdefault(a, []).append(t)
    enemy = (team == "cao") | cai
    idle = total = 0
    for t in range(split + tick(1), retreat):
        alive = state[t] == 0
        foes = path[t, alive & enemy]
        if not len(foes):
            continue
        for i in np.flatnonzero(alive & (team == "shu")):
            if np.linalg.norm(foes - path[t, i], axis=1).min() > 10:
                continue
            total += 1
            still = not np.any(path[t, i] - path[t - tick(1), i])
            idle += still and not any(t - tick(2) <= s <= t for s in struck.get(i, []))
    assert idle / total <= 0.12, f"soldiers idle beside an enemy {idle / total:.1%}"

    later = retreat + tick(10)
    east = (live(shu, later).mean(0) - live(shu, retreat).mean(0))[0]
    fighting = sum(1 for t, a, _, _ in hits if retreat <= t < later and team[a] == "shu")
    assert east >= 30 and fighting >= 10, (east, fighting)

    # The refugees go at four fifths of a soldier's pace, and the host keeps behind their rear,
    # so it is held to their pace and loses men to the pursuit.
    def pace(mask, start):
        stop = start + tick(3)
        men = [i for i in np.flatnonzero(mask) if (state[start:stop + 1, i] == 0).all()]
        return np.percentile(np.linalg.norm(path[stop, men] - path[start, men], axis=1), 90) / 3

    # Soldiers at full stride are the ones running out at the sortie.
    slow = pace(folk, order + tick(1)) / pace(shu & (band != "liubei"), split + tick(.5))
    behind = []
    for t in range(retreat, min(len(path), retreat + tick(15))):
        people = np.sort(live(folk, t)[:, 0])
        if len(people) < 5:
            break
        behind.extend(live(shu, t)[:, 0] <= people[len(people) // 4] + 3)
    lost = sum(1 for i in np.flatnonzero(shu) if state[retreat, i] == 0 and state[-1, i] == 1)
    assert slow <= 0.85 and np.mean(behind) >= 0.9 and lost >= 3, (slow, np.mean(behind), lost)
    print("bands: moved out at", {b: t / 10 for b, t in moved.items()}, "| heading",
          {b: np.round(h).astype(int).tolist() for b, h in heading.items()}, "| from the gate",
          {b: round(d) for b, d in reach.items()})
    print(f"refugees {huddle:.0f} cells from 유비's band and {from_gate:.0f} from the gate; garrison met at"
          f" {met / 10}s, heading for Liu Bei's men {np.mean(aim):.2f}, struck refugees {len(cut)} times"
          f" ({early} before the order); 유비's band struck it {blows} times;"
          f" riders on the left flanks and 유비's back"
          f" {before:.2f}/s -> {after:.2f}/s ({rear} from behind); idle beside an enemy {idle / total:.1%};"
          f" withdrew {east:.0f} cells east in 10 s striking {fighting} times")
    print(f"장비 beside 조운 at {np.round(rel).astype(int).tolist()}; refugees went {detour:.0f} cells"
          f" east before the order and run at {slow:.0%} of a soldier's pace; the host kept behind"
          f" them {np.mean(behind):.0%} and lost {lost} men after the order to withdraw")


def cavalry(trace: dict, team: np.ndarray, path: np.ndarray, state: np.ndarray) -> None:
    """Every rider fights the host and keeps fighting until the pursuit is given up, and the
    host stays between the riders and the refugees until 유비's band turns on the garrison."""
    riders = np.flatnonzero(team == "cao")
    first = {}
    for tick, actor, victim, _ in trace["hits"]:
        assert not (team[actor] == "cao" and team[victim] == "folk"), "a rider struck a refugee"
        if team[actor] == "cao" and team[victim] == "shu":
            first.setdefault(actor, tick)
    assert set(first) == set(riders), f"riders that never fought: {set(riders) - set(first)}"
    shu, folk = team == "shu", team == "folk"
    near = idle = total = longest = 0
    screened = exposed = 0
    over = round(trace["chase"] / trace["dt"])
    turn = round(trace["events"]["intercept_liubei"] / trace["dt"])
    for r in riders:
        stand = 0
        for t in range(first[r], min(over, len(path))):
            if state[t, r] != 0 or not (state[t, shu] == 0).any():
                break
            foes = path[t, (state[t] == 0) & shu]
            d = np.linalg.norm(foes - path[t, r], axis=1).min()
            total += 1
            near += d <= 8
            still = not np.any(path[t, r] - path[t - 5, r])
            stand = stand + 1 if d > 8 and still else 0
            idle += stand > 0
            longest = max(longest, stand)
            refugees = path[t, (state[t] == 0) & folk]
            if t >= turn or not len(refugees):
                continue
            k = np.linalg.norm(refugees - path[t, r], axis=1).argmin()
            if np.linalg.norm(refugees[k] - path[t, r]) > 40:
                continue
            exposed += 1
            a, b = path[t, r], refugees[k]
            v = b - a
            s = np.clip(((foes - a) @ v) / max(1e-9, v @ v), 0, 1)
            screened += (np.linalg.norm(a + s[:, None] * v - foes, axis=1) <= 4.5).any()
    print(f"riders within 8 cells of the host {near / total:.0%}, standing idle {idle / total:.1%}"
          f" (longest {longest / 10:.1f}s), host between rider and refugee {screened / max(1, exposed):.1%}")
    # In the melee a rider may wait behind the press a while before it finds a way in.
    assert near / total >= 0.65 and idle / total <= 0.05 and longest <= 40
    # Riders kept away from the column never put it at risk.
    assert not exposed or screened / exposed >= 0.93


def check_animation(replay, trace: dict) -> None:
    """Verify world-space contacts before subtracting the camera pan."""
    from render import PROJ, FPS

    ticks = round(FPS * trace["dt"])
    path = replay.pos[::ticks] @ np.linalg.inv(PROJ)
    visible = replay.status[::ticks].copy()
    visible[visible == 3] = 0
    print("rendered spacing", separation(path, visible))
    for _, feet in replay.gaits:
        planted = feet[:, :, 4] < 1e-8
        both = planted[1:] & planted[:-1]
        drift = np.diff(feet[:, :, 2:4], axis=0)[both]
        assert np.allclose(drift, 0)
    for frame, attacker, _, _ in replay.hits:
        hold = slice(frame - 2 * ticks, frame + 3 * ticks + 1)
        assert np.allclose(np.ptp(replay.pos[hold, attacker], axis=0), 0)
        feet = replay.gaits[attacker][1][hold, :, 2:]
        assert np.allclose(np.ptp(feet, axis=0), 0)
    print("verified planted feet and stationary attacks", len(replay.hits))


if __name__ == "__main__":
    check(json.loads(Path(sys.argv[1]).read_text()))
