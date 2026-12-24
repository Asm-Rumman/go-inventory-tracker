// Command inventory is a small stock tracker that keeps its data in a JSON file.
package main

import (
	"os"

	"github.com/Asm-Rumman/go-inventory-tracker/internal/cli"
)

func main() {
	path := os.Getenv("INVENTORY_FILE")
	if path == "" {
		path = "inventory.json"
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, path))
}
