// Package table provides a utility for rendering ASCII tables with box-drawing characters
package table

import (
	"os"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/term"
)

const (
	// ANSI codes
	//DimStyleStart = "\x1b[38;5;242m"
	// faint + darker gray for very subdued borders
	DimStyleStart = "\x1b[2m\x1b[38;5;240m"

	DimStyleEnd    = "\x1b[0m"
	BoldStyleStart = "\x1b[1m" // Bold style for highlighting
	BoldStyleEnd   = "\x1b[0m"

	// Box drawing characters
	TopLeft     = "┌"
	TopRight    = "┐"
	BottomLeft  = "└"
	BottomRight = "┘"
	HLine       = "─"
	VLine       = "│"
	LeftT       = "├"
	RightT      = "┤"
	TopT        = "┬"
	BottomT     = "┴"
	Cross       = "┼"

	// Cell sizing constants
	defaultWidth   = 80 // Used if the terminal width can't be detected
	maxColumnWidth = 50 // Not applied to tables that fill a known width

	// Descriptions get at least this much room (or their own length, if shorter)
	minDescriptionWidth = 40
)

// Table represents a table with borders and alignment control
type Table struct {
	Headers            []string
	Rows               [][]string
	Descriptions       map[int][]string // row index -> description
	DescriptionTitles  map[int][]string // row index -> title (optional)
	columnWidths       []int
	alignments         []string // "left", "right", "center" for each column
	consoleWidth       int      // Maximum width of the console
	consoleWidthSet    bool     // consoleWidth was set explicitly, so honor it without a terminal
	fillWidth          bool
	fillWidthSet       bool        // fillWidth was set explicitly, not derived from the terminal
	keepIndentation    bool        // Keep the layout of descriptions, e.g. for code
	rowSeparators      bool        // Draw a line between rows
	maxWidths          map[int]int // Maximum width for specific columns
	dimBorder          bool        // New field
	supportANSI        bool        // Support for ANSI codes
	borderless         bool        // Flag to disable borders
	highlightHeaders   bool        // Always highlight headers
	highlightedHeaders []int       // Indices of headers to highlight
	rowCountEnabled    bool        // Flag to enable row count
	// Reference to the table group this table belongs to (if any)

	group *TableGroup
}

func (t *Table) EnableRowCount(enabled bool) *Table {
	t.rowCountEnabled = enabled
	return t
}

// ansiRegexp matches any CSI sequence (e.g. "\x1b[31m", "\x1b[0K", etc.)
var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// stripANSI removes ALL ANSI escape sequences from s.
func stripANSI(s string) string {
	return ansiRegexp.ReplaceAllString(s, "")
}

// TableGroup manages multiple tables with consistent column widths
type TableGroup struct {
	tables       []*Table
	columnWidths []int
	maxWidths    map[int]int // Smallest limit any table sets for a column
}

// NewGroup creates a new TableGroup for managing multiple tables
func NewGroup() *TableGroup {
	return &TableGroup{
		tables: []*Table{},
	}
}

// GetTables returns the tables in the group (public method for testing)
func (g *TableGroup) GetTables() []*Table {
	return g.tables
}

// SetBorderless enables/disables drawing of any box‐drawing characters.
func (t *Table) SetBorderless(on bool) {
	t.borderless = on
}

func (t *Table) SetDimBorder(enabled bool) {
	t.dimBorder = enabled
}

// SetHeaderHighlighting enables/disables header highlighting
func (t *Table) SetHeaderHighlighting(enabled bool) {
	t.highlightHeaders = enabled
}

// SetHighlightedHeaders sets which headers should be highlighted
func (t *Table) SetHighlightedHeaders(indices []int) {
	t.highlightedHeaders = indices
}

// AddHighlightedHeader adds a header to the highlighted list
func (t *Table) AddHighlightedHeader(index int) {
	if index >= 0 && index < len(t.Headers) {
		t.highlightedHeaders = append(t.highlightedHeaders, index)
	}
}

// ClearHighlightedHeaders removes all header highlights
func (t *Table) ClearHighlightedHeaders() {
	t.highlightedHeaders = nil
}

// isHighlightedHeader checks if a header at given index should be highlighted
func (t *Table) isHighlightedHeader(index int) bool {
	if t.highlightHeaders {
		return true // Highlight all headers if this flag is set
	}
	for _, i := range t.highlightedHeaders {
		if i == index {
			return true
		}
	}
	return false
}

