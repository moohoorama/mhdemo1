// 2D vector crowd simulation for Title Reel `eunuchs` (십상시의 난 — 밤, 낙양 궁성 앞, 무대사 감정 말풍선 연출).
// Coordinates are directly in S_title_luoyang game cells:
//   v = 2: palace wall; v = 4..10: palace forecourt; v = 12..14: grand east-west avenue; v = 16..24: city blocks.
const SEND = 19.5, DT = 1 / 30, NF = Math.round(SEND / DT) + 2;
const CAM0 = [14, 11], CAM1 = [9, 12], PAN0 = 13.0, PAN1 = 18.5;
const camAt = t => {
  const a = Math.min(1, Math.max(0, (t - PAN0) / (PAN1 - PAN0)));
  return [CAM0[0] + (CAM1[0] - CAM0[0]) * a, CAM0[1] + (CAM1[1] - CAM0[1]) * a];
};

let seed = 189;
const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
const rr = (a, b) => a + rnd() * (b - a);
const dist = (a, b) => Math.hypot(a.u - b.u, a.v - b.v);

const FIRES = [[7.5, 5.5], [15.5, 5.5], [22.5, 7.5], [11.5, 16.5], [20.5, 16.5]];

const ents = [];
const blows = [], falls = [], emotes = [], arrows = [];
function ent(side, group, u, v, o = {}) {
  const e = {
    id: ents.length, side, group, u, v, vu: 0, vv: 0, ku: 0, kv: 0,
    r: o.ride ? 0.52 : 0.42, ride: !!o.ride, hero: !!o.hero, eunuch: !!o.eunuch,
    face: o.face != null ? o.face : Math.PI / 2,
    spd: o.spd || (o.ride ? 3.8 : 2.8),
    hp: o.hp || (o.eunuch ? 1 : side === 'han' ? 2 : 5),
    alive: true, die: 1e9, foe: null, natt: 0, cd: rr(0, 0.4), scan: 0,
    start: o.start || 0, off: !!o.off, ph: rnd() * 6.28,
    biasA: o.biasA != null ? o.biasA : rr(-0.6, 0.6),
    mass: o.ride ? 2.6 : o.eunuch ? 0.7 : 1.0,
    gu: u, gv: v, vmax: 0, faceT: null,
  };
  ents.push(e);
  return e;
}

// 1. Eunuchs (16 noncombat) clustered in the palace forecourt v=4..8
const eunuchs = [];
for (let i = 0; i < 16; i++) {
  const u = 6 + (i % 8) * 2.1 + rr(-0.5, 0.5);
  const v = 4.5 + Math.floor(i / 8) * 2.4 + rr(-0.4, 0.4);
  const e = ent('han', 'eunuch', u, v, { eunuch: true, spd: rr(2.4, 3.0), hp: 1, face: Math.PI / 2 });
  eunuchs.push(e);
  emotes.push({ t: +(0.4 + rnd() * 1.4).toFixed(2), id: e.id, emote: i % 3 === 0 ? '…' : '!' });
  emotes.push({ t: +(3.6 + rnd() * 3.0).toFixed(2), id: e.id, emote: '!!' });
}

// 2. Han palace guards (10) holding the forecourt edge v=9..10
const hanGuards = [];
for (let i = 0; i < 10; i++) {
  const u = 6 + i * 1.7 + rr(-0.3, 0.3);
  const v = 9.5 + (i % 2) * 1.2;
  const g = ent('han', 'han_guard', u, v, { spd: 2.3, hp: 2, face: Math.PI / 2 });
  hanGuards.push(g);
  if (i % 2 === 0) emotes.push({ t: +(1.2 + i * 0.15).toFixed(2), id: g.id, emote: '?' });
}

// 3. Yuan Shao (yuanshao, gold) + 14 Yuan troops surging in from SE/east (off-screen u >= 28)
const yuanshao = ent('yuan', 'yuanshao', 30, 12.5, { off: true, hero: true, ride: true, start: 1.0, spd: 3.6, hp: 50, face: Math.PI });
emotes.push({ t: 2.6, id: yuanshao.id, emote: '!!' });
const yuanMen = [];
for (let i = 0; i < 14; i++) {
  const start = 0.6 + (i % 5) * 0.35 + rr(0, 0.2);
  const u = 29 + (i % 4) * 2.0 + rr(0, 1);
  const v = 11.5 + (i % 3) * 1.2;
  const m = ent('yuan', 'yuan', u, v, { off: true, start, spd: rr(3.2, 3.8), hp: 5, face: Math.PI });
  yuanMen.push(m);
  if (i < 4) emotes.push({ t: +(2.4 + i * 0.3).toFixed(2), id: m.id, emote: '!!' });
}

