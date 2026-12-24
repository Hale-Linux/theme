package ink

import (
	"encoding/json"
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

// Six colours that cannot be told apart are useless.
func TestColoursDiffer(t *testing.T) {
	all, _ := inks(t)
	for _, i := range all {
		colours := []tokens.Color{i.Red, i.Green, i.Yellow, i.Blue, i.Magenta, i.Cyan}
		for a, p := range colours {
			for _, q := range colours[a+1:] {
				d := func(x, y uint8) int { return (int(x) - int(y)) * (int(x) - int(y)) }
				if got := d(p.R, q.R) + d(p.G, q.G) + d(p.B, q.B); got < 24*24 {
					t.Errorf("%s: %s and %s are too close", i.Mood, p.Hex(), q.Hex())
				}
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
