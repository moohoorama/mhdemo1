"""The cut of 26장's gate scene: what is said over the battle and where the camera looks (see scene.py).

Seconds here are the rehearsal's (scenario-game.txt, seed 11): 유비's order at 7.5, the ranks fall back 9.5, the
riders in sight 13.3 and more behind them to the end, 장비 and 조운 out 15.7, 유비 16.7, the first blows 18, the gate
26, the garrison over the bridge 29.1, the first refugee cut down 30.6 and all of them running, 유비 turning on the
garrison 31.5, his stand against the riders 37 to 45, then east after the refugees with 조운 behind him.
"""
import math

CRIES = [(2.95, 3, "화살이다!"), (3.35, 17, "아이고, 우리를 쏘네!"), (3.8, 29, "얘야, 이리 와!")]
MURMUR = {0: "문을 열어 주시오…", 9: "아이가 굶고 있소", 14: "제발…", 18: "살려 주시오"}


class Cut:
    # The rehearsal's seconds in one of the game's, from a second on: slower while the lines meet and 채모 decides.
    rates = [(0, 1.5), (17.8, 1.25), (28.3, 1), (30.8, 1.5)]
    end = 60
    opening = (8, -7)
    time = ""           # the time of day (Step.Time)
    weather = ""        # Step.Weather
    music = None        # the scene's theme; the one it has now when unset
    zooms = []          # the seconds the zoom changes near the fighting

    def direct(self, script, battle):
        self.s, self.b = script, battle
        self.cried = set()      # the refugees who have cried out
        folk = [battle.key[i] for i in range(battle.n) if battle.team[i] == "folk"]
        self.folk = [i for i in range(battle.n) if battle.team[i] == "folk"]
        for i in MURMUR:
            script.at(2.5, Actor=folk[i], Chatter="-")
        for t, i, text in CRIES:
            script.at(t, Actor=folk[i], Say=text)
        script.at(3.2, Actor="유비", Emote="!")
        self.battle()
        script.at(self.after(self.end, -1.3), Fade="out")
        return dict(ambient=[dict(CamAt=list(self.opening), **({"Time": self.time} if self.time else {}),
                                  **({"Weather": self.weather} if self.weather else {}))] +
                    [dict(Actor=folk[i], Chatter=text) for i, text in MURMUR.items()])

    def after(self, second, game):
        """The rehearsal's second so many of the game's seconds after (before, when negative) one."""
        clock = self.b.clock
        return clock.sim(clock.tick(second) + game / .07)

    def say(self, second, who, text):
        """A bubble, unless the speaker is down or not on the stage by then."""
        i = self.b.who.get(who)
        if i is not None and not self.b.alive(i, self.b.clock.tick(second)):
            raise SystemExit(f"{who} cannot say {text!r} at {second}")
        self.s.at(second, Actor=who, Say=text)

    def refugee(self, second, at, child=False):
        """The grown refugee (or child) nearest a cell who has not spoken yet, to cry out there."""
        b = self.b
        who = self.soldier(second, at, "folk",
                           {b.key[i] for i in self.folk if (i in b.child) != child} | self.cried)
        self.cried.add(who)
        return who

    def soldier(self, second, at, team="shu", taken=()):
        """The soldier (or refugee) nearest a cell at a second, to speak there."""
        b, t = self.b, self.b.clock.tick(second)
        stay = t + 2 / .07
        near = [i for i in range(b.n) if b.team[i] == team and i not in b.hero and b.key[i] not in taken
                and b.alive(i, t) and b.off[i] > min(stay, b.clock.ticks - 1)]
        return b.key[min(near, key=lambda i: math.dist(b.cell(i, t), at))]

    def rail(self, start, end, where, every=.35):
        """The camera goes along with a moving point: a shot every so often, eased from one to the next."""
        clock = self.b.clock
        t, last = clock.tick(start), None
        while t < clock.tick(end):
            u, v = where(t)
            at = [round(u * 2) / 2, round(v * 2) / 2]
            if at != last:
                self.s.add(t, CamAt=at)
                last = at
            t += every / .07

    def between(self, *people, weights=None, shift=(0, 0)):
        """The point between people (each a key, a list of unit numbers or a point that moves) at a tick, by weight."""
        b = self.b
        weights = weights or [1] * len(people)

        def where(t):
            u = v = w = 0
            for p, k in zip(people, weights):
                c = p(t) if callable(p) else b.cell(b.who[p], t) if isinstance(p, str) else b.middle(p, t)
                u, v, w = u + k * c[0], v + k * c[1], w + k
            return u / w + shift[0], v / w + shift[1]
        return where


    def last(self, people, count=12):
        """The middle of the hindmost (furthest west) of a group on foot, at a tick."""
        b = self.b

        def where(t):
            up = sorted((i for i in people if b.alive(i, t)), key=lambda i: b.cell(i, t)[0])
            return b.middle(up[:count], t)
        return where


