"""3-cut silent Title Reel sequence for 동탁의 죽음 (dongzhuo1, dongzhuo2, dongzhuo3) — Upgraded:
  1. dongzhuo1 (S_title_dongzhuo_garden) : Fengyi Pavilion garden — Lu Bu & Diaochan -> Dong Zhuo hurls the halberd
                                           FROM DONG ZHUO'S OWN POSITION (halberd_throw with e.from) -> Lu Bu deflects
                                           & flees NW (away from Dong Zhuo).
  2. dongzhuo2 (S_title_eunuchs_palace)  : Same palace garden road as He Jin's assassination, COMPLETELY DIFFERENT FLOW:
                                           Han ambush soldiers rush in from all 4 sides -> Dong Zhuo swings and blasts
                                           ALL of them backward in opposite directions (block motion + sparks + Push=2,
                                           like breakthrough!) -> Dong Zhuo flees SW toward ON-FOOT HALBERD LU BU
                                           (lubu_foot_halberd) shouting '!!!' for help -> screen FLASH + Lu Bu cuts
                                           Dong Zhuo down into prone corpse (Pose='lie', 3s hold).
  3. dongzhuo3 (S_title_dongzhuo_changan): Large-scale 50+ unit Chang'an battle (20 Li Jue cavalry + 30 Lu Bu infantry
                                           + 12 Chang'an ambush infantry) with smooth crowd-sim choreography:
                                           continuous Lu Bu vs Li Jue duel -> fire on wall + ambush infantry run in
                                           along the wall foot from past the NW rim and hit the rear ->
                                           rear-most Lu Bu troops killed from behind, remaining pop simultaneous '!'
                                           and fight -> Lu Bu blasts Li Jue far back with a massive critical blow
                                           (Gather + Crit + Push=3) -> Lu Bu retreats SE -> surviving Lu Bu troops
                                           retreat SE -> Li Jue's 20 cavalry + Chang'an infantry pursue!
"""
import math

STEP = 0.28
STRIKE_TEMPO = 1.6


def r2(x):
    return round(x + 1e-9, 2)


def build_dongzhuo1(Shot, ROOT):
    # Cut A: Fengyi Pavilion garden — Dong Zhuo enters from off-screen SW, stops just inside the lower-left edge (7, 12),
    #        pops '!' once and hurls the halberd across the courtyard -> Lu Bu deflects & flees NW (away from Dong Zhuo)
    s = Shot('dongzhuo1', 'S_title_dongzhuo_garden', (7.5, 7.5), radius=.46, time='dusk', hold=.2)
    s.ambient.append(dict(Effect='petals'))

    s.actor('초선', (7, 6), 'SE', 'diaochan_noncombat', 'han')
    s.actor('여포', (8, 6), 'NW', 'lubu_noncombat', 'dong')
    # Start off-screen SW (7, 17) so Dong Zhuo walks into the lower-left rim (7, 12) and throws from afar
    s.actor('동탁', (7, 17), 'NE', 'dongzhuo_noncombat', 'dong', Off=True)

    g = [
        dict(Actor='여포', Emote='…', After=.3),
        dict(Actor='초선', Play='action', After=.5),
        # 0.1..2.0s: Dong Zhuo walks in from off-screen SW to the lower-left edge (7, 12)
        dict(Actor='동탁', Enter=[7, 17], Move=[7, 12], Ease='line', Speed=.75, After=.1, Free=True),
        # 2.1s: Stops at lower-left, pops '!' once, then immediately hurls the halberd across the courtyard!
        dict(Actor='동탁', Emote='!', After=2.10),
        dict(Actor='초선', Emote='!', After=2.45),
        dict(Actor='여포', Face='SW', After=2.50),
        dict(Actor='동탁', Play='action', After=2.65),
        dict(Actor='동탁', Effect='halberd_throw', At=[8, 6], After=2.75),
        dict(Actor='여포', Emote='!', After=3.20),
        dict(Actor='여포', Play='action', After=3.25),
        dict(Effect='glint', At=[8, 6], After=3.30),
        # 3.7s+: Lu Bu flees AWAY from Dong Zhuo toward NW
        dict(Actor='여포', Via=[[8, 5], [-5, 5]], Move=[-5, 5], Speed=1.65, After=3.65, Free=True),
        dict(Actor='동탁', Emote='!!!', After=4.15),
        dict(Actor='동탁', Move=[7, 8], Ease='line', Speed=.85, After=4.35, Free=True),
        dict(Actor='초선', Face='SW', After=4.0),
        dict(Wait=7.6),
    ]
    s.extra['End'] = 7.0
    s.group(g)
    return s


