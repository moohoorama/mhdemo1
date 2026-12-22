// Offline Xiangyang scene rehearsal. The scoring pass never supplies input to actors.
#include "path.hpp"
#include <algorithm>
#include <cmath>
#include <fstream>
#include <iostream>
#include <map>
#include <numeric>
#include <random>
#include <sstream>
#include <stdexcept>
#include <string>
#include <vector>

namespace {
constexpr int hz = 10, exitX = 220, north = -40;
constexpr double south = 1.5707963267948966, pi = 3.141592653589793;
// The near end of the bridge out of the city gate.
constexpr Pos gate{65, 101};
enum Team { Shu, Cao, Cai, Folk };
const std::string teams[] = {"shu", "cao", "cai", "folk"};
enum Status { Active, Fallen, Escaped, Waiting };
struct Combat {
    int hp, block, cooldown;
};
struct Unit {
    Team team;
    std::string name, group, band;
    Pos pos{}, slot{}, offset{}, dir{}, home{};
    int delay{}, hp{}, available{}, ready{}, impact{-1}, victim{-1}, start{};
    // The enemy this fighter has chosen, and since when.
    int mark{-1}, markSince{}, lastStrike{-1}, ban{-1}, banUntil{};
    Status state = Waiting;
    double face{}, speed{}, lag{};
    bool moved{};
    std::vector<Pos> route;
    // This unit's own share of each beat's spread.
    std::vector<std::pair<double, double>> jitter;
    // Its own way through the opening, as (tick, place) stops walked in turn; it keeps to
    // the script until the last stop.
    std::vector<std::pair<int, Pos>> path;
    bool hero() const { return !name.empty(); }
    bool horse() const { return team == Cao || name == "장비" || name == "조운"; }
    bool friendly() const { return team == Shu || team == Folk; }
    double reach() const { return horse() ? 6.5 : 5.9; }
};
struct Timing {
    int advance, cao, gate, east, retreat, end;
};
struct Hit {
    int tick, attacker, target, damage;
};
// A scripted move of the opening: every unit of the groups walks (dx, dy) over the
// duration, each starting up to `spread` ticks late.
struct Beat {
    std::vector<std::string> groups;
    int start, length;
    double dx, dy, jx, jy, spread;
    bool turn;
};
// A hero and the soldiers who follow him. The band charges toward `goal` at `sortie` and
// fights near it; one that intercepts turns on the garrison `react` ticks after the gate opens,
// one that rescues so long after the garrison's first blow at a refugee.
struct Band {
    int hero{-1}, sortie{}, react{-1}, turned{-1};
    bool rescue{};
    Pos goal{};
};
struct Score {
    int early{}, dead{}, folkEarly{}, folkDead{}, east{}, shu{}, folk{}, heroesDead{}, contact{-1};
    int caoDead{}, caiDead{}, plans{}, firstDeath{-1}, firstFolkDeath{-1}, firstCao{-1};
    // Rider-ticks after a rider's first blow, and those spent within striking distance.
    long riderTicks{}, riderEngaged{};
    // Rider-ticks with a refugee within reach of a charge, and those with a soldier in between.
    long exposed{}, screened{};
    std::vector<long> ownTicks, ownEngaged;
};
int ticks(std::istringstream &line) {
    double s;
    if (!(line >> s) || !std::isfinite(s) || s < 0 || s > 600)
        throw std::runtime_error("invalid time");
    return int(std::round(s * hz));
}
double distance(Pos a, Pos b) { return std::hypot(a.x - b.x, a.y - b.y); }
double bearing(Pos a, Pos b) { return std::atan2(b.y - a.y, b.x - a.x); }
bool valid(Pos p) {
    return p.x >= -60 && p.x <= 260 && p.y >= north && p.y <= 175 &&
           (p.y < 109 || p.y > 121 || (p.x >= bridgeWest && p.x <= bridgeEast));
}
// Distance from c to the segment ab.
double segment(Pos a, Pos b, Pos c) {
    double vx = b.x - a.x, vy = b.y - a.y, wx = c.x - a.x, wy = c.y - a.y;
    double s = std::clamp((vx * wx + vy * wy) / std::max(1e-9, vx * vx + vy * vy), 0.0, 1.0);
    return std::hypot(wx - s * vx, wy - s * vy);
}
struct Scene {
    Timing time{};
    Score score;
    std::map<Team, Combat> combat{
        {Shu, {3, 34, 10}}, {Cao, {4, 26, 10}}, {Cai, {3, 26, 10}}, {Folk, {2, 0, 10}}};
    Combat heroCombat{20, 52, 8};
    // How close a refugee must come for the gate garrison to turn aside and cut him down, and
    // how far from its gate it goes after anyone.
    double hunt = 0, range = 90;
    // The same once Liu Bei's army withdraws: the garrison joins the pursuit.
    double pursuit = 0;
    // How close an enemy must come before a refugee runs from it.
    double flee = 19;
    // A fighter takes on enemies this close; a soldier only those this close to his hero.
    double acquire = 24, leash = 30;
    // The riders give up the pursuit this many ticks after the order to withdraw.
    int chase = 1 << 20;
    // 유비 and his band stand against the riders this many ticks after the order to withdraw,
    // giving ground slowly, before they go after the refugees.
    int stand = 0;
    // Where 유비 stood at the order to withdraw, and the tick of the first blow at a refugee.
    int line = 0, cut = -1;
    std::map<std::string, Band> bands;
    std::vector<int> load;
    std::vector<Unit> units;
    std::vector<Hit> hits;
    std::vector<Beat> beats;
    // Groups whose script ends before the sortie.
    std::map<std::string, int> release;
    std::vector<std::pair<std::string, double>> events;
    // The first tick a man of the garrison stands on the near bank.
    int out = -1;
    // Where the refugees are, on average.
    Pos refuge{};
    bool refugees = false;
    // The x the rear of the refugees has reached (a quarter of them are further west).
    int tail = exitX + 8;
    // Where the refugees go to make way for the host, as named by the scenario.
    std::string layout = "return";
    std::mt19937 random;
    explicit Scene(const char *file, unsigned seed) : random(seed) {
        std::ifstream input(file);
        if (!input) throw std::runtime_error("cannot open scenario");
        Pos offset{};
        for (std::string s; std::getline(input, s);) {
            std::istringstream line(s.substr(0, s.find('#')));
            std::string team;
            if (!(line >> team)) continue;
            if (team == "timing") {
                time = {ticks(line), ticks(line), ticks(line),
                        ticks(line), ticks(line), ticks(line)};
                continue;
            }
            if (team == "event") {
                std::string name;
                double at;
                if (!(line >> name >> at) || at < 0) throw std::runtime_error("bad event: " + s);
                events.emplace_back(name, at);
                continue;
            }
            if (team == "beat") {
                // beat groups start duration dx dy jitterX jitterY startJitter wall|move
                Beat b{};
                std::string groups, face, group;
                double spread;
                if (!(line >> groups)) throw std::runtime_error("bad beat: " + s);
                b.start = ticks(line);
                b.length = ticks(line);
                if (!(line >> b.dx >> b.dy >> b.jx >> b.jy >> spread >> face) || b.length < 1 ||
                    (face != "wall" && face != "move") || spread < 0 || spread > 5)
                    throw std::runtime_error("bad beat: " + s);
                for (std::istringstream list(groups); std::getline(list, group, ',');)
                    b.groups.push_back(group);
                b.spread = spread * hz;
                b.turn = face == "move";
                beats.push_back(b);
                continue;
            }
            if (team == "layout") {
                if (!(line >> layout)) throw std::runtime_error("bad layout: " + s);
                continue;
            }
            if (team == "bridge") {
                if (!(line >> bridgeWest >> bridgeEast) || bridgeWest < 54 || bridgeEast > 76 || bridgeWest > bridgeEast)
                    throw std::runtime_error("bad bridge: " + s);
                continue;
            }
            if (team == "path") {
                // path seconds x y [seconds x y ...]: stops for the unit on the line above.
                if (units.empty() || !units.back().friendly()) throw std::runtime_error("path without a unit: " + s);
                auto &stops = units.back().path;
                for (Pos p; line >> std::ws, !line.eof();) {
                    int at = ticks(line);
                    if (!(line >> p.x >> p.y) || !valid(p) || (!stops.empty() && at < stops.back().first))
                        throw std::runtime_error("bad path: " + s);
                    stops.emplace_back(at, p);
                }
                if (stops.size() < 2) throw std::runtime_error("bad path: " + s);
                units.back().slot = stops.back().second;
                continue;
            }
            if (team == "release") {
                std::string group;
                if (!(line >> group)) throw std::runtime_error("bad release: " + s);
                release[group] = ticks(line);
                continue;
            }
            if (team == "band") {
                // band name seconds goalX goalY [intercept secondsAfterGate | rescue secondsAfterFirstCut]
                std::string name, word;
                Band b;
                if (!(line >> name)) throw std::runtime_error("bad band: " + s);
                b.sortie = ticks(line);
                if (!(line >> b.goal.x >> b.goal.y) || !valid(b.goal) || bands.count(name))
                    throw std::runtime_error("bad band: " + s);
                if (line >> word) {
                    if (word != "intercept" && word != "rescue") throw std::runtime_error("bad band: " + s);
                    b.rescue = word == "rescue";
                    b.react = ticks(line);
                }
                bands[name] = b;
                events.emplace_back("sortie_" + name, b.sortie / double(hz));
                continue;
            }
            if (team == "melee") {
                if (!(line >> acquire >> leash) || acquire < 6 || acquire > 80 || leash < 6 || leash > 120)
                    throw std::runtime_error("bad melee: " + s);
                continue;
            }
            if (team == "chase") {
                chase = ticks(line);
                continue;
            }
            if (team == "stand") {
                stand = ticks(line);
                continue;
            }
            if (team == "hunt") {
                if (!(line >> hunt >> range) || hunt < 0 || range < hunt || range > 200)
                    throw std::runtime_error("bad hunt: " + s);
                if (!(line >> pursuit)) pursuit = range;
                if (pursuit < range || pursuit > 400) throw std::runtime_error("bad hunt: " + s);
                continue;
            }
            if (team == "flee") {
                if (!(line >> flee) || flee < 0 || flee > 60) throw std::runtime_error("bad flee: " + s);
                continue;
            }
            if (team == "formation") {
                if (!(line >> offset.x >> offset.y) || !valid(offset))
                    throw std::runtime_error("bad formation anchor: " + s);
                continue;
            }
            if (team == "combat") {
                // combat side|hero hp block% cooldownTicks
                std::string side;
                Combat c{};
                if (!(line >> side >> c.hp >> c.block >> c.cooldown) || c.hp < 1 || c.hp > 99 ||
                    c.block < 0 || c.block > 95 || c.cooldown < 6 || c.cooldown > 40)
                    throw std::runtime_error("bad combat line: " + s);
                if (side == "hero")
                    heroCombat = c;
                else {
                    auto it = std::find(std::begin(teams), std::end(teams), side);
                    if (it == std::end(teams)) throw std::runtime_error("bad combat side: " + s);
                    combat[Team(it - teams)] = c;
                }
                continue;
            }
            Unit u;
            auto it = std::find(std::begin(teams), std::end(teams), team);
            if (it == std::end(teams) || !(line >> u.pos.x >> u.pos.y >> u.offset.x >> u.offset.y) ||
                !valid(u.pos))
                throw std::runtime_error("bad deployment: " + s);
            if (u.offset.x < -320 || u.offset.x > 320 || u.offset.y < -175 || u.offset.y > 175)
                throw std::runtime_error("bad formation offset: " + s);
            u.slot = {u.offset.x + offset.x, u.offset.y + offset.y};
            u.team = Team(it - teams);
            // A soldier's offset is his place beside his hero, not a place on the ground.
            if (u.team != Shu && !valid(u.slot)) throw std::runtime_error("blocked formation slot: " + s);
            u.delay = ticks(line);
            if (!(line >> u.group >> u.band)) throw std::runtime_error("missing group or band: " + s);
            if (u.group == "-") u.group.clear();
            if (u.band == "-") u.band.clear();
            line >> u.name;
            if (u.hero() &&
                (u.team != Shu || (u.name != "유비" && u.name != "장비" && u.name != "조운")))
                throw std::runtime_error("unexpected hero: " + s);
            if ((u.team == Shu) != bands.count(u.band))
                throw std::runtime_error("Liu Bei's men, and only they, follow a declared band: " + s);
            if (u.hero()) {
                if (bands[u.band].hero >= 0) throw std::runtime_error("two heroes lead a band: " + s);
                bands[u.band].hero = int(units.size());
            }
            u.face = u.friendly() ? 1.57 : (u.team == Cao ? 0 : -1.57);
            // The refugees go at four fifths of a foot soldier's pace.
            constexpr double foot = .67;
            u.speed = (u.horse() ? .94 : u.team == Folk ? .8 * foot : foot) * (.93 + double(random() % 14) / 100);
            // Where the host makes a stand for them, one in six cannot keep up.
            if (stand && u.team == Folk && score.folk % 6 == 1) u.speed *= .66;
            for (const auto &v : units)
                if (distance(u.pos, v.pos) < 4) throw std::runtime_error("overlap: " + s);
            units.push_back(u);
            score.shu += u.team == Shu;
            score.folk += u.team == Folk;
        }
        for (const auto &[name, b] : bands)
            if (b.hero < 0) throw std::runtime_error("band without a hero: " + name);
        if (chase < 0) throw std::runtime_error("bad chase");
        if (!(time.advance < time.gate && time.cao < time.gate && time.gate < time.retreat &&
              time.east < time.end && time.retreat < time.end && time.end >= 10 && score.folk &&
              score.shu))
            throw std::runtime_error("invalid timing or missing units");
        std::uniform_real_distribution<double> unit(0, 1);
        for (auto &u : units) {
            u.hp = (u.hero() ? heroCombat : combat[u.team]).hp;
            u.home = u.pos;
            u.lag = unit(random);
            for (const Beat &b : beats)
                u.jitter.emplace_back((2 * unit(random) - 1) * b.jx, (2 * unit(random) - 1) * b.jy);
        }
        load.assign(units.size(), 0);
        score.ownTicks.assign(units.size(), 0);
        score.ownEngaged.assign(units.size(), 0);
    }
    const Combat &stats(const Unit &u) const { return u.hero() ? heroCombat : combat.at(u.team); }
    int released(const std::string &group) const {
        auto it = release.find(group);
        return it == release.end() ? time.advance : it->second;
    }
    // Until the sortie the friendly side plays the opening's beats.
    bool scripted(const Unit &u, int t) const {
        if (!u.path.empty()) return t < u.path.back().first;
        return u.friendly() && t < released(u.group) + u.delay;
    }
    bool moves(const Beat &b, const Unit &u) const {
        return !u.group.empty() && std::find(b.groups.begin(), b.groups.end(), u.group) != b.groups.end();
    }
    Pos script(const Unit &u, int t) const {
        double x = u.home.x, y = u.home.y;
        for (int k = 0; k < int(beats.size()); ++k) {
            const Beat &b = beats[k];
            if (!moves(b, u)) continue;
            double s = std::clamp((t - b.start - b.spread * u.lag) / b.length, 0.0, 1.0);
            s = s < .5 ? 2 * s * s : 1 - (2 - 2 * s) * (2 - 2 * s) / 2;
            x += s * (b.dx + u.jitter[k].first);
            y += s * (b.dy + u.jitter[k].second);
        }
        // Along its own path, from wherever the beats left it.
        const auto &p = u.path;
        if (!p.empty() && t > p.front().first) {
            int k = 1;
            while (k + 1 < int(p.size()) && t >= p[k].first) ++k;
            double s = std::clamp(double(t - p[k - 1].first) / std::max(1, p[k].first - p[k - 1].first), 0.0, 1.0);
            x += p[k - 1].second.x + s * (p[k].second.x - p[k - 1].second.x) - p.front().second.x;
            y += p[k - 1].second.y + s * (p[k].second.y - p[k - 1].second.y) - p.front().second.y;
        }
        return {int(std::lround(x)), int(std::lround(y))};
    }
    // Facing the wall while scripted, unless a beat has set the unit walking away.
    bool facesWall(const Unit &u, int t) const {
        if (!u.path.empty() && t >= u.path.front().first) return false;
        return scripted(u, t) && std::none_of(beats.begin(), beats.end(), [&](const Beat &b) {
                   return b.turn && moves(b, u) && t >= b.start + b.spread * u.lag;
               });
    }
    bool hostile(const Unit &u, const Unit &v) const {
        if (v.state != Active || v.friendly() == u.friendly()) return false;
        // The cavalry is after Liu Bei's army; the refugees are the garrison's victims.
        return !(u.team == Cao && v.team == Folk);
    }
    int nearest(const Unit &u) const {
        int found = -1;
        double best = 1e9;
        for (int j = 0; j < int(units.size()); ++j)
            if (hostile(u, units[j])) {
                double d = distance(u.pos, units[j].pos);
                if (d < best) best = d, found = j;
            }
        return found;
    }
    // Where unit j will be k ticks from now by its own plan.
    Pos ahead(int j, int t, int k) const {
        const Unit &v = units[j];
        int step = t + k - v.start;
        if (v.route.empty() || step < 0) return v.pos;
        return v.route[std::min(step, int(v.route.size()) - 1)];
    }
    // The zealot's choice: the closest enemy the filter allows, shunning one already
    // surrounded so that a press spreads round its targets; `urgency` adds how close the
    // enemy is to the refugees.
    template <class Allowed> int choose(int i, int t, Allowed allowed, double urgency = 0) const {
        const Unit &u = units[i];
        int found = -1;
        double best = 1e9;
        for (int j = 0; j < int(units.size()); ++j) {
            const Unit &v = units[j];
            if (!hostile(u, v) || !allowed(j)) continue;
            double cost = distance(u.pos, v.pos) + (refugees ? urgency * distance(v.pos, refuge) : 0);
            int taken = load[j] - (u.mark == j), seats = v.hero() ? 3 : 2;
            cost += taken < seats ? 3 * taken : 25 + 12 * (taken - seats);
            if (j == u.ban && t < u.banUntil) cost += 60;
            if (j == u.mark) cost -= 3;
            if (cost < best) best = cost, found = j;
        }
        return found;
    }
    void setMark(int i, int j, int t) {
        Unit &u = units[i];
        if (u.mark == j) return;
        if (u.mark >= 0) --load[u.mark];
        u.mark = j;
        u.markSince = t;
        if (j >= 0) ++load[j];
    }
    // A free spot within striking distance of `at`, as near the attacker's side as possible.
    Pos seat(int i, int j, Pos at) const {
        const Unit &u = units[i];
        double base = bearing(at, u.pos), r = 5.2;
        Pos first{};
        bool any = false;
        for (int k : {0, 1, -1, 2, -2, 3, -3, 4}) {
            double a = base + k * pi / 4;
            Pos p{at.x + int(std::lround(r * std::cos(a))), at.y + int(std::lround(r * std::sin(a)))};
            if (!valid(p)) continue;
            // Where 유비 is to make a stand the riders press on from the west and never close the way out behind him.
            if (stand && u.team == Cao && p.x > at.x + 1) continue;
            if (!any) first = p, any = true;
            bool taken = false;
            for (int w = 0; w < int(units.size()) && !taken; ++w)
                taken = w != i && w != j && units[w].state == Active && distance(units[w].pos, p) < 3.6;
            if (!taken) return p;
        }
        return any ? first : at;
    }
    // Go for unit j, leading it by where it is heading; strike it once within reach.
    Pos engage(int i, int j, int t, int &victim) {
        setMark(i, j, t);
        if (distance(units[i].pos, units[j].pos) <= units[i].reach()) victim = j;
        return seat(i, j, ahead(j, t, units[i].horse() ? 6 : 4));
    }
    void strike(int t, int i, Planner &planner) {
        Unit &u = units[i];
        Unit &v = units[u.victim];
        if (v.state != Active || distance(u.pos, v.pos) > u.reach()) return;
        u.face = bearing(u.pos, v.pos);
        // A rider's first blow lands with the weight of the charge behind it.
        bool charge = u.team == Cao && u.lastStrike < 0;
        u.lastStrike = t;
        if ((u.team == Cai || v.team == Cai) && score.contact < 0) {
            score.contact = t;
            score.early = score.dead;
            score.folkEarly = score.folkDead;
        }
        if ((u.team == Cao || v.team == Cao) && score.firstCao < 0) score.firstCao = t;
        int block = stats(v).block;
        bool back = std::cos(v.face - bearing(v.pos, u.pos)) < 0;
        if (back) block /= 3;
        auto once = [&](const char *name) {
            if (std::none_of(events.begin(), events.end(), [&](const auto &e) { return e.first == name; }))
                events.emplace_back(name, t / double(hz));
        };
        // The riders the turned band left behind fall on its back.
        if (back && u.team == Cao && v.team == Shu && bands.at(v.band).turned >= 0) once("rear");
        // The garrison's first blow at a refugee.
        if (u.team == Cai && v.team == Folk) {
            once("cut");
            if (cut < 0) cut = t;
        }
        int damage = int(random() % 100) < block ? 0 : u.hero() || charge ? 2 : 1;
        hits.push_back({t, i, u.victim, damage});
        v.hp = std::max(0, v.hp - damage);
        if (v.hp) return;
        v.state = Fallen;
        setMark(u.victim, -1, t);
        planner.clear(u.victim);
        score.dead += v.team == Shu;
        score.heroesDead += v.hero();
        score.folkDead += v.team == Folk;
        score.caoDead += v.team == Cao;
        score.caiDead += v.team == Cai;
        if (score.firstDeath < 0 && v.team == Shu) score.firstDeath = t;
        if (score.firstFolkDeath < 0 && v.team == Folk) score.firstFolkDeath = t;
    }
    // A: a band charges out after its hero, every man taking the nearest enemy near his hero;
    // once the garrison is out, an intercepting band runs at it past the riders.
    Pos soldier(int t, int i, int &victim, bool &press) {
        Unit &u = units[i];
        const Band &b = bands.at(u.band);
        const Unit &hero = units[b.hero];
        if (t < b.sortie) {
            setMark(i, -1, t);
            return u.pos;
        }
        if (b.turned >= 0) {
            // The man of the garrison nearest the refugees comes first.
            int j = choose(i, t, [&](int j) { return units[j].team == Cai; }, .6);
            if (j >= 0) {
                Pos at = engage(i, j, t, victim), c = units[j].pos;
                // Riders in reach are struck only when they block the way.
                press = victim >= 0 && units[victim].team == Cai;
                // Still far off, run for the ground between it and the refugees to cut it off.
                if (refugees && distance(u.pos, c) > 16) {
                    double a = bearing(c, refuge);
                    at = {c.x + int(std::lround(10 * std::cos(a))), c.y + int(std::lround(10 * std::sin(a)))};
                }
                // Nobody of Liu Bei's goes into the city.
                at.y = std::min(at.y, 106);
                return at;
            }
        }
        // A hero keeps to the ground he was sent to; his men to the enemies near him.
        int j = choose(i, t, [&](int j) {
            Pos p = units[j].pos;
            return distance(u.pos, p) < acquire &&
                   (u.hero() ? distance(b.goal, p) < acquire + 12 : distance(hero.pos, p) < leash);
        });
        // A hero at his goal with nobody close looks further rather than stand idle.
        if (j < 0 && u.hero() && distance(u.pos, b.goal) < 8)
            j = choose(i, t, [&](int j) { return distance(b.goal, units[j].pos) < 2.5 * acquire; });
        if (j >= 0) return engage(i, j, t, victim);
        setMark(i, -1, t);
        if (u.hero()) return b.goal;
        return {hero.pos.x + u.offset.x, hero.pos.y + u.offset.y};
    }
    // D: ordered back, everyone makes east, a soldier swinging at a pursuer only every other
    // time his arm is ready or when cut off; a hero cuts his way through. For a while 장비
    // and 조운 turn on the closest pursuer while men of their band are still behind them.
    Pos withdraw(int t, int i, int enemy, double d, int &victim, bool &press) {
        Unit &u = units[i];
        press = t >= u.ready + (u.hero() ? 0 : stats(u).cooldown);
        // 유비 goes first, with the hindmost refugees, and does not stop to fight; 장비 and 조운 hold
        // the rear and never pass him.
        if (t < time.retreat + stand && u.band == "liubei") {
            const Unit &lord = units[bands.at("liubei").hero];
            int j = choose(i, t, [&](int j) {
                Pos p = units[j].pos;
                return distance(u.pos, p) < (u.hero() ? 14 : acquire) && (u.hero() || distance(lord.pos, p) < leash);
            });
            if (j >= 0) {
                press = true;
                return engage(i, j, t, victim);
            }
            setMark(i, -1, t);
            if (u.hero()) return {line + (t - time.retreat) / 5, u.pos.y};
            return {lord.pos.x + u.offset.x, std::clamp(lord.pos.y + u.offset.y, north + 10, 104)};
        }
        if (u.name == "유비") {
            setMark(i, -1, t);
            press = false;
            return {std::min(exitX + 8, tail + 6), std::clamp(u.pos.y, north + 10, 104)};
        }
        if (u.hero()) {
            const Unit &lord = units[bands.at("liubei").hero];
            // 조운 cuts his way to his lord's side while he makes his stand.
            if (u.name == "조운" && t < time.retreat + stand && std::abs(u.pos.y - lord.pos.y) > 20) {
                setMark(i, -1, t);
                press = false;
                return {lord.pos.x - 8, lord.pos.y - 15};
            }
            if (u.pos.x > lord.pos.x - 24) {
                if (enemy >= 0 && d < 24) {
                    press = true;
                    return engage(i, enemy, t, victim);
                }
                setMark(i, -1, t);
                return u.pos;
            }
        }
        bool rear = u.horse() && t < time.retreat + 12 * hz &&
                    std::any_of(units.begin(), units.end(), [&](const Unit &v) {
                        return v.band == u.band && !v.hero() && v.state == Active &&
                               v.pos.x < u.pos.x - 4 && distance(u.pos, v.pos) < 30;
                    });
        if (rear && enemy >= 0 && d < 12) {
            press = true;
            return engage(i, enemy, t, victim);
        }
        setMark(i, -1, t);
        // 조운 closes up behind 유비, near enough to be seen covering him.
        int y = u.pos.y;
        if (u.name == "조운") y = std::max(y, units[bands.at("liubei").hero].pos.y - 14);
        // Nobody goes ahead of the refugees: the host keeps behind their rear and so is held
        // to their pace, fighting off whoever catches up.
        return {std::min(exitX + 8, tail - 6), std::clamp(y, north + 10, 104)};
    }
    // In the pursuit nobody rides back west for somebody he has passed.
    bool onward(int t, const Unit &u, const Unit &v) const {
        return t < time.retreat || v.pos.x > u.pos.x - 12;
    }
    void decide(int t, int i, Planner &planner) {
        Unit &u = units[i];
        int enemy = nearest(u);
        Pos foe = enemy < 0 ? u.pos : units[enemy].pos;
        double d = enemy < 0 ? 10000 : distance(u.pos, foe);
        Pos target = u.slot;
        int victim = u.team != Folk && d <= u.reach() ? enemy : -1;
        bool press = true;
        double speed = u.speed;
        if (scripted(u, t)) {
            // Head for where the script will be when this plan runs out, at its pace.
            target = script(u, t + 8);
            double need = std::max(std::abs(target.x - u.pos.x), std::abs(target.y - u.pos.y)) / 8.0;
            speed = std::clamp(need, .2, 1.0);
            victim = -1;
        } else if (u.team == Folk) {
            // C: the refugees keep to their places behind the host until told to run east, and
            // run from anyone close.
            bool east = t >= time.east + std::min(3, u.delay);
            if (east)
                target = {exitX + 8, std::clamp(u.pos.y, north + 10, 104)};
            else {
                double need = std::max(std::abs(target.x - u.pos.x), std::abs(target.y - u.pos.y)) / 8.0;
                speed = std::clamp(need, .2, u.speed);
            }
            if (d < flee) {
                double a = bearing(foe, u.pos);
                target = {u.pos.x + int(16 * std::cos(a)) + (east ? 13 : 0),
                          std::clamp(u.pos.y + int(17 * std::sin(a)), north + 10, 104)};
                speed = u.speed;
            }
        } else if (u.team == Shu) {
            target = t >= time.retreat ? withdraw(t, i, enemy, d, victim, press)
                                       : soldier(t, i, victim, press);
            // Once he goes, 유비 rides rather than keeps to his men's pace.
            if (stand && u.name == "유비" && t >= time.retreat + stand) speed = .86;
        } else if (u.team == Cao) {
            // B: every rider rides for his wave's goal and takes the closest of Liu Bei's men
            // he meets that is not already surrounded; once he has fought, he looks anywhere.
            int stale = t - std::max(u.lastStrike, u.markSince);
            if (u.mark >= 0 && stale > 30 && distance(u.pos, units[u.mark].pos) > u.reach()) {
                u.ban = u.mark;
                u.banUntil = t + 50;
            }
            bool loose = u.lastStrike >= 0 || distance(u.pos, u.slot) < 10;
            int j = choose(i, t, [&](int j) { return onward(t, u, units[j]) && (loose || distance(u.pos, units[j].pos) < acquire); });
            if (t >= time.retreat + chase) {
                // The pursuit is over: the riders rein in and ride back west.
                setMark(i, -1, t);
                victim = -1;
                target = {u.pos.x - 30, u.pos.y};
            } else if (j >= 0)
                target = engage(i, j, t, victim);
            else if (t >= time.retreat)     // nobody left before him: on east, not back to his wave's goal
                target = {std::max(u.slot.x, u.pos.x + 20), u.pos.y};
        } else {
            // B: the garrison goes for Liu Bei's men within `range` of its gate, cutting down
            // any refugee who comes within `hunt` on the way, and uses the bridge to get out of
            // the city; when the riders give up, so does it.
            bool over = t >= time.retreat + chase;
            // Until somebody turns on it, a garrison let loose on the refugees goes for them.
            bool loose = std::any_of(bands.begin(), bands.end(), [](const auto &b) {
                return b.second.rescue && b.second.turned < 0;
            });
            int j = over ? -1 : choose(i, t, [&](int j) {
                const Unit &v = units[j];
                if (loose && t < time.retreat) return v.team == Folk && distance(v.pos, gate) < range;
                return onward(t, u, v) && distance(v.pos, gate) < (t >= time.retreat ? pursuit : range) && (v.team != Folk || distance(u.pos, v.pos) < hunt);
            });
            if (over) {
                setMark(i, -1, t);
                victim = -1;
                target = gate;
            } else if (j >= 0)
                target = engage(i, j, t, victim);
            else {
                setMark(i, -1, t);
                target = {std::clamp(u.pos.x, 40, 100), std::min(u.pos.y, 100)};
            }
            if (u.pos.y > 106) target = {std::clamp(u.pos.x, bridgeWest + 1, bridgeEast - 1), 101};
        }
        auto fight = [&] {
            u.face = bearing(u.pos, units[victim].pos);
            u.dir = {0, 0};
            if (t >= u.ready) {
                u.victim = victim;
                u.impact = t + 2;
                u.available = t + 6;
                u.ready = t + stats(u).cooldown + random() % 5;
            } else
                u.available = t + 1;
        };
        if (victim >= 0 && press) return fight();
        target.x = std::clamp(target.x, -55, 248);
        target.y = std::clamp(target.y, north + 2, 170);
        if (!valid(target)) target = u.pos;
        if (distance(u.pos, target) < 1.5) {
            u.dir = {};
            u.available = t + 2;
            return;
        }
        planner.clear(i);
        u.route = planner.plan(i, t, u.pos, target, u.dir, speed, u.horse());
        ++score.plans;
        // Blocked by a press: try to slip round it to either side.
        if (u.route.back().x == u.pos.x && u.route.back().y == u.pos.y && distance(u.pos, target) > 6)
            for (double turn : {.9, -.9, 1.6, -1.6}) {
                double a = bearing(u.pos, target) + turn;
                Pos side{u.pos.x + int(std::lround(10 * std::cos(a))),
                         u.pos.y + int(std::lround(10 * std::sin(a)))};
                if (scripted(u, t)) break;
                if (!valid(side)) continue;
                auto route = planner.plan(i, t, u.pos, side, u.dir, speed, u.horse());
                ++score.plans;
                if (route.back().x != u.pos.x || route.back().y != u.pos.y) {
                    u.route = route;
                    break;
                }
            }
        if (u.route.empty() || distance(u.pos, u.route.front()) != 0)
            throw std::runtime_error("invalid plan");
        bool stuck = u.route.back().x == u.pos.x && u.route.back().y == u.pos.y;
        if (stuck && victim >= 0 && t >= u.ready) {
            u.route.assign(u.route.size(), u.pos);
            planner.reserve(i, t, u.route);
            u.start = t;
            return fight();
        }
        planner.reserve(i, t, u.route);
        u.start = t;
        u.available = t + std::max(1, int(u.route.size()) - 1);
    }
    // The intercepting bands turn on the garrison when they see the gate open.
    void watch(int t) {
        if (t == time.retreat) line = units[bands.at("liubei").hero].pos.x;
        long sx = 0, sy = 0, n = 0;
        for (const Unit &u : units)
            if (u.team == Folk && u.state == Active) sx += u.pos.x, sy += u.pos.y, ++n;
        refugees = n > 0;
        if (n) refuge = {int(sx / n), int(sy / n)};
        std::vector<int> xs;
        for (const Unit &u : units)
            if (u.team == Folk && u.state == Active) xs.push_back(u.pos.x);
        std::nth_element(xs.begin(), xs.begin() + xs.size() / 4, xs.end());
        tail = xs.empty() ? exitX + 8 : xs[xs.size() / 4];
        if (out < 0)
            for (const Unit &u : units)
                if (u.team == Cai && u.state == Active && u.pos.y <= 104) {
                    out = t;
                    events.emplace_back("out", t / double(hz));
                    break;
                }
        for (auto &[name, b] : bands)
            if (b.react >= 0 && b.turned < 0 && t < time.retreat &&
                (b.rescue ? cut >= 0 && t >= cut + b.react : t >= time.gate + b.react)) {
                b.turned = t;
                events.emplace_back("intercept_" + name, t / double(hz));
                // Turning drops every rider they were holding, once a swing has landed.
                for (int i = 0; i < int(units.size()); ++i)
                    if (units[i].band == name) {
                        setMark(i, -1, t);
                        units[i].available = std::min(units[i].available, std::max(t, units[i].impact + 4));
                    }
            }
    }
    void observe(int t) {
        // Engagement: a rider that has fought stays within striking distance of someone,
        // until the pursuit is over.
        if (t >= time.retreat + chase) return;
        for (int i = 0; i < int(units.size()); ++i) {
            const Unit &u = units[i];
            if (u.team != Cao || u.state != Active || u.lastStrike < 0) continue;
            int j = nearest(u);
            if (j < 0) continue;
            ++score.riderTicks;
            ++score.ownTicks[i];
            if (distance(u.pos, units[j].pos) <= u.reach() + 1.5) {
                ++score.riderEngaged;
                ++score.ownEngaged[i];
            }
            // Screening: the refugee closest to the rider, if near enough to charge.
            double best = 1e9;
            int folk = -1;
            for (int k = 0; k < int(units.size()); ++k)
                if (units[k].team == Folk && units[k].state == Active) {
                    double d = distance(u.pos, units[k].pos);
                    if (d < best) best = d, folk = k;
                }
            if (folk < 0 || best > 40) continue;
            ++score.exposed;
            for (const Unit &g : units)
                if (g.team == Shu && g.state == Active &&
                    segment(u.pos, units[folk].pos, g.pos) <= 4.5) {
                    ++score.screened;
                    break;
                }
        }
    }
    void run(std::ostream *trace) {
        Planner planner(int(units.size()));
        // Arrival lanes are occupied off camera before the order to enter.
        for (int i = 0; i < int(units.size()); ++i)
            planner.reserve(i, 0, {units[i].pos});
        std::vector<int> order(units.size());
        std::iota(order.begin(), order.end(), 0);
        // The scene closes two seconds after the last of Liu Bei's people is out of it.
        for (int t = 0, over = 0; t < time.end && over < 20; ++t) {
            watch(t);
            for (int i : order) {
                auto &u = units[i];
                if (u.state == Waiting &&
                    t == (u.friendly() ? 0 : (u.team == Cao ? time.cao : time.gate) + u.delay)) {
                    u.state = Active;
                }
                if (u.state != Active) continue;
                int step = t - u.start;
                u.moved = false;
                if (step > 0 && step < int(u.route.size())) {
                    Pos p = u.route[step];
                    if (distance(p, u.pos) > 0) {
                        u.dir = {p.x - u.pos.x, p.y - u.pos.y};
                        u.face = bearing(u.pos, p);
                        u.moved = true;
                    }
                    u.pos = p;
                }
                if (facesWall(u, t)) u.face = south;
                if (u.friendly() && u.pos.x >= exitX) {
                    score.east += u.team == Folk;
                    u.state = Escaped;
                    setMark(i, -1, t);
                    planner.clear(i);
                }
            }
            // Standing men face their foe; a withdrawing man keeps his face to the pursuit.
            for (auto &u : units)
                if (u.team == Shu && u.state == Active && !scripted(u, t) && (!u.moved || t >= time.retreat)) {
                    int j = u.mark >= 0 && units[u.mark].state == Active ? u.mark : nearest(u);
                    if (j >= 0 && distance(u.pos, units[j].pos) < 12) u.face = bearing(u.pos, units[j].pos);
                }
            for (int i : order)
                if (units[i].state == Active && units[i].impact == t) strike(t, i, planner);
            std::rotate(order.begin(), order.begin() + 1, order.end());
            for (int i : order)
                if (units[i].state == Active && units[i].available <= t) decide(t, i, planner);
            observe(t);
            over = std::any_of(units.begin(), units.end(), [](const Unit &f) {
                       return f.friendly() && (f.state == Active || f.state == Waiting);
                   })
                       ? 0
                       : over + 1;
            if (trace) {
                auto &out = *trace;
                out << (t ? ",[" : "[");
                for (int i = 0; i < int(units.size()); ++i) {
                    const auto &u = units[i];
                    out << (i ? ",[" : "[") << u.pos.x << ',' << u.pos.y << ',' << u.face << ','
                        << u.hp << ',' << u.state << ',' << u.mark << ']';
                }
                out << ']';
            }
        }
    }
    void report(std::ostream &out) const {
        const Score &s = score;
        int riders = 0, engaged = 0, charge = 0, last = 0;
        double worst = 1;
        std::vector<bool> fought(units.size());
        for (int i = 0; i < int(units.size()); ++i)
            if (units[i].team == Cao) {
                ++riders;
                if (s.ownTicks[i] >= 20)
                    worst = std::min(worst, double(s.ownEngaged[i]) / s.ownTicks[i]);
            }
        for (const auto &h : hits) {
            if (units[h.attacker].team != Cao || units[h.target].team != Shu || fought[h.attacker])
                continue;
            fought[h.attacker] = true;
            ++engaged;
            charge += h.tick < time.retreat;
            last = h.tick;
        }
        double held = s.riderTicks ? double(s.riderEngaged) / s.riderTicks : 0;
        double screen = s.exposed ? double(s.screened) / s.exposed : 1;
        bool pass = s.firstCao >= 0 && s.contact > s.firstCao && s.contact <= time.retreat &&
                    s.dead * 100 >= 20 * s.shu && s.dead * 100 <= 50 * s.shu && s.folkEarly == 0 &&
                    s.east * 100 >= 80 * s.folk && !s.heroesDead && engaged == riders;
        out << "{\"riders\":" << riders << ",\"attacked\":" << engaged << ",\"charge\":" << charge
            << ",\"last\":" << last / 10.0 << ",\"held\":" << held << ",\"worstHeld\":" << worst
            << ",\"screen\":" << screen << ",\"early\":" << s.early << ",\"dead\":" << s.dead
            << ",\"shu\":" << s.shu << ",\"folk\":" << s.folk << ",\"folkEarly\":" << s.folkEarly
            << ",\"folkDead\":" << s.folkDead << ",\"east\":" << s.east
            << ",\"heroesDead\":" << s.heroesDead << ",\"caoDead\":" << s.caoDead
            << ",\"caiDead\":" << s.caiDead << ",\"contact\":" << s.contact / 10.0
            << ",\"firstCao\":" << s.firstCao / 10.0 << ",\"firstDeath\":" << s.firstDeath / 10.0
            << ",\"firstFolkDeath\":" << s.firstFolkDeath / 10.0 << ",\"plans\":" << s.plans
            << ",\"hits\":" << hits.size() << ",\"pass\":" << (pass ? "true" : "false") << "}";
    }
    void replay(std::ostream &out) {
        out << "{\"dt\":0.1,\"layout\":\"" << layout << "\",\"exit\":" << exitX << ",\"advance\":" << time.advance / 10.0
            << ",\"cao\":" << time.cao / 10.0 << ",\"gate\":" << time.gate / 10.0
            << ",\"eastOrder\":" << time.east / 10.0 << ",\"retreat\":" << time.retreat / 10.0
            << ",\"chase\":" << std::min(time.end, time.retreat + chase) / 10.0
            << ",\"units\":[";
        for (int i = 0; i < int(units.size()); ++i) {
            const auto &u = units[i];
            if (i) out << ',';
            out << "{\"team\":\"" << teams[u.team] << "\",\"name\":\"" << u.name
                << "\",\"group\":\"" << u.group << "\",\"band\":\"" << u.band
                << "\",\"horse\":" << (u.horse() ? "true" : "false") << "}";
        }
        out << "],\"frames\":[";
        run(&out);
        out << "],\"events\":{";
        for (int k = 0; k < int(events.size()); ++k)
            out << (k ? "," : "") << '"' << events[k].first << "\":" << events[k].second;
        out << "},\"contact\":" << score.contact / 10.0 << ",\"hits\":[";
        for (int i = 0; i < int(hits.size()); ++i) {
            auto h = hits[i];
            out << (i ? ",[" : "[") << h.tick << ',' << h.attacker << ',' << h.target << ','
                << h.damage << ']';
        }
        out << "],\"score\":";
        report(out);
        out << "}\n";
    }
};
} // namespace
int main(int argc, char **argv) try {
    if (argc < 2 || argc > 4)
        throw std::runtime_error("usage: sim scenario.txt [trace.json [seed]]");
    Scene scene(argv[1], argc == 4 ? std::stoul(argv[3]) : 26);
    if (argc > 2) {
        std::ofstream out(argv[2]);
        out.exceptions(std::ios::failbit | std::ios::badbit);
        scene.replay(out);
        out.close();
    } else
        scene.run(nullptr);
    scene.report(std::cout);
    std::cout << '\n';
} catch (const std::exception &e) {
    std::cerr << e.what() << '\n';
    return 1;
}