// getStyledChar returns a border character with optional dim styling
func (t *Table) getStyledChar(char string) string {
	if t.borderless {
		return " "
	}
	if t.dimBorder && t.supportANSI {
		return DimStyleStart + char + DimStyleEnd
	}
	return char
}

// getStyledHLine returns a horizontal line string with optional dim styling
func (t *Table) getStyledHLine(width int) string {
	if t.borderless {
		return strings.Repeat(" ", width)
	}
	if t.dimBorder && t.supportANSI {
		return DimStyleStart + strings.Repeat(HLine, width) + DimStyleEnd
	}
	return strings.Repeat(HLine, width)
}

// getHighlightedText returns text with bold styling if it should be highlighted
func (t *Table) getHighlightedText(text string, headerIndex int) string {
	if !t.supportANSI {
		return text
	}

	if t.isHighlightedHeader(headerIndex) {
		return BoldStyleStart + text + BoldStyleEnd
	}
	return text
}

// Add adds a table to the group
func (g *TableGroup) Add(table *Table) {
	g.tables = append(g.tables, table)
	table.group = g
}

// SetFillWidth sets whether the table should expand to fill the console width.
// This is on by default in a terminal and off otherwise.
func (t *Table) SetFillWidth(enabled bool) {
	t.fillWidth = enabled
	t.fillWidthSet = true
}

// SetRowSeparators sets whether a line is drawn between rows, which is the
// default. Without them a long list takes half the height. Rows with
// descriptions are still set apart.
func (t *Table) SetRowSeparators(enabled bool) {
	t.rowSeparators = enabled
}

// SetKeepIndentation keeps leading indentation and inner blank lines in
// descriptions, which are dropped by default. Use it for code snippets.
func (t *Table) SetKeepIndentation(enabled bool) {
	t.keepIndentation = enabled
}

// SetConsoleWidth sets the maximum width for the table, including when the
// output is piped or written to a file.
func (t *Table) SetConsoleWidth(width int) {
	t.consoleWidth = width
	t.consoleWidthSet = true
}

// SetAlignment sets the alignment for a specific column
func (t *Table) SetAlignment(columnIndex int, alignment string) {
	if columnIndex >= 0 && columnIndex < len(t.alignments) {
		t.alignments[columnIndex] = alignment
	}
}

// SetMaxWidth sets the maximum width for a specific column. It replaces the
// default limit of 50, so it can also be used to allow a wider column.
func (t *Table) SetMaxWidth(columnIndex int, maxWidth int) {
	if columnIndex >= 0 && columnIndex < len(t.Headers) {
		t.maxWidths[columnIndex] = maxWidth
	}
}

// AddRow adds a new row to the table. Short rows are padded with empty cells;
// cells beyond the last header get a column with an empty header.
func (t *Table) AddRow(row []string) {
	row = append([]string(nil), row...)
	for len(row) < len(t.Headers) {
		row = append(row, "")
	}
	t.Rows = append(t.Rows, row)
}

// AddDescription adds a description for a specific row
func (t *Table) AddDescription(rowIndex int, description string) {
	if rowIndex >= 0 && rowIndex < len(t.Rows) {
		if _, ok := t.Descriptions[rowIndex]; !ok {
			t.Descriptions[rowIndex] = []string{}
			t.DescriptionTitles[rowIndex] = []string{}
		}
		t.Descriptions[rowIndex] = append(t.Descriptions[rowIndex], description)
		t.DescriptionTitles[rowIndex] = append(t.DescriptionTitles[rowIndex], "")
	}
}

// AddDescriptionWithTitle adds a description with a title for a specific row
func (t *Table) AddDescriptionWithTitle(rowIndex int, title string, description string) {
	if rowIndex >= 0 && rowIndex < len(t.Rows) {
		if _, ok := t.Descriptions[rowIndex]; !ok {
			t.Descriptions[rowIndex] = []string{}
			t.DescriptionTitles[rowIndex] = []string{}
		}
		t.Descriptions[rowIndex] = append(t.Descriptions[rowIndex], description)
		t.DescriptionTitles[rowIndex] = append(t.DescriptionTitles[rowIndex], title)
	}
}

func (t *Table) renderTopBorder() string {
	var sb strings.Builder
	sb.WriteString(t.getStyledChar(TopLeft))
	for i, w := range t.columnWidths {
		sb.WriteString(t.getStyledHLine(w + 2))
		if i < len(t.columnWidths)-1 {
			sb.WriteString(t.getStyledChar(TopT))
		}
	}
	sb.WriteString(t.getStyledChar(TopRight) + "\n")
	return sb.String()
}

