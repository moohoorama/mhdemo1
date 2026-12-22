"""4-cut constant-speed forced-scroll (SW -> NE) silent Title Reel sequence for 십상시의 난 (eunuchs1..4):
  1. eunuchs1 (S_title_luoyang)       : Real Luoyang avenue & NE walled imperial palace (pwall_u + palace_gate) —
                                        under constant SW->NE scroll, He Jin leaves his guards behind and enters the palace.
  2. eunuchs2 (S_title_eunuchs_palace): Palace outdoor garden path lit by lanterns (no ground fires) — He Jin walks
                                        faster than scroll -> eunuchs burst from all sides and cut him down into a
                                        prone corpse (Pose='lie') -> surrounding eunuchs also pop '!' in shock ->
                                        non-combat Yuan Shao (yuanshao_noncombat) & Yuan Shu command soldiers storming
                                        in from SW -> ongoing melee with hit effects (no white block ovals, no unit
                                        pass-through/vanish) while one eunuch stutter-backs, bolts NE to the shut
                                        palace gate, then flees SE along the palace front out of the circle.
  3. eunuchs3 (S_title_eunuchs_hall)  : Y-shaped palace interior with solid 3D imperial indoor walls (iwall height 8)
                                        occluding the upper corridor -> talk during constant scroll -> detour SE -> exit NE.
  4. eunuchs4 (S_title_eunuchs_escape): Towering height-4 Luoyang city wall with SW city gate visible -> royal party
                                        flees NE -> mounted Dong Zhuo & endless cavalry vanguard appear -> scroll stops ->
                                        lead eunuch '... ... ...' -> Dong Zhuo dismounts BESIDE his horse, stomps SW,
                                        cuts lead eunuch down into prone corpse (Pose='lie') -> staggered '!' within 0.5s.
"""
import math
import random

STEP = 0.28
STRIKE_TEMPO = 1.6


def r2(x):
    return round(x + 1e-9, 2)


