#!/usr/bin/env python3
"""Scene sheets of named officers without a sheet of their own: copies of the official's scene sheet whose robe (the
faction tags) is moved to theme B and given the officer's own colours, as robe_colors.py does for the court ranks.
The robe then stays the same whatever army's colours the officer stands in. maliang() and liuzhang() go a step further:
they take the head and trims of their portraits as well.

  python3 cast_robes.py                 # units/<id>_noncombat.yaml for every officer
  python3 cast_robes.py maliang ...     # only those

Then build the sheets (spritebuild/build.py) as usual and point the character's Look.Scene at <id>_noncombat.
"""
import sys

import dots

# id: (name, robe light/mid/dark, hair light/mid/dark or None to keep). Most of the robe is the darkest shade.
CAST = {
    'zhugexuan': ('제갈현', ['#c4d0d0', '#9aaeb0', '#6e8488'], None),                  # 낭야 선비, 바랜 옥색
    'mizhu': ('미축', ['#e8c878', '#c8a050', '#97702c'], None),                      # 서주 거부, 황토 금빛
    'mifang': ('미방', ['#d89870', '#b06c44', '#7e4628'], None),                     # 아우, 적갈
    'caobao': ('조표', ['#8ca07c', '#627a56', '#3e5236'], ['#7a7268', '#55504a', '#36322e']),  # 늙은 무장, 짙은 녹·희끗한 머리
    'chendeng': ('진등', ['#86b4b0', '#5a8c8a', '#3a6462'], None),                   # 하비 명문, 청록
    'xutan': ('허탐', ['#c07a6a', '#94503e', '#6a3226'], None),                      # 단양병 장수, 검붉은
    'fanya': ('번아', ['#ece6d2', '#cfc6a6', '#a49a78'], None),                      # 의원, 흰 베옷
}


def cast(cid):
    name, robe, hair = CAST[cid]
    doc = dots.with_alpha(dots.load('official_noncombat'))
    ids = dots.tag_ids(doc)
    move = {ids.index(f'faction{i}') + 1: ids.index(f'themeB{i}') + 1 for i in (1, 2, 3)}
    for f in doc['frames']:
        f['tags'] = [[move.get(t, t) for t in row] for row in f['tags']]
    return finish(doc, cid, name, themeB=robe, hair=hair or [])


def finish(doc, cid, name, **colors):
    ids = dots.tag_ids(doc)
    for group, shades in colors.items():
        for i, c in enumerate(shades, 1):
            doc['tag_colors'][ids.index(f'{group}{i}')] = c + 'ff'
    doc['unit'].update(id=f'{cid}_noncombat', name=f'{name}(장면)')
    return doc


def retag(base, pick):
    """The base sheet with every pixel's tag passed through pick(tag id, x, y from the hairline, frame, tag at (x, y));
    pick returns the new tag id or None to keep it."""
    doc = dots.with_alpha(dots.load(base))
    ids = dots.tag_ids(doc)
    for f in doc['frames']:
        old = [[ids[t - 1] if t else '' for t in row] for row in f['tags']]
        top = next(y for y, row in enumerate(old) if any(t.startswith('hair') for t in row))
        at = lambda x, y: old[y + top][x]
        for y, row in enumerate(old):
            for x, t in enumerate(row):
                new = t and pick(t, x, y - top, f, at)
                if new:
                    f['tags'][y][x] = ids.index(new) + 1
    return doc


def hairpin(doc):
    """One light dot (horseSkin1) at the foot of 마량's cap, in the outline's outer dot beside it: on the right seen from
    the front, on the left from behind, outlined above and outside where that was open."""
    ids = dots.tag_ids(doc)
    cap, pin, line = (ids.index(t) + 1 for t in ('horseSkin3', 'horseSkin1', 'outline'))
    for f in doc['frames']:
        y = next(y for y, row in enumerate(f['tags']) if any(t and ids[t - 1].startswith('horseMane') for t in row)) - 2
        foot = [x for x, t in enumerate(f['tags'][y]) if t == cap]
        side = 1 if f['direction'] == 'SW' else -1
        x = (foot[-1] if side > 0 else foot[0]) + 2*side
        assert f['tags'][y][x] == line, (f['animation'], f['direction'])
        f['tags'][y][x] = pin
        for ox, oy in ((x, y - 1), (x + side, y)):
            if not f['tags'][oy][ox]:
                f['tags'][oy][ox], f['alpha'][oy][ox] = line, 'ff'


