// Command scenefmt lays out story scene files (assets/scenes/*.json) the house way, with the game's own writer
// (internal/scenes.Format): one line per cast member and per beat group.
//
//	go run ./cmd/scenefmt                       # rewrite every assets/scenes/*.json
//	go run ./cmd/scenefmt assets/scenes/ch03.json
//	go run ./cmd/scenefmt -o assets/scenes/ch03.json < scenes.json   # a staging script's output
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"srpg/internal/scenes"
)

func main() {
	out := flag.String("o", "", "read a scene file from stdin and write it here")
	flag.Parse()
	if err := run(*out, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "scenefmt:", err)
		os.Exit(1)
	}
}

func run(out string, paths []string) error {
	if out != "" {
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		return write(out, raw)
	}
	if len(paths) == 0 {
		var err error
		if paths, err = filepath.Glob("assets/scenes/*.json"); err != nil {
			return err
		}
	}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := write(p, raw); err != nil {
			return err
		}
	}
	return nil
}

func write(path string, raw []byte) error {
	b := scenes.NewBook()
	if err := b.AddBytes(path, raw); err != nil {
		return err
	}
	return b.Save(path)
}
