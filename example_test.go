package table_test

import (
	"fmt"

	"github.com/plenum-dev/table"
)

// These examples also appear in README.md. Keep the two in sync.

func Example() {
	tbl := table.NewTable([]string{"Name", "Age", "City"})
	tbl.AddRow([]string{"Alice", "30", "New York"})
	tbl.AddRow([]string{"Bob", "25", "San Francisco"})
	tbl.AddDescription(0, "Special customer discount applied")
	fmt.Print(tbl.Render())
	// Output:
	// ┌───────┬─────┬─────────────────────────────┐
	// │ Name  │ Age │ City                        │
	// ├───────┼─────┼─────────────────────────────┤
	// │ Alice │ 30  │ New York                    │
	// │       ├─────┴─────────────────────────────┤
	// │       │ Special customer discount applied │
	// ├───────┼─────┬─────────────────────────────┤
	// │ Bob   │ 25  │ San Francisco               │
	// └───────┴─────┴─────────────────────────────┘
}

func Example_report() {
	tbl := table.NewTable([]string{"File", "Line", "Severity"})
	tbl.SetConsoleWidth(60)
	tbl.SetAlignment(1, "right")
	tbl.EnableRowCount(true)

	tbl.AddRow([]string{"server/handler.go", "42", "High"})
	tbl.AddDescriptionWithTitle(0, "Issue", "The response body is never closed, so connections leak under load.")
	tbl.AddDescriptionWithTitle(0, "Suggestion", "Add defer resp.Body.Close() after the error check.")
	tbl.AddRow([]string{"server/config.go", "7", "Low"})
	fmt.Print(tbl.Render())
	// Output:
	// ┌───┬───────────────────┬──────┬───────────────┐
	// │ # │ File              │ Line │ Severity      │
	// ├───┼───────────────────┼──────┼───────────────┤
	// │ 1 │ server/handler.go │   42 │ High          │
	// │   ├───────────────────┴──────┴───────────────┤
	// │   │ [ Issue ]                                │
	// │   │ The response body is never closed, so    │
	// │   │ connections leak under load.             │
	// │   ├──────────────────────────────────────────┤
	// │   │ [ Suggestion ]                           │
	// │   │ Add defer resp.Body.Close() after the    │
	// │   │ error check.                             │
	// ├───┼───────────────────┬──────┬───────────────┤
	// │ 2 │ server/config.go  │    7 │ Low           │
	// └───┴───────────────────┴──────┴───────────────┘
}
