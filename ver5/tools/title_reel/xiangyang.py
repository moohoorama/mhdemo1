"""Export the 1.4x Xiangyang title composition to scene coordinates."""
import json
import math
from pathlib import Path
from random import Random

out = Path(__file__).resolve().parents[2] / "assets/graphics/title/xiangyang"
out.mkdir(exist_ok=True)
rng = Random(27)
cast, objects, flags = {}, [], []
ground, height = [], []
troops = []


def cell(x, y):
    return 24 + (y-425)/32 + (x-640)/64, 24 + (y-425)/32 - (x-640)/64


def prop(name, x, y):
    u, v = cell(x, y)
    a, b = round(2*u+.5), round(2*v+.5)
    objects.append([name, a, b, x-640-16*(a-b), y-425-8*(a+b-97)])


def bank(u):
    return 38 + round(1.6*math.sin(u*.19) + .65*math.cos(u*.42))


def soldier(x, y, sprite, side, role="", face=None):
    key = f"guard#{len(cast)}"
    cast[key] = dict(At=cell(x, y), Sprite=sprite, Faction=side,
                     Face=face or ("SE" if side == "wei" else "NW"), Hold=True)
    troops.append(dict(Name=key, X=x, Y=y, Role=role, Delay=rng.randrange(180)))


for v in range(-4, 100):
    row = levels = ""
    for u in range(-4, 100):
        wall = 58 <= u < 63 and v >= 37
        dirt = u in range(35, 38) or v in range(50, 54) or (u >= 64 and v >= 62) or math.sin(.4*u)+math.cos(.27*v)>1.65
        row += "Q" if wall else "~" if v < bank(u) else "d" if dirt else "."
        levels += "3" if wall else "0"
    ground.append(row)
    height.append(levels)

fence = 414
gates = (104, 300)
for x in range(-64, 433, 16):
    if min(abs(x-gate) for gate in gates) >= 27:
        prop("sfence_10", x, fence-x//2)

for x in [10, 56, 108, 169, 203, 556, 618, 659, 727, 1076, 1118, 1215, 1263]:
    prop("stree_broad_0", x, -29+x//2+rng.randint(-8, 14))
for x in range(0, 865, 49):
    prop("stree_bush_0", x, -32+x//2+rng.randint(-20, 9))

# Lines parallel to the wall have constant y + x/2.
for j, line in enumerate((334, 307, 280, 242, 211, 164, 138, 112)):
    cavalry = j in (3, 4)
    for i, x in enumerate(range(-46+j%2*13, line-13, 37 if cavalry else 27)):
        if i == 5 and j in (1, 2, 4):
            continue
        y = line - x//2 + rng.randint(-2, 2)
        if cavalry:
            soldier(x, y, "cavalry", "wei", "reserve")
        elif j >= 5:
            soldier(x, y, "archer", "wei", "bow")
        else:
            soldier(x, y, "guards" if not j else "heavy_infantry", "wei")
        if i in (4, 10) and j in (1, 5):
            flags.append([x-5, y, 0])

for gate in gates:
    y = fence - gate//2
    delay = 0 if gate == gates[0] else 120
    soldier(gate-10, y-5, "guards", "wei", "breach")
    troops[-1]["Delay"] = delay
    soldier(gate+10, y+5, "light_infantry", "shu", "hold")
    troops[-1]["Delay"] = delay
    soldier(gate-39, y-5, "guards", "wei", "support")
    soldier(gate-18, y+30, "light_infantry", "shu", "support")
    for lane in (-25, 0, 25):
        x = gate + lane
        soldier(x-49, fence-24-x//2, "guards", "wei", "support")

# Three defensive ranks face the relief army. Keep both breaches clear.
for j, line in enumerate((436, 463, 492)):
    for x in range(-26+j*12, line-12, 26):
        if x < line-470 or not j and min(abs(x-gate-11) for gate in gates) < 39:
            continue
        y = line - x//2
        soldier(x, y, ("light_infantry", "guards", "archer")[j], "shu",
                ("", "shield", "bow")[j])
        if j == 1 and x in (142, 350):
            flags.append([x, y, 1])

# Separate assault companies on either side of the gate road.
for j, line in enumerate((706, 679, 652, 625)):
    for x in range(60+(j%2)*13, line-12, 26):
        y = line - x//2
        if (x > 540 and line > 652) or y > 618:
            continue
        if abs(y-x//2-155) < 43 or 295 < x < 335:
            continue
        soldier(x, y, "archer" if j >= 2 else "guards", "shu",
                "siege" if j >= 2 else "shield", "SE")
        if j == 2 and x in (242, 398, 580):
            flags.append([x, y, 1])

for x in range(354, 878, 26):
    if abs(x-660) > 117 and min(abs(x-k) for k in (482,525,779))>22:
        soldier(x, 928-x//2, "archer", "wei", "wall", "NW")
prop("baimen_tower_v", 660, 598)

for x in range(-64, 84, 16):
    prop("sfence_05", x, 478+x//2)

ladders = []
for i, x in enumerate([482, 525, 779]):
    y = 735 - x//2
    ladders.append([x, y, 74*i])
    soldier(x+14, y+167, "guards", "wei", "repel", "NW")
    troops[-1]["Delay"] = 74*i
    soldier(x-34, y+125, "light_infantry", "shu", "climb", "SE")
    troops[-1]["Delay"] = 74*i

terrain = dict(id="S_xiangyang_day", name="양양 공방전", format=2, size=[48, 48],
               origin=[-4, -4], grass=dict(hue=-12, sat=.61, val=1),
               ground=ground, height=height, objects=objects)
shot = dict(Scene=dict(Map=terrain["id"], Time="", Cast=cast),
            Troops=troops, Flags=flags, Ladders=ladders, Marine="marine", Archer="archer",
            Fallen="light_infantry", LandSides=["wei", "shu"],
            Sides=["jing", "wu"], Pairs=2,
            Fleets=[[[618, 135], [861, 94], [383, 40], [538, 16]],
                    [[658, 115], [901, 74], [711, 42], [790, 220]]])
for name, data in [("map", terrain), ("shot", shot)]:
    (out/f"{name}.json").write_text(json.dumps(data, ensure_ascii=False, indent=1)+"\n")
