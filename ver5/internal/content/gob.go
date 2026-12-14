package content

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"math"
)

// EncodeGob serializes d (after Load/Validate) into Go binary gob format.
func (d *Data) EncodeGob(w io.Writer) error {
	return gob.NewEncoder(w).Encode(d)
}

// DecodeGob deserializes a Data previously written by EncodeGob and rebuilds
// its unexported lookup indexes without running full validation.
func DecodeGob(r io.Reader) (*Data, error) {
	var d Data
	if err := gob.NewDecoder(r).Decode(&d); err != nil {
		return nil, fmt.Errorf("content gob decode: %w", err)
	}
	d.nodeAt = make(map[string]int, len(d.Nodes))
	for i, n := range d.Nodes {
		d.nodeAt[n.ID] = i
	}
	d.link()
	if err := d.linkDifficulties(); err != nil {
		return nil, err
	}
	return &d, nil
}

// DecodeGobBytes decodes Data from a raw gob byte slice.
func DecodeGobBytes(b []byte) (*Data, error) {
	return DecodeGob(bytes.NewReader(b))
}

// Go's encoding/gob omits zero-valued fields, including pointers to zero values
// (*int(0), *float64(0)), decoding them back as nil. TerrainRule.Cost = &0 marks
// impassable tiles (fence 'z', flame 'F', obstacle 'x', beacon 'B', broken bridge 'x'),
// so preserve nil-vs-zero explicitly with compact binary encoding.

func (r TerrainRule) GobEncode() ([]byte, error) {
	var buf [25]byte
	var flags byte
	if r.Factor != nil {
		flags |= 1
		binary.LittleEndian.PutUint64(buf[1:9], math.Float64bits(*r.Factor))
	}
	if r.Cost != nil {
		flags |= 2
		binary.LittleEndian.PutUint64(buf[9:17], uint64(int64(*r.Cost)))
	}
	buf[0] = flags
	binary.LittleEndian.PutUint64(buf[17:25], math.Float64bits(r.Shift))
	return buf[:], nil
}

func (r *TerrainRule) GobDecode(b []byte) error {
	if len(b) != 25 {
		return fmt.Errorf("TerrainRule gob: invalid length %d", len(b))
	}
	flags := b[0]
	if flags&1 != 0 {
		v := math.Float64frombits(binary.LittleEndian.Uint64(b[1:9]))
		r.Factor = &v
	} else {
		r.Factor = nil
	}
	if flags&2 != 0 {
		v := int(int64(binary.LittleEndian.Uint64(b[9:17])))
		r.Cost = &v
	} else {
		r.Cost = nil
	}
	r.Shift = math.Float64frombits(binary.LittleEndian.Uint64(b[17:25]))
	return nil
}

func (s Structure) GobEncode() ([]byte, error) {
	type plain Structure
	type wire struct {
		S                    plain
		HasRestHP, HasRestMP bool
	}
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(wire{
		S:         plain(s),
		HasRestHP: s.RestHP != nil,
		HasRestMP: s.RestMP != nil,
	})
	return buf.Bytes(), err
}

func (s *Structure) GobDecode(b []byte) error {
	type plain Structure
	type wire struct {
		S                    plain
		HasRestHP, HasRestMP bool
	}
	var w wire
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&w); err != nil {
		return err
	}
	*s = Structure(w.S)
	if w.HasRestHP && s.RestHP == nil {
		z := 0
		s.RestHP = &z
	}
	if w.HasRestMP && s.RestMP == nil {
		z := 0
		s.RestMP = &z
	}
	return nil
}

func (s State) GobEncode() ([]byte, error) {
	type plain State
	type wire struct {
		S                    plain
		HasRestHP, HasRestMP bool
	}
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(wire{
		S:         plain(s),
		HasRestHP: s.RestHP != nil,
		HasRestMP: s.RestMP != nil,
	})
	return buf.Bytes(), err
}

func (s *State) GobDecode(b []byte) error {
	type plain State
	type wire struct {
		S                    plain
		HasRestHP, HasRestMP bool
	}
	var w wire
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&w); err != nil {
		return err
	}
	*s = State(w.S)
	if w.HasRestHP && s.RestHP == nil {
		z := 0
		s.RestHP = &z
	}
	if w.HasRestMP && s.RestMP == nil {
		z := 0
		s.RestMP = &z
	}
	return nil
}
