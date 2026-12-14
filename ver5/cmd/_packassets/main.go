// Command _packassets builds a single read-only assets.dat archive containing
// pre-validated gob binaries (data, data_reform, scenes, title_reel) plus all
// non-audio runtime assets (graphics, sprites, fonts, worldmap, etc.).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"srpg/internal/assetpack"
	"srpg/internal/content"
	"srpg/internal/scenes"
)

func main() {
	assetsDir := flag.String("assets", "assets", "path to assets directory")
	outPath := flag.String("out", "assets/assets.dat", "output assets.dat path")
	flag.Parse()

	t0 := time.Now()
	var items []assetpack.Item

	// 1. Pre-load, validate, and gob-encode base + reform content.Data.
	dataDir := filepath.Join(*assetsDir, "data")
	base, err := content.Load(dataDir)
	if err != nil {
		fail("content.Load", err)
	}
	var buf bytes.Buffer
	if err := base.EncodeGob(&buf); err != nil {
		fail("encode data.gob", err)
	}
	items = append(items, assetpack.Item{Path: "gob/data.gob", Data: bytes.Clone(buf.Bytes())})
	fmt.Printf("  gob/data.gob: %.2f MiB\n", float64(buf.Len())/(1024*1024))

	if base.HasReform() {
		ref, err := base.ForRuleSet(content.RuleSetReform)
		if err != nil {
			fail("ForRuleSet(reform)", err)
		}
		buf.Reset()
		if err := ref.EncodeGob(&buf); err != nil {
			fail("encode data_reform.gob", err)
		}
		items = append(items, assetpack.Item{Path: "gob/data_reform.gob", Data: bytes.Clone(buf.Bytes())})
		fmt.Printf("  gob/data_reform.gob: %.2f MiB\n", float64(buf.Len())/(1024*1024))
	}

	// 2. Pre-load and gob-encode scenes Book and title Reel.
	scenesDir := filepath.Join(*assetsDir, "scenes")
	if book, err := scenes.Load(scenesDir); err == nil {
		buf.Reset()
		if err := book.EncodeGob(&buf); err != nil {
			fail("encode scenes.gob", err)
		}
		items = append(items, assetpack.Item{Path: "gob/scenes.gob", Data: bytes.Clone(buf.Bytes())})
		fmt.Printf("  gob/scenes.gob: %.2f MiB\n", float64(buf.Len())/(1024*1024))
	}
	reelPath := filepath.Join(scenesDir, "title", "reel.json")
	if reel, err := scenes.LoadReel(reelPath); err == nil {
		buf.Reset()
		if err := reel.EncodeGob(&buf); err != nil {
			fail("encode title_reel.gob", err)
		}
		items = append(items, assetpack.Item{Path: "gob/title_reel.gob", Data: bytes.Clone(buf.Bytes())})
		fmt.Printf("  gob/title_reel.gob: %.2f MiB\n", float64(buf.Len())/(1024*1024))
	}
	if unlockRaw, err := os.ReadFile(filepath.Join(scenesDir, "title", "unlock.json")); err == nil {
		items = append(items, assetpack.Item{Path: "scenes/title/unlock.json", Data: unlockRaw})
	}

	// 3. Pack all non-audio, non-gob-replaced runtime files from assets/.
	absAssets, err := filepath.Abs(*assetsDir)
	if err != nil {
		fail("abs assets", err)
	}
	absOut, err := filepath.Abs(*outPath)
	if err != nil {
		fail("abs out", err)
	}
	err = filepath.WalkDir(absAssets, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(absAssets, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			// Skip raw JSON directories already compiled into gob/*.gob.
			// Music & sounds are packed into assets.dat and streamed directly via pread SectionReader.
			switch rel {
			case "data", "data_reform", "scenario", "scenes":
				return filepath.SkipDir
			}
			return nil
		}
		if p == absOut || strings.HasSuffix(name, ".dat") || strings.HasSuffix(name, ".md") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		items = append(items, assetpack.Item{Path: rel, Data: b})
		return nil
	})
	if err != nil {
		fail("walk assets", err)
	}

	if err := assetpack.Write(*outPath, items); err != nil {
		fail("assetpack.Write", err)
	}
	st, _ := os.Stat(*outPath)
	fmt.Printf("Packed %d entries into %s (%.2f MiB) in %v\n", len(items), *outPath, float64(st.Size())/(1024*1024), time.Since(t0).Round(time.Millisecond))
}

func fail(what string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", what, err)
	os.Exit(1)
}
