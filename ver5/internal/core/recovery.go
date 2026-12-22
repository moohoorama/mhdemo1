package core

// RecoveryPreview is the recovery at the next start of the unit's faction,
// assuming units stay at their current positions and no new actions occur.
type RecoveryPreview struct {
	HP, MP    int
	TerrainHP bool
}

// NextTurnRecovery runs turn transitions in a private world, leaving the engine unchanged.
func (e *Engine) NextTurnRecovery(id string) RecoveryPreview {
	u := e.unit(id)
	if e.state.Phase != "battle" || u == nil || u.HP <= 0 {
		return RecoveryPreview{}
	}
	restHP := e.CellProps(u.X, u.Y).RestHP
	out := RecoveryPreview{TerrainHP: restHP > 0 || (restHP < 0 && e.groundToll(u, 100) > 0)}
	t := fromState(e.data, e.Snapshot())
	// Step forward through every army's phase until the unit's own controller begins its next turn.
	maxPhases := max(3, len(e.data.Stages[e.state.Stage].Armies)+2)
	for i := 0; i < maxPhases; i++ {
		t.events = nil
		t.endFaction()
		if t.state.Phase != "battle" {
			break
		}
		if u.ActsIn(t.state.Turn, t.state.Army) {
			break
		}
	}
	for _, event := range t.events {
		if event.Actor != id {
			continue
		}
		switch event.Kind {
		case "recover-hp":
			out.HP += event.Amount
		case "recover-mp":
			out.MP += event.Amount
		}
	}
	return out
}