// 4. Cao Cao (caocao_sword, blue) + 7 Wei guards entering from south-east / avenue
const caocao = ent('wei', 'caocao', 29, 14.0, { off: true, hero: true, start: 1.8, spd: 3.1, hp: 50, face: Math.PI });
emotes.push({ t: 3.8, id: caocao.id, emote: '!' });
const weiMen = [];
for (let i = 0; i < 7; i++) {
  const start = 1.6 + i * 0.25;
  const u = 30 + (i % 3) * 1.8;
  const v = 13.0 + (i % 2) * 1.2;
  weiMen.push(ent('wei', 'wei', u, v, { off: true, start, spd: rr(3.0, 3.5), hp: 5, face: Math.PI }));
}

// 5. Act 3: Dong Zhuo + 8 Xiliang royal_guard cavalry entering steadily from off-screen west (u = -9..-5, v = 12..14)
const dongzhuo = ent('dong', 'dongzhuo', -9, 13.0, { off: true, hero: true, start: 13.4, spd: 2.8, hp: 50, face: 0 });
const dongCav = [];
for (let i = 0; i < 8; i++) {
  const col = Math.floor(i / 3), row = i % 3;
  const u = -6 - col * 2.4;
  const v = 11.8 + row * 1.2;
  dongCav.push(ent('dong', 'dong_cav', u, v, { off: true, ride: true, start: 12.6 + col * 0.35, spd: 3.2, hp: 20, face: 0 }));
}

// Fire arrows at t=1.6..3.2 from attackers toward the burning forecourt
for (let i = 0; i < 6; i++) {
  arrows.push({ t0: +(1.6 + i * 0.28).toFixed(2), from: yuanMen[i].id, u: +(8 + i * 2.5).toFixed(1), v: +(5.5 + (i % 2) * 1.5).toFixed(1), fire: true });
}

const reach = (a, b) => a.r + b.r + 0.55;
function blow(a, b, t) {
  a.cd = t + rr(0.7, 1.0);
  const d = dist(a, b) || 1, uu = (b.u - a.u) / d, uv = (b.v - a.v) / d;
  const hitP = b.eunuch ? 1.0 : a.side === 'han' ? 0.22 : 0.45;
  let hit = rnd() < hitP, kill = false;
  if (b.hero) { hit = false; kill = false; }
  else if (hit) { b.hp--; if (b.hp <= 0) kill = true; }
  blows.push({ t: +t.toFixed(2), a: a.id, b: b.id, hit, kill });
  if (kill) {
    b.alive = false; b.die = t; b.foe = null;
    falls.push({ t: +t.toFixed(2), id: b.id });
    return;
  }
  b.ku += uu * (hit ? 2.5 : 0.9);
  b.kv += uv * (hit ? 2.5 : 0.9);
}

