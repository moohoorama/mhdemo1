// 1280 × 850, origin at top left, screen coordinates. Negative IDs are off-screen.
const pos = {
  1: [1120, 685],
  2: [852, 616],
  3: [766, 413],
  4: [499, 326],
  5: [310, 332],
  6: [473, 204],
  7: [165, 151],
  '-1': [1420, 812],
  '-2': [-138, 12],
  '-3': [-142, -77],
  '-5': [-146, 564],
  '-6': [609, -139],
}
const walls = [
  [
    [-20, 310],
    [150, 395],
  ],
  [
    [150, 395],
    [210, 365],
  ],
  [
    [310, 415],
    [250, 445],
  ],
  [
    [250, 445],
    [1090, 865],
  ],
  [
    [150, -50],
    [490, 120],
  ],
  [
    [490, 120],
    [430, 150],
  ],
  [
    [530, 200],
    [590, 170],
  ],
  [
    [590, 170],
    [1310, 530],
  ],
]
const routes = {
  '-1:1': [[1230, 733]],
  '1:2': [[977, 632]],
  '1:3': [
    [1036, 576],
    [915, 476],
  ],
  '2:3': [[813, 516]],
  '2:5': [
    [705, 552],
    [516, 450],
    [390, 401],
  ],
  '3:4': [
    [671, 347],
    [598, 324],
  ],
  '3:6': [
    [689, 310],
    [590, 263],
  ],
  '4:5': [[405, 393]],
  '4:6': [
    [400, 266],
    [409, 229],
  ],
  '4:7': [
    [384, 251],
    [273, 208],
  ],
  '5:7': [[247, 263]],
  '6:7': [
    [378, 178],
    [280, 172],
  ],
  '6:-3': [
    [337, 139],
    [205, 85],
  ],
  '7:-2': [[56, 110]],
  '-5:5': [
    [135, 430],
    [204, 395],
    [263, 369],
  ],
  '-6:6': [
    [536, 97],
    [486, 165],
  ],
}
const radii = [
  [0, 0],
  [88, 62],
  [46, 32],
  [62, 43],
  [77, 49],
  [55, 38],
  [56, 38],
  [60, 40],
]

function path(a, b) {
  return [pos[a], ...routes[a + ':' + b], pos[b]]
}
function dist(a, b) {
  return Math.hypot(a[0] - b[0], a[1] - b[1])
}
function lengthOf(line) {
  return line.slice(1).reduce((n, p, i) => n + dist(p, line[i]), 0)
}
function at(line, d) {
  for (let i = 1; i < line.length; i++) {
    const [x, y] = line[i - 1],
      [u, v] = line[i],
      l = dist(line[i - 1], line[i])
    if (d <= l) return [x + ((u - x) * d) / l, y + ((v - y) * d) / l]
    d -= l
  }
  return line.at(-1)
}
function inside([x, y], z) {
  return ((x - pos[z][0]) / radii[z][0]) ** 2 + ((y - pos[z][1]) / radii[z][1]) ** 2 <= 1
}
function random(seed) {
  return () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 4294967296
}
const rand = random(222)
const people = [],
  groups = {},
  since = {}

function recruit(z, n, redOnly = false) {
  return Array.from({ length: n }, (_, i) => {
    const p = { slot: i, red: redOnly || i % 2 === 1, legs: [], home: z }
    people.push(p)
    return p
  })
}
function slot(p, z, i) {
  // Two separate engagements. Each pair faces its own escape route.
  if (z === 1) {
    const upper = i >= 6,
      rank = ((i % 6) >> 1) - 1,
      side = p.red ? 1 : -1
    return upper
      ? [31 + rank * 21 + side * 9, -26 - rank * 8 + side * 10]
      : [-33 - rank * 9 + side * 12, 25 + rank * 16 + side * 4]
  }
  const side = p.red ? 1 : -1
  const rank = (i >> 1) - 1
  if (i >= 6)
    return [
      [-38, 0],
      [0, 29],
      [39, 2],
    ][i - 6]
  const y = -rank * 15 + side * 6
  return [rank * 18 + side * 12 + (rank === 0 ? z * 1.2 : 0), [2, 4, 7].includes(z) ? -y : y]
}
function place(z, n) {
  groups[z] = recruit(z, n)
  if (z === 5 || z === 6) for (const p of groups[z].slice(6)) p.red = true
  since[z] = -6
  groups[z].forEach((p, i) => (p.offset = slot(p, z, i)))
}
place(1, 12)
place(4, 6)
place(5, 9)
place(6, 9)
place(7, 6)

function onRoad(leg, t) {
  const q = (t - leg.start) / (leg.end - leg.start)
  const [x, y] = at(leg.line, leg.len * q)
  const k = Math.sin(Math.PI * q)
  return [
    x + (leg.from[0] * (1 - q) + leg.to[0] * q) * (1 - 0.36 * k),
    y + (leg.from[1] * (1 - q) + leg.to[1] * q) * (1 - 0.36 * k),
  ]
}

