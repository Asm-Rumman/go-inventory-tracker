// Package inventory holds the domain model for the inventory tracker:
// items, the in-memory store, JSON persistence and reports.
package inventory

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalid is wrapped by every validation error so callers can test for it.
var ErrInvalid = errors.New("invalid item")

// Item is one stock line. Prices are stored in cents to avoid float rounding.
type Item struct {
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Quantity     int    `json:"quantity"`
	PriceCents   int64  `json:"price_cents"`
	ReorderLevel int    `json:"reorder_level"`
}

// NormalizeSKU trims spaces and upper-cases a SKU so lookups are case-insensitive.
func NormalizeSKU(sku string) string {
	return strings.ToUpper(strings.TrimSpace(sku))
}

// Validate reports the first problem with the item, or nil.
func (i Item) Validate() error {
	switch {
	case i.SKU == "":
		return fmt.Errorf("%w: sku is required", ErrInvalid)
	case strings.ContainsAny(i.SKU, " \t,\""):
		return fmt.Errorf("%w: sku %q must not contain spaces, commas or quotes", ErrInvalid, i.SKU)
	case strings.TrimSpace(i.Name) == "":
		return fmt.Errorf("%w: name is required", ErrInvalid)
	case i.Quantity < 0:
		return fmt.Errorf("%w: quantity must not be negative", ErrInvalid)
	case i.PriceCents < 0:
		return fmt.Errorf("%w: price must not be negative", ErrInvalid)
	case i.ReorderLevel < 0:
		return fmt.Errorf("%w: reorder level must not be negative", ErrInvalid)
	}
	return nil
}

// ValueCents is the stock value of the line (quantity times unit price).
func (i Item) ValueCents() int64 {
	return int64(i.Quantity) * i.PriceCents
}

// NeedsReorder is true when stock is at or below the reorder level.
func (i Item) NeedsReorder() bool {
	return i.Quantity <= i.ReorderLevel
}

// ParsePrice converts text such as "12", "12.5" or "12.50" into cents.
// More than two decimal places and negative values are rejected.
func ParsePrice(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return 0, fmt.Errorf("%w: bad price %q", ErrInvalid, s)
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return 0, fmt.Errorf("%w: bad price %q", ErrInvalid, s)
	}
	if len(frac) > 2 {
		return 0, fmt.Errorf("%w: price %q has more than two decimals", ErrInvalid, s)
	}
	frac += strings.Repeat("0", 2-len(frac))
	w, err := strconv.ParseInt(orZero(whole), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: bad price %q", ErrInvalid, s)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: bad price %q", ErrInvalid, s)
	}
	const maxWhole = (1<<62)/100 - 1
	if w > maxWhole {
		return 0, fmt.Errorf("%w: price %q is too large", ErrInvalid, s)
	}
	return w*100 + f, nil
}

func orZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

// FormatCents renders cents as a decimal string such as "1234.50".
func FormatCents(c int64) string {
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}

func trimName(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
