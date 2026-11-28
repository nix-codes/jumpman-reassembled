// Command remade writes Jumpman Junior Remade's cartridge file (package
// remade). Run it from the project's root.
package main

import (
	"log"
	"os"

	"jumpman/internal/remade"
)

func main() {
	b, err := remade.File()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(remade.Path, b, 0o644); err != nil {
		log.Fatal(err)
	}
}
