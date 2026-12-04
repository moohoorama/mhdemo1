// 2D vector crowd simulation for Title Reel shot 19 `shore` (적벽 나루·평지 조조군 도주 & 오군 추격).
// Coordinates are directly in S_title_chibi_shore game cells (u: east + / west -, v: south + / north -).
// Shore is at v = -6; river & landing stages are v >= -5; burning plain is v in [-34, -7].
const SEND = 25.0, DT = 1 / 30, NF = Math.round(SEND / DT) + 2;
const U0 = -2, U1 = -42, V = -20, SHORE = -6, T0 = 3.4, CS = 0.56, STEP = 0.28;
const RUN_DIST = Math.hypot(U0 - U1, 10);
const camAt = t => {
  const a = Math.min(1, Math.max(0, t - T0) * CS / STEP / RUN_DIST);
  return [U0 + (U1 - U0) * a, (V + 10) + (V - (V + 10)) * a];
};

let seed = 1909;
const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
const rr = (a, b) => a + rnd() * (b - a);
const dist = (a, b) => Math.hypot(a.u - b.u, a.v - b.v);

// Fires & burning huts along the shore and plain (units steer around these)
const FIRES = [];
for (let v = -28; v <= -13; v += 3) {
  for (let u = 10 - (Math.abs(v) % 3) * 4; u >= -64; u -= 14) {
    FIRES.push([u + rr(-1.5, 1.5), v]);
  }
}
const HUTS = [[-13, -11], [-6, -10], [-1, -8], [3, -8], [9, -9], [14, -8], [21, -9], [28, -8]];
const HAZARDS = [...FIRES, ...HUTS];

const ents = [];
const blows = [], falls = [], arrows = [];
function ent(side, group, u, v, o = {}) {
  const e = {
    id: ents.length, side, group, u, v, vu: 0, vv: 0, ku: 0, kv: 0,
    r: o.ride ? 0.55 : 0.42, ride: !!o.ride, bow: !!o.bow,
    face: o.face != null ? o.face : Math.PI, // NW (-u)
    spd: o.spd || (o.ride ? 4.4 : 2.6),
    hp: o.hp || (side === 'wei' ? 2 : 4),
    alive: true, die: 1e9, foe: null, natt: 0, cd: rr(0, 0.5), scan: 0,
    start: o.start || 0, boat: !!o.boat, landT: o.landT || 0,
    off: !!o.off, ph: rnd() * 6.28,
    biasV: o.biasV || rr(-0.22, 0.22),
    panicT: o.panicT || 0, stander: !!o.stander,
    mass: o.ride ? 2.5 : 1.0,
    gu: u, gv: v, vmax: 0, faceT: null,
  };
  ents.push(e);
  return e;
}

// 1. Cao Cao's routed army (36 foot + 5 cavalry stragglers) spread across the burning shore & plain
const cao = [];
for (let i = 0; i < 36; i++) {
  const col = i % 9, row = Math.floor(i / 9);
  const u = -24 + col * 4.4 + rr(-1.4, 1.4);
  const v = -29 + row * 5.4 + rr(-1.5, 1.5);
  const stander = (i % 3 === 1) && u > -18;
  cao.push(ent('wei', 'cao', u, Math.min(-8.5, v), {
    spd: stander ? rr(2.1, 2.5) : rr(2.3, 2.9),
    hp: stander ? 3 : 2,
    panicT: rr(0.2, 1.8),
    stander,
    bow: i % 8 === 0,
    biasV: rr(-0.28, 0.22),
  }));
}
for (let i = 0; i < 5; i++) {
  cao.push(ent('wei', 'cao_cav', -16 + i * 7 + rr(-1.5, 1.5), -26 + (i % 3) * 6 + rr(-1, 1), {
    ride: true, spd: rr(3.6, 4.3), hp: 3, panicT: rr(0.3, 1.5), biasV: rr(-0.2, 0.15),
  }));
}

// 2. Wu boat raiders rowing across the Yangtze from SW (v=10 -> SHORE=-6)
const BOAT_US = [-6, -2, 2, 6, 10, 14];
const wuBoat = [];
BOAT_US.forEach((bu, i) => {
  const t0 = 0.2 + (i % 3) * 0.55 + rr(0, 0.3);
  const landT = t0 + (10 - SHORE) / 5.4;
  wuBoat.push(ent('wu', 'wu_boat', bu, 10, {
    off: true, boat: true, start: t0, landT, face: -Math.PI / 2, spd: rr(3.3, 3.8), hp: 5,
  }));
});

// 3. Wu rear pursuers sweeping in from SE (+u, outside camera)
const wuRear = [];
for (let i = 0; i < 18; i++) {
  const start = rr(0.4, 9.5);
  const [cu, cv] = camAt(start);
  const u = Math.max(22, cu + 22 + (i % 4) * 3 + rr(0, 3));
  const v = Math.max(-32, Math.min(-9, cv - 10 + (i % 6) * 3.5 + rr(-1, 1)));
  wuRear.push(ent('wu', 'wu_rear', u, v, {
    off: true, start, spd: rr(3.5, 4.3), hp: 5, bow: i % 6 === 0,
  }));
}

