// Package assetpack provides a single-file read-only asset archive (assets.dat)
// backed by POSIX pread (*os.File.ReadAt) for lock-free concurrent access with
// zero upfront RAM allocation and transparent fallback to loose files on disk.
package assetpack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const (
	magic   = "MHPK"
	version = uint32(1)
	headerN = 4 + 4 + 4 + 8 // magic + version + count + tocOffset
)

// Entry locates one packed asset inside assets.dat.
type Entry struct {
	Offset uint64
	Size   uint64
}

// Pack is an opened read-only assets.dat archive. All read methods are safe for concurrent use.
type Pack struct {
	f          *os.File
	path       string
	baseOffset int64
	entries    map[string]Entry
}

var (
	defMu   sync.RWMutex
	defPack *Pack
	defRoot string // canonical assets/ directory that defPack represents
)

// Mount opens path as the process-wide default Pack for assets under rootDir.
func Mount(path, rootDir string) (*Pack, error) {
	return MountAt(path, 0, -1, rootDir)
}

// MountAt opens a Pack stored inside container file path starting at baseOffset (e.g. uncompressed inside an Android APK).
func MountAt(path string, baseOffset, length int64, rootDir string) (*Pack, error) {
	p, err := OpenAt(path, baseOffset, length)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		abs = filepath.Clean(rootDir)
	}
	defMu.Lock()
	old := defPack
	defPack = p
	defRoot = filepath.Clean(abs)
	defMu.Unlock()
	if old != nil && old != p {
		_ = old.Close()
	}
	return p, nil
}

// Unmount closes and clears the default Pack.
func Unmount() {
	defMu.Lock()
	old := defPack
	defPack = nil
	defRoot = ""
	defMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

// Default returns the currently mounted Pack and its root directory, or (nil, "").
func Default() (*Pack, string) {
	defMu.RLock()
	defer defMu.RUnlock()
	return defPack, defRoot
}

// RelPath converts an on-disk path under the mounted rootDir into a normalized pack key.
func RelPath(diskPath string) (string, bool) {
	defMu.RLock()
	p, root := defPack, defRoot
	defMu.RUnlock()
	if p == nil || root == "" {
		return "", false
	}
	abs, err := filepath.Abs(diskPath)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(root, filepath.Clean(abs))
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// ReadFile reads diskPath from the mounted Pack if present, else falls back to os.ReadFile.
func ReadFile(diskPath string) ([]byte, error) {
	if rel, ok := RelPath(diskPath); ok {
		defMu.RLock()
		p := defPack
		defMu.RUnlock()
		if p != nil && p.Has(rel) {
			return p.Read(rel)
		}
	}
	return os.ReadFile(diskPath)
}

// ReadRel reads a relative asset key (e.g. "gob/data.gob" or "graphics/ui/dragon.png") from the mounted Pack.
func ReadRel(relPath string) ([]byte, bool, error) {
	defMu.RLock()
	p := defPack
	defMu.RUnlock()
	if p == nil || !p.Has(relPath) {
		return nil, false, nil
	}
	b, err := p.Read(relPath)
	return b, true, err
}

// Open opens an existing assets.dat file and reads only its TOC header into memory.
func Open(path string) (*Pack, error) {
	return OpenAt(path, 0, -1)
}

// OpenAt opens an assets.dat embedded inside path at byte offset baseOffset with byte length (or -1 for rest of file).
func OpenAt(path string, baseOffset, length int64) (*Pack, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if length < 0 {
		length = st.Size() - baseOffset
	}
	if baseOffset < 0 || length < headerN || baseOffset+length > st.Size() {
		_ = f.Close()
		return nil, errors.New("assetpack: invalid base offset or length")
	}
	var hdr [headerN]byte
	if _, err := f.ReadAt(hdr[:], baseOffset); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("assetpack header: %w", err)
	}
	if string(hdr[0:4]) != magic {
		_ = f.Close()
		return nil, fmt.Errorf("assetpack: bad magic %q", string(hdr[0:4]))
	}
	ver := binary.LittleEndian.Uint32(hdr[4:8])
	if ver != version {
		_ = f.Close()
		return nil, fmt.Errorf("assetpack: unsupported version %d", ver)
	}
	count := binary.LittleEndian.Uint32(hdr[8:12])
	tocOffset := binary.LittleEndian.Uint64(hdr[12:20])

	if tocOffset > uint64(length) {
		_ = f.Close()
		return nil, errors.New("assetpack: truncated toc")
	}
	tocBytes := make([]byte, uint64(length)-tocOffset)
	if _, err := f.ReadAt(tocBytes, baseOffset+int64(tocOffset)); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("assetpack toc: %w", err)
	}

	entries := make(map[string]Entry, count)
	r := bytes.NewReader(tocBytes)
	for i := uint32(0); i < count; i++ {
		var nameLen uint16
		if err := binary.Read(r, binary.LittleEndian, &nameLen); err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("assetpack toc entry %d: %w", i, err)
		}
		nameBuf := make([]byte, nameLen)
		if _, err := io.ReadFull(r, nameBuf); err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("assetpack toc name %d: %w", i, err)
		}
		var off, sz uint64
		if err := binary.Read(r, binary.LittleEndian, &off); err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("assetpack toc offset %d: %w", i, err)
		}
		if err := binary.Read(r, binary.LittleEndian, &sz); err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("assetpack toc size %d: %w", i, err)
		}
		entries[string(nameBuf)] = Entry{Offset: off, Size: sz}
	}
	return &Pack{f: f, path: path, baseOffset: baseOffset, entries: entries}, nil
}

