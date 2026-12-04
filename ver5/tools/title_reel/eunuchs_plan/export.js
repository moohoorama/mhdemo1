// node export.js : runs eunuchs_plan/sim.js headless and prints 10Hz JSON for title_reel/eunuchs_sim.py.
const fs = require('fs'), path = require('path');
const src = fs.readFileSync(path.join(__dirname, 'sim.js'), 'utf8');
const tail = `
const EVERY = 3, r1 = x => Math.round(x * 10) / 10;
const out = {
  SEND, dt: DT * EVERY, CAM0, CAM1, PAN0, PAN1, fires: FIRES,
  ents: ents.map(e => ({
    id: e.id, side: e.side, group: e.group, ride: e.ride, hero: e.hero, eunuch: e.eunuch,
    off: e.off, start: +e.start.toFixed(2), die: e.die > 1e8 ? null : +e.die.toFixed(2),
  })),
  u: [], v: [], f: [], blows, falls, emotes, arrows,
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
