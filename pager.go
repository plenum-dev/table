package table

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"golang.org/x/term"
)

const lessPrompt = "?e(END) .Enter = next line, Space = next page, q = quit"

// Print renders the table to stdout. In a terminal, a table taller than the
// screen is shown one page at a time; see Page.
func (t *Table) Print() error {
	return Page(t.Render())
}

// Page writes text to stdout, one screen at a time if it is taller than the
// terminal. Use it to show several tables as one document.
//
// Paging uses $PAGER, or less if that is unset, or a built-in pager if neither
// works. Text is written directly, without waiting for any input, if it fits on
// the screen or if stdin or stdout is not a terminal.
func Page(text string) error {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	height, interactive := screenHeight()
	// One line is left over for the shell prompt
	if !interactive || strings.Count(text, "\n") < height {
		_, err := io.WriteString(os.Stdout, text)
		return err
	}
	if runPager(text) {
		return nil
	}
	return pageLines(os.Stdin, os.Stdout, text, height-1)
}

// screenHeight returns the terminal height, and whether a user is there to page.
func screenHeight() (int, bool) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || os.Getenv("TERM") == "dumb" {
		return 0, false
	}
	_, height, err := term.GetSize(int(os.Stdout.Fd()))
	return height, err == nil && height > 1
}

// runPager shows text in an external pager and reports whether that worked.
func runPager(text string) bool {
	cmd := exec.Command("less", "-FRX", "-P"+lessPrompt)
	if pager := os.Getenv("PAGER"); pager != "" {
		cmd = exec.Command("sh", "-c", pager)
		if os.Getenv("LESS") == "" {
			cmd.Env = append(os.Environ(), "LESS=FRX") // Keep colors if it is less
		}
	}
	cmd.Stdin = strings.NewReader(text)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Ctrl-C belongs to the pager. Dying here would leave it without a parent
	// and the terminal in a bad state.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)

	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode() < 0 // Killed by a signal, so it did start
	}
	return err == nil
}

// pageLines is the built-in pager. It shows pageSize lines at a time and waits
// for Enter, stopping early on q or at the end of the input.
func pageLines(in io.Reader, out io.Writer, text string, pageSize int) error {
	lines := strings.SplitAfter(strings.TrimSuffix(text, "\n"), "\n")
	for {
		n := min(max(pageSize, 1), len(lines))
		if _, err := io.WriteString(out, strings.Join(lines[:n], "")); err != nil {
			return err
		}
		lines = lines[n:]
		if len(lines) == 0 {
			_, err := fmt.Fprintln(out)
			return err
		}
		fmt.Fprint(out, "-- Enter = next page, q = quit --")
		answer, err := readLine(in)
		if err != nil {
			fmt.Fprintln(out)
			return nil
		}
		fmt.Fprint(out, "\x1b[1A\x1b[2K\r") // Erase the prompt
		if strings.EqualFold(strings.TrimSpace(answer), "q") {
			return nil
		}
	}
}

// readLine reads byte by byte so that it never consumes input past the newline.
func readLine(in io.Reader) (string, error) {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := in.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				return string(line), nil
			}
			line = append(line, buf[0])
		}
		if err != nil {
			return "", err
		}
	}
}
