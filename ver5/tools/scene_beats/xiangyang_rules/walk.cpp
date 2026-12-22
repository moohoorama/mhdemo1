// Turns the rehearsal's tracks into the game's walk: whole cells, one of eight directions a stride.
//
// Every person's whole walk is planned at once, as the cheapest run of strides and halts that keeps
// near his track in the rehearsal: a stride away from it, a turn, a halt and a change of pace all
// cost. People are planned one after another round the cells already spoken for, then a second time
// with everyone else's walk known, so foes end up next to each other when a blow lands.
//
// stdin (written by scene.py):
//   ticks passes
//   walls n, then n cells "u v" nobody walks on
//   cuts n, then n ticks no stride may span
//   units n, then for each:
//     on off body dir
//     starts k, then k cells he may first appear on
//     stands k, then k "from to weight" while he should stand (a swing; scene.py drops one he cannot stop for)
//     hits k, then k "tick other weight": in reach of `other` at the tick
//     off - on + 1 rows "u v pace": the track, and the ticks a cell takes at its speed (0 at rest)
// stdout: per unit "unit i on k misses", then k strides "from to u0 v0 u1 v1".
#include <algorithm>
#include <array>
#include <cmath>
#include <cstdint>
#include <iostream>
#include <limits>
#include <string>
#include <vector>

namespace {
constexpr int west = -64, east = 110, north = -56, south = 14;
constexpr int W = east - west + 1, H = south - north + 1;
constexpr int reach = 3, side = 2 * reach + 1, tube = side * side;
// Ticks a straight stride may take; a diagonal one takes the square root of two as long.
constexpr std::array<int, 8> paces{2, 3, 4, 5, 6, 7, 8, 10};
constexpr int standing = 8, gaits = 9, states = tube * 8 * gaits;
constexpr float inf = std::numeric_limits<float>::infinity();
// The eight directions in order round the compass, so that their distance is the turn between them.
constexpr int du[] = {1, 1, 0, -1, -1, -1, 0, 1}, dv[] = {0, 1, 1, 1, 0, -1, -1, -1};
constexpr float turning[] = {0, .7f, 2.2f, 4.f, 5.f};

struct Cell {
    int u, v;
    bool operator==(const Cell &o) const { return u == o.u && v == o.v; }
};
struct Mark {
    float u, v;
    int pace;
};
struct Hit {
    int tick, other;
    float weight;
};
struct Stride {
    int from, to;
    Cell a, b;
};
struct Unit {
    int on, off, body, dir;
    std::vector<Cell> starts;
    std::vector<std::array<int, 3>> stands;
    std::vector<Hit> hits;
    std::vector<Mark> track;
    // The plan: where he is at each tick from `on`, and his strides.
    std::vector<Cell> at;
    std::vector<Stride> strides;
    int start{}, misses{};
    bool planned{};
    std::vector<uint8_t> still;  // by tick: what a stride costs him in a swing, 0 out of one
    std::vector<int> nextStand;  // by tick: when the next swing starts
};
// Who holds a cell at a tick. A cell being left by a stride may be entered behind it.
struct Hold {
    int16_t who = -1, end = 0;
    int8_t dir = -1;
};

int index(Cell c) { return (c.v - north) * W + c.u - west; }
bool inside(Cell c) { return c.u >= west && c.u <= east && c.v >= north && c.v <= south; }
int angle(int a, int b) {
    int d = std::abs(a - b);
    return std::min(d, 8 - d);
}
int length(int dir, int pace) { return dir % 2 ? int(std::lround(pace * 1.4142)) : pace; }

struct Stage {
    int ticks{}, passes{};
    std::vector<uint8_t> wall = std::vector<uint8_t>(W * H);
    std::vector<uint8_t> cut;
    std::vector<int> nextCut;
    std::vector<Unit> units;
    std::vector<Hold> holds;
    std::vector<int> body = std::vector<int>(W * H, 1 << 30);

    Hold &hold(int t, Cell c) { return holds[size_t(t) * W * H + index(c)]; }