function fireAvoid(u, v) {
  let fu = 0, fv = 0;
  for (const [hu, hv] of FIRES) {
    const du = u - hu, dv = v - hv, d = Math.hypot(du, dv);
    if (d < 2.2 && d > 0.01) {
      const w = (2.2 - d) * 1.5;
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

const N = ents.length;
const RX = new Float32Array(NF * N), RY = new Float32Array(NF * N), RF = new Float32Array(NF * N);

function separate() {
  for (let i = 0; i < N; i++) {
    const a = ents[i];
    if (!a.alive) continue;
    for (let j = i + 1; j < N; j++) {
      const b = ents[j];
      if (!b.alive) continue;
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

let dongNoticeDone = false;
for (let f = 0; f < NF; f++) {
  const t = f * DT;
  const hanLive = ents.filter(e => e.alive && e.side === 'han');
  const attackers = ents.filter(e => e.alive && (e.side === 'yuan' || e.side === 'wei') && t >= e.start);

  if (!dongNoticeDone && t >= 15.2) {
    dongNoticeDone = true;
    for (const m of attackers.slice(0, 4)) emotes.push({ t: +(15.2 + rnd() * 1.0).toFixed(2), id: m.id, emote: '…' });
    emotes.push({ t: 15.6, id: caocao.id, emote: '…' });
    emotes.push({ t: 15.8, id: yuanshao.id, emote: '!' });
  }

  for (const e of ents) {
    if (!e.alive || t < e.start) { e.gu = e.u; e.gv = e.v; e.vmax = 0; continue; }
    const [au, av] = fireAvoid(e.u, e.v);

    if (e.side === 'dong') {
      // Xiliang cavalry & Dong Zhuo advance steadily east along grand avenue v=12..14
      const targetU = e.group === 'dongzhuo' ? 7.5 : (10.5 - Math.floor(dongCav.indexOf(e) / 3) * 2.2);
      const targetV = e.group === 'dongzhuo' ? 13.0 : (11.8 + (dongCav.indexOf(e) % 3) * 1.2);
      e.gu = targetU; e.gv = targetV; e.vmax = e.spd; e.faceT = 0;
      continue;
    }

    if (e.eunuch) {
      if (t < 2.6) {
        e.gu = e.u; e.gv = e.v; e.vmax = 0; e.faceT = Math.PI / 2;
      } else {
        // Flee away from Yuan/Wei attackers & fires, scattering across forecourt & avenue
        const nearA = nearest(e, attackers, 12);
        let du = Math.cos(e.biasA) * 0.6, dv = 0.5 + Math.sin(e.biasA) * 0.4;
        if (nearA) {
          const d = dist(e, nearA) || 1;
          du += (e.u - nearA.u) / d * 1.3;
          dv += (e.v - nearA.v) / d * 1.1;
        }
        if (t > 13.0 && e.u < 12) du += 1.0; // recoil east when Dong Zhuo approaches from west
        du += au * 0.8; dv += av * 0.8;
        const m = Math.hypot(du, dv) || 1;
        e.gu = e.u + (du / m) * 4; e.gv = e.v + (dv / m) * 4;
        e.vmax = e.spd; e.faceT = null;
      }
      continue;
    }

    if (e.side === 'han') {
      const f0 = nearest(e, attackers, 10);
      if (f0) {
        const d = dist(e, f0) || 1;
        e.gu = f0.u + (e.u - f0.u) / d * 0.9 + au * 0.4;
        e.gv = f0.v + (e.v - f0.v) / d * 0.9 + av * 0.4;
        e.vmax = d > 1.3 ? e.spd : 0.8;
        e.faceT = Math.atan2(f0.v - e.v, f0.u - e.u);
        if (d <= reach(e, f0) && t >= e.cd) blow(e, f0, t);
      } else {
        e.gu = e.u; e.gv = e.v; e.vmax = 0; e.faceT = Math.PI / 2;
      }
      continue;
    }

    // Yuan & Wei attackers: storm forecourt, break Han guards, hunt eunuchs; pause & look west when Dong Zhuo arrives
    if (t >= 15.2) {
      e.gu = Math.max(13, e.u); e.gv = Math.max(6, Math.min(15, e.v));
      e.vmax = 1.4; e.faceT = Math.PI; // face west toward Dong Zhuo
      continue;
    }
    const preyPool = e.side === 'yuan' ? hanLive : hanGuards.filter(g => g.alive);
    const f0 = nearest(e, preyPool.length ? preyPool : hanLive, 26);
    if (f0) {
      const d = dist(e, f0) || 1;
      const so = e.r + f0.r + 0.15;
      e.gu = f0.u + (e.u - f0.u) / d * so + au * 0.5;
      e.gv = f0.v + (e.v - f0.v) / d * so + av * 0.5;
      e.vmax = d > so + 0.9 ? e.spd : Math.max(1.5, e.spd * 0.6);
      e.faceT = Math.atan2(f0.v - e.v, f0.u - e.u);
      if (d <= reach(e, f0) && t >= e.cd) blow(e, f0, t);
    } else {
      e.gu = 14 + Math.cos(e.ph) * 4; e.gv = 9 + Math.sin(e.ph) * 2;
      e.vmax = 1.8; e.faceT = null;
    }
  }

  for (const e of ents) {
    if (!e.alive || t < e.start) continue;
    const du = e.gu - e.u, dv = e.gv - e.v, d = Math.hypot(du, dv);
    let tu = 0, tv = 0;
    if (d > 0.01) { const sp = Math.min(e.vmax, d * 4.5); tu = du / d * sp; tv = dv / d * sp; }
    e.vu += (tu - e.vu) * 0.24 + e.ku; e.vv += (tv - e.vv) * 0.24 + e.kv;
    e.ku = e.kv = 0;
    e.u += e.vu * DT; e.v += e.vv * DT;
    // keep south of palace wall v >= 4
    if (e.v < 4.0) e.v = 4.0;
    if (e.v > 23.0) e.v = 23.0;
    let ft = e.faceT;
    if (ft == null) ft = Math.hypot(e.vu, e.vv) > 0.35 ? Math.atan2(e.vv, e.vu) : e.face;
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
