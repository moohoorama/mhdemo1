package core

import (
	"slices"
	"strings"

	"srpg/internal/content"
)

type skillReq struct {
	id  string
	req []string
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
				ts = append(ts, skillReq{id: id, req: s.Requires})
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
	var seenBuf [32]string
	seen := seenBuf[:0]
	add := func(s []string) {
		for _, id := range s {
			if slices.Contains(seen, id) {
				continue
			}
			seen = append(seen, id)
			for k, v := range e.data.Traits[id].Effects {
				if v != 0 {
					m[k] += v
				}
			}
		}
	}
	add(innate(c))
	add(c.Learned)
	for _, eq := range c.Equipment {
		add(e.data.Equipment[eq].Traits)
	}
	if d := e.char(c.Deputy); d != nil && !d.Dead {
		add(innate(d))
		add(d.Learned)
		var dupBuf [16]string
		dup := dupBuf[:0]
		cInnate := innate(c)
		addDup := func(s []string) {
			for _, t := range s {
				if slices.Contains(dup, t) {
					continue
				}
				if slices.Contains(cInnate, t) || slices.Contains(c.Learned, t) {
					for k, v := range e.data.Traits[t].Effects {
						if v != 0 && strings.HasPrefix(k, content.FxStatIncrease) {
							m[k] += v
						}
					}
					dup = append(dup, t)
				}
			}
		}
		addDup(innate(d))
		addDup(d.Learned)
	}
	e.readCache.fx[c.ID] = m
	return m
}
