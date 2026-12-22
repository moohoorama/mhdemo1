"""Write scenario.txt.

The opening copies the approved plan sketch (../xiangyang_plan/sim.js): the host in three
ranks before the moat with 조운 and 장비 at 유비's sides, the refugees behind it, the volley,
장비's step toward the gate and, at 유비's order, the refugees moving off north-east while
the host backs away rank by rank facing the wall. From the sortie on, the rules take over:
the host splits into the bands of 장비, 조운 and 유비 (each soldier following the hero he
stands nearest), 장비 and 조운 charge north and north-west, 유비 follows west a little later
and turns on the gate garrison once it is out. Every value the simulator reads stays in the
scenario file; this script only lays the rows out.

python3 gen.py [--out scenario.txt] [--gate 19] ...
"""

import argparse
import math
import random
from pathlib import Path

# The sketch's pixels to grid cells: the gate (x 600) and the moat's near bank (y 657).
SCALE, GATE, BANK = 4, (600, 65), (657, 108)
# Scene seconds of the sketch minus OPENING are simulator seconds.
OPENING = 2.5


def cell(x, y):
    return (round(GATE[1] + (x - GATE[0]) / SCALE), round(BANK[1] + (y - BANK[0]) / SCALE))


def cost(a, b):
    return (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2


def assign(slots, pool):
    """Pick a start for every slot, minimising the summed squared walk (greedy + swaps)."""
    free = list(pool)
    chosen = []
    for s in slots:
        p = min(free, key=lambda p: cost(s, p))
        free.remove(p)
        chosen.append(p)
    improved = True
    while improved:
        improved = False
        for i in range(len(slots)):
            for j in range(i + 1, len(slots)):
                a, b = chosen[i], chosen[j]
                if cost(slots[i], b) + cost(slots[j], a) < cost(slots[i], a) + cost(slots[j], b):
                    chosen[i], chosen[j] = b, a
                    improved = True
            for k, p in enumerate(free):
                if cost(slots[i], p) < cost(slots[i], chosen[i]):
                    chosen[i], free[k] = p, chosen[i]
                    improved = True
    return chosen


def bands(soldiers, heroes):
    """Each hero takes an equal share of the soldiers, those standing nearest him."""
    quota = len(soldiers) // len(heroes)
    slots = [k for k in range(len(heroes)) for _ in range(quota)]
    slots += list(range(len(soldiers) - len(slots)))
    chosen = assign([heroes[k] for k in slots], soldiers)
    return {p: k for k, p in zip(slots, chosen, strict=True)}


def host():
    """The sketch's deployment: group -> starting cells, from sim.js."""
    return {
        "front": [cell(470 + 20 * k, 622) for k in range(14)],
        "second": [cell(480 + 20 * k, 602) for k in range(13)],
        "rear": [cell(500 + 20 * k, 518) for k in range(11)],
        "bows": [cell(x, 543) for x in (548, 574, 626, 652)],
    }


def ease(s):
    s = min(max(s, 0.0), 1.0)
    return 2 * s * s if s < .5 else 1 - (2 - 2 * s) ** 2 / 2


def routes(layout, starts, beats, t0, pace):
    """Each refugee's way out of the host's path, as (seconds, x, y) stops, and its place.

    The host's rear rank (x 40-90) backs north through the refugees. Whoever can get east of
    it before it reaches him runs straight for the east side of the host; the rest first slip
    north of it, on lanes by row, and go round the host's back. `bank` takes everyone down
    the host's east side onto the bank east of the gate, `flank` leaves them beside the host.
    """
    def rear(t):
        return 73 + sum(b[4] * ease((t - b[1]) / b[2]) for b in beats if "rear" in b[0].split(","))

    def reached(y):
        return next(t0 + k / 10 for k in range(200) if rear(t0 + k / 10) <= y + 6)

    if layout == "bank":
        slots = [(79 + 5 * c + (2 if r % 2 else 0), 79 + 5 * r) for r in range(5) for c in range(9)]
    else:
        slots = [(102 + 5 * c + (2 if r % 2 else 0), 36 + 5 * r) for r in range(6) for c in range(8)]
    rows = [k // 11 for k in range(len(starts))]
    direct = [k for k, (x, y) in enumerate(starts) if 95 - x <= pace * (reached(y) - t0) - 2]
    over = [k for k in range(len(starts)) if k not in direct]
    lane = {r: 22 + 4 * r for r in range(4)}
    if layout == "bank":
        # Those going straight take the places nearest the gate; the long way round, the rest.
        slots.sort()
        turn = {k: 104 + round((starts[k][0] - 56) / 4) for k in direct}
        turn.update({k: 103 + 4 * (3 - rows[k]) for k in over})
        entry = {k: (turn[k], 76) for k in turn}
    else:
        # Beside the host the near rows fill first; those from round its back come in above.
        slots.sort(key=lambda p: -p[1])
        entry = {k: (max(starts[k][0], 97), starts[k][1]) for k in direct}
        entry.update({k: (100 + 12 * (3 - rows[k]), lane[rows[k]]) for k in over})
    place = {}
    for group, pool in [(direct, slots[:len(direct)]), (over, slots[len(direct):])]:
        place.update(zip(group, assign([entry[k] for k in group], pool), strict=True))
    out = []
    for k, (x, y) in enumerate(starts):
        sx, sy = place[k]
        if layout == "bank":
            way = ([(turn[k], y)] if k in direct else [(x, lane[rows[k]]), (turn[k], lane[rows[k]])])
            way += [(turn[k], 76)]
        else:
            # The last leg runs south-east, straight down the screen, so nobody is seen going
            # right and coming back.
            if k in direct:
                way = [(max(x, min(97, sx - max(0, sy - y))), y)]
            else:
                way = [(x, lane[rows[k]]), (sx - (sy - lane[rows[k]]), lane[rows[k]])]
        stops, at, here = [(t0 + (k * 7 % 5) * .1, x, y)], t0 + (k * 7 % 5) * .1, (x, y)
        for p in way + [(sx, sy)]:
            at += math.dist(here, p) / pace
            if layout == "bank" and p == (sx, sy) and k in direct:
                # Into the places by the gate only once the host's front has gone by.
                stops.append((max(at - math.dist(here, p) / pace, 13.8), *here))
                at = stops[-1][0] + math.dist(here, p) / pace
            stops.append((at, *p))
            here = p
        out.append((stops, (sx, sy)))
    return out


def folk_cluster(rng):
    """44 refugees over the sketch's crowd behind the host (x 450-770, y 410-488)."""
    (x0, y0), (x1, y1) = cell(452, 412), cell(768, 486)
    out = []
    for r in range(4):
        for c in range(11):
            x = x0 + (x1 - x0) * c / 10 + (1.5 if r % 2 else -1.5) + rng.uniform(-.6, .6)
            y = y0 + (y1 - y0) * r / 3 + rng.uniform(-.8, .8)
            out.append((round(x), round(y)))
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, default=Path(__file__).with_name("scenario.txt"))
    parser.add_argument("--seed", type=int, default=7)
    parser.add_argument("--sortie", type=float, default=18.2 - OPENING,
                        help="장비 and 조운 charge out; the opening's script ends")
    parser.add_argument("--later", type=float, default=1.0, help="how much later 유비's band goes")
    parser.add_argument("--react", type=float, default=2.5,
                        help="how long after the gate opens 유비's band turns on the garrison")
    parser.add_argument("--cavalry", type=float, default=15.8 - OPENING)
    parser.add_argument("--gate", type=float, default=23)
    parser.add_argument("--east", type=float, default=32.5)
    parser.add_argument("--retreat", type=float, default=34.5)
    parser.add_argument("--end", type=float, default=100)
    parser.add_argument("--chase", type=float, default=12,
                        help="how long after the order to withdraw the riders keep up the pursuit")
    parser.add_argument("--zhangfei", type=int, nargs=2, default=(36, 8),
                        help="장비's goal, to the right of 조운 on screen (north of him)")
    parser.add_argument("--zhaoyun", type=int, nargs=2, default=(26, 34), help="조운's goal (north-west)")
    parser.add_argument("--liubei", type=int, nargs=2, default=(38, 72), help="유비's goal (west)")
    parser.add_argument("--acquire", type=float, default=24)
    parser.add_argument("--leash", type=float, default=18)
    parser.add_argument("--camp", type=int, nargs=2, default=(48, 62),
                        help="north-west corner of the refugees' places behind 유비's band")
    parser.add_argument("--descend", type=float, default=17,
                        help="when the refugees come down from the north-east, once 장비's band has passed")
    parser.add_argument("--middle", type=float, default=72, help="centre y of the first wave")
    parser.add_argument("--flank", type=float, default=0, help="centre y of the second wave")
    parser.add_argument("--charge", type=int, default=45,
                        help="how far east the first wave rides, each rider straight along his lane")
    parser.add_argument("--swing", type=int, nargs=2, default=(46, 4),
                        help="where the second wave rides: round the north at 장비")
    parser.add_argument("--spread", type=float, default=5.5)
    parser.add_argument("--wave", type=float, default=1, help="how much later the second wave comes")
    parser.add_argument("--south", type=float, default=2.0,
                        help="how much later the first wave's southern lanes come, to meet 유비")
    parser.add_argument("--approach", type=int, default=10, help="extra cells the riders start west")
    parser.add_argument("--hunt", type=float, nargs=2,
                        help="how close a refugee must come for the garrison to turn aside for him, and"
                        " how far from its gate the garrison goes after anyone (8 60; 14 60 for the"
                        " bank, whose refugees huddle beside the bridge rather than in the garrison's way)")
    parser.add_argument("--layout", choices=["return", "bank", "flank"], default="return",
                        help="where the refugees make way for the host: off north-east and back down"
                        " behind 유비's band (return), round it onto the bank east of the gate (bank) or"
                        " beside it, where they stay (flank)")
    parser.add_argument("--pace", type=float, default=8,
                        help="cells a second the refugees run while making way (bank, flank)")
    parser.add_argument("--bridge", type=int, nargs=2, default=(54, 76),
                        help="west and east edge of the bridge (61 69 is the game map's, two men abreast)")
    parser.add_argument("--flee", type=float, default=10,
                        help="how close an enemy comes before a refugee runs")
    parser.add_argument("--combat", nargs="*", default=[
        "shu 4 76 12", "cao 6 50 18", "cai 4 30 12", "folk 2 0 10", "hero 80 75 8"])
    args = parser.parse_args()
    args.hunt = args.hunt or ((14, 60) if args.layout == "bank" else (8, 60))
    rng = random.Random(args.seed)

    start = host()
    groups = [g for g, cells in start.items() for _ in cells]
    starts = [p for cells in start.values() for p in cells]

    def t(scene):
        return round(scene - OPENING, 2)

    # (groups, start, duration, dx, dy, jitter x, jitter y, start jitter, facing), from sim.js.
    beats = [("folk", t(5.3), .8, 0, -14.5 / SCALE, 6 / SCALE, 7.5 / SCALE, 1.2, "wall")]
    beats += [("zhangfei", t(8.5), .6, 0, 15 / SCALE, 0, 0, 0, "wall"),
              ("zhangfei", t(9.6), .6, 0, -15 / SCALE, 0, 0, 0, "wall")]
    if args.layout == "return":
        beats.append(("folk", t(12), 4.2, 150 / SCALE, -182.5 / SCALE, 30 / SCALE, 17.5 / SCALE, .8, "move"))
    for g, at, d in [("rear", 12.3, 135), ("bows", 12.5, 127), ("liubei,zhangfei,zhaoyun", 12.7, 112),
                     ("second", 12.9, 112), ("front", 13.1, 108)]:
        d /= SCALE
        beats.append((g, t(at), 1.3, 0, -.45 * d, 2.5 / SCALE, 0, .5, "wall"))
        beats.append((g, t(at + 1.8), 1.55, 0, -.55 * d, 3 / SCALE, 0, .5, "wall"))

    def shift(group, p):
        """Where the opening leaves someone of the group, before any jitter."""
        moves = [b for b in beats if group in b[0].split(",")]
        return (p[0] + sum(b[3] for b in moves), p[1] + sum(b[4] for b in moves))

    heroes = [("조운", "zhaoyun", (555, 572), args.zhaoyun, args.sortie),
              ("장비", "zhangfei", (645, 572), args.zhangfei, args.sortie),
              ("유비", "liubei", (600, 570), args.liubei, args.sortie + args.later)]
    leaders = [shift(g, cell(*p)) for _, g, p, _, _ in heroes]
    after = [shift(g, p) for g, p in zip(groups, starts, strict=True)]
    follow = bands(after, leaders)
    # Between fights a soldier keeps the place beside his hero he had when the bands split.
    offsets = [tuple(round(a - b) for a, b in zip(p, leaders[follow[p]], strict=True)) for p in after]
    for k in range(len(heroes)):
        mine = [o for p, o in zip(after, offsets, strict=True) if follow[p] == k] + [(0, 0)]
        gap = min(math.dist(a, b) for i, a in enumerate(mine) for b in mine[i + 1:])
        assert gap >= 4, f"{heroes[k][0]}'s band gathers too tight: {gap:.2f}"

    folk_start = folk_cluster(rng)
    if args.layout == "return":
        # From where the opening leaves them the refugees come straight down behind 유비's band.
        cx, cy = args.camp
        folk_slots = [(cx + 5 * col + (2 if r % 2 else 0), cy + 5 * r) for r in range(6) for col in range(8)]
        folk_slots = assign([shift("folk", p) for p in folk_start], folk_slots)
        folk_paths = [None] * len(folk_start)
    else:
        # They run at 유비's order, from where the start of the volley left them.
        ways = routes(args.layout, [shift("folk", p) for p in folk_start], beats, t(10.0), args.pace)
        folk_paths = [w for w, _ in ways]
        folk_slots = [p for _, p in ways]

    events = [("volley", t(5.0)), ("step", t(8.4)), ("order", t(10.0)), ("withdraw", t(12.0)),
              # The refugees are on their way down behind 유비's band.
              ("huddle", args.descend + 3.5)]

    rows = [
        f"timing {args.sortie:g} {args.cavalry:g} {args.gate:g} {args.east:g} {args.retreat:g} {args.end:g}",
        "# timing in seconds: sortie, cavalry, gate, east order, withdraw, duration",
        "# combat side|hero hp block% cooldownTicks",
        *[f"combat {line}" for line in args.combat],
        "# melee acquire leash: a fighter takes on enemies within `acquire` cells of himself, a",
        "# soldier only those within `leash` cells of his hero.",
        f"melee {args.acquire:g} {args.leash:g}",
        "# chase seconds: the riders give up the pursuit that long after the order to withdraw.",
        f"chase {args.chase:g}",
        "# hunt cells range: the gate garrison goes for Liu Bei's men within `range` of its gate and",
        "# turns aside only for a refugee `cells` close.",
        f"hunt {args.hunt[0]:g} {args.hunt[1]:g}",
        *([
            "# bridge west east: the x range of the bridge over the moat.",
            f"bridge {args.bridge[0]} {args.bridge[1]}",
        ] if tuple(args.bridge) != (54, 76) else []),
        "# flee cells: a refugee runs from an enemy this close.",
        f"flee {args.flee:g}",
        "# event name seconds: moments the replay shows (the volley, 장비's step, 유비's order).",
        *[f"event {name} {at:g}" for name, at in events],
        *([
            "# release group seconds: the group leaves the script then instead of at the sortie",
            "# (the refugees come down behind 유비's band once 장비's has gone by).",
            f"release folk {args.descend:g}",
        ] if args.layout == "return" else [
            "# layout name: where the refugees make way for the host; each refugee's `path` row",
            "# (seconds x y ...) lists the stops it runs through until its place.",
            f"layout {args.layout}",
        ]),
        "# beat groups start duration dx dy jitterX jitterY startJitter wall|move",
        "# moves every unit of the groups by (dx, dy) with an ease in and out until the sortie;",
        "# each unit adds its own jitter, and `wall` keeps it facing the gate.",
        *[f"beat {g} {at:g} {d:g} {dx:.2f} {dy:.2f} {jx:.2f} {jy:.2f} {jt:g} {face}"
          for g, at, d, dx, dy, jx, jy, jt, face in beats],
        "# band name seconds goalX goalY [intercept seconds]: the band's hero charges toward the",
        "# goal at that time with his soldiers and fights near it; an intercepting band turns on",
        "# the garrison that long after the gate opens.",
        *[f"band {g} {at:g} {x} {y}" + (f" intercept {args.react:g}" if g == "liubei" else "")
          for _, g, _, (x, y), at in heroes],
        "# formation X Y sets the anchor for the following rows' places.",
        "# side startX startY offsetX offsetY delay group band [name]",
        "# (a soldier's offset is his place beside his band's hero)",
        "",
    ]
    for name, group, p, _, _ in heroes:
        sx, sy = cell(*p)
        rows.append(f"shu {sx} {sy} 0 0 0 {group} {group} {name}")
    for k, (p, (sx, sy), g) in enumerate(zip(after, starts, groups, strict=True)):
        ox, oy = offsets[k]
        rows.append(f"shu {sx} {sy} {ox} {oy} {k % 5 * .1:.1f} {g} {heroes[follow[p]][1]}")
    rows.append("")
    rows.append("formation 0 0")
    for k, ((sx, sy), (x, y), way) in enumerate(zip(folk_start, folk_slots, folk_paths, strict=True)):
        rows.append(f"folk {sx} {sy} {x} {y} {(k * 7 % 13) * .1:.1f} folk -")
        if way:
            rows.append("path " + " ".join(f"{at:.1f} {round(px)} {round(py)}" for at, px, py in way))
    rows.append("")
    # Two waves, each two ranks of eight riders. A rider's place is where he rides until he
    # meets someone: the first wave at the host from the west (its southern lanes a little
    # later, when 유비's band is out), the second round the north.
    for k in range(32):
        wave, rest = divmod(k, 16)
        rank, j = divmod(rest, 8)
        y = round((args.flank if wave else args.middle) + (j - 3.5) * args.spread) + 2 * rank
        gx, gy = (args.swing[0], args.swing[1] + round((j - 3.5) * 4)) if wave else (args.charge, y)
        delay = (args.wave if wave else args.south * (j >= 4)) + rank * .3 + (j * 5 % 7) * .1
        rows.append(f"cao {-8 - args.approach - 7 * rank - 16 * wave} {y} {gx} {gy} {delay:.1f} - -")
    rows.append("")
    rows.append("formation 200 80")
    for k in range(20):
        r, j = divmod(k, 5)
        rows.append(f"cai {55 + 5 * j} {123 + 6 * r} 0 {-10 + 5 * j} {(k * 3 % 5) * .1:.1f} - -")
    args.out.write_text("\n".join(rows) + "\n")


if __name__ == "__main__":
    main()