    // Nobody else holds c over [t, end).
    bool free(Cell c, int t, int end) {
        for (int k = t; k < end; ++k)
            if (hold(k, c).who >= 0) return false;
        return true;
    }
    bool enter(Cell c, int dir, int t, int end) {
        const Hold h = hold(t, c);
        if (h.who < 0) return free(c, t, end);
        // Close behind someone who is leaving it the same way.
        return h.dir >= 0 && angle(h.dir, dir) <= 1 && h.end <= end && free(c, h.end, end);
    }
    // Two people never pass through each other corner to corner.
    bool crosses(Cell c, int dir, int t) {
        if (dir % 2 == 0) return false;
        int a = hold(t, {c.u + du[dir], c.v}).who, b = hold(t, {c.u, c.v + dv[dir]}).who;
        return a >= 0 && a == b;
    }
    Cell place(int i, int t) const {
        const Unit &u = units[i];
        int k = std::clamp(t, u.on, u.off) - u.on;
        if (u.planned && t >= u.start) return u.at[k];
        return {int(std::lround(u.track[k].u)), int(std::lround(u.track[k].v))};
    }
    void claim(int i, bool take) {
        Unit &u = units[i];
        if (!u.planned) return;
        auto set = [&](int t, Cell c, Hold h) {
            Hold &now = hold(t, c);
            if (take && now.who < 0) now = h;
            if (!take && now.who == i) now = {};
        };
        size_t next = 0;
        for (int t = u.start; t < u.off;) {
            if (next < u.strides.size() && u.strides[next].from == t) {
                const Stride &s = u.strides[next++];
                int dir = 0;
                while (du[dir] != s.b.u - s.a.u || dv[dir] != s.b.v - s.a.v) ++dir;
                for (; t < s.to; ++t) {
                    set(t, s.a, {int16_t(i), int16_t(s.to), int8_t(dir)});
                    set(t, s.b, {int16_t(i), int16_t(s.to), -1});
                }
            } else
                set(t, u.at[t - u.on], {int16_t(i), 0, -1}), ++t;
        }
        if (u.body) {
            int k = index(u.at.back());
            body[k] = take ? std::min(body[k], u.off) : 1 << 30;
        }
    }

    bool plan(int i, bool strict) {
        Unit &u = units[i];
        const int n = u.off - u.on;
        std::vector<float> cost(size_t(n + 1) * states, inf);
        std::vector<int> from(size_t(n + 1) * states, -1);
        std::vector<Cell> base(n + 1);
        for (int k = 0; k <= n; ++k)
            base[k] = {int(std::lround(u.track[k].u)), int(std::lround(u.track[k].v))};
        std::vector<std::vector<const Hit *>> hits(n + 1);
        for (const Hit &h : u.hits)
            if (h.tick >= u.on && h.tick <= u.off) hits[h.tick - u.on].push_back(&h);
        auto away = [&](Cell c, int k) {
            float a = c.u - u.track[k].u, b = c.v - u.track[k].v, d = a * a + b * b;
            return .07f * d + (d > 4 ? .12f * (d - 4) : 0);
        };
        auto apart = [&](Cell c, int k) {
            float sum = 0;
            for (const Hit *h : hits[k]) {
                Cell o = place(h->other, h->tick);
                int d = std::max(std::abs(o.u - c.u), std::abs(o.v - c.v));
                sum += h->weight * (d == 0 ? 2 : float((d - 1) * (d - 1)));
            }
            return sum;
        };
        auto relax = [&](int k, Cell c, int dir, int gait, float value, int parent) {
            int a = c.u - base[k].u + reach, b = c.v - base[k].v + reach;
            if (a < 0 || b < 0 || a >= side || b >= side) return;
            size_t at = size_t(k) * states + ((b * side + a) * 8 + dir) * gaits + gait;
            if (value < cost[at]) cost[at] = value, from[at] = parent;
        };
        // Someone who comes out of the gate may wait inside for a place on the bridge.
        const int late = u.starts.size() > 1 ? std::min(n, 60) : 0;
        for (Cell c : u.starts)
            for (int k = 0; k <= late; ++k)
                relax(k, c, u.dir, standing, .12f * k, -1);
        constexpr float beam = 18;
        for (int k = 0; k < n; ++k) {
            const int t = u.on + k;
            float *row = &cost[size_t(k) * states];
            float best = *std::min_element(row, row + states);
            if (best == inf) continue;
            const int ideal = u.track[k].pace;
            for (int s = 0; s < states; ++s) {
                const float now = row[s];
                if (now > best + beam) continue;
                const int gait = s % gaits, dir = s / gaits % 8, spot = s / gaits / 8;
                const Cell c{base[k].u + spot % side - reach, base[k].v + spot / side - reach};
                const int parent = int(size_t(k) * states + s);
                const bool lying = body[index(c)] <= t;
                float blocked = 0;
                if (hold(t, c).who >= 0) {
                    if (strict) continue;
                    blocked = 12;
                }
                relax(k + 1, c, dir, standing,
                      now + away(c, k + 1) + apart(c, k + 1) + blocked + (gait < standing ? .9f : 0) +
                          (lying ? .25f : 0), parent);
                const int room = std::min(n - k, nextCut[t] - t);
                for (int d = 0; d < 8; ++d) {
                    const Cell to{c.u + du[d], c.v + dv[d]};
                    if (!inside(to) || wall[index(to)]) continue;
                    if (d % 2 && (wall[index({to.u, c.v})] || wall[index({c.u, to.v})])) continue;
                    float bend = turning[angle(dir, d)];
                    if (gait == standing) bend = .9f + .3f * bend;
                    for (int p = 0; p < int(paces.size()); ++p) {
                        const int pace = paces[p];
                        if (ideal ? pace * 10 < ideal * 6 || pace * 10 > ideal * 17 : pace < 4 || pace > 6) continue;
                        const int m = length(d, pace);
                        if (m > room) break;
                        float hard = blocked + (u.nextStand[k] < k + m ? u.still[u.nextStand[k]] : u.still[k]);
                        if (!free(c, t, t + m) || !enter(to, d, t, t + m) || crosses(c, d, t)) {
                            if (strict) continue;
                            hard += 12;
                        }
                        float value = now + bend + hard + (body[index(to)] <= t + m ? 1.5f : 0);
                        if (gait < standing) value += .35f * std::abs(gait - p);
                        if (ideal) value += .5f * std::abs(std::log(float(pace) / ideal));
                        // Along the stride: near the track, and in reach when a blow lands.
                        const int half = m / 2;
                        for (int q = 1; q <= m; ++q) value += away(q <= half ? c : to, k + q);
                        for (int q = 1; q <= m; ++q)
                            if (!hits[k + q].empty()) value += apart(q <= half ? c : to, k + q) + .8f;
                        relax(k + m, to, d, p, value, parent);
                    }
                }
            }
        }
        const float *last = &cost[size_t(n) * states];
        const float *best = std::min_element(last, last + states);
        if (*best == inf) return false;
        u.at.assign(n + 1, {});
        u.strides.clear();
        u.misses = 0;
        auto spot = [&](int s) {
            int k = s / states, c = s % states / gaits / 8;
            return std::pair<int, Cell>{k, {base[k].u + c % side - reach, base[k].v + c / side - reach}};
        };
        int s = n * states + int(best - last);
        for (;;) {
            auto [k, c] = spot(s);
            u.at[k] = c;
            int parent = from[s];
            if (parent < 0) {
                u.start = u.on + k;
                for (int q = 0; q < k; ++q) u.at[q] = c;
                break;
            }
            auto [j, a] = spot(parent);
            for (int q = j + 1; q < k; ++q) u.at[q] = q - j <= (k - j) / 2 ? a : c;
            if (!(a == c)) u.strides.push_back({u.on + j, u.on + k, a, c});
            s = parent;
        }
        std::reverse(u.strides.begin(), u.strides.end());
        u.planned = true;
        if (!strict)
            for (int t = u.start; t < u.off; ++t) u.misses += hold(t, u.at[t - u.on]).who >= 0;
        return true;
    }

