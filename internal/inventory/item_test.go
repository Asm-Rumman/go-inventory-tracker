package inventory

import (
	"errors"
	"testing"
)

func TestParsePrice(t *testing.T) {
	good := map[string]int64{
		"0": 0, "12": 1200, "12.5": 1250, "12.50": 1250, "0.05": 5, ".5": 50, "7.": 700, " 3.99 ": 399,
	}
	for in, want := range good {
		got, err := ParsePrice(in)
		if err != nil || got != want {
			t.Errorf("ParsePrice(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	bad := []string{"", " ", "-1", "+1", "abc", "1.234", "1,5", "1.2.3", ".", "99999999999999999999", "92233720368547758"}
	for _, in := range bad {
		if _, err := ParsePrice(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("ParsePrice(%q) error = %v; want ErrInvalid", in, err)
		}
	}
}

func TestFormatCents(t *testing.T) {
	cases := map[int64]string{0: "0.00", 5: "0.05", 1250: "12.50", 123456: "1234.56", -250: "-2.50"}
	for in, want := range cases {
		if got := FormatCents(in); got != want {
			t.Errorf("FormatCents(%d) = %q; want %q", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Item{SKU: "A1", Name: "Pen", Quantity: 1, PriceCents: 100, ReorderLevel: 2}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid item rejected: %v", err)
	}
	mutations := map[string]func(*Item){
		"empty sku":      func(i *Item) { i.SKU = "" },
		"space in sku":   func(i *Item) { i.SKU = "A 1" },
		"comma in sku":   func(i *Item) { i.SKU = "A,1" },
		"empty name":     func(i *Item) { i.Name = "  " },
		"negative qty":   func(i *Item) { i.Quantity = -1 },
		"negative price": func(i *Item) { i.PriceCents = -1 },
		"negative level": func(i *Item) { i.ReorderLevel = -1 },
	}
	for name, mutate := range mutations {
		it := ok
		mutate(&it)
		if err := it.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error = %v; want ErrInvalid", name, err)
		}
	}
}

func TestItemHelpers(t *testing.T) {
	it := Item{SKU: "A", Name: "x", Quantity: 3, PriceCents: 250, ReorderLevel: 3}
	if it.ValueCents() != 750 {
		t.Errorf("ValueCents = %d; want 750", it.ValueCents())
	}
	if !it.NeedsReorder() {
		t.Error("quantity equal to reorder level should need reorder")
	}
	it.Quantity = 4
	if it.NeedsReorder() {
		t.Error("quantity above reorder level should not need reorder")
	}
}