func (t *Table) renderMiddleBorder() string {
	var sb strings.Builder
	sb.WriteString(t.getStyledChar(LeftT))
	for i, w := range t.columnWidths {
		sb.WriteString(t.getStyledHLine(w + 2))
		if i < len(t.columnWidths)-1 {
			sb.WriteString(t.getStyledChar(Cross))
		}
	}
	sb.WriteString(t.getStyledChar(RightT) + "\n")
	return sb.String()
}

func (t *Table) renderBottomBorder() string {
	var sb strings.Builder
	sb.WriteString(t.getStyledChar(BottomLeft))
	for i, w := range t.columnWidths {
		sb.WriteString(t.getStyledHLine(w + 2))
		if i < len(t.columnWidths)-1 {
			sb.WriteString(t.getStyledChar(BottomT))
		}
	}
	sb.WriteString(t.getStyledChar(BottomRight) + "\n")
	return sb.String()
}

// detectTerminalWidth gets the current terminal width or returns a default
func detectTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return defaultWidth
	}
	return width
}

func PlenumDevTable(headers []string) *Table {
	// Create a copy of the headers slice to avoid modifying the original
	headersCopy := make([]string, len(headers))
	copy(headersCopy, headers)

	return NewTable(headersCopy)
}

func NewTable(headers []string) *Table {
	// Auto-detect terminal width
	termWidth := detectTerminalWidth()

	table := &Table{
		Headers:            headers,
		Rows:               [][]string{},
		Descriptions:       make(map[int][]string),
		DescriptionTitles:  make(map[int][]string), // Initialize the new field
		columnWidths:       make([]int, len(headers)),
		alignments:         make([]string, len(headers)),
		consoleWidth:       termWidth,
		fillWidth:          term.IsTerminal(int(os.Stdout.Fd())),
		dimBorder:          true,
		supportANSI:        term.IsTerminal(int(os.Stdout.Fd())),
		maxWidths:          make(map[int]int),
		highlightHeaders:   true,    // Always highlight headers by default
		highlightedHeaders: []int{}, // Initialize the highlighted headers slice
		rowCountEnabled:    false,
		rowSeparators:      true,
	}

	if !table.supportANSI {
		table.dimBorder = false
		table.highlightHeaders = false
	}

	// Set default left alignment for all columns
	for i := range headers {
		table.alignments[i] = "left"
	}

	return table
}

// formatCellContent formats a cell's content with alignment and padding
func (t *Table) formatCellContent(content string, colIndex int) string {
	pad := max(t.columnWidths[colIndex]-displayWidth(content), 0)
	left := 0
	switch t.alignments[colIndex] {
	case "right":
		left = pad
	case "center":
		left = pad / 2
	}
	return " " + strings.Repeat(" ", left) + content + strings.Repeat(" ", pad-left) + " "
}

// view returns a normalized copy of the table that is safe to lay out and draw:
// every row has one cell per column, the row-number column is materialized, and
// ANSI codes are removed when unsupported. The caller's data is never modified.
func (t *Table) view() *Table {
	v := *t
	clean := func(s string) string {
		if !t.supportANSI {
			s = stripANSI(s)
		}
		return normalizeText(s)
	}

	cols := len(t.Headers)
	for _, row := range t.Rows {
		cols = max(cols, len(row))
	}
	shift := 0
	if t.rowCountEnabled {
		shift = 1
	}

	v.Headers = make([]string, cols+shift)
	v.alignments = make([]string, cols+shift)
	for i, h := range t.Headers {
		v.Headers[i+shift] = clean(h)
	}
	copy(v.alignments[shift:], t.alignments)

	v.Rows = make([][]string, len(t.Rows))
	for ri, row := range t.Rows {
		v.Rows[ri] = make([]string, cols+shift)
		for ci, cell := range row {
			v.Rows[ri][ci+shift] = clean(cell)
		}
	}

	v.maxWidths = make(map[int]int, len(t.maxWidths))
	for col, width := range t.maxWidths {
		v.maxWidths[col+shift] = width
	}
	v.highlightedHeaders = make([]int, len(t.highlightedHeaders))
	for i, col := range t.highlightedHeaders {
		v.highlightedHeaders[i] = col + shift
	}

	if t.rowCountEnabled {
		v.Headers[0] = "#"
		v.alignments[0] = "right"
		v.maxWidths[0] = len(strconv.Itoa(len(t.Rows))) // Never stretch it
		for ri := range v.Rows {
			v.Rows[ri][0] = strconv.Itoa(ri + 1)
		}
	}

	cleanAll := func(src map[int][]string) map[int][]string {
		dst := make(map[int][]string, len(src))
		for ri, texts := range src {
			dst[ri] = make([]string, len(texts))
			for i, text := range texts {
				dst[ri][i] = clean(text)
			}
		}
		return dst
	}
	v.Descriptions = cleanAll(t.Descriptions)
	v.DescriptionTitles = cleanAll(t.DescriptionTitles)

	v.columnWidths = v.naturalColumnWidths()
	return &v
}

