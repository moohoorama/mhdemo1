#!/usr/bin/env python3
"""Generate the c34v-altar Hanzhong King coronation long-take scene in ver5/assets/scenes/ch34v.json.

  python3 ver5/tools/scene_maps/hanzhong_altar_scene.py

Every actor stands on an integer open game cell (verified against scenemap.Footing via cmd/_reelgrid so no actor
ever overlaps a prop footprint or closed tile), with Liu Bei walking from (16, 48) all the way up the 4-tier
concentric stone altar to (16, 5) in one continuous Follow-camera long take while civil and unarmed silver-armored
military officials bow in waves as he passes.
"""
import json
import subprocess
from pathlib import Path

VER5 = Path(__file__).resolve().parents[2]
CH34V = VER5 / 'assets/scenes/ch34v.json'
MAP_ID = 'S_hanzhong_altar'

# Query exact walkable/open cells from the engine itself!
out = subprocess.check_output(
    ['go', 'run', './cmd/_reelgrid', MAP_ID],
    cwd=VER5,
    env={'PATH': '/usr/local/bin:/usr/bin:/bin:/opt/homebrew/bin', 'CGO_ENABLED': '0',
         'HOME': str(Path.home()), 'GOPATH': str(Path.home() / 'go')},
    text=True,
)
grid_info = json.loads(out)[MAP_ID]
u0_grid, v0_grid = grid_info['U0'], grid_info['V0']
footing_rows = grid_info['Rows']


def is_open(u, v):
    x, y = u - u0_grid, v - v0_grid
    if 0 <= y < len(footing_rows) and 0 <= x < len(footing_rows[0]):
        return footing_rows[y][x] in ('.', ':')
    return False


cast = {}
occupied = set()


def place(key, u, v, face, sprite=None, faction='shu', hold=True, pose=None):
    assert isinstance(u, int) and isinstance(v, int), f'non-int {(key, u, v)}'
    if (u, v) in occupied or not is_open(u, v):
        return False
    occupied.add((u, v))
    entry = {'At': [u, v], 'Face': face}
    if faction:
        entry['Faction'] = faction
    if sprite:
        entry['Sprite'] = sprite
    if hold:
        entry['Hold'] = True
    if pose:
        entry['Pose'] = pose
    cast[key] = entry
    return True


# 1. Liu Bei — Hanzhong King in full imperial trailing robe, starting mid-procession at (16, 32) (~6s mark)
# so the scene fades in gradually while he is already walking!
START_V = 32
assert place('유비', 16, START_V, 'NE', sprite='liubei_king_noncombat', faction='shu', hold=False)

# 2. Tier 4 Grand Summit (lift 32, v=3..7) — Core Six Inner Council flanking Liu Bei
# Note: keep central spine u=16 clear for Liu Bei's arrival at (16, 5)
assert place('제갈량', 14, 5, 'SW', faction='shu', hold=True)
assert place('방통', 14, 6, 'SW', faction='shu', hold=True)
assert place('법정', 13, 5, 'SW', faction='shu', hold=True)
assert place('장비', 18, 5, 'SW', faction='shu', hold=True)
assert place('조운', 18, 6, 'SW', faction='shu', hold=True)
assert place('황충', 19, 5, 'SW', faction='shu', hold=True)

# 3. Tier 3 Upper Terrace (lift 24, v=8..9 & flanks) — Civil Advisors + Unarmed Silver-Armor Generals
place('미축', 13, 8, 'SE', faction='shu', hold=True)
place('간옹', 12, 9, 'SE', faction='shu', hold=True)
place('손건', 11, 8, 'SE', faction='shu', hold=True)
place('유파', 11, 7, 'SE', faction='shu', hold=True)
place('마초', 19, 8, 'NW', sprite='military_officer_white_noncombat', faction='shu', hold=True)
place('위연', 20, 9, 'NW', sprite='military_officer_dark_noncombat', faction='shu', hold=True)
place('이엄', 21, 8, 'NW', sprite='military_officer_gold_noncombat', faction='shu', hold=True)
place('마대', 21, 5, 'NW', sprite='military_officer_blue_noncombat', faction='shu', hold=True)

# 4. Tier 2 Lower Terrace (lift 16, v=10..11 & flanks)
bow_tier2 = []
for k, u, v, spr in (
    ('이적', 13, 11, 'official_blue_noncombat'),
    ('마량', 11, 11, None),
    ('원로#1', 10, 11, 'official_crimson_noncombat'),
    ('원로#2', 9, 10, 'official_purple_noncombat'),
):
    if place(k, u, v, 'SE', sprite=spr, faction='shu', hold=True):
        if spr and spr.startswith('official_'):
            bow_tier2.append((k, v))

for i, (u, v, spr) in enumerate((
    (19, 11, 'military_officer_crimson_noncombat'),
    (20, 11, 'military_officer_crimson_noncombat'),
    (21, 11, 'military_officer_purple_noncombat'),
    (22, 11, 'military_officer_purple_noncombat'),
    (23, 10, 'military_officer_gold_noncombat'),
), 1):
    k = f'상장무관#{i}'
    if place(k, u, v, 'NW', sprite=spr, faction='shu', hold=True):
        bow_tier2.append((k, v))

