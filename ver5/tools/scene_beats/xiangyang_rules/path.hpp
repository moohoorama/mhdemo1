#pragma once

#include <algorithm>
#include <array>
#include <cmath>
#include <vector>

struct Pos {
    int x, y;
};
// The x range of the bridge over the moat (y 109-121), as the scenario sets it.
inline int bridgeWest = 54, bridgeEast = 76;

class Planner {
    static constexpr int horizon = 8, limit = 64;
    struct Reservation {
        int tick;
        std::vector<Pos> path;
        Pos at(int t) const { return path[std::clamp(t - tick, 0, int(path.size()) - 1)]; }
    };
    std::vector<Reservation> reservations;

    static bool walkable(Pos p) {
        return -60 <= p.x && p.x <= 260 && -40 <= p.y && p.y <= 175 &&
               (p.y < 109 || p.y > 121 || (bridgeWest <= p.x && p.x <= bridgeEast));
    }

    // Minimise |r + t*v|² over [0,1] in relative coordinates.
    static bool collision(Pos a, Pos b, Pos c, Pos d) {
        int x = b.x - d.x, y = b.y - d.y;
        int end = x * x + y * y;
        if (end < 16) return true;
        if (end >= 24) return false; // valid start, |v|² <= 8
        int vx = x - (a.x - c.x), vy = y - (a.y - c.y);
        int projection = x * vx + y * vy, vv = vx * vx + vy * vy;
        return projection > 0 && projection < vv && (end - 16) * vv < projection * projection;
    }

    struct Step {
        Pos from, to;
    };
    std::array<std::vector<Step>, horizon> nearby;

    bool freeStep(int t, Pos from, Pos to) const {
        for (auto s : nearby[t])
            if (collision(from, to, s.from, s.to)) return false;
        return true;
    }

    struct Node {
        Pos p, dir;
        int t, parent;
        double cost, score;
    };
    static double turn(Pos a, Pos b, bool horse) {
        if (!(a.x || a.y) || !(b.x || b.y)) return 0;
        int dot = a.x * b.x + a.y * b.y, cross = a.x * b.y - a.y * b.x;
        double penalty = dot > 0 ? (cross ? 0.42 : 0) : dot == 0 ? 1.2 : cross ? 1.8 : 2.2;
        return horse ? 2 * penalty : penalty;
    }

  public:
    explicit Planner(int unitCount) : reservations(unitCount) {}

    void reserve(int id, int tick, const std::vector<Pos> &path) {
        reservations[id] = {tick, path};
    }
    void clear(int id) { reservations[id].path.clear(); }

    std::vector<Pos> plan(int id, int tick, Pos start, Pos target, Pos previousDirection,
                          double speed, bool horse) {
        // Only replan from a reserved stop. Staying here is always safe.
        if (start.x == target.x && start.y == target.y) return std::vector<Pos>(horizon + 1, start);
        int last = tick + horizon;
        for (auto &list : nearby)
            list.clear();
        for (auto &r : reservations) {
            if (r.path.empty()) continue;
            last = std::max(last, r.tick + int(r.path.size()) - 1);
            Pos p = r.at(tick);
            if (std::max(std::abs(p.x - start.x), std::abs(p.y - start.y)) > 2 * horizon + 4)
                continue;
            for (int t = 0; t < horizon; ++t) {
                Pos q = r.at(tick + t + 1);
                if (std::max(std::abs(q.x - start.x), std::abs(q.y - start.y)) <= t + 5)
                    nearby[t].push_back({p, q});
                p = q;
            }
        }
        auto canStop = [&](Pos p, int t) {
            for (; t < horizon; ++t)
                if (!freeStep(t, p, p)) return false;
            for (int k = tick + horizon; k < last; ++k)
                for (auto &r : reservations)
                    if (!r.path.empty() && collision(p, p, r.at(k), r.at(k + 1))) return false;
            return true;
        };

        // Absolute tick keeps each unit's gait continuous across replans.
        bool move[horizon];
        double phase = (id * 37 % 101) / 101.0;
        for (int t = 0; t < horizon; ++t)
            move[t] =
                std::floor((tick + t + 1) * speed + phase) > std::floor((tick + t) * speed + phase);

        constexpr int width = 2 * horizon + 1;
        bool closed[horizon + 1][width][width] = {};
        Node nodes[1 + 9 * limit];
        int open[1 + 9 * limit], count = 1, size = 1;
        nodes[0] = {start, previousDirection, 0, -1, 0, 0};
        open[0] = 0;
        auto worse = [&](int a, int b) { return nodes[a].score > nodes[b].score; };
        int best = 0;
        double bestScore = 1e30;
        for (int expanded = 0; size && expanded < limit;) {
            std::pop_heap(open, open + size, worse);
            int index = open[--size];
            const Node &n = nodes[index];
            bool &seen = closed[n.t][n.p.x - start.x + horizon][n.p.y - start.y + horizon];
            if (seen) continue;
            seen = true;
            ++expanded;
            bool arrived = n.p.x == target.x && n.p.y == target.y;
            if (arrived || n.t == horizon) {
                if (canStop(n.p, n.t)) {
                    best = index;
                    break;
                }
                if (n.t == horizon) continue;
            }
            double stopScore = n.score + horizon - n.t;
            if (index && stopScore < bestScore && canStop(n.p, n.t)) {
                best = index;
                bestScore = stopScore;
            }
            int step = move[n.t] ? 1 : 0;
            for (int dx = -step; dx <= step; ++dx) {
                for (int dy = -step; dy <= step; ++dy) {
                    Pos p{n.p.x + dx, n.p.y + dy};
                    if (!walkable(p) || !freeStep(n.t, n.p, p)) continue;
                    Pos dir{dx, dy};
                    double cost = n.cost + (dx && dy ? 1.4142 : 1) + turn(n.dir, dir, horse);
                    int x = std::abs(p.x - target.x), y = std::abs(p.y - target.y);
                    double distance = std::max(x, y) + 0.4142 * std::min(x, y);
                    double score = cost + 1.7 * distance;
                    nodes[count] = {p, dx || dy ? dir : n.dir, n.t + 1, index, cost, score};
                    open[size++] = count++;
                    std::push_heap(open, open + size, worse);
                }
            }
        }
        std::vector<Pos> path(horizon + 1, nodes[best].p);
        for (int i = best; i >= 0; i = nodes[i].parent)
            path[nodes[i].t] = nodes[i].p;
        return path;
    }
};
