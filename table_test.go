package table

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

const red = "\x1b[31m"

// newTestTable returns a table whose ANSI support does not depend on stdout.
func newTestTable(ansi bool, headers ...string) *Table {
	t := NewTable(headers)
	t.supportANSI = ansi
	t.dimBorder = ansi
	t.highlightHeaders = ansi
	t.fillWidth = false
	t.consoleWidth = 80
	return t
}

// checkAligned fails unless every line is equally wide, and returns that width.
func checkAligned(t *testing.T, out string) int {
	t.Helper()
	if !utf8.ValidString(out) {
		t.Errorf("invalid UTF-8:\n%q", out)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	width := displayWidth(lines[0])
	for _, line := range lines {
		if got := displayWidth(line); got != width {
			t.Errorf("line %q is %d wide, want %d in:\n%s", line, got, width, out)
			break
		}
	}
	return width
}

func checkOutput(t *testing.T, got, want string) {
	t.Helper()
	if want = strings.TrimPrefix(want, "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSingleColumnDescription(t *testing.T) {
	// Used to loop forever, allocating until the machine ran out of memory.
	tbl := newTestTable(false, "A")
	tbl.AddRow([]string{"1"})
	tbl.AddDescriptionWithTitle(0, "Note", "hi there")
	tbl.AddDescription(0, "more")
	tbl.AddRow([]string{"2"})
	checkOutput(t, tbl.Render(), `
┌──────────┐
│ A        │
├──────────┤
│ 1        │
├──────────┤
│ [ Note ] │
│ hi there │
├──────────┤
│ more     │
├──────────┤
│ 2        │
└──────────┘
`)
}

func TestWrapTerminatesForAnyWidth(t *testing.T) {
	for _, width := range []int{-5, 0, 1, 2} {
		for _, s := range []string{"", " ", "abc def", "日本", "a,b/c", "\n\n", red} {
			wrapCell(s, width)
			wrapText(s, width)
		}
	}
	tbl := newTestTable(false, "A", "B")
	tbl.SetMaxWidth(0, 0)
	tbl.SetMaxWidth(1, -1)
	tbl.AddRow([]string{"abc", "def"})
	tbl.AddDescription(0, "some words")
	checkAligned(t, tbl.Render())
}

func TestConsoleWidthWithoutTerminal(t *testing.T) {
	long := strings.Repeat("quick brown fox ", 5)
	tbl := newTestTable(false, "A", "B", "C")
	tbl.AddRow([]string{long, long, long})
	if width := checkAligned(t, tbl.Render()); width <= 80 {
		t.Errorf("width limited to %d although none was requested", width)
	}
	tbl.SetConsoleWidth(60)
	if width := checkAligned(t, tbl.Render()); width != 60 {
		t.Errorf("width = %d, want 60", width)
	}
}

func TestFillWidthWithoutTerminal(t *testing.T) {
	tbl := newTestTable(false, "A", "B")
	tbl.SetConsoleWidth(70)
	tbl.SetFillWidth(true)
	tbl.AddRow([]string{"1", "2"})
	if width := checkAligned(t, tbl.Render()); width != 70 {
		t.Errorf("width = %d, want 70", width)
	}
}

func TestFillWidth(t *testing.T) {
	tbl := newTestTable(true, "ID", "Message")
	tbl.SetFillWidth(true)
	tbl.EnableRowCount(true)
	tbl.SetConsoleWidth(150)
	tbl.AddRow([]string{"1", strings.Repeat("word ", 20) + "end"})
	out := tbl.Render()
	if width := checkAligned(t, out); width != 150 {
		t.Errorf("width = %d, want 150", width)
	}
	// 103 characters fit on one line, despite the usual column limit of 50
	if lines := strings.Count(out, "\n"); lines != 5 {
		t.Errorf("got %d lines, want 5:\n%s", lines, stripANSI(out))
	}
	if !strings.HasPrefix(stripANSI(out), "┌───┬────┬─") {
		t.Errorf("short columns were stretched:\n%s", stripANSI(out))
	}
}

func TestGroupFillsWidthAlike(t *testing.T) {
	a, b := newTestTable(true, "A", "B"), newTestTable(true, "A", "B")
	g := NewGroup()
	for _, tbl := range []*Table{a, b} {
		tbl.SetFillWidth(true)
		tbl.SetConsoleWidth(90)
		g.Add(tbl)
	}
	a.SetMaxWidth(0, 8)
	a.AddRow([]string{"1", "2"})
	b.AddRow([]string{"longer", "some value"})
	g.SyncColumnWidths()
	outA, outB := a.Render(), b.Render()
	if width := checkAligned(t, outA+outB); width != 90 {
		t.Errorf("width = %d, want 90", width)
	}
	if strings.SplitN(outA, "\n", 2)[0] != strings.SplitN(outB, "\n", 2)[0] {
		t.Errorf("columns differ:\n%s%s", stripANSI(outA), stripANSI(outB))
	}
}

func TestRenderPlainIgnoresTerminal(t *testing.T) {
	render := func(terminal, grouped bool) string {
		a, b := newTestTable(terminal, "ID", "Message"), newTestTable(terminal, "ID", "Message")
		g := NewGroup()
		for _, tbl := range []*Table{a, b} {
			tbl.fillWidth = terminal // The default, as opposed to calling SetFillWidth
			tbl.consoleWidth = map[bool]int{true: 200, false: 80}[terminal]
			if grouped {
				g.Add(tbl)
			}
		}
		a.AddRow([]string{red + "1" + ansiReset, "short"})
		a.AddDescriptionWithTitle(0, "Note", red+"text"+ansiReset)
		b.AddRow([]string{"longer", strings.Repeat("word ", 30)})
		g.SyncColumnWidths()
		before := a.Render()
		out := a.RenderPlain(70) + b.RenderPlain(70) + a.RenderPlain(0)
		if a.Render() != before {
			t.Error("RenderPlain changed the table")
		}
		if grouped {
			checkAligned(t, a.RenderPlain(40)+b.RenderPlain(40))
		}
		return out
	}
	for _, grouped := range []bool{false, true} {
		terminal, piped := render(true, grouped), render(false, grouped)
		if terminal != piped {
			t.Errorf("grouped %v: output differs in a terminal:\n%s\nand piped:\n%s", grouped, terminal, piped)
		}
		if strings.Contains(terminal, "\x1b") {
			t.Errorf("output contains ANSI codes: %q", terminal)
		}
	}
}

func TestRenderPlainWidth(t *testing.T) {
	tbl := newTestTable(true, "A", "B")
	tbl.AddRow([]string{"1", strings.Repeat("word ", 30)})
	if width := checkAligned(t, tbl.RenderPlain(40)); width != 40 {
		t.Errorf("width = %d, want 40", width)
	}
	if width := checkAligned(t, tbl.RenderPlain(100)); width >= 100 {
		t.Errorf("width = %d, but filling was not requested", width)
	}
	tbl.SetFillWidth(true)
	if width := checkAligned(t, tbl.RenderPlain(100)); width != 100 {
		t.Errorf("width = %d, want 100", width)
	}
}

func TestKeepIndentation(t *testing.T) {
	tbl := newTestTable(false, "File", "Line")
	tbl.AddRow([]string{"main.go", "1"})
	tbl.AddDescription(0, "\nif err != nil {\n\treturn wrap(err, name)\n\n}\n\n")
	checkOutput(t, tbl.RenderPlain(33), `
┌─────────┬─────────────────────┐
│ File    │ Line                │
├─────────┼─────────────────────┤
│ main.go │ 1                   │
│         ├─────────────────────┤
│         │ if err != nil {     │
│         │ return wrap(err,    │
│         │ name)               │
│         │ }                   │
└─────────┴─────────────────────┘
`)
	tbl.SetKeepIndentation(true)
	checkOutput(t, tbl.RenderPlain(33), `
┌─────────┬─────────────────────┐
│ File    │ Line                │
├─────────┼─────────────────────┤
│ main.go │ 1                   │
│         ├─────────────────────┤
│         │ if err != nil {     │
│         │     return          │
│         │     wrap(err, name) │
│         │                     │
│         │ }                   │
└─────────┴─────────────────────┘
`)
}

func TestNoRowSeparators(t *testing.T) {
	tbl := newTestTable(false, "A", "B")
	tbl.SetRowSeparators(false)
	tbl.AddRow([]string{"1", "one"})
	tbl.AddRow([]string{"2", "two"})
	tbl.AddDescription(1, "note")
	tbl.AddRow([]string{"3", "three"})
	tbl.AddRow([]string{"4", "four"})
	checkOutput(t, tbl.Render(), `
┌───┬───────┐
│ A │ B     │
├───┼───────┤
│ 1 │ one   │
├───┼───────┤
│ 2 │ two   │
│   ├───────┤
│   │ note  │
├───┼───────┤
│ 3 │ three │
│ 4 │ four  │
└───┴───────┘
`)
}

func TestMaxWidthAboveDefault(t *testing.T) {
	long := strings.Repeat("x", 70)
	tbl := newTestTable(false, "A", "B")
	tbl.SetMaxWidth(1, 80)
	tbl.AddRow([]string{long, long})
	lines := strings.Split(tbl.Render(), "\n")
	if got := displayWidth(lines[3]); got != 1+52+1+72+1 {
		t.Errorf("width = %d: column A should stop at 50, column B at 70:\n%s", got, strings.Join(lines, "\n"))
	}
}

func TestNoANSIWithoutTerminal(t *testing.T) {
	tbl := newTestTable(false, red+"A"+ansiReset, "B")
	tbl.SetDimBorder(true)
	tbl.SetHeaderHighlighting(true)
	tbl.AddRow([]string{red + "1" + ansiReset, "2"})
	tbl.AddDescriptionWithTitle(0, red+"Title"+ansiReset, red+"text"+ansiReset)
	if out := tbl.Render(); strings.Contains(out, "\x1b") {
		t.Errorf("output contains ANSI codes: %q", out)
	}
}

func TestNarrowTableWidensForDescription(t *testing.T) {
	tbl := newTestTable(false, "File", "Line")
	tbl.AddRow([]string{"main.go", "1"})
	tbl.AddDescriptionWithTitle(0, "Issue", "some short words")
	checkOutput(t, tbl.Render(), `
┌─────────┬──────────────────┐
│ File    │ Line             │
├─────────┼──────────────────┤
│ main.go │ 1                │
│         ├──────────────────┤
│         │ [ Issue ]        │
│         │ some short words │
└─────────┴──────────────────┘
`)
}

func TestLongTitleWraps(t *testing.T) {
	tbl := newTestTable(true, "A", "B")
	tbl.SetConsoleWidth(30)
	tbl.AddRow([]string{"1", "2"})
	tbl.AddDescriptionWithTitle(0, strings.Repeat("title ", 20), "text")
	if width := checkAligned(t, tbl.Render()); width != 30 {
		t.Errorf("width = %d, want 30", width)
	}
}

func TestNewlineInTitle(t *testing.T) {
	tbl := newTestTable(false, "A", "B")
	tbl.AddRow([]string{"1", "2"})
	tbl.AddDescriptionWithTitle(0, "two\nlines", "text")
	checkAligned(t, tbl.Render())
}

func TestWideAndMultibyteText(t *testing.T) {
	tbl := newTestTable(false, "S", "B")
	tbl.SetMaxWidth(0, 5)
	tbl.AddRow([]string{"ééééééééé", "x"})
	tbl.AddRow([]string{"✅ 日本", "x"})
	tbl.AddRow([]string{"👨‍👩‍👧 ok", "x"})
	checkAligned(t, tbl.Render())
}

func TestRowLengthMismatch(t *testing.T) {
	tbl := newTestTable(false, "A")
	tbl.AddRow([]string{"1", "2"})
	tbl.AddRow([]string{"3"})
	checkOutput(t, tbl.Render(), `
┌───┬───┐
│ A │   │
├───┼───┤
│ 1 │ 2 │
├───┼───┤
│ 3 │   │
└───┴───┘
`)
}

func TestNewlinesAndTabsInCells(t *testing.T) {
	tbl := newTestTable(false, "A", "B")
	tbl.AddRow([]string{"one\r\ntwo", "\tx"})
	checkOutput(t, tbl.Render(), `
┌─────┬───────┐
│ A   │ B     │
├─────┼───────┤
│ one │     x │
│ two │       │
└─────┴───────┘
`)
}

func TestWrapBreaks(t *testing.T) {
	for _, tc := range []struct {
		in    string
		width int
		want  []string
	}{
		{"New York, San Jose, Rome", 14, []string{"New York,", "San Jose, Rome"}},
		{"a sentence that is long, yes", 12, []string{"a sentence", "that is", "long, yes"}},
		{"pkg/server/handler.go", 12, []string{"pkg/server", "/handler.go"}},
		{"abcdefghijkl,b", 5, []string{"abcde", "fghij", "kl,b"}},
		{red + "one two" + ansiReset + " x", 4, []string{
			red + "one" + ansiReset, red + "two" + ansiReset, "x"}},
	} {
		if got := wrapCell(tc.in, tc.width); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("wrapCell(%q, %d) = %q, want %q", tc.in, tc.width, got, tc.want)
		}
	}
}

func TestRenderDoesNotModifyInput(t *testing.T) {
	headers, row := []string{red + "A" + ansiReset}, []string{red + "x" + ansiReset}
	tbl := newTestTable(false, headers...)
	tbl.AddRow(row)
	first := tbl.Render()
	if headers[0] != red+"A"+ansiReset || row[0] != red+"x"+ansiReset || tbl.Rows[0][0] != row[0] {
		t.Error("Render modified its input")
	}
	if tbl.Render() != first {
		t.Error("second Render differs from the first")
	}
}

func TestGroupSharesWidths(t *testing.T) {
	for _, ansi := range []bool{false, true} {
		for _, rowCount := range []bool{false, true} {
			a, b := newTestTable(ansi, "A", "B"), newTestTable(ansi, "A", "B")
			a.EnableRowCount(rowCount)
			b.EnableRowCount(rowCount)
			a.AddRow([]string{"1", "2"})
			b.AddRow([]string{"a longer value", "2"})
			b.AddDescription(0, "a description that is wider than the table")
			g := NewGroup()
			g.Add(a)
			g.Add(b)
			g.SyncColumnWidths()
			outA, outB := stripANSI(a.Render()), stripANSI(b.Render())
			checkAligned(t, outA+outB)
			if strings.SplitN(outA, "\n", 2)[0] != strings.SplitN(outB, "\n", 2)[0] {
				t.Errorf("columns differ (ansi %v, row count %v):\n%s%s", ansi, rowCount, outA, outB)
			}
		}
	}
}

func TestGroupEdgeCases(t *testing.T) {
	a, b := newTestTable(false, "A", "B"), newTestTable(false, "A")
	b.AddRow([]string{"1"})
	g := NewGroup()
	g.Add(a)
	g.Add(b)
	checkAligned(t, b.Render()) // Not synced yet
	g.SyncColumnWidths()
	checkAligned(t, a.Render())
	checkAligned(t, b.Render())
}

func TestRowCountShiftsHighlightedHeaders(t *testing.T) {
	tbl := newTestTable(true, "A", "B")
	tbl.SetHeaderHighlighting(false)
	tbl.SetHighlightedHeaders([]int{1})
	tbl.EnableRowCount(true)
	out := tbl.Render()
	if !strings.Contains(out, BoldStyleStart+"B") || strings.Contains(out, BoldStyleStart+"A") {
		t.Errorf("wrong header highlighted: %q", out)
	}
}

func TestEmptyTables(t *testing.T) {
	if out := newTestTable(false).Render(); out != "" {
		t.Errorf("table without columns = %q", out)
	}
	checkAligned(t, newTestTable(false, "A", "B").Render())
	tbl := newTestTable(false)
	tbl.AddRow([]string{"x"})
	checkAligned(t, tbl.Render())
}

func TestRandomTablesAreAligned(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pieces := []string{"a", "word", " ", ", ", ",", "/", ".", "é", "日本", "✅", "\n", "\t",
		red, "\x1b[1m", ansiReset, "averyveryverylongwordwithoutbreaks"}
	text := func() string {
		var sb strings.Builder
		for i := rng.Intn(20); i > 0; i-- {
			sb.WriteString(pieces[rng.Intn(len(pieces))])
		}
		return sb.String()
	}
	for i := 0; i < 3000 && !t.Failed(); i++ {
		cols := 1 + rng.Intn(5)
		headers := make([]string, cols)
		for c := range headers {
			headers[c] = text()
		}
		tbl := newTestTable(rng.Intn(2) == 0, headers...)
		tbl.SetConsoleWidth(20 + rng.Intn(100))
		tbl.SetFillWidth(rng.Intn(2) == 0)
		tbl.EnableRowCount(rng.Intn(2) == 0)
		tbl.SetKeepIndentation(rng.Intn(2) == 0)
		tbl.SetRowSeparators(rng.Intn(2) == 0)
		tbl.SetAlignment(0, []string{"left", "right", "center"}[rng.Intn(3)])
		tbl.SetMaxWidth(rng.Intn(cols), 2+rng.Intn(30))
		for r := rng.Intn(4); r > 0; r-- {
			row := make([]string, rng.Intn(cols+1))
			for c := range row {
				row[c] = text()
			}
			tbl.AddRow(row)
			for d := rng.Intn(3); d > 0; d-- {
				tbl.AddDescriptionWithTitle(len(tbl.Rows)-1, text(), text())
			}
		}
		checkAligned(t, tbl.Render())
		checkAligned(t, tbl.RenderPlain(rng.Intn(100)))
	}
}

func BenchmarkRender(b *testing.B) {
	for _, rows := range []int{1000, 10000} {
		b.Run(fmt.Sprint(rows), func(b *testing.B) {
			tbl := newTestTable(true, "File", "Line", "Message")
			for i := 0; i < rows; i++ {
				tbl.AddRow([]string{"pkg/a/b/c.go", "12", strings.Repeat("quick brown fox ", 4)})
				tbl.AddDescription(i, strings.Repeat("the lazy dog jumps ", 12))
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tbl.Render()
			}
		})
	}
}
