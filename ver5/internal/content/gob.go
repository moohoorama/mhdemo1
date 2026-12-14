package content

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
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