def build_dongzhuo2(Shot, ROOT):
    # Cut B: Dong Zhuo surrounded -> blasts attackers back in all 4 directions (block + Push=2) ->
    #        flees SW toward on-foot halberd Lu Bu shouting '!!!' -> screen FLASH -> Lu Bu cuts him down!
    s = Shot('dongzhuo2', 'S_title_eunuchs_palace', (6, 20), radius=.46, time='dusk', hold=.2)
    s.cams += [(6, 19), (6, 23)]
    s.actor('cam#1', (6, 20), 'NE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # Dong Zhuo walking NE up the crimson carpet
    s.actor('동탁', (6, 24), 'NE', 'dongzhuo_noncombat', 'dong')
    # Wang Yun watching from NE
    s.actor('왕윤', (6, 14), 'SW', 'official_black_noncombat', 'han', Hold=True)
    # ON-FOOT HALBERD LU BU walks in from past the SW rim to (6, 25), waiting to betray him!
    s.actor('여포', (6, 31), 'NE', 'lubu_foot_halberd', 'han', Off=True)

    # 4 Han ambushers closing in from 4 cardinal/diagonal sides around (6, 19):
    #   #1 from NW (u=3 -> u=5, v=19)  -> pushed back NW to (3, 19)!
    #   #2 from SE (u=9 -> u=7, v=19)  -> pushed back SE to (9, 19)!
    #   #3 from NE (u=6, v=16 -> v=18) -> pushed back NE to (6, 16)!
    #   #4 from SW-left (u=4, v=21 -> (5, 20)) -> pushed back SW-left!
    #   #5 from SE-right (u=8, v=21 -> (7, 20)) -> pushed back SE-right!
    ambushers = [
        ('한군#1', (2, 19), (5, 19), 'SE'),
        ('한군#2', (10, 19), (7, 19), 'NW'),
        ('한군#3', (6, 15), (6, 18), 'SW'),
        ('한군#4', (3, 21), (5, 20), 'NE'),
        ('한군#5', (9, 21), (7, 20), 'NW'),
    ]
    for k, start, _, face in ambushers:
        s.actor(k, start, face, 'pikeman', 'han')

    g = [
        # 0.0..2.2s: Dong Zhuo strides NE from (6, 24) to (6, 19)
        dict(Actor='동탁', Move=[6, 19], Ease='line', Speed=.85, After=0, Free=True),
        dict(Actor='cam#1', Move=[6, 19], Ease='line', Speed=.35, After=0, Free=True),
    ]
    # 1.8..2.7s: Ambush soldiers rush in from all sides around Dong Zhuo!
    for i, (k, _, dst, _) in enumerate(ambushers):
        g.append(dict(Actor=k, Emote='!!', After=r2(1.75 + (i % 3) * .08)))
        g.append(dict(Actor=k, Move=list(dst), Ease='line', Speed=1.55, After=r2(1.80 + i * .05), Free=True))

    # 2.9..3.6s: Dong Zhuo roars ('!!') and swings, BLASTING ALL 5 attackers backward in opposite directions
    #            (React='block' + Push=2 -> block motion, sparks, dust puff, sliding back along the blow!)
    g.append(dict(Actor='동탁', Emote='!!', After=2.85))
    for i, (k, _, _, _) in enumerate(ambushers):
        g.append(dict(Actor='동탁', Strike=k, Motion='action', React='block', Push=2, Tempo=1.6, After=r2(3.15 + i * .07)))

    # 3.9s: On-foot halberd Lu Bu steps up in SW at (6, 25) facing NE; camera tracks SW with fleeing Dong Zhuo!
    # (enters past the circle's rim at v=31 and reaches (6, 25) at ~4.1s, before Dong Zhuo turns to him)
    g.append(dict(Actor='여포', Enter=[6, 31], Move=[6, 25], Ease='line', Speed=1.3, After=2.8, Free=True))
    g.append(dict(Actor='동탁', Emote='!!!', After=4.4))
    g.append(dict(Actor='동탁', Move=[6, 24], Ease='line', Speed=1.15, After=4.45, Free=True))
    g.append(dict(Actor='cam#1', Move=[6, 23], Ease='line', Speed=.75, After=4.5, Free=True))

    # 6.0s: Dong Zhuo reaches Lu Bu pleading '!!!' -> sudden screen FLASH + Lu Bu cuts Dong Zhuo down!
    g.append(dict(Actor='동탁', Emote='!!!', After=5.75))
    g.append(dict(Effect='flash', At=[6, 24], After=6.20))
    g.append(dict(Actor='여포', Strike='동탁', React='hit', Crit=True, Tempo=1.3, After=6.15))
    g.append(dict(Actor='동탁', Pose='lie', Hold=True, After=6.55))

    # 7.0..10.2s: Hold the stunned aftermath for ~3.5 seconds before fade-out
    g.append(dict(Actor='왕윤', Emote='…', After=7.2))
    g.append(dict(Wait=10.6))
    s.extra['End'] = 9.9
    s.group(g)
    return s


def build_dongzhuo3(Shot, ROOT):
    # Cut C: Massive 50+ unit Chang'an battle (20 Li Jue cavalry + 30 Lu Bu infantry + 12 Chang'an gate infantry)
    #        Continuous Lu Bu vs Li Jue duel -> Chang'an wall fire + gate infantry ambush from behind ->
    #        rear Lu Bu troops killed, rest pop simultaneous '!' & fight -> Lu Bu blasts Li Jue far back with Crit+Push=3 ->
    #        Lu Bu retreats SE -> surviving Lu Bu troops retreat SE -> Li Jue's 20 cavalry & gate infantry pursue!
    s = Shot('dongzhuo3', 'S_title_dongzhuo_changan', (12, 14.5), radius=.46, time='dusk', hold=.2)
    s.cams += [(14, 14.5)]
    s.actor('cam#1', (12, 14.5), 'SE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # Mounted Lu Bu vs Li Jue (1v1 duel in center)
    s.actor('여포', (11, 15), 'SW', 'lubu', 'han')
    s.actor('이각', (11, 17), 'NE', 'royal_guard', 'dong')

    # 30 Lu Bu infantry in 3 ranks behind Lu Bu (v=11, 12, 13; u=6..15, leaving u=11 open on v=13 for Lu Bu!)
    lb_troops = []
    idx = 0
    for v in (11, 12, 13):
        for u in range(6, 17):
            if v == 13 and u == 11:
                continue
            if idx >= 30:
                break
            idx += 1
            k = f'여포군#{idx}'
            s.actor(k, (u, v), 'SW', 'light_infantry' if idx % 3 else 'pikeman', 'han')
            lb_troops.append((k, u, v))

    # 20 Li Jue Xiliang cavalry in 2 dense ranks in SW (v=20, 21; u=6..15)
    xj_cav = []
    idx = 0
    for v in (20, 21):
        for u in range(6, 16):
            idx += 1
            k = f'서량기병#{idx}'
            s.actor(k, (u, v), 'NE', 'light_cavalry', 'dong')
            xj_cav.append((k, u, v))

    # 12 Chang'an ambush infantry running in single file along the foot of the wall from past the NW rim
    # (the gate is shut: nobody comes out of it in the middle of the shot) and halting together behind Lu Bu's
    # back rank: #1..#10 on v=10 (u=6..15), #11..#12 on v=9 (u=9, 13)
    g_dsts = [(6 + i, 10) for i in range(10)] + [(9, 9), (13, 9)]
    lane_in = {10: -3, 9: -4}  # first cell past the rim on each lane while the camera holds (12, 14.5)
    gate_inf = []
    for i, (du, dv) in enumerate(g_dsts):
        k = f'이각보병#{i + 1}'
        s.actor(k, (lane_in[dv], dv), 'SE', 'pikeman' if i % 2 == 0 else 'light_infantry', 'dong', Off=True)
        gate_inf.append((k, lane_in[dv], dv))

    g = [
        # 0.3..8.4s: Continuous fierce 1v1 duel — Lu Bu keeps fighting Li Jue the whole time until the big Crit knockback!
        dict(Actor='여포', Move=[11, 16], Ease='line', Speed=1.30, After=.3, Free=True),
        dict(Actor='여포', Strike='이각', React='hit', Tempo=1.45, After=1.1),
        dict(Actor='이각', Strike='여포', React='block', Tempo=1.45, After=2.0),
        dict(Actor='여포', Strike='이각', React='hit', Tempo=1.45, After=2.9),
        dict(Actor='이각', Strike='여포', React='block', Tempo=1.45, After=3.8),
        dict(Actor='여포', Strike='이각', React='hit', Tempo=1.45, After=4.7),
        dict(Actor='이각', Strike='여포', React='block', Tempo=1.45, After=5.6),
        dict(Actor='여포', Strike='이각', React='hit', Tempo=1.45, After=6.5),
        # 3.0..3.5s: Fires & smoke blaze along Chang'an's wall crest — the signal for the ambush column
        dict(Effect='bonfire', At=[8, 4], After=3.0),
        dict(Effect='bonfire', At=[11, 4], After=3.2),
        dict(Effect='bonfire', At=[15, 4], After=3.4),
        dict(Effect='fire', At=[9, 5], After=3.1),
        dict(Effect='fire', At=[14, 5], After=3.3),
        dict(Effect='smoke', At=[10, 4], After=3.3),
        dict(Effect='smoke', At=[13, 4], After=3.5),
    ]

    # 3.3s+: the ambush column runs in along the wall, a cell apart, the farthest-bound first, so that all twelve
    # halt behind Lu Bu's back rank (v=11) together at HALT, just before the first blows from behind
    HALT, RUN = 6.6, 1.55
    for (k, eu, ev), dst in zip(gate_inf, g_dsts):
        t_in = r2(HALT - (dst[0] - eu) * STEP / RUN)
        g.append(dict(Actor=k, Enter=[eu, ev], Move=list(dst), Ease='line', Speed=RUN, After=t_in, Free=True))

    # 6.8..7.5s: Rear-most Lu Bu troops (6 on v=11: #1, #3, #5, #7, #9, #10) are ambushed & killed from behind!
    killed_rear = {0, 2, 4, 6, 8, 9}
    for ki in sorted(killed_rear):
        gk = gate_inf[ki][0]
        tk = lb_troops[ki][0]
        g.append(dict(Actor=gk, Strike=tk, React='hit', Kill=True, Tempo=STRIKE_TEMPO, After=r2(6.95 + (ki % 3) * .14)))

    # 7.3..7.7s: Remaining 24 Lu Bu troops pop simultaneous '!' and turn NE to fight back against the gate infantry!
    for i, (tk, u, v) in enumerate(lb_troops):
        if i in killed_rear:
            continue
        g.append(dict(Actor=tk, Emote='!', After=r2(7.35 + (i % 5) * .07)))
        g.append(dict(Actor=tk, Face='NE', After=r2(7.45 + (i % 5) * .06)))
    # Front-to-back clashes between surviving v=11 troops (#2, #4, #6, #8) and gate infantry
    for si in (1, 3, 5, 7):
        g.append(dict(Actor=lb_troops[si][0], Strike=gate_inf[si][0], React='hit', Tempo=STRIKE_TEMPO, After=r2(7.85 + si * .08)))
        g.append(dict(Actor=gate_inf[si][0], Strike=lb_troops[si][0], React='hit', Tempo=STRIKE_TEMPO, After=r2(8.45 + si * .08)))

    # 8.1s: Lu Bu looks back NE ('!!'), then unleashes a MASSIVE CRITICAL BLOW (Gather + Crit + Push=3) blasting Li Jue back!
    g.append(dict(Actor='여포', Emote='!!', After=8.10))
    g.append(dict(Actor='여포', Strike='이각', Gather=.35, React='hit', Crit=True, Push=3, Tempo=1.2, After=8.35))
    g.append(dict(Actor='이각', Emote='!', After=8.95))

    # 9.35s: Lu Bu retreats SE (+u) FIRST, then surviving Lu Bu troops retreat SE behind him (wave by wave, no overlap!)
    g.append(dict(Actor='여포', Move=[26, 16], Ease='line', Speed=1.80, After=9.35, Free=True))
    g.append(dict(Actor='cam#1', Move=[14.5, 14.5], Ease='line', Speed=.45, After=9.5, Free=True))
    # Sort surviving Lu Bu troops by rightmost u first (descending u) so front runners pull away cleanly with zero collisions!
    survivors = [(i, tk, u, v) for i, (tk, u, v) in enumerate(lb_troops) if i not in killed_rear]
    survivors.sort(key=lambda item: (-item[2], item[3]))
    # Distinct SE escape columns per row (v=11, 12, 13)
    row_slot = {11: 24, 12: 24, 13: 24}
    for rank_i, (_, tk, u, v) in enumerate(survivors):
        dst_u = row_slot[v]
        row_slot[v] += 1
        t_flee = r2(9.65 + (16 - u) * .12)
        g.append(dict(Actor=tk, Move=[dst_u, v], Ease='line', Speed=1.50, After=t_flee, Free=True))

    # 10.6s+: Li Jue's 20 cavalry (south pincer v=17..18) + Chang'an's 12 gate infantry (north pincer v=9..10) pursue SE!
    g.append(dict(Actor='이각', Emote='!!', After=10.4))
    g.append(dict(Actor='이각', Move=[18, 17], Ease='line', Speed=1.40, After=10.65, Free=True))
    for i, (ck, u, v) in enumerate(xj_cav):
        t_p = r2(10.7 + (v - 20) * .35 + (15 - u) * .06)
        g.append(dict(Actor=ck, Via=[[u, v - 2]], Move=[u + 7, v - 2], Speed=1.55, After=t_p, Free=True))
    for i, ((gk, _, _), (du, dv)) in enumerate(zip(gate_inf, g_dsts)):
        t_p = r2(11.0 + (16 - du) * .08)
        g.append(dict(Actor=gk, Move=[du + 7, dv], Ease='line', Speed=1.35, After=t_p, Free=True))

    g.append(dict(Wait=15.0))
    s.extra['End'] = 14.2
    s.group(g)
    return s
