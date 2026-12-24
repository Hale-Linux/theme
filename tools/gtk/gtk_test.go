package gtk

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/theme/tools/tokens"
)

func load(t *testing.T) *tokens.Tokens {
	t.Helper()
	all, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestReadable(t *testing.T) {
	all := load(t)
	for name, m := range map[string]tokens.Mood{"night": all.Moods.Night, "day": all.Moods.Day} {
		for _, p := range Pairs(m) {
			if c := tokens.Contrast(p.Back, p.On); c < 4.5 {
				t.Errorf("%s: text on %s has a contrast of %.2f", name, p.Name, c)
			}
		}
		for what, c := range map[string]tokens.Color{"accent": m.AccentText, "red": m.Red, "green": m.Green, "orange": m.Orange} {
			if got := tokens.Contrast(c, m.Panel); got < 4.5 {
				t.Errorf("%s: %s text on a window has a contrast of %.2f", name, what, got)
			}
		}
	}
}

// Everything must stand inside one of the two conditions, see CSS.
func TestBothMoodsApart(t *testing.T) {
	css := string(CSS(load(t)))
	if !strings.HasPrefix(css, Mark+"\n") {
		t.Error("the mark is not the first line")
	}
	parts := strings.Split(css, "@media (prefers-color-scheme: ")
	if len(parts) != 3 || !strings.HasPrefix(parts[1], "dark)") || !strings.HasPrefix(parts[2], "light)") {
		t.Fatal("there have to be a dark and a light part")
	}
	parts[2], _, _ = strings.Cut(parts[2], "\n"+Import)
	if strings.Contains(parts[0], "{") || !strings.HasSuffix(css, "}\n\n"+Import+"\n") {
		t.Error("something stands outside of the two parts")
	}
	names := regexp.MustCompile(`(?m)^    (--[a-z-]+): (#[0-9a-f]{6}|rgba\([0-9., ]+\)|\d+px);$`)
	var sets [2]string
	for i, part := range parts[1:] {
		if strings.Count(part, "{") != strings.Count(part, "}") {
			t.Error("the braces do not match")
		}
		for _, m := range names.FindAllStringSubmatch(part, -1) {
			sets[i] += m[1] + " "
		}
		if lines := strings.Count(part, "--"); lines != strings.Count(sets[i], "--") {
			t.Errorf("part %d has a line that is not a colour or a size", i)
		}
	}
	if sets[0] != sets[1] || sets[0] == "" {
		t.Error("the moods do not set the same names")
	}
}
