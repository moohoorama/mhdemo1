"""Generate the scene map and placement data for the Red Cliffs title preview."""
import json
import math
from pathlib import Path

OUT = Path(__file__).resolve().parents[2] / 'assets/graphics/title/redcliff'
PIERS = {28: 7, 43: 8, 56: 6, 73: 10}
objects = []
ground = []
height = []


def bank(u):
    return 44 + round(1.3 * math.sin(u * 0.24) + 0.9 * math.sin(u * 0.51))


def cell(x, y):
    """1280x850 composition, camera on (24,24), 64x32 cells."""
    return (24 + (y - 425) / 32 + (x - 640) / 64, 24 + (y - 425) / 32 - (x - 640) / 64)


def prop(name, x, y):
    u, v = cell(x, y)
    a, b = round(2 * u + 0.5), round(2 * v + 0.5)
    objects.append([name, a, b, x - 640 - 16 * (a - b), y - 425 - 8 * (a + b - 97)])


for v in range(-4, 100):
    row = levels = ''
    for u in range(-4, 100):
        water = v >= bank(u)
        road = any(p <= u <= p + 1 for p in PIERS) or v in (30, 31) and u > 24
        dry = math.sin(u * 0.45 + v * 0.17) + math.cos(v * 0.5 - u * 0.13) > 1.41
        ridge = (
            (u - 13) ** 2 / 56 + (v - 32) ** 2 / 17 < 1
            or (u - 48) ** 2 / 94 + (v - 11) ** 2 / 65 < 1
            or (u - 66) ** 2 / 44 + (v - 16) ** 2 / 65 < 1
        )
        row += '~' if water else 'd' if road or dry else '.'
        levels += '7' if ridge else '0'
    ground.append(row)
    height.append(levels)

for start, length in PIERS.items():
    for a in [start, start + 1]:
        for b in range(bank(a) - 1, bank(start) + length):
            objects.append(['sbridge_v', a, b, {'body': '#ffdcab'}])
    for a in [start, start + 1]:
        end = bank(start) + length
        for b in range(bank(a), end):
            objects.append(['bridge_rail_nw' if a == start else 'bridge_edge_se', a, b])
        objects.append(['bridge_edge_sw', a, end - 1])

for name, points in {
    'tent': [(309, 123), (446, 68), (754, 204), (1103, 110), (1124, 371), (1223, 409)],
    'tent_round': [(274, 96), (801, 235), (934, 66), (1167, 345)],
    'command_tent': [(885, 139)],
    'burnt_camp': [(471, 112), (685, 283), (1010, 307), (1212, 477)],
    'banner': [(392, 104), (657, 77), (950, 259), (1076, 379), (1217, 198)],
    'grain_cart': [(816, 136), (969, 330)],
    'grain_sack': [(785, 147), (801, 154), (941, 336), (342, 144), (1154, 378)],
    'fallen_flag': [(195, 68), (497, 150), (647, 315), (880, 282), (1159, 452), (1026, 172)],
    'broken_spear': [
        (216, 92),
        (248, 58),
        (380, 167),
        (440, 191),
        (486, 59),
        (546, 216),
        (593, 170),
        (722, 256),
        (743, 89),
        (841, 267),
        (867, 358),
        (928, 199),
        (1004, 422),
        (1060, 248),
        (1101, 467),
        (1173, 425),
        (1236, 261),
    ],
    'charred_0': [(322, 114), (370, 140), (703, 275), (1152, 377), (880, 176), (571, 265)],
    'charred_3': [(760, 213), (696, 300), (991, 301), (465, 146), (504, 92), (895, 362)],
    'rock_pile_0': [(148, 45), (987, 37), (1243, 161), (1272, 343)],
    'rock_pile_1': [(97, 34), (1108, 197), (881, 33), (555, 46)],
    'wreck_boat_half': [(192, 633), (775, 744)],
    'drift_planks': [
        (87, 437),
        (147, 609),
        (227, 643),
        (252, 680),
        (337, 367),
        (369, 590),
        (716, 754),
        (778, 709),
        (841, 768),
        (883, 770),
        (953, 542),
        (1150, 744),
    ],
}.items():
    for x, y in points:
        prop(name, x, y)

