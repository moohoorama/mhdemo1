// _mapcheck prints scenemap.Check's problems for the given map files (temporary).
//
//	go run ./cmd/_mapcheck assets/graphics/maps/S_x.json ...
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"srpg/internal/scenemap"
)

func main() {
	cat, err := scenemap.LoadCatalog("assets/graphics")
	if err != nil {
		panic(err)
	}
	for _, p := range os.Args[1:] {
		b, _ := os.ReadFile(p)
		m, _, err := scenemap.Parse(b)
		if err != nil {
			fmt.Println(p, err)
			continue
		}
		for _, pr := range scenemap.Check(m, cat) {
			fmt.Printf("%s (%d,%d) %s\n", filepath.Base(p), pr.U, pr.V, pr.Msg)
		}
	}
}
