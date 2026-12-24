package inventory

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sample(t *testing.T) *Store {
	t.Helper()
	s := NewStore()
	items := []Item{
		{SKU: "pen-01", Name: "Blue  pen", Quantity: 40, PriceCents: 150, ReorderLevel: 10},
		{SKU: "NOTE-02", Name: "Notebook", Quantity: 5, PriceCents: 450, ReorderLevel: 5},
		{SKU: "TAPE-03", Name: "Tape", Quantity: 0, PriceCents: 200, ReorderLevel: 2},
	}
	for _, it := range items {
		if err := s.Add(it); err != nil {
			t.Fatalf("Add(%v): %v", it, err)
		}
	}
	return s
}

func TestAddNormalizesAndRejectsDuplicates(t *testing.T) {
	s := sample(t)
	it, err := s.Get(" PEN-01 ")
	if err != nil {
		t.Fatal(err)
	}
	if it.SKU != "PEN-01" || it.Name != "Blue pen" {
		t.Errorf("not normalized: %+v", it)
	}
	if err := s.Add(Item{SKU: "Pen-01", Name: "Other"}); !errors.Is(err, ErrExists) {
		t.Errorf("duplicate add error = %v; want ErrExists", err)
	}
	if err := s.Add(Item{SKU: "", Name: "x"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("invalid add error = %v; want ErrInvalid", err)
	}
	if s.Len() != 3 {
		t.Errorf("Len = %d; want 3", s.Len())
	}
}

func TestAdjust(t *testing.T) {
	s := sample(t)
	it, err := s.Adjust("pen-01", -15)
	if err != nil || it.Quantity != 25 {
		t.Fatalf("Adjust(-15) = %+v, %v", it, err)
	}
	it, err = s.Adjust("PEN-01", 5)
	if err != nil || it.Quantity != 30 {
		t.Fatalf("Adjust(+5) = %+v, %v", it, err)
	}
	if _, err := s.Adjust("PEN-01", -31); !errors.Is(err, ErrInsufficient) {
		t.Errorf("over-issue error = %v; want ErrInsufficient", err)
	}
	if got, _ := s.Get("PEN-01"); got.Quantity != 30 {
		t.Errorf("failed adjust changed stock to %d", got.Quantity)
	}
	if _, err := s.Adjust("NOPE", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown sku error = %v; want ErrNotFound", err)
	}
	maxInt := int(^uint(0) >> 1)
	if _, err := s.Adjust("PEN-01", maxInt); !errors.Is(err, ErrInvalid) {
		t.Errorf("overflow error = %v; want ErrInvalid", err)
	}
}

func TestRemove(t *testing.T) {
	s := sample(t)
	if err := s.Remove("tape-03"); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("tape-03"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second remove error = %v; want ErrNotFound", err)
	}
}

func TestListAndLowStockAreSorted(t *testing.T) {
	s := sample(t)
	var skus []string
	for _, it := range s.List() {
		skus = append(skus, it.SKU)
	}
	if got := strings.Join(skus, ","); got != "NOTE-02,PEN-01,TAPE-03" {
		t.Errorf("List order = %s", got)
	}
	skus = nil
	for _, it := range s.LowStock() {
		skus = append(skus, it.SKU)
	}
	if got := strings.Join(skus, ","); got != "NOTE-02,TAPE-03" {
		t.Errorf("LowStock = %s; want NOTE-02,TAPE-03", got)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inv.json")
	s := sample(t)
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a, b := s.List(), loaded.List()
	if len(a) != len(b) {
		t.Fatalf("loaded %d items; want %d", len(b), len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("item %d differs: %+v vs %+v", i, a[i], b[i])
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %d entries", len(entries))
	}
}

func TestLoadMissingFileGivesEmptyStore(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || s.Len() != 0 {
		t.Fatalf("Load missing = %v, %v", s, err)
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"not json":        "{",
		"wrong version":   `{"version":2,"items":[]}`,
		"invalid item":    `{"version":1,"items":[{"sku":"A","name":"","quantity":1}]}`,
		"duplicate items": `{"version":1,"items":[{"sku":"A","name":"x"},{"sku":"a","name":"y"}]}`,
	}
	for name, body := range cases {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "_")+".json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("%s: Load succeeded; want an error", name)
		}
	}
}
