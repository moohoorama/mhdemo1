#!/usr/bin/env python3
"""Lay out assets/scenes/*.json the house way with the game's own writer (cmd/scenefmt, internal/scenes.Format):
one line per cast member and per beat group, so a diff shows which beat changed.

  python3 ver5/tools/scene_maps/scene_format.py            # rewrite every chapter file
  from scene_format import write; write(path, scenes)       # from a staging script
"""
import json
import subprocess
import sys
from pathlib import Path

VER5 = Path(__file__).resolve().parents[2]


def write(path, scenes):
    data = json.dumps({'Scenes': scenes}, ensure_ascii=False)
    subprocess.run(['go', 'run', './cmd/scenefmt', '-o', str(Path(path).resolve())], cwd=VER5, input=data.encode(),
                   check=True)


if __name__ == '__main__':
    subprocess.run(['go', 'run', './cmd/scenefmt', *[str(Path(p).resolve()) for p in sys.argv[1:]]], cwd=VER5,
                   check=True)
