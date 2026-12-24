package inventory

import (
	"bytes"
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	sum := sample(t).Summary()
	// 40*1.50 + 5*4.50 + 0*2.00 = 60.00 + 22.50 = 82.50
	want := Summary{Distinct: 3, Units: 45, ValueCents: 8250, LowStock: 2}
	if sum != want {
		t.Errorf("Summary = %+v; want %+v", sum, want)
	}
}

func TestWriteTable(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, sample(t).List()); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines; want 4:\n%s", len(lines), buf.String())
	}
	if !strings.HasPrefix(lines[0], "SKU") || !strings.Contains(lines[2], "PEN-01") || !strings.Contains(lines[2], "60.00") {
		t.Errorf("unexpected table:\n%s", buf.String())
	}
}

func TestWriteSummary(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteSummary(&buf, sample(t).Summary()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Items: 3", "Units in stock: 45", "Stock value: 82.50", "Below reorder level: 2"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("summary missing %q:\n%s", want, buf.String())
		}
	}
}

func TestWriteCSVQuotesAndNeutralizesFormulas(t *testing.T) {
	s := NewStore()
	if err := s.Add(Item{SKU: "A1", Name: `Cable, "USB" 2m`, Quantity: 2, PriceCents: 999}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(Item{SKU: "A2", Name: "=SUM(A1:A9)", Quantity: 1, PriceCents: 100}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, s.List()); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.HasPrefix(got, "sku,name,quantity,price,value,reorder_level\n") {
		t.Errorf("missing header:\n%s", got)
	}
	if !strings.Contains(got, `"Cable, ""USB"" 2m"`) {
		t.Errorf("comma and quotes not escaped:\n%s", got)
	}
	if !strings.Contains(got, "'=SUM(A1:A9)") {
		t.Errorf("formula not neutralized:\n%s", got)
	}
}
