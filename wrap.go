package table

import (
	"strings"

	"github.com/rivo/uniseg"
)

const ansiReset = "\x1b[0m"

// displayWidth returns the number of terminal cells s occupies, ignoring ANSI
// sequences and counting wide characters (CJK, emoji) as two cells.
func displayWidth(s string) int {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] >= 0x7f {
			ascii = false
			break
		}
	}
	if ascii {
		return len(s)
	}
	return uniseg.StringWidth(stripANSI(s))
}

// normalizeText makes line endings and tabs safe to measure and draw.
func normalizeText(s string) string {
	if !strings.ContainsAny(s, "\r\t") {
		return s
	}
	return strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(s)
}

// atom is one user-perceived character plus the ANSI styling active on it.
type atom struct {
	text  string
	width int
	style string
}

func parseAtoms(s string) []atom {
	var atoms []atom
	style := ""
	addText := func(text string) {
		state := -1
		for text != "" {
			var cluster string
			var width int
			cluster, text, width, state = uniseg.FirstGraphemeClusterInString(text, state)
			atoms = append(atoms, atom{cluster, width, style})
		}
	}

	pos := 0
	for _, loc := range ansiRegexp.FindAllStringIndex(s, -1) {
		addText(s[pos:loc[0]])
		seq := s[loc[0]:loc[1]]
		pos = loc[1]
		switch {
		case !strings.HasSuffix(seq, "m"):
			// Cursor movement and the like has no place inside a table.
		case seq == ansiReset || seq == "\x1b[m":
			style = ""
		case strings.HasPrefix(seq, "\x1b[0;"):
			style = seq
		case !strings.HasSuffix(style, seq): // Skip immediate repeats
			style += seq
		}
	}
	addText(s[pos:])
	return atoms
}

// joinAtoms turns atoms back into a string. Styling is always closed at the
// end, so colors never bleed into borders or neighboring cells.
func joinAtoms(atoms []atom) string {
	var sb strings.Builder
	current := ""
	for _, a := range atoms {
		if a.style != current {
			if strings.HasPrefix(a.style, current) {
				sb.WriteString(a.style[len(current):])
			} else {
				sb.WriteString(ansiReset + a.style)
			}
			current = a.style
		}
		sb.WriteString(a.text)
	}
	if current != "" {
		sb.WriteString(ansiReset)
	}
	return sb.String()
}

// wrapCell wraps cell content. Lists whose comma-separated items all fit are
// broken only at commas, keeping multi-word items whole.
func wrapCell(s string, width int) []string {
	return wrap(s, width, true)
}

// wrapText wraps prose, preferring to break at spaces.
func wrapText(s string, width int) []string {
	return wrap(s, width, false)
}

// wrapIndented wraps one line of text, indenting continuation lines like the first.
func wrapIndented(s string, width int) []string {
	if displayWidth(s) <= width {
		return wrapText(s, width)
	}
	atoms := parseAtoms(s)
	indent := 0
	for indent < len(atoms) && atoms[indent].text == " " {
		indent++
	}
	atoms = atoms[indent:]
	indent = min(indent, max(width, 0)/2) // Leave room for the text
	lines := wrapLine(atoms, max(width-indent, 1), false)
	for i := range lines {
		lines[i] = strings.Repeat(" ", indent) + lines[i]
	}
	return lines
}

// wrap splits s into lines at most width cells wide. Existing newlines are kept.
// Every pass consumes at least one character, so it terminates for any width.
func wrap(s string, width int, keepItems bool) []string {
	width = max(width, 1)
	var lines []string
	atoms := parseAtoms(s)
	start := 0
	for i, a := range atoms {
		if a.text == "\n" {
			lines = append(lines, wrapLine(atoms[start:i], width, keepItems)...)
			start = i + 1
		}
	}
	return append(lines, wrapLine(atoms[start:], width, keepItems)...)
}

func wrapLine(atoms []atom, width int, keepItems bool) []string {
	byItem := keepItems && itemsFit(atoms, width)
	var lines []string
	for {
		// Find how many characters fit, always taking at least one.
		end, used := 0, 0
		for end < len(atoms) && (end == 0 || used+atoms[end].width <= width) {
			used += atoms[end].width
			end++
		}
		if end == len(atoms) {
			return append(lines, joinAtoms(atoms))
		}

		end = breakPoint(atoms, end, byItem)
		lines = append(lines, joinAtoms(trimRight(atoms[:end])))
		atoms = atoms[end:]
		for len(atoms) > 0 && atoms[0].text == " " {
			atoms = atoms[1:]
		}
		if len(atoms) == 0 {
			return lines
		}
	}
}

// breakPoint picks where to end a line that can hold at most end characters:
// at a space if possible, else after a comma or before a slash, else mid-word.
func breakPoint(atoms []atom, end int, byItem bool) int {
	space, comma, slash := 0, 0, 0
	seenText := false
	for i := 0; i <= end; i++ {
		switch text := atoms[i].text; {
		case text == " ":
			if seenText {
				space = i
			}
			continue
		case text == "," && i < end:
			comma = i + 1
		case text == "/" && seenText:
			slash = i
		}
		seenText = true
	}
	switch {
	case byItem && comma > 0:
		return comma
	case space > 0:
		return space
	case comma > 0 || slash > 0:
		return max(comma, slash)
	}
	return end
}

// itemsFit reports whether atoms is a comma-separated list in which every item,
// including its trailing comma, fits within width.
func itemsFit(atoms []atom, width int) bool {
	hasComma, item := false, 0
	for _, a := range atoms {
		if item == 0 && a.text == " " {
			continue
		}
		item += a.width
		if item > width {
			return false
		}
		if a.text == "," {
			hasComma, item = true, 0
		}
	}
	return hasComma
}

func trimRight(atoms []atom) []atom {
	for len(atoms) > 0 && atoms[len(atoms)-1].text == " " {
		atoms = atoms[:len(atoms)-1]
	}
	return atoms
}