// 4. Wu flanking squads cutting in from NE (-v, outside camera)
const wuNE = [];
for (let i = 0; i < 12; i++) {
  const start = 3.5 + i * 1.15 + rr(0, 0.4);
  const [cu] = camAt(start);
  const u = Math.max(-56, Math.min(8, cu - 4 + rr(-8, 8)));
  const v = -35 - (i % 3) * 1.5;
  wuNE.push(ent('wu', 'wu_ne', u, v, {
    off: true, start, face: Math.PI / 2, spd: rr(3.4, 4.1), hp: 5, bow: i % 5 === 0,
  }));
}

// 5. Wu shore pursuers coming up from the river bank behind the main camera sweep
const wuSW = [];
for (let i = 0; i < 8; i++) {
  const start = 5.0 + i * 1.6 + rr(0, 0.4);
  const [cu] = camAt(start);
  const u = Math.max(-44, Math.min(10, cu + 8 + rr(-4, 6)));
  wuSW.push(ent('wu', 'wu_sw', u, SHORE - 0.5, {
    off: true, start, face: -Math.PI / 2, spd: rr(3.5, 4.2), hp: 5,
  }));
}

const reach = (a, b) => a.r + b.r + 0.55;
function blow(a, b, t) {
  a.cd = t + rr(0.7, 1.05);
  const d = dist(a, b) || 1, uu = (b.u - a.u) / d, uv = (b.v - a.v) / d;
  const hitP = a.side === 'wu' ? 0.48 : 0.22;
  let hit = rnd() < hitP, kill = false;
  if (hit) {
    b.hp--;
    if (b.hp <= 0) kill = true;
  }
  blows.push({ t: +t.toFixed(2), a: a.id, b: b.id, hit, kill });
  if (kill) {
    b.alive = false; b.die = t; b.foe = null;
    falls.push({ t: +t.toFixed(2), id: b.id });
    return;
  }
  b.ku += uu * (hit ? 2.8 : 1.0);
  b.kv += uv * (hit ? 2.8 : 1.0);
  if (b.side === 'wei' && !b.foe) b.foe = a;
}

function fireAvoid(u, v) {
  let fu = 0, fv = 0;
  for (const [hu, hv] of HAZARDS) {
    const du = u - hu, dv = v - hv, d = Math.hypot(du, dv);
    if (d < 2.2 && d > 0.01) {
      const w = (2.2 - d) * 1.4;
      fu += (du / d) * w; fv += (dv / d) * w;
    }
  }
  return [fu, fv];
}

function nearest(e, list, maxD) {
  let best = null, bd = maxD;
  for (const c of list) {
    const d = dist(e, c);
    if (d < bd) { bd = d; best = c; }
  }
  return best;
}

function pickCao(e, list) {
  let best = null, bs = 1e9;
  for (const c of list) {
    const d = dist(e, c);
    if (d > 24) continue;
    const n = c.natt - (e.foe === c ? 1 : 0);
    if (n >= 3) continue;
    const s = d + n * 4.5;
    if (s < bs) { bs = s; best = c; }
  }
  return best || nearest(e, list, 40);
}

const N = ents.length;
const RX = new Float32Array(NF * N), RY = new Float32Array(NF * N), RF = new Float32Array(NF * N);

function separate() {
  for (let i = 0; i < N; i++) {
    const a = ents[i];
    if (!a.alive || a.v > SHORE + 0.5) continue;
    for (let j = i + 1; j < N; j++) {
      const b = ents[j];
      if (!b.alive || b.v > SHORE + 0.5) continue;
      const du = b.u - a.u, dv = b.v - a.v, min = a.r + b.r;
      if (Math.abs(du) > min || Math.abs(dv) > min) continue;
      const d = Math.hypot(du, dv);
      if (d >= min) continue;
      const uu = d < 0.01 ? Math.cos(a.ph) : du / d, uv = d < 0.01 ? Math.sin(a.ph) : dv / d;
      const p = (min - d) * 0.65, wa = b.mass / (a.mass + b.mass), wb = 1 - wa;
      a.u -= uu * p * wa; a.v -= uv * p * wa;
      b.u += uu * p * wb; b.v += uv * p * wb;
    }
  }
}

