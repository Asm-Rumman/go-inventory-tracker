package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run executes one command against a data file and returns code, stdout, stderr.
func run(t *testing.T, path string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut, path)
	return code, out.String(), errOut.String()
}

func TestFullWorkflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inv.json")

	code, out, errOut := run(t, path, "add", "-sku", "pen-01", "-name", "Blue pen", "-qty", "40", "-price", "1.50", "-reorder", "10")
	if code != 0 || !strings.Contains(out, "added PEN-01 (40 in stock)") {
		t.Fatalf("add: code=%d out=%q err=%q", code, out, errOut)
	}
	if code, _, _ := run(t, path, "add", "-sku", "NOTE-02", "-name", "Notebook", "-qty", "5", "-price", "4.50", "-reorder", "5"); code != 0 {
		t.Fatalf("second add failed: %d", code)
	}

	code, out, _ = run(t, path, "list")
	if code != 0 || !strings.Contains(out, "PEN-01") || !strings.Contains(out, "NOTE-02") {
		t.Fatalf("list: code=%d out=%q", code, out)
	}

	code, out, _ = run(t, path, "adjust", "PEN-01", "-35")
	if code != 0 || !strings.Contains(out, "PEN-01 now has 5 in stock") {
		t.Fatalf("adjust: code=%d out=%q", code, out)
	}
	code, out, _ = run(t, path, "adjust", "pen-01", "+20")
	if code != 0 || !strings.Contains(out, "now has 25 in stock") {
		t.Fatalf("adjust +: code=%d out=%q", code, out)
	}

	code, out, _ = run(t, path, "low")
	if code != 0 || !strings.Contains(out, "NOTE-02") || strings.Contains(out, "PEN-01") {
		t.Fatalf("low: code=%d out=%q", code, out)
	}

	code, out, _ = run(t, path, "report")
	if code != 0 || !strings.Contains(out, "Items: 2") || !strings.Contains(out, "Stock value: 60.00") {
		t.Fatalf("report: code=%d out=%q", code, out)
	}

	code, out, _ = run(t, path, "export")
	if code != 0 || !strings.HasPrefix(out, "sku,name,quantity,price,value,reorder_level") {
		t.Fatalf("export: code=%d out=%q", code, out)
	}

	code, out, _ = run(t, path, "remove", "note-02")
	if code != 0 || !strings.Contains(out, "removed NOTE-02") {
		t.Fatalf("remove: code=%d out=%q", code, out)
	}
	_, out, _ = run(t, path, "list")
	if strings.Contains(out, "NOTE-02") {
		t.Errorf("removed item still listed: %q", out)
	}
}

func TestFailuresAreReportedAndDoNotChangeTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inv.json")
	run(t, path, "add", "-sku", "A1", "-name", "Thing", "-qty", "2")

	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"duplicate", []string{"add", "-sku", "a1", "-name", "Again"}, 1, "already exists"},
		{"missing name", []string{"add", "-sku", "B2"}, 1, "name is required"},
		{"bad price", []string{"add", "-sku", "B2", "-name", "x", "-price", "1.999"}, 1, "more than two decimals"},
		{"over-issue", []string{"adjust", "A1", "-5"}, 1, "not enough stock"},
		{"unknown sku", []string{"adjust", "ZZZ", "1"}, 1, "item not found"},
		{"remove unknown", []string{"remove", "ZZZ"}, 1, "item not found"},
		{"adjust words", []string{"adjust", "A1", "lots"}, 2, "not a whole number"},
		{"adjust args", []string{"adjust", "A1"}, 2, "adjust needs"},
		{"remove args", []string{"remove"}, 2, "remove needs"},
		{"bad flag", []string{"add", "-nope"}, 2, "flag provided but not defined"},
		{"extra arg", []string{"add", "-sku", "B2", "-name", "x", "extra"}, 2, "unexpected argument"},
		{"unknown command", []string{"explode"}, 2, "unknown command"},
	}
	for _, c := range cases {
		code, _, errOut := run(t, path, c.args...)
		if code != c.code || !strings.Contains(errOut, c.want) {
			t.Errorf("%s: code=%d (want %d) stderr=%q (want %q)", c.name, code, c.code, errOut, c.want)
		}
	}
	_, out, _ := run(t, path, "list")
	if !strings.Contains(out, "A1") || strings.Contains(out, "B2") {
		t.Errorf("failed commands changed the data: %q", out)
	}
}

func TestUsageAndFileFlag(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inv.json")
	if code, _, errOut := run(t, path); code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Errorf("no args: code=%d stderr=%q", code, errOut)
	}
	if code, _, errOut := run(t, path, "help"); code != 0 || !strings.Contains(errOut, "Commands:") {
		t.Errorf("help: code=%d stderr=%q", code, errOut)
	}

	other := filepath.Join(t.TempDir(), "other.json")
	if code, _, _ := run(t, path, "-file", other, "add", "-sku", "X1", "-name", "Elsewhere"); code != 0 {
		t.Fatal("add with -file failed")
	}
	if _, out, _ := run(t, other, "list"); !strings.Contains(out, "X1") {
		t.Errorf("-file did not write to the chosen path: %q", out)
	}
	if _, out, _ := run(t, path, "list"); strings.Contains(out, "X1") {
		t.Errorf("-file leaked into the default file: %q", out)
	}
}

func TestCorruptDataFileIsReportedAndLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inv.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, path, "add", "-sku", "A1", "-name", "Thing")
	if code != 1 || !strings.Contains(errOut, "error:") {
		t.Fatalf("corrupt file: code=%d stderr=%q", code, errOut)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "{broken" {
		t.Errorf("corrupt file was overwritten: %q", data)
	}
}