// naturalColumnWidths computes the width each column wants, before the console
// width is taken into account.
func (t *Table) naturalColumnWidths() []int {
	widths := make([]int, len(t.Headers))
	measure := func(col int, text string) {
		for _, line := range strings.Split(text, "\n") {
			widths[col] = max(widths[col], displayWidth(line))
		}
	}
	for i, header := range t.Headers {
		measure(i, header)
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			measure(i, cell)
		}
	}

	for i := range widths {
		if maxWidth, exists := t.maxWidths[i]; exists {
			widths[i] = min(widths[i], max(maxWidth, 1))
		} else if !t.fillWidth || !t.widthLimited() {
			widths[i] = min(widths[i], maxColumnWidth)
		}
	}
	t.widenForDescriptions(widths)
	return widths
}

// widenForDescriptions grows the last unconstrained column so that descriptions
// under narrow columns stay readable.
func (t *Table) widenForDescriptions(widths []int) {
	if len(widths) == 0 {
		return
	}
	needed := 0
	for ri, descs := range t.Descriptions {
		if ri < 0 || ri >= len(t.Rows) {
			continue
		}
		for di, desc := range descs {
			for _, line := range t.descriptionLines(desc) {
				needed = max(needed, displayWidth(line))
			}
			if title := t.descriptionTitle(ri, di); title != "" {
				needed = max(needed, displayWidth(title))
			}
		}
	}

	missing := min(needed, minDescriptionWidth) - (descriptionWidth(widths) - 2)
	if missing <= 0 {
		return
	}
	first := min(1, len(widths)-1) // Column 0 is only used if it is the only one
	for i := len(widths) - 1; i >= first; i-- {
		if _, constrained := t.maxWidths[i]; !constrained {
			widths[i] += missing
			return
		}
	}
	// Every column is constrained, so use whatever room their limits leave
	for i := len(widths) - 1; i >= first && missing > 0; i-- {
		grow := min(missing, max(t.maxWidths[i]-widths[i], 0))
		widths[i] += grow
		missing -= grow
	}
}

// descriptionLines splits a description into the lines to draw, before wrapping.
func (t *Table) descriptionLines(desc string) []string {
	var lines []string
	blanks := 0
	for _, line := range strings.Split(desc, "\n") {
		if strings.TrimSpace(line) == "" {
			blanks++
			continue
		}
		if t.keepIndentation {
			if len(lines) > 0 {
				lines = append(lines, make([]string, blanks)...)
			}
			lines = append(lines, strings.TrimRight(line, " "))
		} else {
			lines = append(lines, strings.TrimSpace(line))
		}
		blanks = 0
	}
	return lines
}

// descriptionTitle returns the decorated title of a description, or "".
func (t *Table) descriptionTitle(row, index int) string {
	titles := t.DescriptionTitles[row]
	if index >= len(titles) || titles[index] == "" {
		return ""
	}
	if !t.supportANSI {
		return "[ " + titles[index] + " ]"
	}
	return "[ " + BoldStyleStart + titles[index] + BoldStyleEnd + " ]"
}

// descriptionWidth returns the width between the borders of a description block,
// which spans every column but the first, or the only column if there is just one.
func descriptionWidth(widths []int) int {
	if len(widths) > 1 {
		widths = widths[1:]
	}
	total := len(widths) - 1 // Inner borders
	for _, w := range widths {
		total += w + 2
	}
	return total
}

// widthLimited reports whether the table must stay within the console width.
// Without a terminal there is no width to respect unless one was requested.
func (t *Table) widthLimited() bool {
	return t.supportANSI || t.consoleWidthSet
}