def build_eunuchs1(Shot, ROOT):
    # Cut A: Luoyang avenue & grand NE palace_gate with B's imperial palace garden visible behind the wall;
    #        fade out right as He Jin reaches the palace gate (no Exit=True translucency/speed-up!)
    s = Shot('eunuchs1', 'S_title_eunuchs_gate', (14, 11), radius=.46, time='dusk', hold=.2)
    s.cams += [(14, 8), (14, 4)]
    s.actor('cam#1', (14, 11), 'NE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # He Jin walking NE along the Luoyang main avenue straight to the grand NE palace_gate (u=14, v=4)
    s.actor('하진', (14, 13), 'NE', 'hejin_noncombat', 'han')
    # 6 guards waiting outside on the Luoyang avenue / square before the palace gate
    guard_spots = [(13, 8), (15, 8), (13, 10), (15, 10), (13, 12), (15, 12)]
    for i, at in enumerate(guard_spots):
        spr = 'guards' if i < 2 else 'light_infantry'
        s.actor(f'하진병#{i + 1}', at, 'NE', spr, 'han', Hold=True)

    g = [
        # Constant-speed SW->NE forced scroll: (14, 11) -> (14, 3) at Speed 0.44
        dict(Actor='cam#1', Move=[14, 3], Ease='line', Speed=.44, After=0, Free=True),
        # He Jin walks steadily up to the palace gate (arrives ~3.7s; fade-out begins at End=3.35s right as he reaches the gate)
        dict(Actor='하진', Move=[14, 4], Ease='line', Speed=.68, After=0, Free=True),
        dict(Wait=4.2),
    ]
    s.extra['End'] = 3.35
    s.group(g)
    return s


def build_eunuchs2(Shot, ROOT):
    # Cut 2: Palace outdoor garden road (lantern-lit, NO ground fires) —
    #        sudden ambush on moving He Jin -> He Jin falls as prone corpse (Pose='lie'), surrounding eunuchs shocked ->
    #        non-combat Yuan Shao & Yuan Shu command soldiers in an ongoing melee (hit effects only, no vanish/pass-through) ->
    #        one eunuch stutter-steps back until near center, then bolts NE into the palace while melee rages behind
    s = Shot('eunuchs2', 'S_title_eunuchs_palace', (6, 28), radius=.46, time='night', hold=.2)
    s.cams += [(6, 22), (6, 15), (6, 8)]
    s.actor('cam#1', (6, 28), 'NE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # He Jin walking NE faster than the constant scroll
    s.actor('하진', (6, 29), 'NE', 'hejin_noncombat', 'han')

    # 6 ambush eunuchs in the side garden alcoves (#1 is the lone survivor who stutter-backs & escapes)
    ambush_spots = [
        (3, 18), (10, 18), (2, 19), (11, 19), (3, 20), (10, 20),
    ]
    # 8 surrounding eunuchs stationed around the palace garden courtyard
    extra_spots = [
        (2, 22), (11, 22), (3, 24), (10, 24),
        (2, 16), (11, 16), (4, 15), (9, 15),
    ]
    eunuchs = []
    for i, at in enumerate(ambush_spots + extra_spots):
        k = f'환관#{i + 1}'
        s.actor(k, at, 'SE' if at[0] < 6 else 'NW', 'eunuch_noncombat', 'han')
        eunuchs.append(k)

    # Non-combat Yuan Shao & Yuan Shu commanding 13 troops storming in from SW (never walking through any unit!)
    s.actor('원소', (6, 36), 'NE', 'yuanshao_noncombat', 'yuan', Off=True)
    s.actor('원술', (7, 37), 'NE', 'yuanshu_noncombat', 'yuan', Off=True)
    troops = []
    for i in range(13):
        u = 5 + (i % 4)
        v = 36 + (i // 4) * 2
        k = f'원소군#{i + 1}'
        s.actor(k, (u, v), 'NE', 'guards' if i % 2 == 0 else 'light_infantry', 'yuan', Off=True)
        troops.append((k, u, v))

    g = []
    # Constant-speed SW->NE forced scroll for the ENTIRE cut: (6, 28) -> (6, 5), Speed 0.50 (~12.9s)
    g.append(dict(Actor='cam#1', Move=[6, 5], Ease='line', Speed=.50, After=0, Free=True))

    # 0.0..3.1s: He Jin walks NE faster than the scroll ((6, 29) -> (6, 19), Speed 0.90)
    g.append(dict(Actor='하진', Move=[6, 19], Ease='line', Speed=.90, After=0, Free=True))

    # 2.45..3.15s: While He Jin is STILL walking, 6 ambush eunuchs suddenly burst out from all sides!
    ambush_dsts = [(6, 18), (7, 19), (5, 19), (7, 20), (5, 20), (6, 20)]
    for i, (k, dst) in enumerate(zip(eunuchs[:6], ambush_dsts)):
        g.append(dict(Actor=k, Emote='!!', After=r2(2.4 + (i % 3) * .08)))
        g.append(dict(Actor=k, Move=list(dst), Ease='line', Speed=1.75, After=r2(2.45 + i * .05), Free=True))

    # 3.05..4.1s: He Jin shocked ('!'), slashed twice (hit effect), and collapses into a prone corpse (Pose='lie')!
    g.append(dict(Actor='하진', Emote='!', After=3.05))
    g.append(dict(Actor='환관#2', Strike='하진', Motion='action', React='hit', Tempo=STRIKE_TEMPO, After=3.35))
    g.append(dict(Actor='환관#3', Strike='하진', Motion='action', React='hit', Tempo=STRIKE_TEMPO, After=3.85))
    g.append(dict(Actor='하진', Pose='lie', Hold=True, After=4.05))

    # 3.5..4.0s: Surrounding non-assassin eunuchs (#7..#14) ALSO pop '!' in shock when He Jin is assassinated!
    for i, k in enumerate(eunuchs[6:]):
        g.append(dict(Actor=k, Emote='!', After=r2(3.55 + (i % 4) * .11)))

    # 4.7..5.1s: Eunuchs pop '!' again and turn SW as Yuan Shao & soldiers burst in from SW
    for i, k in enumerate(eunuchs):
        g.append(dict(Actor=k, Emote='!', After=r2(4.75 + (i % 4) * .09)))
        if k != '환관#1':
            g.append(dict(Actor=k, Face='SW', After=r2(4.85 + (i % 4) * .08)))

    # 4.3s+: Non-combat Yuan Shao & Yuan Shu advance behind the vanguard (stopping cleanly at v=23..24, clear of all fights)
    g.append(dict(Actor='원소', Enter=[6, 36], Move=[6, 23], Ease='line', Speed=1.55, After=4.3, Free=True))
    g.append(dict(Actor='원소', Emote='!!', After=6.7))
    g.append(dict(Actor='원소', Play='action', After=7.0))
    g.append(dict(Actor='원술', Enter=[7, 37], Move=[7, 24], Ease='line', Speed=1.50, After=4.45, Free=True))
    g.append(dict(Actor='원술', Emote='!!', After=6.9))

    # Ongoing active melee across all 13 non-escaping eunuchs (#2..#14) —
    # EVERY strike uses React='hit' (NO white block oval!) and NO Kill=True (nobody vanishes or gets walked through!).
    # Clashes continue in repeated exchanges all the way through t=12.0s while 환관#1 stutter-backs & bolts NE!
    # Format: (troop_idx, eunuch_key, waypoints_list, t_in)
    brawl_plan = [
        # Wave 1: outer courtyard eunuchs (v=22..24)
        (0,  '환관#9',  [(3, 25)],                4.25),
        (1,  '환관#10', [(10, 25)],               4.35),
        (2,  '환관#7',  [(2, 23)],                4.45),
        (3,  '환관#8',  [(11, 23)],               4.55),
        # Wave 2: ambushers around He Jin's corpse (v=19..20)
        (4,  '환관#6',  [(6, 21)],                4.65),
        (5,  '환관#5',  [(5, 21)],                4.75),
        (6,  '환관#4',  [(7, 21)],                4.85),
        (7,  '환관#3',  [(4, 19)],                5.05),
        (8,  '환관#2',  [(8, 19)],                5.15),
        # Wave 3: upper courtyard eunuchs (v=15..16), routed cleanly around Wave 1/2 fighters
        (9,  '환관#11', [(4, 23), (3, 18), (2, 17)],  5.20),
        (10, '환관#12', [(9, 23), (10, 18), (11, 17)], 5.30),
        (11, '환관#13', [(4, 22), (3, 17), (4, 16)],  5.55),
        (12, '환관#14', [(9, 22), (9, 16)],           5.65),
    ]
    for ti, ek, wps, t_in in brawl_plan:
        k, eu, ev = troops[ti]
        cur_u, cur_v, cur_t = eu, ev, t_in
        for wi, dst in enumerate(wps):
            step = dict(Actor=k, Move=list(dst), Ease='line', Speed=1.55, After=r2(cur_t), Free=True)
            if wi == 0:
                step['Enter'] = [eu, ev]
            g.append(step)
            cur_t += math.hypot(dst[0] - cur_u, dst[1] - cur_v) * STEP / 1.55
            cur_u, cur_v = dst
        arr = cur_t
        # Keep continuous back-and-forth clashes with hit effects until end of cut (t ~ 12.2s)
        t_hit = arr + .10
        step_i = 0
        while t_hit < 11.8:
            if step_i % 2 == 0:
                g.append(dict(Actor=k, Strike=ek, React='hit', Tempo=STRIKE_TEMPO, After=r2(t_hit)))
            else:
                g.append(dict(Actor=ek, Strike=k, Motion='action', React='hit', Tempo=STRIKE_TEMPO, After=r2(t_hit)))
            t_hit += 1.05 + (ti % 3) * .18
            step_i += 1

    # 5.3..8.1s: Lone eunuch (환관#1) stutter-steps backward NE little by little (keeping Face='SW' toward the brawl!)
    for ts, pos in ((5.30, [6, 17]), (6.10, [6, 16]), (6.90, [6, 15]), (7.65, [6, 14])):
        g.append(dict(Actor='환관#1', Move=pos, Ease='line', Speed=.55, Face='SW', After=r2(ts), Free=True))

    # 8.25s+: Near screen center, 환관#1 pops '!!' and bolts rapidly NE up to the grand palace_gate (10.0s)
    g.append(dict(Actor='환관#1', Emote='!!', After=8.25))
    g.append(dict(Actor='환관#1', Move=[6, 4], Ease='line', Speed=1.70, After=8.35, Free=True))
    # 10.05s+: the gate is shut — he looks back at the melee, then runs out of the pillared forecourt and SE along
    #          the palace front, past the circle's rim (nobody fades out in the middle of the shot)
    g.append(dict(Actor='환관#1', Emote='!', After=10.05))
    g.append(dict(Actor='환관#1', Face='SW', After=10.2))
    g.append(dict(Actor='환관#1', Via=[[6, 8]], Move=[22, 8], Speed=1.80, After=10.45, Free=True))

    g.append(dict(Wait=12.8))
    s.extra['End'] = 12.1
    s.group(g)
    return s


def build_eunuchs3(Shot, ROOT):
    # Cut 3: Y-shaped palace interior with solid 3D imperial indoor walls (iwall height 8) occluding the upper corridor
    s = Shot('eunuchs3', 'S_title_eunuchs_hall', (7.5, 16), radius=.46, time='night', hold=.2, interior=True)
    s.cams += [(7.5, 11), (7.5, 5)]
    s.actor('cam#1', (7.5, 16), 'NE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # Royal family seated at the Y-junction directly in front of the solid imperial wall (v=8)
    s.actor('소제', (7, 10), 'SW', 'xiandi_noncombat', 'han', Pose='throne', Hold=True)
    s.actor('하태후', (6, 10), 'SW', 'empress_he_noncombat', 'han', Pose='sit', Hold=True)
    s.actor('유협', (8, 10), 'SW', 'liuxie_noncombat', 'han', Pose='sit', Hold=True)
    s.actor('시녀#1', (5, 10), 'SE', 'palace_maid_noncombat', 'han')
    s.actor('시녀#2', (9, 10), 'NW', 'palace_maid_noncombat', 'han')

    # Lead eunuch & 4 palace guards rushing up the SW stem
    s.actor('환관#1', (7, 16), 'NE', 'eunuch_noncombat', 'han')
    guards = [('금군#1', 6, 16), ('금군#2', 8, 16), ('금군#3', 6, 17), ('금군#4', 8, 17)]
    for k, u, v in guards:
        s.actor(k, (u, v), 'NE', 'guards', 'han')

    g = [
        # Constant-speed SW->NE forced scroll throughout Cut 3 ((7.5, 16) -> (7.5, 2), Speed 0.44 -> ~8.9s)
        dict(Actor='cam#1', Move=[7.5, 2], Ease='line', Speed=.44, After=0, Free=True),
        dict(Actor='환관#1', Emote='!!', After=.25),
        dict(Actor='환관#1', Move=[7, 12], Ease='line', Speed=1.35, After=.1, Free=True),
        dict(Actor='금군#1', Move=[6, 12], Ease='line', Speed=1.25, After=.25, Free=True),
        dict(Actor='금군#2', Move=[8, 12], Ease='line', Speed=1.25, After=.25, Free=True),
        dict(Actor='금군#3', Move=[6, 13], Ease='line', Speed=1.25, After=.45, Free=True),
        dict(Actor='금군#4', Move=[8, 13], Ease='line', Speed=1.25, After=.45, Free=True),
        # Talk during constant scroll
        dict(Actor='환관#1', Emote='…', After=1.5),
        dict(Actor='환관#1', Emote='…', After=2.35),
        dict(Actor='소제', Emote='!', After=2.55),
        dict(Actor='하태후', Emote='!', After=2.70),
        dict(Actor='유협', Emote='!', After=2.82),
        dict(Actor='소제', Pose='idle', After=2.95),
        dict(Actor='하태후', Pose='idle', After=3.05),
        dict(Actor='유협', Pose='idle', After=3.10),
        # Near center, everyone walks in ONE continuous Via->Move far down the extra-long NE corridor (v=-15..-23)
        # with NO Exit=True: by fade-out (End=8.2s) nobody has reached the corridor end, so nobody can ever turn back!
        dict(Actor='환관#1', Via=[[11, 12]], Move=[11, -18], Speed=1.20, After=3.10, Free=True),
        dict(Actor='소제',   Via=[[11, 10]], Move=[11, -19], Speed=1.05, After=3.35, Free=True),
        dict(Actor='유협',   Via=[[12, 10]], Move=[12, -18], Speed=1.05, After=3.55, Free=True),
        dict(Actor='하태후', Via=[[11, 10]], Move=[11, -20], Speed=1.00, After=3.80, Free=True),
        dict(Actor='시녀#1', Via=[[11, 10]], Move=[11, -21], Speed=1.05, After=4.20, Free=True),
        dict(Actor='시녀#2', Via=[[12, 10]], Move=[12, -19], Speed=1.05, After=4.35, Free=True),
        dict(Actor='금군#1', Via=[[11, 12]], Move=[11, -22], Speed=1.15, After=4.65, Free=True),
        dict(Actor='금군#2', Via=[[12, 12]], Move=[12, -20], Speed=1.15, After=4.85, Free=True),
        dict(Actor='금군#3', Via=[[6, 12], [11, 12]], Move=[11, -23], Speed=1.15, After=5.15, Free=True),
        dict(Actor='금군#4', Via=[[8, 12], [12, 12]], Move=[12, -21], Speed=1.15, After=5.35, Free=True),
        dict(Wait=8.8),
    ]
    s.extra['End'] = 8.2
    s.group(g)
    return s


def build_eunuchs4(Shot, ROOT):
    # Cut 4: High Luoyang city wall (height 4, SW gate visible at v=30) -> royal party emerges NE ->
    #        mounted Dong Zhuo & endless cavalry vanguard appear -> scroll stops ->
    #        lead eunuch '... ... ...' -> Dong Zhuo dismounts BESIDE his horse (8, 7), stomps SW, cuts lead eunuch
    #        into a prone corpse (Pose='lie', does NOT disappear!) -> surviving royal party pops staggered '!' within 0.5s
    rnd = random.Random(1894)
    s = Shot('eunuchs4', 'S_title_eunuchs_escape', (9.5, 27), radius=.46, time='night', hold=.3)
    s.cams += [(9.5, 19), (9.5, 11.5)]
    s.actor('cam#1', (9.5, 27), 'NE', 'light_infantry', 'han', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # Royal fleeing party starting right behind the NE foot of the towering height-4 wall (v=21..24, height 0)
    party = [
        ('환관#1', (9, 21), 'eunuch_noncombat', (9, 13)),
        ('환관#2', (8, 22), 'eunuch_noncombat', (8, 14)),
        ('소제',   (9, 22), 'xiandi_noncombat', (9, 14)),
        ('환관#3', (10, 22), 'eunuch_noncombat', (10, 14)),
        ('시녀#1', (8, 23), 'palace_maid_noncombat', (8, 15)),
        ('하태후', (9, 23), 'empress_he_noncombat', (9, 15)),
        ('유협',   (10, 23), 'liuxie_noncombat', (10, 15)),
        ('시녀#2', (9, 24), 'palace_maid_noncombat', (9, 16)),
    ]
    for k, start, spr, _ in party:
        s.actor(k, start, 'NE', spr, 'han')

    # Mounted Dong Zhuo (dongzhuo_mounted -> dismounts BESIDE horse at [8, 7] as dongzhuo_noncombat)
    s.actor('동탁', (9, 7), 'SW', 'dongzhuo_mounted', 'dong', Hold=True)
    s.actor('동탁말', (9, 7), 'SW', 'royal_guard_horse', 'dong', Off=True, Hold=True)

    # 4 royal guard generals flanking Dong Zhuo (kept clear of (8, 7) dismount cell!)
    generals = [(6, 7), (11, 7), (7, 6), (10, 6)]
    for i, at in enumerate(generals):
        s.actor(f'서량장수#{i + 1}', at, 'SW', 'royal_guard', 'dong', Hold=True)

    # Endless light cavalry vanguard stretching deep into off-screen NE (v=5 back to v=-2)
    cav_spots = [
        (4, 6), (6, 5), (9, 5), (12, 5), (14, 6),
        (3, 4), (5, 4), (8, 4), (11, 4), (13, 4), (15, 4),
        (4, 2), (7, 2), (10, 2), (13, 2), (16, 2),
        (3, 0), (6, 0), (9, 0), (12, 0), (15, 0),
        (5, -2), (8, -2), (11, -2), (14, -2),
    ]
    for i, at in enumerate(cav_spots):
        s.actor(f'서량기병#{i + 1}', at, 'SW', 'light_cavalry', 'dong', Hold=True)

    g = []
    # 0.0..6.8s: Constant-speed SW->NE scroll ((9.5, 27) -> (9.5, 11.5), Speed 0.64 -> 6.78s) -> STOPS!
    g.append(dict(Actor='cam#1', Move=[9.5, 11.5], Ease='line', Speed=.64, After=0, Free=True))

    # 0.2..4.4s: Royal party flees NE faster than the scroll (Speed 0.88), emerging from behind the high wall
    for i, (k, start, _, dst) in enumerate(party):
        g.append(dict(Actor=k, Move=list(dst), Ease='line', Speed=.88, After=r2(.2 + i * .06), Free=True))

    # 6.9..9.1s: Scroll has stopped; lead eunuch pleads '... ... ...' three times facing Dong Zhuo
    g.append(dict(Actor='환관#1', Emote='…', After=6.9))
    g.append(dict(Actor='환관#1', Emote='…', After=7.9))
    g.append(dict(Actor='환관#1', Emote='…', After=8.9))

    # 9.6s: Dong Zhuo dismounts BESIDE his horse ([8, 7], next to horse at [9, 7]!), then stomps SW to [9, 12]
    g.append(dict(Actor='동탁말', Place=[9, 7], After=9.6))
    g.append(dict(Actor='동탁', Sprite='dongzhuo_noncombat', Place=[8, 7], Face='SW', After=9.6))
    g.append(dict(Actor='동탁', Move=[9, 12], Ease='line', Speed=.54, After=9.9, Free=True))

    # 12.6s: Dong Zhuo cuts down the lead eunuch (hit effect) -> lead eunuch falls as prone corpse (Pose='lie')!
    g.append(dict(Actor='동탁', Strike='환관#1', Motion='action', React='hit', Tempo=1.3, After=12.65))
    g.append(dict(Actor='환관#1', Pose='lie', Hold=True, After=12.90))

    # 13.05..13.55s: Every surviving member of the imperial party pops '!' staggered randomly within 0.5s
    shocked = [k for k, _, _, _ in party if k != '환관#1']
    for k in shocked:
        g.append(dict(Actor=k, Emote='!', After=r2(13.05 + rnd.uniform(0.03, 0.47))))

    # Hold the post-kill '!' tableau for ~3 full seconds before fade-out!
    g.append(dict(Wait=17.5))
    s.extra['End'] = 16.8
    s.group(g)
    return s