def maliang():
    """마량, 백미: his portrait's sage robe over cream and black hair under white brows, on the official's body.
    As on his battle sheet (mounted_kits/story_cast.py) the hair tags hold only the brows; the hair, hat and tablet are
    in the horse tags. He has no Look.Palette: both sheets carry his colours themselves. The knob of his jade hairpin
    is where that sheet has it (story_heads.white_browed)."""
    def pick(t, x, y, f, at):
        group, shade = t[:-1], t[-1]
        if group == 'skin' and f['direction'] == 'SW' and y == 3:  # the brow row; the eyes stand two pixels tall under it
            skin = lambda x: at(x, y + 1).startswith('skin')
            left, right = [e for e in range(1, 55) if at(e, y + 1) == at(e, y + 2) == 'outline' and skin(e - 1) and skin(e + 1)]
            return 'hair1' if x in (left - 1, left, right, right + 1) else None
        if group == 'hair':
            return 'horseMane' + shade
        if group == 'iron':
            return 'horseSkin' + shade if y < 0 or shade == '1' else 'saddle' + ('1' if shade == '2' else '2')
        return 'themeB' + shade if group == 'faction' else None

    doc = retag('official_noncombat', pick)
    hairpin(doc)
    return finish(doc, 'maliang', '마량', themeB=['#c9d8bd', '#a9c0a0', '#86a383'],
                  hair=['#f7f7fa', '#d8dae0', '#90949e'], horseMane=['#5a4638', '#352920', '#1c1614'],
                  horseSkin=['#f1f6f5', '#93a3af', '#3f4a56'], saddle=['#f5f1e6', '#d6cebc', '#857d6c'])


def liuzhang():
    """유장, 익주목: his portrait's wine robe with gold collar and hat band, indigo sash and hem, on 공융's body with the
    long beard cut to a short one over the white inner robe."""
    def pick(t, x, y, f, at):
        group, shade = t[:-1], t[-1]
        if group == 'hair' and f['direction'] == 'SW' and y >= 7:  # the beard: its first row and the middle of the next
            kept = y == 7 or y == 8 and at(x - 1, y).startswith('hair') and at(x + 1, y).startswith('hair')
            return None if kept else 'iron1'
        if group == 'iron' and y < 0:
            return 'themeC2' if y == -1 else None
        if group == 'iron':
            return 'themeC2' if shade == '1' and y < 13 else 'saddle' + ('1' if shade == '2' else '2')

    return finish(retag('kongrong_noncombat', pick), 'liuzhang', '유장', themeB=['#a4688a', '#7f4a69', '#59324c'],
                  themeC=['#f0cf7a', '#c39a45', '#7f5f24'], saddle=['#8a84b4', '#5d5788', '#3b365c'])


def jiangwan():
    """장완: his portrait's grey-green robe with brown collar and belt, a black hat and tan bamboo slips for the tablet.
    His Look.Palette gilds the iron tags and reddens the saddle ones (the battle sheet), so neither is used."""
    def pick(t, x, y, f, at):
        group, shade = t[:-1], t[-1]
        if group == 'iron':
            return 'horseMane' + shade if y < 0 else 'horseSkin1' if shade == '1' else 'themeA' + str(int(shade) - 1)
        return 'themeB' + shade if group == 'faction' else None

    return finish(retag('official_noncombat', pick), 'jiangwan', '장완', themeB=['#93a07c', '#6b7a58', '#4a583e'],
                  themeA=['#8a6444', '#64442c', '#3e2a1c'], horseMane=['#8c949c', '#5a626a', '#2e343a'],
                  horseSkin=['#e6cc94', '#c2a066', '#8c6c3c'])


def main():
    drawn = {'maliang': maliang, 'liuzhang': liuzhang, 'jiangwan': jiangwan}
    for cid in sys.argv[1:] or [*CAST, *drawn]:
        print(dots.save(drawn[cid]() if cid in drawn else cast(cid)))


if __name__ == '__main__':
    main()
