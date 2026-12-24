# go-inventory-tracker

> Portfolio project. A small, dependency-free stock tracker for the command line, written in Go.

## The problem

Small teams and stores often track stock in a loose spreadsheet. Quantities get typed over, nobody notices when an item runs low, and there is no record of what was issued. This tool keeps one tidy stock list in a single JSON file, refuses changes that would break it (such as issuing more than is on the shelf), and answers the two questions that matter day to day: *what is running low?* and *what is the stock worth?*

## Features

- Add, list, adjust and remove items from the command line
- Stock can never go below zero; an adjustment that would do so is refused and nothing changes
- Reorder levels with a `low` command that lists items at or below their level
- Totals report: distinct items, units in stock, stock value, items below reorder level
- CSV export for spreadsheets (cells that start with `=`, `+`, `-` or `@` are prefixed with a quote so a spreadsheet does not run them as formulas)
- Prices are stored as whole cents, so totals never suffer from floating-point rounding
- SKUs are case-insensitive (`pen-01` and `PEN-01` are the same item)
- Safe saving: data is written to a temporary file and renamed, so a crash cannot leave a half-written file
- A damaged data file is reported and left untouched, never overwritten

## Tech stack

Go, standard library only. No third-party packages, so there is nothing to download after installing Go.

## Project structure

~~~text
go-inventory-tracker/
├── go.mod
├── cmd/inventory/main.go          entry point: reads INVENTORY_FILE and calls the CLI
└── internal/
    ├── cli/
    │   ├── cli.go                 command parsing and output (Run takes its streams as arguments)
    │   └── cli_test.go            end-to-end tests of every command and error path
    └── inventory/
        ├── item.go                Item type, validation, price parsing and formatting
        ├── store.go               in-memory store, adjustments, JSON load and save
        ├── report.go              totals, text table and CSV output
        ├── item_test.go
        ├── store_test.go
        └── report_test.go
~~~

## Setup

You need Go 1.22 or newer (the project was built and tested with Go 1.24).

~~~bash
git clone https://github.com/Asm-Rumman/go-inventory-tracker.git
cd go-inventory-tracker
go build -o inventory ./cmd/inventory
~~~

## Usage

The data lives in `inventory.json` in the current folder. Use the `INVENTORY_FILE` environment variable or the `-file PATH` option to choose another file.

~~~bash
./inventory add -sku pen-01  -name "Blue pen"     -qty 40 -price 1.50 -reorder 10
./inventory add -sku note-02 -name "A5 notebook"  -qty 5  -price 4.50 -reorder 5
./inventory add -sku tape-03 -name "Packing tape" -qty 12 -price 2.25 -reorder 4

./inventory adjust PEN-01 -35     # issue 35 pens
./inventory adjust PEN-01 +20     # receive 20 more
./inventory list
./inventory low
./inventory report
./inventory export > stock.csv
./inventory remove tape-03
~~~

After the first three `add` commands and `adjust PEN-01 -35`, `list` prints:

~~~text
SKU      NAME          QTY  PRICE  VALUE  REORDER
NOTE-02  A5 notebook   5    4.50   22.50  5
PEN-01   Blue pen      5    1.50   7.50   10
TAPE-03  Packing tape  12   2.25   27.00  4
~~~

`low` then shows only `NOTE-02` and `PEN-01`, because both are at or below their reorder level, and `report` prints:

~~~text
Items: 3
Units in stock: 22
Stock value: 57.00
Below reorder level: 2
~~~

Mistakes are explained and use an exit code that scripts can test:

~~~text
$ ./inventory adjust tape-03 -50
error: not enough stock: TAPE-03 has 12, cannot remove 50
~~~

Exit codes: `0` success, `1` the command failed (for example unknown SKU or not enough stock), `2` wrong usage.

## Running the tests

~~~bash
go vet ./...
go test ./... -cover
go test -race ./...
~~~

The suite covers price parsing (including bad and oversized input), validation, adding, duplicate and unknown SKUs, stock adjustments (including integer overflow), sorting, saving and loading, corrupt and wrong-version files, the CSV formula guard, and every command with its error cases. Statement coverage was about 97% for the CLI package and 90% for the inventory package when last run.

## Design notes

- `Run` in `internal/cli` receives its output streams and data path as arguments instead of using globals, which is what makes the end-to-end tests simple.
- The data file has a `version` field, so a future format change can be detected instead of misread.
- Money is an `int64` of cents. `ParsePrice` accepts `12`, `12.5` and `12.50`, and rejects more than two decimals, signs and values that would overflow.

## Limitations and next steps

- One user at a time: there is no file locking, so two programs writing the same file at once could overwrite each other's changes.
- No history of changes (who issued what, and when).
- A single price per item and a single currency.
- Next steps: an append-only movement log, a `search` command, and import from CSV.
