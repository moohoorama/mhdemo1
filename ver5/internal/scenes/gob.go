package scenes

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
)

type untieRef struct {
	Scene string
	Node  string // "*" means Ambient
	Line  int
	Group int
	Step  int
}

type bookGob struct {
	Scenes map[string]*Scene
	Unties []untieRef
}

// EncodeGob serializes Book into gob format, preserving Step.Bound = &false
// (which Go's encoding/gob would otherwise drop as a zero-valued pointer).
func (b *Book) EncodeGob(w io.Writer) error {
	var unties []untieRef
	for sid, sc := range b.Scenes {
		for si, st := range sc.Ambient {
			if st.Bound != nil && !*st.Bound {
				unties = append(unties, untieRef{Scene: sid, Node: "*", Step: si})
			}
		}
		for nid, lines := range sc.Beats {
			for li, groups := range lines {
				for gi, group := range groups {
					for si, st := range group {
						if st.Bound != nil && !*st.Bound {
							unties = append(unties, untieRef{Scene: sid, Node: nid, Line: li, Group: gi, Step: si})
						}
					}
				}
			}
		}
	}
	return gob.NewEncoder(w).Encode(bookGob{Scenes: b.Scenes, Unties: unties})
}

// DecodeGob deserializes a Book written by EncodeGob and rebuilds its byNode index.
func DecodeGob(r io.Reader) (*Book, error) {
	var wg bookGob
	if err := gob.NewDecoder(r).Decode(&wg); err != nil {
		return nil, fmt.Errorf("scenes gob decode: %w", err)
	}
	b := Book{Scenes: wg.Scenes}
	for _, u := range wg.Unties {
		sc := b.Scenes[u.Scene]
		if sc == nil {
			continue
		}
		f := false
		if u.Node == "*" {
			if u.Step < len(sc.Ambient) {
				sc.Ambient[u.Step].Bound = &f
			}
			continue
		}
		if lines := sc.Beats[u.Node]; u.Line < len(lines) && u.Group < len(lines[u.Line]) && u.Step < len(lines[u.Line][u.Group]) {
			lines[u.Line][u.Group][u.Step].Bound = &f
		}
	}
	b.byNode = make(map[string]*Scene)
	for _, s := range b.Scenes {
		for _, n := range s.Nodes {
			b.byNode[n] = s
		}
	}
	return &b, nil
}

// DecodeGobBytes decodes Book from raw gob bytes.
func DecodeGobBytes(raw []byte) (*Book, error) {
	return DecodeGob(bytes.NewReader(raw))
}

// EncodeGob serializes Reel into gob format.
func (r *Reel) EncodeGob(w io.Writer) error {
	return gob.NewEncoder(w).Encode(r)
}

// DecodeReelGobBytes decodes Reel from raw gob bytes.
func DecodeReelGobBytes(raw []byte) (*Reel, error) {
	var r Reel
	if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&r); err != nil {
		return nil, fmt.Errorf("reel gob decode: %w", err)
	}
	return &r, nil
}