for i, (u, v, face) in enumerate(((9, 5, 'SE'), (9, 8, 'SE'), (23, 5, 'NW'), (23, 8, 'NW')), 1):
    place(f'근위2#{i}', u, v, face, sprite='guards', faction='shu', hold=True)

# 5. Tier 1 Outer Plinth (lift 8, v=12..13 & flanks)
g1 = 0
for u in (8, 9, 10, 11, 12):
    g1 += 1
    place(f'근위1L#{g1}', u, 13, 'SE', sprite='guards', faction='shu', hold=True)
    place(f'근위1R#{g1}', 32 - u, 13, 'NW', sprite='guards', faction='shu', hold=True)
for i, v in enumerate((3, 6, 9), 1):
    place(f'측위1L#{i}', 7, v, 'SE', sprite='heavy_infantry', faction='shu', hold=True)
    place(f'측위1R#{i}', 25, v, 'NW', sprite='heavy_infantry', faction='shu', hold=True)

# 6. Grand Officials Stone Plaza (v = 16..25):
# West = Civil Officials (crimson -> purple -> blue -> green), East = Unarmed Silver-Armor Military Officers (matching tiers!)
civil_cols = [
    (13, 'official_crimson_noncombat'),
    (12, 'official_crimson_noncombat'),
    (10, 'official_purple_noncombat'),
    (9, 'official_purple_noncombat'),
    (7, 'official_blue_noncombat'),
    (6, 'official_blue_noncombat'),
    (4, 'official_green_noncombat'),
    (3, 'official_green_noncombat'),
]
mil_cols = [
    (19, 'military_officer_crimson_noncombat'),
    (20, 'military_officer_crimson_noncombat'),
    (22, 'military_officer_purple_noncombat'),
    (23, 'military_officer_purple_noncombat'),
    (25, 'military_officer_blue_noncombat'),
    (26, 'military_officer_blue_noncombat'),
    (28, 'military_officer_green_noncombat'),
    (29, 'military_officer_green_noncombat'),
]
plaza_rows = [16, 17, 19, 20, 22, 23, 25]
bow_waves = {}  # v -> [actor keys]
c_idx = m_idx = 0
for v in plaza_rows:
    bow_waves[v] = []
    for u, spr in civil_cols:
        c_idx += 1
        k = f'문관#{c_idx}'
        if place(k, u, v, 'SE', sprite=spr, faction='shu', hold=True):
            bow_waves[v].append(k)
    for u, spr in mil_cols:
        m_idx += 1
        k = f'무관#{m_idx}'
        if place(k, u, v, 'NW', sprite=spr, faction='shu', hold=True):
            bow_waves[v].append(k)

# 7. Ultra-Dense Three-Army Phalanx Blocks (v = 28..53) — 4 disciplined legion blocks + outer cavalry wings!
army_blocks = [
    [28, 29, 30, 31, 32],
    [35, 36, 37, 38, 39],
    [42, 43, 44, 45, 46],
    [49, 50, 51, 52, 53],
]
cheer_soldiers = []
s_idx = 0
for bi, rows in enumerate(army_blocks):
    for ri, v in enumerate(rows):
        # Inner Honor Guards (u = 11, 12, 13 / 19, 20, 21)
        for u in (11, 12, 13):
            s_idx += 1
            kl, kr = f'친위L#{s_idx}', f'친위R#{s_idx}'
            if place(kl, u, v, 'SE', sprite='guards', faction='shu', hold=True) and ri == 0 and u == 13:
                cheer_soldiers.append(kl)
            if place(kr, 32 - u, v, 'NW', sprite='guards', faction='shu', hold=True) and ri == 0 and u == 13:
                cheer_soldiers.append(kr)
        # Heavy Infantry (u = 8, 9, 10 / 22, 23, 24)
        for u in (8, 9, 10):
            s_idx += 1
            place(f'중보L#{s_idx}', u, v, 'SE', sprite='heavy_infantry', faction='shu', hold=True)
            place(f'중보R#{s_idx}', 32 - u, v, 'NW', sprite='heavy_infantry', faction='shu', hold=True)
        # Standard Infantry (u = 4, 5, 6 / 26, 27, 28)
        for u in (4, 5, 6):
            s_idx += 1
            place(f'보병L#{s_idx}', u, v, 'SE', sprite='infantry_noncombat', faction='shu', hold=True)
            place(f'보병R#{s_idx}', 32 - u, v, 'NW', sprite='infantry_noncombat', faction='shu', hold=True)

# Outer Cavalry Wings (v = 28..52, step 2)
cav_idx = 0
for v in range(28, 54, 2):
    for u, spr in ((2, 'heavy_cavalry'), (0, 'light_cavalry')):
        cav_idx += 1
        place(f'기병L#{cav_idx}', u, v, 'SE', sprite=spr, faction='shu', hold=True)
        place(f'기병R#{cav_idx}', 32 - u, v, 'NW', sprite=spr, faction='shu', hold=True)