    void read(std::istream &in) {
        std::string word;
        int n;
        in >> ticks >> passes >> word >> n;
        for (Cell c; n-- > 0 && in >> c.u >> c.v;) wall[index(c)] = 1;
        cut.assign(ticks + 2, 0);
        in >> word >> n;
        for (int t; n-- > 0 && in >> t;) cut[t] = 1;
        nextCut.assign(ticks + 2, ticks + 1);
        for (int t = ticks; t >= 0; --t) nextCut[t] = cut[t + 1] ? t + 1 : nextCut[t + 1];
        in >> word >> n;
        units.resize(n);
        for (Unit &u : units) {
            int k;
            in >> u.on >> u.off >> u.body >> u.dir >> word >> k;
            u.starts.resize(k);
            for (Cell &c : u.starts) in >> c.u >> c.v;
            in >> word >> k;
            u.stands.resize(k);
            for (auto &[a, b, w] : u.stands) in >> a >> b >> w;
            in >> word >> k;
            u.hits.resize(k);
            for (Hit &h : u.hits) in >> h.tick >> h.other >> h.weight;
            const int len = u.off - u.on;
            u.track.resize(len + 1);
            for (Mark &m : u.track) in >> m.u >> m.v >> m.pace;
            u.still.assign(len + 1, 0);
            u.nextStand.assign(len + 2, len + 1);
            for (auto [a, b, w] : u.stands)
                for (int t = std::max(a, u.on); t < std::min(b, u.off); ++t) u.still[t - u.on] = uint8_t(w);
            for (int q = len; q >= 0; --q)
                u.nextStand[q] = q < len && u.still[q + 1] ? q + 1 : u.nextStand[q + 1];
        }
        if (!in) throw std::runtime_error("short input");
        holds.assign(size_t(ticks + 2) * W * H, {});
    }
    void run() {
        for (int pass = 0; pass < passes; ++pass)
            for (int i = 0; i < int(units.size()); ++i) {
                claim(i, false);
                if (!plan(i, true) && !plan(i, false))
                    throw std::runtime_error("no walk for unit " + std::to_string(i));
                claim(i, true);
            }
        for (int i = 0; i < int(units.size()); ++i) {
            const Unit &u = units[i];
            std::cout << "unit " << i << ' ' << u.start << ' ' << u.at[u.start - u.on].u << ' '
                      << u.at[u.start - u.on].v << ' ' << u.strides.size() << ' ' << u.misses << '\n';
            for (const Stride &s : u.strides)
                std::cout << s.from << ' ' << s.to << ' ' << s.a.u << ' ' << s.a.v << ' ' << s.b.u << ' ' << s.b.v
                          << '\n';
        }
    }
};
} // namespace

int main() try {
    std::ios::sync_with_stdio(false);
    Stage stage;
    stage.read(std::cin);
    stage.run();
} catch (const std::exception &e) {
    std::cerr << e.what() << '\n';
    return 1;
}
