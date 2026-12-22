# /// script
# dependencies = ["numpy", "pillow"]
# ///
"""Run with uv run run.py output.mp4. Use --check to require the scene targets."""

import argparse
import json
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

from check import check, check_animation
from render import Replay


def main() -> None:
    root = Path(__file__).resolve().parent
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, nargs="?", help="MP4, omit to simulate only")
    parser.add_argument("--scenario", type=Path, default=root / "scenario.txt")
    parser.add_argument("--seed", type=int, default=7)
    parser.add_argument("--check", action="store_true", help="verify motion and casualty goals")
    args = parser.parse_args()
    with TemporaryDirectory() as tmp:
        sim, trace = Path(tmp) / "sim", Path(tmp) / "trace.json"
        subprocess.run(
            [os.environ.get("CXX", "c++"), "-std=c++17", "-O3", root / "sim.cpp", "-o", sim],
            check=True,
        )
        subprocess.run([sim, args.scenario, trace, str(args.seed)], check=True)
        if not args.output and not args.check:
            return
        data = json.loads(trace.read_text())
        if args.check:
            check(data)
        replay = Replay(data)
        if args.check:
            check_animation(replay, data)
        if args.output:
            args.output.parent.mkdir(parents=True, exist_ok=True)
            replay.export(str(args.output))


if __name__ == "__main__":
    main()
