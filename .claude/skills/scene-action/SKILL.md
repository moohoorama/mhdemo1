---
name: scene-action
description: Choreographs action in the ver5 SRPG's scenes and title reel — cheers and jumps (Hop), deaths (Fall/Kill: reel, kneel, topple; riders thrown with Drop), duels (Strike exchanges at Tempo 2 with counters on landing, backstep dodges facing the foe, pushes the striker follows, footwork, a stronger side via favor) and melees (engage on arrival, fights of set exchanges, chases cutting from behind, routs in lanes with gang-ups, brawls) — with nobody idle, every blow in reach, nobody popping in or out mid-screen, no walking through walls or people, and shots that open and close while people are still moving; built with the helpers and checks of tools/title_reel/build.py and checked by TestTitleReelNoPopIn and game captures. Use for "일기토 연출", "합이 끊겨/급박하게", "등 보이며 피해", "교전/난전 연출", "쓰러지는 모습", "죽는 연출", "점프/환호", "병사들이 멀뚱히 있어", "칼이 안 닿는데 휘둘러", "겹쳐 보여", "갑자기 나타나/사라져", or when a scene or reel shot has fighting in it.
---

# Scene action

Work from `ver5/`. Read `docs/presentation-scene-action.md` first: the rules the user set (nobody idle, blows only at
reach, enter and leave past the edge, no overlaps, facing after a move, props never sliding in empty hands, closing
while still moving), the engine steps for jumps, deaths, duels and melees, the generator helpers (`duel`, `fight`,
`engage`, `chase`, `flee`, `melee_round`, `brawl`, `cheer`) and what `Shot.check` and the tests catch. The step format
is `docs/presentation-scene.md`. Report to the user in Korean.

## Steps

1. **Read the moment.** Who fights whom, who wins, who runs, how long the shot lasts, where the camera goes. For a
   duel decide the exchanges and whether one side dominates; for a melee who is outnumbered and where help comes from.
2. **Lay it out in time, not in rounds.** Every step has an `After`; one group per beat. Compute arrivals so a blow
   lands the moment two people are adjacent (`engage` returns the arrival), and so a fighter who has cut one man down
   meets the next at once (bring the next foe toward him if he is far).
3. **Build with the helpers** in `tools/title_reel/build.py` (story scenes in `assets/scenes/chNN.json` use the same
   steps by hand). Rows a cell apart overlap on screen: run crowds two or three rows apart, followers on a side row.
4. **Check** with `python3 tools/title_reel/build.py` (writes only when every shot passes); for one shot import the
   function and run `check()`. Never silence a failed check by dropping a person without dropping what is tied to
   them (a boat, a prop, their blows).
5. **Look** at it: `uidemo-vm -ui titlereel -node <컷> -frames N -at …` (or `-ui scenenode -stage <노드>`), one
   capture at a time under `lockf`, several frames in a row for a motion; crop and enlarge for facing and reach.
   `go test -p 1 -run 'TestTitleReel|TestScene' ./internal/gui/`.
6. **Record** what changed in `docs/history.md`, and add any new rule or trap to `docs/presentation-scene-action.md`.

Engine changes (a new motion rule, a new step) go in `internal/gui/scene_melee.go`, `scene_strike.go` or `scene.go`
with the step documented in `internal/scenes/scenes.go` and `docs/presentation-scene.md`; game data names must not
appear in engine code (`go test ./internal/content/` checks it).