// Measure when a moving dot crosses its source or destination boundary.
function crossing(leg, z, leaving) {
  let lo = leg.start,
    hi = leg.end
  for (let j = 0; j < 18; j++) {
    const mid = (lo + hi) / 2
    if (inside(onRoad(leg, mid), z) === leaving) lo = mid
    else hi = mid
  }
  return hi
}
function prepare(a, b, split = false) {
  const reinforce = a < -1
  if (b > 0 && !reinforce && groups[b]) throw Error('reserved ' + b)
  const team =
    a < 0 ? recruit(a, reinforce ? 3 : 12, reinforce) : split ? groups[a].splice(0, 6) : groups[a]
  if (a > 0 && !split) delete groups[a]
  const target = reinforce ? groups[b] : []
  const line = path(a, b),
    len = lengthOf(line),
    seconds = len / (83 + rand() * 21)
  const legs = team.map((p, i) => {
    const from = p.legs.at(-1)?.to || p.offset || slot(p, 1, i)
    const to = slot(p, b, target.length)
    const start = rand() * 0.18 + (p.red && !reinforce ? 0.44 : 0)
    const leg = {
      a,
      b,
      line,
      len,
      from,
      to,
      slot: target.length,
      start,
      end: start + seconds + rand() * 0.16,
    }
    target.push(p)
    p.legs.push(leg)
    return leg
  })
  if (b > 0) groups[b] = target
  const leave = a > 0 ? Math.max(...legs.map((l) => crossing(l, a, true))) : 0
  const enter = b > 0 ? Math.min(...legs.map((l) => crossing(l, b, false))) : Infinity
  function schedule(start) {
    for (const l of legs) {
      l.start += start
      l.end += start
    }
    const end = Math.max(...legs.map((l) => l.end))
    if (b > 0) since[b] = Math.max(since[b] ?? 0, end)
  }
  return { leave, enter, schedule }
}

// Each wave returns to the same five occupied sites with different survivors.
// Departures overlap. Only the interval between clearing and filling a site
// needs to be exclusive, so there are always four or five occupied sites.
let filled = 0
const clear = { 1: -5, 2: -5, 3: -5, 4: -5, 5: -5, 6: -5, 7: -5 },
  ready = (z) => since[z] + 2.2 + rand() * 1.4
function exchange(code) {
  const a = Math.floor(code / 10),
    b = code % 10
  const party = prepare(a, b)
  const start = Math.max(ready(a), filled - party.leave + 0.18 + rand() * 0.68, clear[b] + 0.15)
  party.schedule(start)
  clear[a] = start + party.leave
  filled = start + party.enter
  if (filled < clear[a]) throw Error('formation spans both sites ' + code)
  if (b === 5 || b === 6) {
    const ambush = prepare(-b, b)
    ambush.schedule(Math.max(clear[b] + 0.12, filled - ambush.enter + 0.13 + rand() * 0.6))
  }
}
function escape(z, split) {
  const out = prepare(z, z === 7 ? -2 : -3)
  const start = Math.max(0.65, ready(z), filled - out.leave + 0.22 + rand() * 0.44)
  out.schedule(start)
  clear[z] = start + out.leave
  if (split) {
    const left = prepare(1, 2, true),
      upper = prepare(1, 3)
    const first = Math.max(
      ready(1),
      clear[2] + 0.1,
      clear[z] + 0.28 + rand() * 0.62 - left.enter,
      1.2,
    )
    left.schedule(first)
    const second = Math.max(
      first + 0.8 + rand() * 0.55,
      first + left.enter + 0.22 - upper.leave,
      clear[3] + 0.1,
    )
    upper.schedule(second)
    clear[1] = second + upper.leave
    filled = second + upper.enter
  } else {
    const incoming = prepare(-1, 1)
    const entry = Math.max(clear[1] + 0.14, clear[z] + 0.35 + rand() * 0.85 - incoming.enter)
    incoming.schedule(entry)
    filled = entry + incoming.enter
  }
}
// First exit releases the two groups at 1. Then 57 means 5 to 7,
// and -6 means 6 exits while the next pursuit enters.
const waves = [
  [7, 57, -6, 46, 25, 34],
  [6, 36, 23, -7, 47, 34],
  [7, 67, 46, 34, -7, 57, 45, 23, 34],
  [6, 46, -7, 57, 25, 34],
  [7, 47, 34, -6, 23, 36],
]
for (const i of [0, 1, 2, 3, 4, 2, 0, 3, 1, 4]) {
  const [exit, ...steps] = waves[i]
  escape(exit, true)
  for (const step of steps)
    if (step < 0) escape(-step, false)
    else exchange(step)
}

// Export movement spans only. The scene animates each soldier at runtime.
const paths = Object.keys(routes).map((key) => path(...key.split(':').map(Number)))
const troops = people.map((p) => ({
  red: p.red,
  home: p.home,
  slot: p.slot,
  legs: p.legs.map(({ a, b, start, end, from, to, slot }) => ({
    start,
    end,
    from,
    to,
    slot,
    dest: b,
    path: Object.keys(routes).indexOf(a + ':' + b),
  })),
}))
process.stdout.write(
  JSON.stringify({
    paths,
    troops,
    walls,
    zones: radii.slice(1).map((r, i) => [...pos[i + 1], ...r]),
  }),
)
