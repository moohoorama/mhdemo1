package core

import "srpg/internal/content"

type skillReq struct {
	id    string
	req   []string
	exact bool
}

type engineReadCache struct {
	depth       int
	fx          map[string]map[string]float64
	traits      map[string][]string
	skills      map[string][]string
	traitSkills []skillReq
	threat      map[string][]content.Point
	obs         Observation
	hasObs      bool
}

// BeginReadCache enables a scoped read-only cache on e for pure evaluation phases
// (such as AI move ranking) where characters, units, and stage state are not mutated.
// Nested calls are reference-counted; the returned cleanup must be deferred.
func (e *Engine) BeginReadCache() func() {
	if e.readCache == nil {
		ts := make([]skillReq, 0, 24)
		for id, s := range e.data.Skills {
			if !s.Deprecated && len(s.Requires) > 0 {
				ts = append(ts, skillReq{id: id, req: s.Requires, exact: s.RequiresExact})
			}
		}
		e.readCache = &engineReadCache{
			depth:       1,
			fx:          make(map[string]map[string]float64, len(e.charIDs)),
			traits:      make(map[string][]string, len(e.charIDs)),
			skills:      make(map[string][]string, len(e.charIDs)),
			traitSkills: ts,
			threat:      make(map[string][]content.Point, len(e.unitIDs)),
		}
	} else {
		e.readCache.depth++
	}
	return func() {
		if e.readCache == nil {
			return
		}
		e.readCache.depth--
		if e.readCache.depth <= 0 {
			e.readCache = nil
		}
	}
}

func (e *Engine) cachedCharFX(c *Character) map[string]float64 {
	if m, ok := e.readCache.fx[c.ID]; ok {
		return m
	}
	m := make(map[string]float64, 8)
	for _, id := range e.activeTraits(c) {
		for k, v := range e.data.Traits[id].Effects {
			if v != 0 {
				m[k] += v
			}
		}
	}
	e.readCache.fx[c.ID] = m
	return m
}