// fitColumnWidths shrinks or expands the columns to suit the console width.
func (t *Table) fitColumnWidths() {
	fill, maxWidths := t.fillWidth, t.maxWidths
	if t.group != nil && t.group.columnWidths != nil {
		// Expand all tables of a group alike, or their columns won't line up
		copy(t.columnWidths, t.group.columnWidths)
		maxWidths = t.group.maxWidths
		for _, table := range t.group.tables {
			fill = fill && table.fillWidth && len(table.Headers) == len(t.group.tables[0].Headers)
		}
	}

	total := 1 // Left border
	for _, w := range t.columnWidths {
		total += w + 2 + 1 // Content + padding + separator
	}
	if total > t.consoleWidth {
		if t.widthLimited() {
			t.shrinkColumnsToFit(total - t.consoleWidth)
		}
	} else if fill {
		t.expandColumnsToFit(t.consoleWidth-total, maxWidths)
	}
}

// shrinkColumnsToFit reduces column widths to fit within available space
func (t *Table) shrinkColumnsToFit(excessWidth int) {
	for ; excessWidth > 0; excessWidth-- {
		// Find the widest column that can be shrunk
		maxWidth, idx := 0, -1
		for i, w := range t.columnWidths {
			// Don't shrink below minimum usable width (3 chars)
			if w > maxWidth && w > 3 {
				maxWidth, idx = w, i
			}
		}
		if idx < 0 {
			// No more columns can be shrunk, we'll have to live with horizontal scrolling
			return
		}
		t.columnWidths[idx]--
	}
}

// expandColumnsToFit distributes extra space in proportion to the column widths,
// so that short columns such as IDs stay narrow.
func (t *Table) expandColumnsToFit(extraWidth int, maxWidths map[int]int) {
	natural := append([]int(nil), t.columnWidths...)
	for ; extraWidth > 0; extraWidth-- {
		// Find the column that has grown the least relative to its content
		idx, least := -1, 0.0
		for i, w := range t.columnWidths {
			if limit, exists := maxWidths[i]; exists && w >= limit {
				continue
			}
			if growth := float64(w+1) / float64(max(natural[i], 1)); idx < 0 || growth < least {
				idx, least = i, growth
			}
		}
		if idx < 0 {
			return
		}
		t.columnWidths[idx]++
	}
}

// Render draws the table and returns it as a string. When stdout is not a
// terminal the output contains no ANSI codes, and it is only limited in width
// if SetConsoleWidth was called.
func (t *Table) Render() string {
	v := t.view()
	if len(v.Headers) == 0 {
		return ""
	}
	v.fitColumnWidths()
	return v.draw()
}

// RenderPlain renders the table as plain text at most width characters wide, or
// without a limit if width is 0. Unlike Render, it gives the same result whether
// or not stdout is a terminal, so use it for files, CI logs and other reports.
//
// The width replaces any set with SetConsoleWidth. The table only expands to the
// full width if SetFillWidth(true) was called. Columns of a synced group line up
// if all its tables are rendered with the same width.
func (t *Table) RenderPlain(width int) string {
	p := t.plain(width)
	if t.group != nil && t.group.columnWidths != nil {
		// The synced widths may depend on the terminal, so compute plain ones
		group := NewGroup()
		for _, table := range t.group.tables {
			group.Add(table.plain(width))
		}
		group.SyncColumnWidths()
		p.group = group
	}
	return p.Render()
}

// plain returns a copy of the table without any settings derived from stdout.
func (t *Table) plain(width int) *Table {
	p := *t
	p.supportANSI = false
	p.consoleWidth = width
	p.consoleWidthSet = width > 0
	p.fillWidth = t.fillWidth && t.fillWidthSet
	return &p
}

func (t *Table) draw() string {
	var sb strings.Builder
	sb.WriteString(t.renderTopBorder())

	headerLines := make([][]string, len(t.Headers))
	for i, h := range t.Headers {
		headerLines[i] = wrapCell(h, t.columnWidths[i])
		for li, line := range headerLines[i] {
			headerLines[i][li] = t.getHighlightedText(line, i)
		}
	}
	t.writeRow(&sb, headerLines)
	sb.WriteString(t.renderMiddleBorder())

	for ri, row := range t.Rows {
		rowLines := make([][]string, len(row))
		for ci, cell := range row {
			rowLines[ci] = wrapCell(cell, t.columnWidths[ci])
		}
		t.writeRow(&sb, rowLines)

		isLast := ri == len(t.Rows)-1
		hasDescription := len(t.Descriptions[ri]) > 0
		if hasDescription {
			t.writeDescriptions(&sb, ri)
		}
		switch {
		case hasDescription && isLast:
			sb.WriteString(t.renderDescBottomBorder())
		case hasDescription:
			sb.WriteString(t.renderDescToDataBorder())
		case !isLast && (t.rowSeparators || len(t.Descriptions[ri+1]) > 0):
			sb.WriteString(t.renderMiddleBorder())
		}
	}

	if len(t.Descriptions[len(t.Rows)-1]) == 0 {
		sb.WriteString(t.renderBottomBorder())
	}
	return sb.String()
}

