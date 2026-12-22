"""Lays rain puddles and wet earth over the field before 양양's gate (S_xiangyang_wall): pools of a wet patch with one
to three puddles on it, spread evenly, none in the moat, on the bridge or over another.

python3 puddles.py OUT.json     # then, from ver5/: go run ./cmd/_mapfmt OUT.json
"""
import json
import math
import random
import sys
from pathlib import Path

MAP = Path(__file__).resolve().parents[3] / "assets/graphics/maps/S_xiangyang_wall.json"
FIELD = (-40, 62, -62, -15)     # u from, to, v from, to: what the camera sees north of the moat
APART = 7                       # cells between pools


def pools(ground: list[str], origin: list[int], rng: random.Random) -> list[list]:
    def dry(u: int, v: int) -> bool:
        return all(ground[v + dv - origin[1]][u + du - origin[0]] in ".d" for du in range(-3, 4) for dv in range(-3, 4))

    spots, out = [], []
    for _ in range(4000):
        u, v = rng.randint(*FIELD[:2]), rng.randint(*FIELD[2:])
        if not dry(u, v) or any(math.dist((u, v), p) < APART for p in spots):
            continue
        spots.append((u, v))
        out.append([f"wet_patch_{rng.randrange(4)}", u, v, 0, -8])
        for du, dv in rng.sample([(0, 0), (2, -1), (-1, 2), (-2, -1)], rng.randint(1, 3)):
            out.append([f"puddle_{rng.randrange(6)}", u + du, v + dv, 0, -8])
    return out


def main() -> None:
    doc = json.loads(MAP.read_text())
    doc["objects"] = [o for o in doc["objects"] if not o[0].startswith(("wet_patch", "puddle"))]
    laid = pools(doc["ground"], doc["origin"], random.Random(26))
    doc["objects"] += laid
    Path(sys.argv[1]).write_text(json.dumps(doc, ensure_ascii=False))
    print(len(laid), "laid")


if __name__ == "__main__":
    main()
