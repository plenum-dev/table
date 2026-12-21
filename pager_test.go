package table

import (
	"io"
	"strings"
	"testing"
)

func TestBuiltInPager(t *testing.T) {
	const text = "1\n2\n3\n4\n5\n"
	for _, tc := range []struct {
		name, input, want, rest string
	}{
		{"enter shows everything", "\n\nnext", "12345", "next"},
		{"q stops", "q\nnext", "12", "next"},
		{"end of input stops", "", "12", ""},
	} {
		in := strings.NewReader(tc.input)
		var out strings.Builder
		if err := pageLines(in, &out, text, 2); err != nil {
			t.Fatal(err)
		}
		shown := strings.ReplaceAll(stripANSI(out.String()), "-- Enter = next page, q = quit --", "")
		shown = strings.NewReplacer("\n", "", "\r", "").Replace(shown)
		if shown != tc.want {
			t.Errorf("%s: showed %q, want %q", tc.name, shown, tc.want)
		}
		if rest, _ := io.ReadAll(in); string(rest) != tc.rest {
			t.Errorf("%s: left %q unread, want %q", tc.name, rest, tc.rest)
		}
	}
}