// writeRow draws one table row from the wrapped lines of each of its cells.
func (t *Table) writeRow(sb *strings.Builder, cells [][]string) {
	height := 0
	for _, lines := range cells {
		height = max(height, len(lines))
	}
	for line := 0; line < height; line++ {
		sb.WriteString(t.getStyledChar(VLine))
		for ci, lines := range cells {
			text := ""
			if line < len(lines) {
				text = lines[line]
			}
			sb.WriteString(t.formatCellContent(text, ci))
			sb.WriteString(t.getStyledChar(VLine))
		}
		sb.WriteString("\n")
	}
}

// writeDescriptions draws the description blocks below a row.
func (t *Table) writeDescriptions(sb *strings.Builder, row int) {
	width := descriptionWidth(t.columnWidths)
	gutter := ""
	if len(t.columnWidths) > 1 {
		gutter = t.getStyledChar(VLine) + t.formatCellContent("", 0)
	}
	writeLines := func(lines []string) {
		for _, line := range lines {
			pad := max(width-1-displayWidth(line), 0)
			sb.WriteString(gutter + t.getStyledChar(VLine) + " " + line)
			sb.WriteString(strings.Repeat(" ", pad) + t.getStyledChar(VLine) + "\n")
		}
	}

	for di, desc := range t.Descriptions[row] {
		sb.WriteString(gutter + t.getStyledChar(LeftT))
		if di == 0 && len(t.columnWidths) > 1 {
			// Close off the columns of the data row above
			for i := 1; i < len(t.columnWidths); i++ {
				if i > 1 {
					sb.WriteString(t.getStyledChar(BottomT))
				}
				sb.WriteString(t.getStyledHLine(t.columnWidths[i] + 2))
			}
		} else {
			sb.WriteString(t.getStyledHLine(width))
		}
		sb.WriteString(t.getStyledChar(RightT) + "\n")

		if title := t.descriptionTitle(row, di); title != "" {
			writeLines(wrapText(title, width-2))
		}
		for _, line := range t.descriptionLines(desc) {
			writeLines(wrapIndented(line, width-2))
		}
	}
}

// SyncColumnWidths ensures all tables in the group have consistent column widths.
// Call it after all rows and descriptions have been added.
func (g *TableGroup) SyncColumnWidths() {
	g.columnWidths = nil
	g.maxWidths = make(map[int]int)
	for _, table := range g.tables {
		v := table.view()
		for i, limit := range v.maxWidths {
			if current, exists := g.maxWidths[i]; !exists || limit < current {
				g.maxWidths[i] = limit
			}
		}
		for i, width := range v.columnWidths {
			if i == len(g.columnWidths) {
				g.columnWidths = append(g.columnWidths, 0)
			}
			g.columnWidths[i] = max(g.columnWidths[i], width)
		}
	}
}

// renderDescToDataBorder draws the border after a description before the next data row,
// using ANSI-aware dimmed characters.
func (t *Table) renderDescToDataBorder() string {
	if len(t.columnWidths) == 1 {
		return t.renderMiddleBorder()
	}
	var sb strings.Builder
	sb.WriteString(t.getStyledChar(LeftT))
	sb.WriteString(t.getStyledHLine(t.columnWidths[0] + 2))
	sb.WriteString(t.getStyledChar(Cross))
	for i := 1; i < len(t.columnWidths); i++ {
		sb.WriteString(t.getStyledHLine(t.columnWidths[i] + 2))
		if i < len(t.columnWidths)-1 {
			sb.WriteString(t.getStyledChar(TopT))
		}
	}
	sb.WriteString(t.getStyledChar(RightT) + "\n")
	return sb.String()
}

// renderDescBottomBorder draws the bottom border when the last row has a description.
func (t *Table) renderDescBottomBorder() string {
	if len(t.columnWidths) == 1 {
		return t.renderBottomBorder()
	}
	return t.getStyledChar(BottomLeft) + t.getStyledHLine(t.columnWidths[0]+2) +
		t.getStyledChar(BottomT) + t.getStyledHLine(descriptionWidth(t.columnWidths)) +
		t.getStyledChar(BottomRight) + "\n"
}
