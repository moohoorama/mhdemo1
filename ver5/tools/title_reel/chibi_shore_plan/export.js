// node export.js : runs sim.js headless and prints the 10Hz record as JSON for title_reel/build.py shore().
const fs = require('fs'), path = require('path');
const src = fs.readFileSync(path.join(__dirname, 'sim.js'), 'utf8');
const tail = `
const EVERY = 3, r1 = x => Math.round(x * 10) / 10;
const out = {
  SEND, dt: DT * EVERY, U0, U1, V, SHORE, T0, CS,
  fires: FIRES.map(([u, v]) => [r1(u), r1(v)]),
  huts: HUTS,
  boat_us: BOAT_US,
  ents: ents.map(e => ({
    id: e.id, side: e.side, group: e.group, ride: e.ride, bow: e.bow,
    boat: e.boat, off: e.off, start: +e.start.toFixed(2), landT: +e.landT.toFixed(2),
    die: e.die > 1e8 ? null : +e.die.toFixed(2),
  })),
  u: [], v: [], f: [], blows, falls, arrows,
};
for (let f = 0; f < NF; f += EVERY) {
  const o = f * N;
  out.u.push(Array.from(RX.subarray(o, o + N), r1));
  out.v.push(Array.from(RY.subarray(o, o + N), r1));
  out.f.push(Array.from(RF.subarray(o, o + N), x => Math.round(x * 100) / 100));
}
process.stdout.write(JSON.stringify(out));
`;
new Function(src + tail)();
