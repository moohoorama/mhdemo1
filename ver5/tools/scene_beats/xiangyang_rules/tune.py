"""Explore command times without changing the source formation or combat rules.

python3 tune.py /tmp/xy_sim --gate 9 10 11 --flee 13 14 --retreat 16 17
"""

import argparse
import json
import subprocess
from concurrent.futures import ThreadPoolExecutor
from itertools import product
from pathlib import Path
from tempfile import TemporaryDirectory


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sim", type=Path)
    parser.add_argument("--scenario", type=Path,
                        default=Path(__file__).with_name("scenario.txt"))
    parser.add_argument("--jobs", type=int, default=4)
    for key in ("gate", "flee", "retreat"):
        parser.add_argument("--" + key, type=float, nargs="+")
    args = parser.parse_args()
    header, roster = args.scenario.read_text().split("\n", 1)
    _, form, charge, gate, flee, retreat, duration = header.split()
    trials = product(args.gate or [float(gate)], args.flee or [float(flee)],
                     args.retreat or [float(retreat)])

    def run_trial(times: tuple[float, float, float]) -> dict:
        start, escape, withdraw = times
        line = f"timing {form} {charge} {start:g} {escape:g} {withdraw:g} {duration}"
        with TemporaryDirectory() as directory:
            candidate = Path(directory) / "scenario.txt"
            candidate.write_text(f"{line}\n{roster}")
            output = subprocess.check_output([args.sim.resolve(), candidate])
        return {"timing": line, **json.loads(output)}

    with ThreadPoolExecutor(args.jobs) as pool:
        for result in pool.map(run_trial, trials):
            print(json.dumps(result, ensure_ascii=False), flush=True)


if __name__ == "__main__":
    main()
