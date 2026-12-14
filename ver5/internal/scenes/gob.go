package scenes

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
)

// EncodeGob serializes Book into gob format.
func (b *Book) EncodeGob(w io.Writer) error {
	return gob.NewEncoder(w).Encode(b)
}

// DecodeGob deserializes a Book written by EncodeGob and rebuilds its byNode index.
func DecodeGob(r io.Reader) (*Book, error) {
	var b Book
	if err := gob.NewDecoder(r).Decode(&b); err != nil {
		return nil, fmt.Errorf("scenes gob decode: %w", err)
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