// Close closes the underlying file handle.
func (p *Pack) Close() error {
	if p == nil || p.f == nil {
		return nil
	}
	return p.f.Close()
}

// Has reports whether relPath exists in the pack.
func (p *Pack) Has(relPath string) bool {
	if p == nil {
		return false
	}
	_, ok := p.entries[relPath]
	return ok
}

// Count returns the number of entries in the pack.
func (p *Pack) Count() int {
	if p == nil {
		return 0
	}
	return len(p.entries)
}

// Read reads the full bytes of relPath via pread (*os.File.ReadAt).
func (p *Pack) Read(relPath string) ([]byte, error) {
	if p == nil {
		return nil, os.ErrNotExist
	}
	e, ok := p.entries[relPath]
	if !ok {
		return nil, os.ErrNotExist
	}
	buf := make([]byte, e.Size)
	if e.Size == 0 {
		return buf, nil
	}
	if _, err := p.f.ReadAt(buf, p.baseOffset+int64(e.Offset)); err != nil {
		return nil, fmt.Errorf("assetpack read %s: %w", relPath, err)
	}
	return buf, nil
}

// Section returns an io.SectionReader for streaming relPath via pread without copying the whole entry.
func (p *Pack) Section(relPath string) (*io.SectionReader, bool) {
	if p == nil {
		return nil, false
	}
	e, ok := p.entries[relPath]
	if !ok {
		return nil, false
	}
	return io.NewSectionReader(p.f, p.baseOffset+int64(e.Offset), int64(e.Size)), true
}

// List returns all sorted entry keys starting with prefix.
func (p *Pack) List(prefix string) []string {
	if p == nil {
		return nil
	}
	var out []string
	for k := range p.entries {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// Item is one input entry passed to Write.
type Item struct {
	Path string // slash-separated relative key
	Data []byte
}

// Write creates an assets.dat archive at outPath containing items sorted by Path.
func Write(outPath string, items []Item) error {
	sorted := append([]Item(nil), items...)
	slices.SortFunc(sorted, func(a, b Item) int { return strings.Compare(a.Path, b.Path) })

	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	var zeroHdr [headerN]byte
	if _, err := f.Write(zeroHdr[:]); err != nil {
		return err
	}
	offset := uint64(headerN)
	type tocRec struct {
		path   string
		offset uint64
		size   uint64
	}
	toc := make([]tocRec, 0, len(sorted))
	padBuf := [8]byte{}
	for _, it := range sorted {
		if pad := (8 - (offset % 8)) % 8; pad > 0 {
			if _, err := f.Write(padBuf[:pad]); err != nil {
				return err
			}
			offset += pad
		}
		if len(it.Data) > 0 {
			if _, err := f.Write(it.Data); err != nil {
				return err
			}
		}
		toc = append(toc, tocRec{path: it.Path, offset: offset, size: uint64(len(it.Data))})
		offset += uint64(len(it.Data))
	}

	tocOffset := offset
	var tocBuf bytes.Buffer
	for _, r := range toc {
		if len(r.path) > 0xffff {
			return fmt.Errorf("assetpack: path too long: %s", r.path)
		}
		_ = binary.Write(&tocBuf, binary.LittleEndian, uint16(len(r.path)))
		tocBuf.WriteString(r.path)
		_ = binary.Write(&tocBuf, binary.LittleEndian, r.offset)
		_ = binary.Write(&tocBuf, binary.LittleEndian, r.size)
	}
	if _, err := f.Write(tocBuf.Bytes()); err != nil {
		return err
	}

	var hdr [headerN]byte
	copy(hdr[0:4], magic)
	binary.LittleEndian.PutUint32(hdr[4:8], version)
	binary.LittleEndian.PutUint32(hdr[8:12], uint32(len(toc)))
	binary.LittleEndian.PutUint64(hdr[12:20], tocOffset)
	if _, err := f.WriteAt(hdr[:], 0); err != nil {
		return err
	}
	return f.Close()
}