class Tidy(Cut):
    """Fewer lines, and a camera that goes from cause to effect."""
    time = "storm"
    weather = "rain:2"
    music = "suno-defeat"
    zooms = [17.9, 40, 43.8]

    def draw_back(self, second, where, glide):
        """Out or in to a zoom while the camera goes straight to where the rail takes over; returns when it does."""
        zoom, take = glide
        there = self.after(second, take + .1)
        u, v = where(self.b.clock.tick(there))
        self.s.at(second, CamAt=[round(u * 2) / 2, round(v * 2) / 2], Zoom=zoom, ZoomTime=take)
        return there

    def battle(self):
        s, b, say, after = self.s, self.b, self.say, self.after
        folk = [i for i in range(b.n) if b.team[i] == "folk"]
        s.cower()
        # 1. The refugees make way, the ranks fall back one by one.
        say(8.6, self.soldier(8.6, (14, -19), "folk"), "이쪽으로 돌아!")
        say(10.1, "조운", "한 줄씩 물러나라!")
        self.rail(8.4, 13, self.between([i for i in range(b.n) if b.team[i] == "shu"], folk, weights=[2, 1]))
        # 2. The riders, and the three bands that go to meet them.
        s.at(13.3, Actor="장비", Shout="조조군이다!", ShoutSize=40)
        # Out as the cry goes up: 조조's riders coming on rank after rank in the west, 유비's host before them.
        s.at(13.3, CamAt=[-4, -23], Zoom=1, ZoomTime=1.0)
        say(14.9, "조운", "서쪽은 제가 막겠습니다!")
        say(16.3, "장비", "북쪽은 내가 맡겄슈!")
        say(17.5, "유비", "나머지는 나를 따르라!")
        fight = self.between("조운", "유비", weights=[3, 1], shift=(1, .5))
        self.rail(self.draw_back(17.9, fight, (2, .9)), after(22.7, -.8), fight)
        # 3. The wall: the order that turns the fight.
        order = 22.7
        s.at(after(order, -.8), CamAt=[8, -6])
        s.at(order, Actor="채모", Play="action")
        s.at(order, Actor="채모", Say="성문을 열어라! 승상의 군사에 호응한다!")
        s.at(after(order, 1.75), Actor="형주병#1", Say="하지만…… 저기 형주 백성들이……")
        s.at(after(order, 3.2), Actor="채모", Say="닥쳐!!!!")
        s.harass(29, 46)
        # 4. The garrison comes out at the refugees; only at their scream does 유비 see it and turn.
        self.garrison(folk)
        # 5. He stands against the riders till 조운 has him go; the refugees are well away by then.
        self.stand(folk)

    def garrison(self, folk):
        s, b, say = self.s, self.b, self.say
        s.at(27.3, CamAt=[9, -10])
        hurt, cry = b.key[b.cut["to"]], b.clock.sim(b.cut["at"])    # his cry sets them all running
        self.cried.add(hurt)
        say(cry, hurt, "꺄악……!")
        # They cannot believe the garrison is coming for them, until the first is cut down.
        for t, at, child, text in [(-2.7, (12, -12), False, "형주군이……"), (-1.4, (15, -13), False, "설마, 우리를……"),
                                   (.4, (15, -12), False, "살려 줘!!"), (.8, (18, -13), False, "도망쳐!!"),
                                   (1.3, (17, -10), True, "엄마!!"), (1.9, (13, -13), False, "사람 살려!!"),
                                   (2.5, (20, -12), False, "뛰어, 어서!!")]:
            say(cry + t, self.refugee(cry + t, at, child), text)
        s.at(cry + .4, Actor="유비", Face="SE")
        s.at(cry + .4, Actor="유비", Emote="!")
        say(cry + 1.1, "유비", "백성들을 보호하라!")
        self.rail(cry + .3, 36.6, self.between("유비", self.last(folk), weights=[1, 1]))
        say(34.4, "유비", "모두 동쪽으로 피하시오! 어서!")

    def stand(self, folk):
        say, last = self.say, self.last(folk)
        say(37, "유비", "백성이 먼저다! 여기서 막아라!")
        self.rail(36.6, 40, self.between("유비", last, weights=[3, 1]))
        say(38.6, self.soldier(38.6, (22, -12), "folk"), "아이 손 놓지 마!")
        # Out to the whole of it: fresh riders behind those already on them. Then in on 유비 and 조운.
        far = self.between("유비", "조운", shift=(-3, -3))
        self.rail(self.draw_back(40, far, (1, 1.0)), 43.8, far)
        say(40.8, "장비", "형! 조조군이 더 몰려와유!")
        both = self.between("유비", "조운", weights=[3, 2])
        self.rail(self.draw_back(43.8, both, (2, .9)), self.end, both)
        say(45, "조운", "중과부족입니다! 주군!")
        say(47.2, "조운", "후퇴하십시오! 주군!")
        say(49.2, "유비", "싸우면서 동쪽으로 물러나라!")


CUTS = {"tidy": Tidy()}