# ---- Long-Take Choreography (Beats) ----
# stepTime = 0.28s/cell. At Speed = 0.75, Liu Bei walks 0.3733s/cell -> 27 cells (32 -> 5) = 10.08 seconds!
# Starts on c34v-altar (frame 0) while FadeIn=2.0s gradually brightens from black as he walks.
WALK_SPEED = 0.75
SEC_PER_CELL = 0.28 / WALK_SPEED

longtake_group = [
    {'Follow': '유비'},
    {'Actor': '유비', 'Move': [16, 5], 'Speed': WALK_SPEED, 'Face': 'SW'},
]

# Wave-bow choreography: as Liu Bei approaches each row of the plaza, civil & silver-armored military officials bow together!
for v in sorted(bow_waves.keys(), reverse=True):
    t_bow = round(max(0.5, (START_V - (v + 1)) * SEC_PER_CELL), 2)
    for k in bow_waves[v]:
        longtake_group.append({'Actor': k, 'After': t_bow, 'Pose': 'bow'})

# Tier 2 officials bow as Liu Bei climbs Tier 1 -> Tier 2 stairs
t_t2 = round((START_V - 12) * SEC_PER_CELL, 2)
for k, _ in bow_tier2:
    longtake_group.append({'Actor': k, 'After': t_t2, 'Pose': 'bow'})

# Tier 3 silver-armored generals (마초, 위연, 이엄, 마대) bow as Liu Bei climbs Tier 2 -> Tier 3 stairs
t_t3 = round((START_V - 9) * SEC_PER_CELL, 2)
for k in ('마초', '위연', '이엄', '마대'):
    if k in cast:
        longtake_group.append({'Actor': k, 'After': t_t3, 'Pose': 'bow'})

# Summit council turns toward Liu Bei as he arrives at (16, 5)
t_arrive = round((START_V - 5) * SEC_PER_CELL, 2)
for k, face in (('제갈량', 'SE'), ('방통', 'SE'), ('법정', 'SE'), ('장비', 'NW'), ('조운', 'NW'), ('황충', 'NW')):
    longtake_group.append({'Actor': k, 'After': t_arrive, 'Face': face})

# Release follow cleanly onto the grand summit frame once Liu Bei arrives
summit_settle = [
    {'Follow': '-', 'CamAt': [16, 6]},
    {'Wait': 0.5},
]

# Climax cheers on c34v-c04 ("한중왕 만세! 우리 형님 만세!")
cheer_group = [
    {'Actor': '장비', 'Hop': 2, 'Play': 'action', 'Shout': '한중왕 만세!'},
    {'Actor': '조운', 'After': 0.15, 'Hop': 1, 'Play': 'action', 'Shout': '만세!'},
    {'Actor': '황충', 'After': 0.25, 'Hop': 1, 'Play': 'action', 'Shout': '만세!'},
    {'Actor': '방통', 'After': 0.2, 'Play': 'action'},
    {'Actor': '법정', 'After': 0.25, 'Play': 'action'},
    {'Actor': '제갈량', 'After': 0.15, 'Play': 'action'},
]
for k in ('미축', '간옹', '손건', '마초', '위연', '이엄'):
    if k in cast:
        cheer_group.append({'Actor': k, 'After': 0.3, 'Play': 'action'})
for i, k in enumerate(cheer_soldiers[:6]):
    cheer_group.append({'Actor': k, 'After': round(0.35 + i * 0.08, 2), 'Hop': 2})

scene_def = {
    'Map': MAP_ID,
    'Music': 'mystical-china',
    'FadeIn': 2.0,
    'Steps': 0.5,
    'Nodes': ['c34v-altar', 'c34v-c01', 'c34v-c02', 'c34v-c03', 'c34v-c04'],
    'NarrationBelow': ['c34v-c01'],
    'Ambient': [
        {'CamAt': [16, START_V]},
    ],
    'Cast': cast,
    'Beats': {
        'c34v-altar': [
            [longtake_group, summit_settle],
        ],
        'c34v-c02': [
            [[{'Actor': '제갈량', 'Play': 'action', 'Face': 'SW'}, {'Actor': '유비', 'Face': 'SW'}]],
        ],
        'c34v-c03': [
            [[{'Actor': '유비', 'Play': 'action', 'Face': 'SW'}]],
        ],
        'c34v-c04': [
            [cheer_group],
        ],
    },
}

book = json.loads(CH34V.read_text())
book['Scenes']['c34v-altar'] = scene_def
CH34V.write_text(json.dumps(book, ensure_ascii=False, indent=1) + '\n')

subprocess.run(
    ['go', 'run', './cmd/scenefmt', str(CH34V)],
    cwd=VER5,
    env={'PATH': '/usr/local/bin:/usr/bin:/bin:/opt/homebrew/bin', 'CGO_ENABLED': '0',
         'HOME': str(Path.home()), 'GOPATH': str(Path.home() / 'go')},
    check=True,
)
print(f'Wrote c34v-altar scene to {CH34V} with {len(cast)} cast members!')