fires = []
for u, v, length in [(10, 14, 4), (17, 20, 4), (19, 10, 4), (26, 18, 5), (26, 12, 3), (33, 17, 3)]:
    for i in range(length):
        if i != 2:
            objects.append(['sfence_05', 2 * (u + i) + 1, 2 * v + 1])
        objects.append(['sfence_05', 2 * (u + i), 2 * v + 1])
        if i in (0, 1, length - 1):
            fires.append([u + i, v, 'F' if i < 2 else 'e'])

for x, y in [(193, 74), (612, 171), (780, 341), (1150, 418), (1092, 200), (864, 70)]:
    u, v = cell(x, y)
    fires.append([round(u), round(v), 'e'])

cast = {}
for i, (x, y, pose, d) in enumerate(
    [
        (237, 77, 1, 'NE'),
        (367, 146, 4, 'NW'),
        (473, 180, 1, 'SW'),
        (524, 86, 4, 'SE'),
        (554, 155, 4, 'SW'),
        (613, 133, 1, 'NW'),
        (717, 305, 1, 'SE'),
        (735, 247, 4, 'NE'),
        (761, 103, 1, 'SW'),
        (781, 272, 1, 'NW'),
        (828, 308, 4, 'SE'),
        (911, 206, 1, 'NE'),
        (861, 376, 4, 'NW'),
        (963, 425, 1, 'SE'),
        (991, 211, 4, 'NW'),
        (1087, 447, 4, 'SW'),
        (1038, 481, 1, 'SW'),
        (1199, 267, 1, 'SE'),
        (1241, 515, 4, 'NE'),
    ]
):
    cast[f'경보병#{i+1}'] = dict(At=cell(x, y), Face=d, Sprite=f'prone_{pose}', Faction='wei', Hold=True)

# Hull pivots, then the along-deck offsets of the fires.
fleet = [
    (146, 278, [15]),
    (289, 403, [34]),
    (100, 469, [-26, 16]),
    (421, 465, [-27]),
    (279, 566, []),
    (444, 570, [-36, 8]),
    (630, 529, [3, 38]),
    (852, 532, [-20, 37]),
    (63, 681, [10]),
    (369, 715, [31]),
    (471, 758, [-20]),
    (705, 662, [-32]),
    (889, 684, []),
    (1161, 702, [21]),
    (1012, 810, [-16]),
    (208, 812, []),
]
ships = [dict(At=cell(x, y), Fires=spots) for x, y, spots in fleet]
# One casualty on each selected deck, offset along the hull from its pivot.
for index, offset, pose, face in [
    (1, -22, 1, 'NE'),
    (3, 28, 4, 'SW'),
    (4, -6, 1, 'SW'),
    (11, 26, 1, 'NE'),
    (12, 12, 4, 'NW'),
]:
    ships[index]['Fallen'] = dict(Offset=offset, Sprite=f'prone_{pose}', Face=face, Faction='wei')
terrain = dict(
    id='S_redcliff_aftermath',
    name='적벽의 잿더미',
    format=2,
    size=[48, 48],
    origin=[-4, -4],
    grass=dict(hue=-19, sat=0.63, val=0.86),
    ground=ground,
    height=height,
    objects=objects,
)
scene = dict(
    Scene=dict(Map=terrain['id'], Time='dusk', Cast=cast),
    Fires=[dict(U=u, V=v, State=st) for u, v, st in fires],
    Ships=ships,
)
for name, data in [('map', terrain), ('shot', scene)]:
    (OUT / f'{name}.json').write_text(json.dumps(data, ensure_ascii=False, indent=1) + '\n')
