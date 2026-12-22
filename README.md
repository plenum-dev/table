# plenum-dev Table

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/plenum-dev/table.svg)](https://pkg.go.dev/github.com/plenum-dev/table)

A Go library for drawing text tables with box-drawing characters, where any row can
carry comments ("descriptions") underneath it. It works in a terminal and for plain
reports written to a file, a pipe or a CI log.

## Features

- Any number of descriptions per row, each with an optional title
- Wrapping that understands words, comma-separated lists, paths and ANSI colors
- Fills the terminal width, and pages like `less` when taller than the screen
- Correct alignment for accented, CJK and emoji text
- Plain output without color codes when stdout is not a terminal
- Column alignment, maximum widths, row numbers, and dim or hidden borders
- Groups of tables that share column widths

## Installation

Requires Go 1.23 or later.

```bash
go get github.com/plenum-dev/table
```

## Quick start

```go
package main

import (
	"fmt"

	"github.com/plenum-dev/table"
)

func main() {
	tbl := table.NewTable([]string{"Name", "Age", "City"})
	tbl.AddRow([]string{"Alice", "30", "New York"})
	tbl.AddRow([]string{"Bob", "25", "San Francisco"})
	tbl.AddDescription(0, "Special customer discount applied")
	fmt.Print(tbl.Render())
}
```

```
┌───────┬─────┬─────────────────────────────┐
│ Name  │ Age │ City                        │
├───────┼─────┼─────────────────────────────┤
│ Alice │ 30  │ New York                    │
│       ├─────┴─────────────────────────────┤
│       │ Special customer discount applied │
├───────┼─────┬─────────────────────────────┤
│ Bob   │ 25  │ San Francisco               │
└───────┴─────┴─────────────────────────────┘
```

## Reports and other non-interactive output

```go
tbl := table.NewTable([]string{"File", "Line", "Severity"})
tbl.SetAlignment(1, "right")
tbl.EnableRowCount(true)

tbl.AddRow([]string{"server/handler.go", "42", "High"})
tbl.AddDescriptionWithTitle(0, "Issue", "The response body is never closed, so connections leak under load.")
tbl.AddDescriptionWithTitle(0, "Suggestion", "Add defer resp.Body.Close() after the error check.")
tbl.AddRow([]string{"server/config.go", "7", "Low"})
fmt.Print(tbl.RenderPlain(60))
```

```
┌───┬───────────────────┬──────┬───────────────┐
│ # │ File              │ Line │ Severity      │
├───┼───────────────────┼──────┼───────────────┤
│ 1 │ server/handler.go │   42 │ High          │
│   ├───────────────────┴──────┴───────────────┤
│   │ [ Issue ]                                │
│   │ The response body is never closed, so    │
│   │ connections leak under load.             │
│   ├──────────────────────────────────────────┤
│   │ [ Suggestion ]                           │
│   │ Add defer resp.Body.Close() after the    │
│   │ error check.                             │
├───┼───────────────────┬──────┬───────────────┤
│ 2 │ server/config.go  │    7 │ Low           │
└───┴───────────────────┴──────┴───────────────┘
```

`RenderPlain(width)` returns plain text at most that wide, or unlimited if width is 0.
The result never depends on the terminal, so a report looks the same locally, in a file
and in CI.

`Render` and `Print` do adapt. `NewTable` checks whether stdout is a terminal, and that decides the defaults:

| | Terminal | Pipe, file or CI log |
|---|---|---|
| ANSI colors and bold | Kept | Removed |
| Total width | Fills the terminal | As wide as the content, unlimited unless you call `SetConsoleWidth` |
| Paging with `Print` | If taller than the screen | Never |

## Usage

### Printing and paging

```go
err := tbl.Print()                                  // One table
err = table.Page(table1.Render() + table2.Render()) // Several tables, paged as one
fmt.Print(tbl.Render())                             // Never pages
```

If the output is taller than the terminal, `Print` and `Page` show it in `less`: Enter
moves down a line, Space a page, and q quits. Set `$PAGER` to use another pager, or
`PAGER=cat` to turn paging off. Without `less`, a simple built-in pager is used.

Nothing waits for a key when stdin or stdout is not a terminal, so scripts and CI jobs
never hang.

### Rows and descriptions

```go
tbl.AddRow([]string{"001", "Wireless Mouse", "Active"})
tbl.AddDescription(0, "Currently on backorder") // 0 is the row index
tbl.AddDescriptionWithTitle(0, "Advisory", "High demand, consider restocking")
```

- Add a row before its descriptions. A description for a row that does not exist is ignored.
- Short rows are padded with empty cells. Extra cells get a column with an empty header.
- Newlines in cells and descriptions are kept. Descriptions drop blank lines and
  leading indentation unless you call `SetKeepIndentation(true)`:

```go
tbl.SetKeepIndentation(true)
tbl.AddDescriptionWithTitle(0, "Suggestion", "if err != nil {\n\treturn err\n}")
```

### Table options

| Method | Effect | Default |
|---|---|---|
| `SetConsoleWidth(n)` | Maximum total width | Detected, see above |
| `SetFillWidth(bool)` | Expand to the full width; in a group, all tables must have it on and the same number of columns | On in a terminal |
| `SetMaxWidth(col, n)` | Maximum width of one column; can also raise the default limit | 50, or no limit when filling the width |
| `SetAlignment(col, a)` | `"left"`, `"right"` or `"center"` | `"left"` |
| `SetRowSeparators(bool)` | Draw a line between rows; off makes long lists compact | `true` |
| `EnableRowCount(bool)` | Add a `#` column with row numbers | `false` |
| `SetKeepIndentation(bool)` | Keep indentation and inner blank lines in descriptions, for code | `false` |
| `SetDimBorder(bool)` | Dim the borders (terminal only) | `true` |
| `SetBorderless(bool)` | Draw spaces instead of borders | `false` |
| `SetHeaderHighlighting(bool)` | Make all headers bold (terminal only) | `true` |
| `SetHighlightedHeaders([]int)` | Choose the bold headers, once `SetHeaderHighlighting(false)` is set | none |

Column indices start at 0 and do not count the `#` column.

### Colors

Put ANSI codes directly in headers, cells, titles or descriptions. They do not affect
alignment, and colors carry over correctly when text wraps.

```go
tbl.AddRow([]string{"API", "\x1b[31mDown\x1b[0m"})
```

### Table groups

Tables in a group share column widths. Call `SyncColumnWidths` after adding all rows
and descriptions.

```go
group := table.NewGroup()
group.Add(table1)
group.Add(table2)
group.SyncColumnWidths()

fmt.Println(table1.Render())
fmt.Println(table2.Render())
```

## Development

| Command | What it does |
|---|---|
| `make` | Build, vet and run the tests |
| `make test` | Run every test and list each one |
| `make test-short` | Run the tests with summary output only |
| `make check` | Check formatting, vet and test without changing files |
| `make cover` | Write a coverage report to `coverage.html` |
| `make bench` | Measure rendering speed |
| `make example` | Run the demo in `example/main.go` |
| `make help` | List all targets |

To run a single test, or see the demo as it looks when piped:

```bash
go test -v -run TestSingleColumnDescription .
go run ./example | cat
```

### Tests

- `table_test.go`: one regression test per layout behavior, a test that renders 3,000
  random tables and checks that every line is equally wide, and the benchmark.
- `pager_test.go`: the built-in pager.
- `example_test.go`: the examples in this README. `go test` compares their output exactly.
- `main_test.go`: stops the run if the tests use more than 4 GB of memory, so an endless
  loop cannot take down the machine.

### Code layout

- `table.go`: the public API, column widths and drawing.
- `pager.go`: `Print`, `Page` and the pagers.
- `wrap.go`: measuring and wrapping text.

## License

MIT, see [LICENSE](LICENSE).
