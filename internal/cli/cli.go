// Package cli implements the command-line interface. Run is written so that it
// takes its streams and data path as arguments, which keeps it easy to test.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Asm-Rumman/go-inventory-tracker/internal/inventory"
)

const usage = `Usage: inventory [-file PATH] <command> [arguments]

Commands:
  add -sku SKU -name NAME [-qty N] [-price 12.50] [-reorder N]
  list                       show every item
  adjust SKU DELTA           change stock, e.g. adjust PEN-01 +20 or adjust PEN-01 -3
  remove SKU                 delete an item
  low                        show items at or below their reorder level
  report                     show totals
  export                     print all items as CSV

The data file defaults to inventory.json in the current folder.
`

// Run executes one command and returns the process exit code:
// 0 on success, 1 for a failed command, 2 for a usage error.
func Run(args []string, stdout, stderr io.Writer, defaultPath string) int {
	path := defaultPath
	if len(args) >= 2 && args[0] == "-file" {
		path = args[1]
		args = args[2:]
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stderr, usage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}

	cmd, rest := args[0], args[1:]
	store, err := inventory.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	changed := false
	switch cmd {
	case "add":
		err = runAdd(store, rest, stdout)
		changed = err == nil
	case "list":
		err = inventory.WriteTable(stdout, store.List())
	case "adjust":
		err = runAdjust(store, rest, stdout)
		changed = err == nil
	case "remove":
		err = runRemove(store, rest, stdout)
		changed = err == nil
	case "low":
		err = inventory.WriteTable(stdout, store.LowStock())
	case "report":
		err = inventory.WriteSummary(stdout, store.Summary())
	case "export":
		err = inventory.WriteCSV(stdout, store.List())
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", cmd, usage)
		return 2
	}

	var usageErr usageError
	if errors.As(err, &usageErr) {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if changed {
		if err := store.Save(path); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
	}
	return 0
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func runAdd(store *inventory.Store, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	sku := fs.String("sku", "", "item SKU")
	name := fs.String("name", "", "item name")
	qty := fs.Int("qty", 0, "starting quantity")
	price := fs.String("price", "0", "unit price, e.g. 12.50")
	reorder := fs.Int("reorder", 0, "reorder level")
	if err := fs.Parse(args); err != nil {
		return usageError{err.Error()}
	}
	if fs.NArg() > 0 {
		return usageError{fmt.Sprintf("unexpected argument %q", fs.Arg(0))}
	}
	cents, err := inventory.ParsePrice(*price)
	if err != nil {
		return err
	}
	it := inventory.Item{SKU: *sku, Name: *name, Quantity: *qty, PriceCents: cents, ReorderLevel: *reorder}
	if err := store.Add(it); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "added %s (%d in stock)\n", inventory.NormalizeSKU(*sku), *qty)
	return err
}

func runAdjust(store *inventory.Store, args []string, stdout io.Writer) error {
	if len(args) != 2 {
		return usageError{"adjust needs a SKU and a change, e.g. adjust PEN-01 -3"}
	}
	delta, err := strconv.Atoi(strings.TrimPrefix(args[1], "+"))
	if err != nil {
		return usageError{fmt.Sprintf("%q is not a whole number", args[1])}
	}
	it, err := store.Adjust(args[0], delta)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%s now has %d in stock\n", it.SKU, it.Quantity)
	return err
}

func runRemove(store *inventory.Store, args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return usageError{"remove needs exactly one SKU"}
	}
	if err := store.Remove(args[0]); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "removed %s\n", inventory.NormalizeSKU(args[0]))
	return err
}
