package ink

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

func inks(t *testing.T) ([]Inks, []scheme.Scheme) {
	t.Helper()
	k, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	return Both(k), scheme.Both(k)
}

// Text of every colour must be readable on the paper of the terminal.
func TestTerminalIsReadable(t *testing.T) {
	all, _ := inks(t)
	for _, i := range all {
		normal, bright := i.table()
		for n := range 8 {
			if n > 0 || !i.dark { // black on a dark window is a background, not a text
				if got := tokens.Contrast(normal[n], i.Paper); got < scheme.TextContrast {
					t.Errorf("%s: %s has contrast %.2f", i.Mood, ansi[n], got)
				}
			}
			if got := tokens.Contrast(bright[n], i.Paper); got < scheme.TextContrast {
				t.Errorf("%s: bright %s has contrast %.2f", i.Mood, ansi[n], got)
			}
		}
		if got := tokens.Contrast(i.Text, i.wash(i.Accent, 0.3)); got < scheme.TextContrast {
			t.Errorf("%s: selected text has contrast %.2f", i.Mood, got)
		}
	}
}

// Six colours that cannot be told apart are useless.
func TestColoursDiffer(t *testing.T) {
	all, _ := inks(t)
	for _, i := range all {
		normal, _ := i.table()
		for a := 1; a < 7; a++ {
			for b := a + 1; b < 7; b++ {
				d := func(x, y uint8) int { return (int(x) - int(y)) * (int(x) - int(y)) }
				p, q := normal[a], normal[b]
				if got := d(p.R, q.R) + d(p.G, q.G) + d(p.B, q.B); got < 24*24 {
					t.Errorf("%s: %s %s and %s %s are too close", i.Mood, ansi[a], p.Hex(), ansi[b], q.Hex())
				}
			}
		}
	}
}

func TestTerminalFile(t *testing.T) {
	all, _ := inks(t)
	entry := regexp.MustCompile(`^[a-z_]+ = "(#[0-9a-f]{6}|CellForeground)"$`)
	for _, i := range all {
		seen := map[string]bool{}
		for line := range strings.Lines(string(i.Terminal())) {
			line = strings.TrimSpace(line)
			switch {
			case line == "" || line[0] == '#':
			case line[0] == '[':
				if seen[line] {
					t.Errorf("%s: %s twice", i.Mood, line)
				}
				seen[line] = true
			case !entry.MatchString(line):
				t.Errorf("%s: cannot read %q", i.Mood, line)
			}
		}
		for _, want := range []string{"[colors.primary]", "[colors.normal]", "[colors.bright]", "[colors.cursor]", "[colors.selection]"} {
			if !seen[want] {
				t.Errorf("%s: %s is missing", i.Mood, want)
			}
		}
	}
}

// The editor finds its theme by the paper and the selection of the colour scheme.
func TestEditorMatchesScheme(t *testing.T) {
	all, schemes := inks(t)
	for n, i := range all {
		data, err := i.Editor()
		if err != nil {
			t.Fatal(err)
		}
		var theme struct {
			Metadata struct{ Name string }
			Styles   map[string]style  `json:"text-styles"`
			Colors   map[string]string `json:"editor-colors"`
		}
		if err := json.Unmarshal(data, &theme); err != nil {
			t.Fatal(err)
		}
		if got, want := theme.Colors["BackgroundColor"], schemes[n].View.Background.Hex(); got != want {
			t.Errorf("%s: background %s, the scheme has %s", i.Mood, got, want)
		}
		if got, want := theme.Colors["TextSelection"], schemes[n].Selection.Background.Hex(); got != want {
			t.Errorf("%s: selection %s, the scheme has %s", i.Mood, got, want)
		}
		if theme.Metadata.Name != i.Name || len(theme.Styles) != 31 || len(theme.Colors) != 28 {
			t.Errorf("%s: name %q, %d styles, %d colours", i.Mood, theme.Metadata.Name, len(theme.Styles), len(theme.Colors))
		}
		for name, s := range theme.Styles {
			c, err := tokens.Parse(s.Text)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if got := tokens.Contrast(c, i.Paper); got < scheme.TextContrast {
				t.Errorf("%s: %s has contrast %.2f", i.Mood, name, got)
			}
		}
	}
}
