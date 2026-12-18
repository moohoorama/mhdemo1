package content

import (
	"slices"
	"sort"
)

// TraitGroup returns the enhancement group key of trait id (t.Group when set, else id).
func (d *Data) TraitGroup(id string) string {
	if t, ok := d.Traits[id]; ok && t.Group != "" {
		return t.Group
	}
	return id
}

// TraitStage returns the enhancement stage of trait id (0 for single-tier traits, 1..3 for tiered traits).
func (d *Data) TraitStage(id string) int {
	return d.Traits[id].Stage
}

// TraitFamily returns all trait IDs sharing id's enhancement Group, ordered by Stage ascending.
// For single-tier traits (Group == ""), it returns []string{id}.
func (d *Data) TraitFamily(id string) []string {
	t, ok := d.Traits[id]
	if !ok {
		return nil
	}
	if t.Group == "" {
		return []string{id}
	}
	var out []string
	for k, tr := range d.Traits {
		if tr.Group == t.Group {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		si, sj := d.Traits[out[i]].Stage, d.Traits[out[j]].Stage
		if si != sj {
			return si < sj
		}
		return out[i] < out[j]
	})
	return out
}

// TraitHighest deduplicates ids by enhancement Group, keeping only the highest Stage in each group.
// Traits without a Group are kept as-is (deduplicated by id).
func (d *Data) TraitHighest(ids []string) []string {
	bestByGroup := map[string]string{}
	order := make([]string, 0, len(ids))
	for _, id := range ids {
		t, ok := d.Traits[id]
		if !ok {
			continue
		}
		g := t.Group
		if g == "" {
			g = id
		}
		prev, exists := bestByGroup[g]
		if !exists {
			bestByGroup[g] = id
			order = append(order, g)
		} else if t.Stage > d.Traits[prev].Stage {
			bestByGroup[g] = id
		}
	}
	out := make([]string, 0, len(order))
	for _, g := range order {
		out = append(out, bestByGroup[g])
	}
	return out
}

// HasTraitOrHigher reports whether owned contains req or a higher Stage in req's enhancement Group.
func (d *Data) HasTraitOrHigher(owned []string, req string) bool {
	if slices.Contains(owned, req) {
		return true
	}
	rt, ok := d.Traits[req]
	if !ok || rt.Group == "" {
		return false
	}
	for _, id := range owned {
		if ot, ok := d.Traits[id]; ok && ot.Group == rt.Group && ot.Stage >= rt.Stage {
			return true
		}
	}
	return false
}
