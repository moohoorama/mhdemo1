package ai

import (
	"slices"
	"strconv"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

// subPlan distills active secondary (bonus) objectives into tactical signals for evaluator.
// Every signal is derived generically from the stage's Sub goals, Duels, Events, and Areas.
type subPlan struct {
	protect     map[string]bool       // ally unit IDs to protect/heal (alive:X, alive:tag>=N, fled:X)
	kill        map[string]float64    // enemy unit IDs to prioritize defeating -> worth multiplier
	noKill      map[string]bool       // enemy unit IDs other allies must not kill (pending duel partner)
	noHit       map[string]bool       // enemy unit IDs not to damage yet (prerequisite !hp:X<100)
	duelTarget  string                // enemy unit ID this actor must move adjacent to for a sub duel
	duelWalk    *walkGrid // BFS walk distance toward duelTarget
	goalArea    *walkGrid // BFS walk distance toward a sub goal's at:me:area
	goalCells     []content.Point       // target cells for goalArea (for plan/onWay when rushing)
	goalLeaves    bool                  // true when stepping into goalArea immediately exits/escapes the unit
	killWalk    *walkGrid // BFS walk distance toward sub-kill targets
	killUrgent  bool                  // true when a sub-kill target must not flee (!fled:X)
	protectWalk *walkGrid // BFS walk distance toward threatened/wounded protected allies
	protectUrgent bool                  // true when a protected ally is actively wounded (<80% HP)
	defendAreas []int                 // area IDs enemies must not enter (!flag:F events with at:enemy:A)
	defendCells map[content.Point]bool
	avoidAreas  []int                 // area IDs allies must not enter (!flag:F events with at:ally:A)
	avoidCells  map[content.Point]bool
	delayWin    bool // hold off on finishing victory early while achievable sub goals remain
	clearGoal   bool // clear x.goal completely while prerequisite victory flag areas are uncaptured
	noFarm      bool // disable FarmKills stalling when protecting allies, defending areas, or under a turn limit
	rushLimit   int  // effective round limit (>0) when a sub goal requires finishing before a round
}

func buildSubPlan(x *evaluator) *subPlan {
	if x.me.Faction != "ally" || x.o.Map == nil {
		return nil
	}
	subs := x.o.Map.Sub
	if !x.SubGoals || len(subs) == 0 {
		sp := &subPlan{}
		applyVictoryAreaPlan(x, sp)
		if sp.goalArea == nil && !sp.clearGoal {
			return nil
		}
		return sp
	}
	done := x.e.SubDone()
	sp := &subPlan{
		protect: map[string]bool{},
		kill:    map[string]float64{},
		noKill:  map[string]bool{},
		noHit:   map[string]bool{},
	}

	// Effective turns left for deciding whether it is still safe to delay victory.
	turnsLeft := 8
	if limit := x.o.Map.TurnLimit; limit > 0 {
		turnsLeft = max(1, limit-x.o.Round+1)
	}

	// Helper: match living units of a faction by exact ID or tag.
	matchUnits := func(faction, key string) []core.UnitView {
		src := x.enemyUnits
		if faction == "ally" {
			src = x.allyUnits
		}
		var out []core.UnitView
		for _, u := range src {
			if u.ID == key || u.Group == key {
				out = append(out, u)
			}
		}
		return out
	}

	var areaSeeds []content.Point
	hasPendingDuel := false
	for i, sub := range subs {
		isDone := i < len(done) && done[i]
		hasNoFlee := false
		for _, cond := range sub.If {
			if strings.HasPrefix(cond, "!fled:") {
				hasNoFlee = true
			}
		}
		for _, cond := range sub.If {
			switch {
			case strings.HasPrefix(cond, "alive:"):
				// alive:id or alive:tag>=N
				body := strings.TrimPrefix(cond, "alive:")
				if idx := strings.IndexAny(body, ">=<"); idx >= 0 {
					body = body[:idx]
				}
				for _, u := range matchUnits("ally", body) {
					sp.protect[u.ID] = true
				}

			case strings.HasPrefix(cond, "fled:"):
				if isDone {
					continue
				}
				target := strings.TrimPrefix(cond, "fled:")
				if allies := matchUnits("ally", target); len(allies) > 0 {
					for _, u := range allies {
						sp.protect[u.ID] = true
					}
					sp.delayWin = true
				}

			case strings.HasPrefix(cond, "!defeated:"):
				if !isDone {
					continue // already failed
				}
				target := strings.TrimPrefix(cond, "!defeated:")
				if target == "ally" {
					for _, u := range x.allyUnits {
						sp.protect[u.ID] = true
					}
				} else {
					for _, u := range matchUnits("ally", target) {
						sp.protect[u.ID] = true
					}
				}

			case strings.HasPrefix(cond, "defeated:"), strings.HasPrefix(cond, "alldefeated:"):
				if isDone {
					continue
				}
				target := strings.TrimPrefix(strings.TrimPrefix(cond, "alldefeated:"), "defeated:")
				if enemies := matchUnits("enemy", target); len(enemies) > 0 {
					mult := x.weights().SubKillWorth
					if hasNoFlee {
						mult = max(8.0, mult*2.2)
						sp.killUrgent = true
					}
					for _, u := range enemies {
						if mult > sp.kill[u.ID] {
							sp.kill[u.ID] = mult
						}
					}
					sp.delayWin = true
				} else {
					// If the sub-kill target hasn't spawned yet (scheduled by a later event, e.g. round>=6),
					// delay ending the battle early until it arrives.
					spawned := false
					for _, uv := range x.o.UnitViews {
						if uv.ID == target || uv.Group == target {
							spawned = true
							break
						}
					}
					if !spawned {
						for _, ev := range x.o.Map.Events {
							if _, ok := eventSpawnPoint(ev, target); ok {
								sp.delayWin = true
								break
							}
						}
					}
				}

			case strings.HasPrefix(cond, "duel:"):
				if isDone {
					continue
				}
				duelID := strings.TrimPrefix(cond, "duel:")
				for _, d := range x.o.Map.Duels {
					if d.ID != duelID {
						continue
					}
					ally := x.unit(d.Ally)
					if ally == nil || ally.HP <= 0 {
						continue
					}
					enemy := x.unit(d.Enemy)
					if enemy == nil || enemy.HP <= 0 {
						// Check if d.Enemy has never spawned yet (not present in UnitViews at all).
						spawned := false
						for _, uv := range x.o.UnitViews {
							if uv.ID == d.Enemy {
								spawned = true
								break
							}
						}
						if !spawned {
							if x.me.ID == d.Ally {
								// Walk to the at:ally:<area> trigger closest to where our duel partner spawns!
								bestDist := 999
								var bestCells []content.Point
								for _, ev := range x.o.Map.Events {
									spPt, ok := eventSpawnPoint(ev, d.Enemy)
									if !ok {
										continue
									}
									for _, a := range eventAllyAreas(ev) {
										cells := stageAreaCells(x.o.Map, a)
										for _, c := range cells {
											if dist := distance(spPt.X, spPt.Y, c.X, c.Y); dist < bestDist {
												bestDist = dist
												bestCells = cells
											}
										}
									}
								}
								if len(bestCells) > 0 {
									areaSeeds = append(areaSeeds, bestCells...)
								}
							}
							if x.o.Round <= 3 {
								hasPendingDuel = true
								sp.delayWin = true
							}
						}
						continue
					}
					if x.me.ID == d.Ally {
						sp.duelTarget = d.Enemy
					} else {
						sp.noKill[d.Enemy] = true
					}
					hasPendingDuel = true
					sp.delayWin = true
				}

			case strings.HasPrefix(cond, "at:"):
				if isDone {
					continue
				}
				parts := strings.Split(cond, ":")
				if len(parts) == 3 {
					unitKey := parts[1]
					areaID, err := strconv.Atoi(parts[2])
					if err == nil {
						if allies := matchUnits("ally", unitKey); len(allies) > 0 {
							sp.delayWin = true
							if x.me.ID == unitKey || x.me.Group == unitKey {
								areaSeeds = append(areaSeeds, stageAreaCells(x.o.Map, areaID)...)
							}
						}
					}
				}

			case strings.HasPrefix(cond, "!round>="):
				if n, err := strconv.Atoi(strings.TrimPrefix(cond, "!round>=")); err == nil && n > 1 {
					if sp.rushLimit == 0 || n-1 < sp.rushLimit {
						sp.rushLimit = n - 1
					}
				}

			case strings.HasPrefix(cond, "!flag:"):
				if !isDone {
					continue // already failed
				}
				flagName := strings.TrimPrefix(cond, "!flag:")
				for _, ev := range x.o.Map.Events {
					if !eventSetsFlag(ev, flagName) {
						continue
					}
					for _, ec := range ev.If {
						if strings.HasPrefix(ec, "at:") {
							parts := strings.Split(ec, ":")
							if len(parts) == 3 {
								unitKey := parts[1]
								if areaID, err := strconv.Atoi(parts[2]); err == nil {
									if unitKey == "ally" || len(matchUnits("ally", unitKey)) > 0 {
										if !slices.Contains(sp.avoidAreas, areaID) {
											sp.avoidAreas = append(sp.avoidAreas, areaID)
										}
									} else {
										if !slices.Contains(sp.defendAreas, areaID) {
											sp.defendAreas = append(sp.defendAreas, areaID)
										}
										if unitKey != "enemy" {
											for _, u := range matchUnits("enemy", unitKey) {
												if 8.0 > sp.kill[u.ID] {
													sp.kill[u.ID] = 8.0
												}
												sp.killUrgent = true
											}
										}
									}
								}
							}
						} else if strings.HasPrefix(ec, "round>=") {
							if n, err := strconv.Atoi(strings.TrimPrefix(ec, "round>=")); err == nil && n > 1 {
								if sp.rushLimit == 0 || n-1 < sp.rushLimit {
									sp.rushLimit = n - 1
								}
							}
						}
					}
				}

			case strings.HasPrefix(cond, "flag:"):
				if isDone {
					continue
				}
				flagName := strings.TrimPrefix(cond, "flag:")
				if x.o.Flags[flagName] != 0 || x.o.PendingFlags[flagName] != 0 {
					continue
				}
				for _, ev := range x.o.Map.Events {
					if !eventSetsFlag(ev, flagName) {
						continue
					}
					var prereqAlive bool
					for _, ec := range ev.If {
						if strings.HasPrefix(ec, "defeated:") || strings.HasPrefix(ec, "alldefeated:") {
							target := strings.TrimPrefix(strings.TrimPrefix(ec, "alldefeated:"), "defeated:")
							for _, u := range matchUnits("enemy", target) {
								prereqAlive = true
								if 5.0 > sp.kill[u.ID] {
									sp.kill[u.ID] = 5.0
								}
							}
						} else if strings.HasPrefix(ec, "at:") {
							parts := strings.Split(ec, ":")
							if len(parts) == 3 {
								unitKey := parts[1]
								if areaID, err := strconv.Atoi(parts[2]); err == nil {
									if unitKey == "ally" {
										sp.delayWin = true
										if !x.me.AI && !lord(x.e, *x.me) {
											areaSeeds = append(areaSeeds, stageAreaCells(x.o.Map, areaID)...)
										}
									} else if allies := matchUnits("ally", unitKey); len(allies) > 0 {
										sp.delayWin = true
										if x.me.ID == unitKey || x.me.Group == unitKey {
											areaSeeds = append(areaSeeds, stageAreaCells(x.o.Map, areaID)...)
										}
									} else if enemies := matchUnits("enemy", unitKey); len(enemies) > 0 {
										// Wait for the enemy to reach areaID before defeating them (e.g., retreat-to-trap).
										sp.delayWin = true
										for _, u := range enemies {
											sp.noKill[u.ID] = true
										}
										// If a stage event triggers march toward areaID via a duel, pursue that duel.
										for _, rev := range x.o.Map.Events {
											marchesTarget := false
											for _, act := range rev.Do {
												if act.Kind == "ai" && act.GoalArea == areaID && slices.Contains(act.Targets, unitKey) {
													marchesTarget = true
													break
												}
											}
											if !marchesTarget {
												continue
											}
											for _, rc := range rev.If {
												if strings.HasPrefix(rc, "duel:") {
													duelID := strings.TrimPrefix(rc, "duel:")
													for _, d := range x.o.Map.Duels {
														if d.ID == duelID && x.e.DuelPending(d.Ally, d.Enemy) {
															if x.me.ID == d.Ally {
																sp.duelTarget = d.Enemy
															}
															hasPendingDuel = true
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
					if prereqAlive {
						sp.delayWin = true
						for _, ec := range ev.If {
							if strings.HasPrefix(ec, "!hp:") {
								body := strings.TrimPrefix(ec, "!hp:")
								if idx := strings.IndexAny(body, "<>="); idx >= 0 {
									target := body[:idx]
									for _, u := range matchUnits("enemy", target) {
										sp.noHit[u.ID] = true
									}
								}
							}
						}
					}
				}
			}
		}
	}
	// Never prioritize killing a unit that must stay alive for a pending duel or trap flag.
	for id := range sp.noKill {
		delete(sp.kill, id)
	}

	// Never delay victory if we are about to run out of turns, under a rush limit, or almost out of allies.
	partyFighters := 0
	for _, u := range x.allyUnits {
		if !u.AI && !lord(x.e, u) {
			partyFighters++
		}
	}
	if turnsLeft <= 3 || (sp.rushLimit > 0 && x.o.Round >= sp.rushLimit-2) || partyFighters <= 1 || victoryIsWaypoint(x.o.Map) {
		sp.delayWin = false
	}
	if sp.delayWin && lord(x.e, *x.me) && x.me.HP*10 < x.me.Stats.MaxHP*6 && x.incoming(x.me, content.Point{X: x.me.X, Y: x.me.Y}) > 0 {
		sp.delayWin = false
	}

	// Propagate protected allies into x.vital so existing healing, item, and menace logic covers them.
	for id := range sp.protect {
		if !slices.Contains(x.vital, id) {
			x.vital = append(x.vital, id)
		}
	}

	// Build BFS walk maps as needed.
	if sp.duelTarget != "" {
		if enemy := x.unit(sp.duelTarget); enemy != nil && enemy.HP > 0 {
			var adj []content.Point
			for _, d := range []content.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
				p := content.Point{X: enemy.X + d.X, Y: enemy.Y + d.Y}
				if p.X >= 0 && p.Y >= 0 && p.X < x.o.Map.Width && p.Y < x.o.Map.Height {
					adj = append(adj, p)
				}
			}
			if len(adj) > 0 {
				sp.duelWalk, _ = goalRoute(x.e, x.o, x.me, adj)
			}
		}
	}
	if len(areaSeeds) > 0 {
		sp.goalArea, _ = goalRoute(x.e, x.o, x.me, areaSeeds)
	}
	if len(sp.kill) > 0 && sp.duelTarget == "" && sp.goalArea == nil && (!hasPendingDuel || sp.killUrgent) {
		var seeds []content.Point
		for id := range sp.kill {
			if u := x.unit(id); u != nil && u.HP > 0 {
				seeds = append(seeds, content.Point{X: u.X, Y: u.Y})
			}
		}
		if len(seeds) > 0 {
			sp.killWalk, _ = goalRoute(x.e, x.o, x.me, seeds)
		}
	}
	if len(sp.protect) > 0 && sp.duelTarget == "" && sp.goalArea == nil {
		// Collect living protected allies (excluding me) in deterministic order.
		var protList []core.UnitView
		for id := range sp.protect {
			if u := x.unit(id); u != nil && u.HP > 0 && u.ID != x.me.ID {
				protList = append(protList, *u)
			}
		}
		if len(protList) > 1 && !x.me.AI && !lord(x.e, *x.me) {
			// Multiple protected allies (e.g., two fronts): send up to 2 fastest non-lord allies to the
			// farther/unassisted protected ally while the rest stay with the main front and escort the lord.
			var lordPos content.Point
			for _, a := range x.allyUnits {
				if lord(x.e, a) {
					lordPos = content.Point{X: a.X, Y: a.Y}
					break
				}
			}
			// Sort protected allies by distance from the lord (farthest first).
			slices.SortFunc(protList, func(a, b core.UnitView) int {
				da := distance(a.X, a.Y, lordPos.X, lordPos.Y)
				db := distance(b.X, b.Y, lordPos.X, lordPos.Y)
				if da != db {
					return db - da
				}
				return strings.Compare(a.ID, b.ID)
			})
			farProt := protList[0]
			nearProt := protList[len(protList)-1]
			// Sort non-lord player fighters by Move descending (fastest cavalry first).
			type fInfo struct {
				id   string
				move int
			}
			var fighters []fInfo
			for _, a := range x.allyUnits {
				if !a.AI && !lord(x.e, a) {
					fighters = append(fighters, fInfo{id: a.ID, move: x.e.Data().Classes[a.Class].Move})
				}
			}
			slices.SortFunc(fighters, func(a, b fInfo) int {
				if a.move != b.move {
					return b.move - a.move
				}
				return strings.Compare(a.id, b.id)
			})
			myRank := -1
			for i, f := range fighters {
				if f.id == x.me.ID {
					myRank = i
					break
				}
			}
			rescuers := min(2, max(1, len(fighters)/3))
			if myRank >= 0 && myRank < rescuers {
				sp.protectWalk, _ = goalRoute(x.e, x.o, x.me, []content.Point{{X: farProt.X, Y: farProt.Y}})
				sp.protectUrgent = true // override escort for the dedicated rescue squad
			} else if nearProt.HP*10 < nearProt.Stats.MaxHP*8 || x.nearFight(&nearProt) {
				sp.protectWalk, _ = goalRoute(x.e, x.o, x.me, []content.Point{{X: nearProt.X, Y: nearProt.Y}})
			}
		} else if len(protList) > 0 {
			var wounded, near []content.Point
			for _, u := range protList {
				pt := content.Point{X: u.X, Y: u.Y}
				if u.HP*10 < u.Stats.MaxHP*8 {
					wounded = append(wounded, pt)
				} else if x.nearFight(&u) {
					near = append(near, pt)
				}
			}
			if len(wounded) > 0 {
				sp.protectWalk, _ = goalRoute(x.e, x.o, x.me, wounded)
				sp.protectUrgent = true
			} else if len(near) > 0 {
				sp.protectWalk, _ = goalRoute(x.e, x.o, x.me, near)
			}
		}
	}
	// Victory flag-capture areas (e.g., capture depots before escaping) and fled:me escape areas.
	if sp.duelTarget == "" && sp.goalArea == nil {
		applyVictoryAreaPlan(x, sp)
	}
	if len(sp.defendAreas) > 0 {
		sp.defendCells = map[content.Point]bool{}
		for _, a := range sp.defendAreas {
			for _, p := range stageAreaCells(x.o.Map, a) {
				sp.defendCells[p] = true
			}
		}
	}
	if len(sp.avoidAreas) > 0 {
		sp.avoidCells = map[content.Point]bool{}
		for _, a := range sp.avoidAreas {
			for _, p := range stageAreaCells(x.o.Map, a) {
				sp.avoidCells[p] = true
			}
		}
	}
	if !sp.delayWin && (len(sp.protect) > 0 || len(sp.defendAreas) > 0 || len(sp.avoidAreas) > 0 || sp.rushLimit > 0) {
		sp.noFarm = true
	}
	return sp
}

// eventLeavesUnit reports whether ev contains a cutscene leave step for unitID.
func eventLeavesUnit(ev content.BattleEvent, unitID string) bool {
	for _, a := range ev.Do {
		if a.Kind == "cutscene" {
			for _, grp := range a.Steps {
				for _, st := range grp {
					if st.Kind == "leave" && st.Unit == unitID {
						return true
					}
				}
			}
		}
	}
	return false
}

// applyVictoryAreaPlan guides allies to capture prerequisite Victory flag areas
// (e.g. "flag:..." set by "at:ally:<area>" or "at:<unit>:<area>") and then escape via "fled:<me>" areas.
// It runs for all ally evaluators regardless of SubGoals because these are main Victory conditions.
func applyVictoryAreaPlan(x *evaluator, sp *subPlan) {
	type reqArea struct {
		area int
		unit string // "" for any ally ("at:ally:<area>"), or specific unit ID ("at:<id>:<area>")
	}
	var uncaptured []reqArea
	var myFleeArea int
	for _, vg := range x.o.Map.Victory {
		for _, cond := range vg.If {
			if strings.HasPrefix(cond, "flag:") {
				fn := strings.TrimPrefix(cond, "flag:")
				if x.o.Flags[fn] == 0 && x.o.PendingFlags[fn] == 0 {
					for _, ev := range x.o.Map.Events {
						if !eventSetsFlag(ev, fn) {
							continue
						}
						for _, ec := range ev.If {
							if strings.HasPrefix(ec, "at:") {
								parts := strings.Split(ec, ":")
								if len(parts) == 3 {
									if a, err := strconv.Atoi(parts[2]); err == nil {
										u := parts[1]
										if u == "ally" {
											u = ""
										}
										exists := false
										for _, ra := range uncaptured {
											if ra.area == a && ra.unit == u {
												exists = true
												break
											}
										}
										if !exists {
											uncaptured = append(uncaptured, reqArea{area: a, unit: u})
										}
									}
								}
							}
						}
					}
				}
			}
		}
		for _, cond := range vg.If {
			if cond == "fled:"+x.me.ID {
				for _, ev := range x.o.Map.Events {
					if !eventLeavesUnit(ev, x.me.ID) {
						continue
					}
					for _, ec := range ev.If {
						if strings.HasPrefix(ec, "at:"+x.me.ID+":") {
							if a, err := strconv.Atoi(strings.TrimPrefix(ec, "at:"+x.me.ID+":")); err == nil {
								myFleeArea = a
							}
						}
					}
				}
			}
		}
	}
	if len(uncaptured) > 0 {
		sp.clearGoal = true
		mustFlee := map[string]bool{}
		for _, vg := range x.o.Map.Victory {
			for _, cond := range vg.If {
				if strings.HasPrefix(cond, "fled:") {
					mustFlee[strings.TrimPrefix(cond, "fled:")] = true
				}
			}
		}
		// Check if any uncaptured area specifically requires this unit, or if all require OTHER specific units.
		var mySpecific []int
		var anyAlly []int
		var otherSpecific []int
		for _, ra := range uncaptured {
			if ra.unit == x.me.ID {
				mySpecific = append(mySpecific, ra.area)
			} else if ra.unit == "" {
				anyAlly = append(anyAlly, ra.area)
			} else {
				otherSpecific = append(otherSpecific, ra.area)
			}
		}
		var chosen []content.Point
		if len(mySpecific) > 0 {
			// This unit is specifically required at an area (e.g. Huang Zhong at Wan Castle granary).
			slices.Sort(mySpecific)
			chosen = stageAreaCells(x.o.Map, mySpecific[0])
		} else if len(anyAlly) == 0 && len(otherSpecific) > 0 {
			// Prerequisite area requires a DIFFERENT specific unit.
			if mustFlee[x.me.ID] && myFleeArea > 0 {
				// Another must-flee unit (e.g. Zhao Yun on the decoy flank) heads straight back to its escape area!
				chosen = stageAreaCells(x.o.Map, myFleeArea)
				sp.goalLeaves = true
			} else {
				// Non-flee escorts push toward the required unit's objective area to clear the path.
				slices.Sort(otherSpecific)
				chosen = stageAreaCells(x.o.Map, otherSpecific[0])
			}
		} else {
			var uncapturedAreas []int
			for _, ra := range uncaptured {
				if !slices.Contains(uncapturedAreas, ra.area) {
					uncapturedAreas = append(uncapturedAreas, ra.area)
				}
			}
			slices.Sort(uncapturedAreas)
			mePt := content.Point{X: x.me.X, Y: x.me.Y}
			for _, a := range uncapturedAreas {
				cells := stageAreaCells(x.o.Map, a)
				if slices.Contains(cells, mePt) {
					chosen = cells
					break
				}
			}
			if len(chosen) == 0 {
				var open []int
				for _, a := range uncapturedAreas {
					cells := stageAreaCells(x.o.Map, a)
					occupied := false
					for _, u := range x.allyUnits {
						if u.ID != x.me.ID && slices.Contains(cells, content.Point{X: u.X, Y: u.Y}) {
							occupied = true
							break
						}
					}
					if !occupied {
						open = append(open, a)
					}
				}
				if len(open) > 0 {
					slices.Sort(open)
					type aInfo struct {
						id   string
						move int
					}
					var nonFlee []aInfo
					for _, u := range x.allyUnits {
						if !u.AI && !mustFlee[u.ID] {
							nonFlee = append(nonFlee, aInfo{id: u.ID, move: x.e.Data().Classes[u.Class].Move})
						}
					}
					slices.SortFunc(nonFlee, func(a, b aInfo) int {
						if a.move != b.move {
							return b.move - a.move
						}
						return strings.Compare(a.id, b.id)
					})
					if mustFlee[x.me.ID] {
						chosen = stageAreaCells(x.o.Map, open[0])
					} else {
						myRank := -1
						for i, a := range nonFlee {
							if a.id == x.me.ID {
								myRank = i
								break
							}
						}
						if sp.rushLimit > 0 && len(open) >= 3 && len(nonFlee) >= 6 && myRank >= 0 {
							idx := (len(open) - 1) - ((myRank / 2) % len(open))
							chosen = stageAreaCells(x.o.Map, open[idx])
						} else {
							chosen = stageAreaCells(x.o.Map, open[0])
						}
					}
				}
			}
		}
		if len(chosen) > 0 {
			sp.goalArea, _ = goalRoute(x.e, x.o, x.me, chosen)
			sp.goalCells = chosen
		}
	} else if myFleeArea > 0 {
		if cells := stageAreaCells(x.o.Map, myFleeArea); len(cells) > 0 {
			sp.goalArea, _ = goalRoute(x.e, x.o, x.me, cells)
			sp.goalCells = cells
			sp.goalLeaves = true
		}
	}
}

// victoryIsWaypoint reports whether every current Victory clause is actually an intermediate waypoint
// (i.e., an event with Kind "goals" triggers on the same conditions and replaces Victory rather than ending the battle).
func victoryIsWaypoint(m *content.Stage) bool {
	if len(m.Victory) == 0 {
		return false
	}
	for _, vg := range m.Victory {
		if len(vg.If) == 0 {
			return false
		}
		matched := false
		for _, ev := range m.Events {
			if len(ev.If) != len(vg.If) {
				continue
			}
			same := true
			for i := range vg.If {
				if ev.If[i] != vg.If[i] {
					same = false
					break
				}
			}
			if !same {
				continue
			}
			for _, act := range ev.Do {
				if act.Kind == "goals" && len(act.Victory) > 0 {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func stageAreaCells(s *content.Stage, area int) []content.Point {
	var out []content.Point
	for _, a := range s.Areas {
		if a.ID != area {
			continue
		}
		for y := max(0, a.Rect.Y); y < min(s.Height, a.Rect.Y+a.Rect.H); y++ {
			for x := max(0, a.Rect.X); x < min(s.Width, a.Rect.X+a.Rect.W); x++ {
				out = append(out, content.Point{X: x, Y: y})
			}
		}
	}
	return out
}

func eventSpawnPoint(ev content.BattleEvent, charID string) (content.Point, bool) {
	for _, act := range ev.Do {
		if act.Kind == "spawn" {
			for _, sp := range act.Spawns {
				if sp.Character == charID {
					return content.Point{X: sp.X, Y: sp.Y}, true
				}
			}
		}
	}
	return content.Point{}, false
}

// eventAllyAreas extracts area IDs from at:ally:<N> conditions (including inside any:[...]).
func eventAllyAreas(ev content.BattleEvent) []int {
	var out []int
	add := func(tok string) {
		tok = strings.TrimSpace(tok)
		if strings.HasPrefix(tok, "at:ally:") {
			if n, err := strconv.Atoi(strings.TrimPrefix(tok, "at:ally:")); err == nil && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	for _, cond := range ev.If {
		if strings.HasPrefix(cond, "any:[") && strings.HasSuffix(cond, "]") {
			inner := cond[len("any:[") : len(cond)-1]
			for _, part := range strings.Split(inner, ",") {
				add(part)
			}
		} else {
			add(cond)
		}
	}
	return out
}

func eventSetsFlag(ev content.BattleEvent, flagName string) bool {
	for _, act := range ev.Do {
		if act.Kind == "flag" || act.Kind == "set" {
			if _, ok := act.Flags[flagName]; ok {
				return true
			}
		}
	}
	return false
}

// hasHealSkill reports whether u has any healing skill.
func (x *evaluator) hasHealSkill(u *core.UnitView) bool {
	for _, s := range u.Skills {
		if x.e.Data().Skills[s].Effect == "heal" {
			return true
		}
	}
	return false
}

// nearDefendArea reports whether point (px, py) is within dist tiles of any defended sub-goal area.
func (sp *subPlan) nearDefendArea(px, py, dist int) bool {
	if sp == nil || len(sp.defendCells) == 0 {
		return false
	}
	for c := range sp.defendCells {
		if distance(px, py, c.X, c.Y) <= dist {
			return true
		}
	}
	return false
}