for (let f = 0; f < NF; f++) {
  const t = f * DT;
  const weiLive = ents.filter(e => e.alive && e.side === 'wei');
  const wuLive = ents.filter(e => e.alive && e.side === 'wu' && t >= e.start && (!e.boat || t >= e.landT));
  for (const e of ents) e.natt = 0;
  for (const e of ents) if (e.alive && e.foe) e.foe.natt++;

  for (const e of ents) {
    if (!e.alive) continue;
    if (t < e.start) { e.gu = e.u; e.gv = e.v; e.vmax = 0; continue; }
    if (e.boat && t < e.landT) {
      const prog = (t - e.start) / Math.max(0.1, e.landT - e.start);
      e.u = BOAT_US[wuBoat.indexOf(e)];
      e.v = 10 + (SHORE - 10) * prog;
      e.gu = e.u; e.gv = SHORE; e.vmax = 0; e.face = -Math.PI / 2;
      continue;
    }
    const [au, av] = fireAvoid(e.u, e.v);
    if (e.side === 'wei') {
      if (t < e.panicT) { e.gu = e.u; e.gv = e.v; e.vmax = 0; continue; }
      const threat = nearest(e, wuLive, e.stander ? 3.2 : 1.7);
      if (threat && (e.stander || dist(e, threat) < reach(e, threat) + 0.3)) {
        const d = dist(e, threat) || 1;
        e.foe = threat;
        // fight while slowly backing NW away from pursuer
        e.gu = e.u - 0.5 + (e.u - threat.u) / d * 0.7 + au * 0.4;
        e.gv = e.v + (e.v - threat.v) / d * 0.5 + av * 0.4;
        e.vmax = d < reach(e, threat) ? 0.6 : 1.5;
        e.faceT = Math.atan2(threat.v - e.v, threat.u - e.u);
        if (d <= reach(e, threat) && t >= e.cd) blow(e, threat, t);
      } else {
        e.foe = null;
        // flee NW organically, weaving around fires and scattering slightly
        const nearW = nearest(e, wuLive, 7);
        let du = -1.0, dv = e.biasV + Math.sin(t * 0.8 + e.ph) * 0.14;
        if (nearW) {
          const d = dist(e, nearW) || 1;
          du += (e.u - nearW.u) / d * 0.55;
          dv += (e.v - nearW.v) / d * 0.55;
        }
        du += au * 0.7; dv += av * 0.7;
        const m = Math.hypot(du, dv) || 1;
        e.gu = e.u + (du / m) * 4; e.gv = e.v + (dv / m) * 4;
        e.vmax = e.spd; e.faceT = null;
      }
    } else {
      // Wu pursuers: hunt nearest fleeing Cao soldier; archers loose fire arrows from mid-range
      if (e.foe && (!e.foe.alive || dist(e, e.foe) > 16)) e.foe = null;
      if (!e.foe || t >= e.scan) { e.scan = t + 0.5; e.foe = pickCao(e, weiLive); }
      if (e.bow && e.foe && dist(e, e.foe) >= 4.5 && dist(e, e.foe) <= 10.5 && t >= e.cd) {
        e.cd = t + rr(2.2, 3.2);
        const tg = e.foe;
        arrows.push({ t0: +t.toFixed(2), from: e.id, to: tg.id, u: +(tg.u - 0.8).toFixed(1), v: +tg.v.toFixed(1), fire: rnd() < 0.65 });
      }
      if (e.foe) {
        const f0 = e.foe, d = dist(e, f0) || 1;
        const so = e.r + f0.r + 0.15;
        e.gu = f0.u + (e.u - f0.u) / d * so + au * 0.5;
        e.gv = f0.v + (e.v - f0.v) / d * so + av * 0.5;
        e.vmax = d > so + 1.0 ? e.spd : Math.max(1.8, e.spd * 0.65);
        e.faceT = Math.atan2(f0.v - e.v, f0.u - e.u);
        if (d <= reach(e, f0) && t >= e.cd) blow(e, f0, t);
      } else {
        // sweep NW with the rout
        e.gu = e.u - 4 + au * 0.5; e.gv = e.v + av * 0.5;
        e.vmax = e.spd * 0.85; e.faceT = null;
      }
    }
  }

  for (const e of ents) {
    if (!e.alive || t < e.start || (e.boat && t < e.landT)) continue;
    const du = e.gu - e.u, dv = e.gv - e.v, d = Math.hypot(du, dv);
    let tu = 0, tv = 0;
    if (d > 0.01) { const sp = Math.min(e.vmax, d * 4.5); tu = du / d * sp; tv = dv / d * sp; }
    e.vu += (tu - e.vu) * 0.25 + e.ku; e.vv += (tv - e.vv) * 0.25 + e.kv;
    e.ku = e.kv = 0;
    e.u += e.vu * DT; e.v += e.vv * DT;
    // keep on land north of shore
    if (e.v > SHORE - 0.3) e.v = SHORE - 0.3;
    if (e.v < -35) e.v = -35;
    if (e.u < -82) e.u = -82;
    let ft = e.faceT;
    if (ft == null) ft = Math.hypot(e.vu, e.vv) > 0.4 ? Math.atan2(e.vv, e.vu) : e.face;
    let da = ft - e.face;
    while (da > Math.PI) da -= 6.2832; while (da < -Math.PI) da += 6.2832;
    e.face += da * 0.28;
  }
  separate();
  for (const e of ents) {
    const o = f * N + e.id;
    RX[o] = e.u; RY[o] = e.v; RF[o] = e.face;
  }
}
