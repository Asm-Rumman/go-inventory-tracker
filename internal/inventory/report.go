package inventory

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Summary holds totals across the whole store.
type Summary struct {
	Distinct   int
	Units      int
	ValueCents int64
	LowStock   int
}

// Summary computes totals for the current contents.
func (s *Store) Summary() Summary {
	var sum Summary
	for _, it := range s.items {
		sum.Distinct++
		sum.Units += it.Quantity
		sum.ValueCents += it.ValueCents()
		if it.NeedsReorder() {
			sum.LowStock++
		}
	}
	return sum
}

// WriteTable prints items as an aligned text table.
func WriteTable(w io.Writer, items []Item) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "SKU\tNAME\tQTY\tPRICE\tVALUE\tREORDER")
	for _, it := range items {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\t%d\n",
			it.SKU, it.Name, it.Quantity, FormatCents(it.PriceCents), FormatCents(it.ValueCents()), it.ReorderLevel)
	}
	return tw.Flush()
}

// WriteSummary prints the totals as short lines of text.
func WriteSummary(w io.Writer, sum Summary) error {
	_, err := fmt.Fprintf(w, "Items: %d\nUnits in stock: %d\nStock value: %s\nBelow reorder level: %d\n",
		sum.Distinct, sum.Units, FormatCents(sum.ValueCents), sum.LowStock)
	return err
}

// WriteCSV writes items as CSV with a header row. Cells that a spreadsheet
// would treat as formulas are prefixed with a quote so they stay plain text.
func WriteCSV(w io.Writer, items []Item) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"sku", "name", "quantity", "price", "value", "reorder_level"}); err != nil {
		return err
	}
	for _, it := range items {
		rec := []string{
			safeCell(it.SKU),
			safeCell(it.Name),
			strconv.Itoa(it.Quantity),
			FormatCents(it.PriceCents),
			FormatCents(it.ValueCents()),
			strconv.Itoa(it.ReorderLevel),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return "'" + s
	}
	return s
}
