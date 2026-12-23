package scheme

import (
	"bufio"
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/theme/tools/tokens"
)

func schemes(t *testing.T) []Scheme {
	t.Helper()
	k, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	return Both(k)
}

// Every ink must be readable on every paper of its set, and every mark visible.
func TestContrast(t *testing.T) {
	for _, s := range schemes(t) {
		for _, g := range s.Sets() {
			papers := map[string]tokens.Color{"normal": g.Set.Background, "alternate": g.Set.Alternate}
			for paper, back := range papers {
				inks := map[string]tokens.Color{
					"text": g.Set.Text, "inactive": g.Set.Inactive, "active": g.Set.Active, "link": g.Set.Link,
					"visited": g.Set.Visited, "bad": g.Set.Bad, "notice": g.Set.Notice, "good": g.Set.Good,
				}
				for ink, c := range inks {
					want := TextContrast
					if paper == "alternate" && ink != "text" {
						want = MarkContrast // hovered buttons and striped rows, only for a moment or in passing
					}
					if got := tokens.Contrast(c, back); got < want {
						t.Errorf("%s %s: %s on %s background has contrast %.2f, needs %.1f", s.ID, g.Name, ink, paper, got, want)
					}
				}
			}
			if got := tokens.Contrast(g.Set.Focus, g.Set.Background); got < MarkContrast {
				t.Errorf("%s %s: focus line has contrast %.2f", s.ID, g.Name, got)
			}
		}
	}
}

// The selection colour also fills progress bars and sliders, so it must stand out from the window.
func TestSelectionIsVisible(t *testing.T) {
	for _, s := range schemes(t) {
		for name, back := range map[string]tokens.Color{"window": s.Window.Background, "view": s.View.Background} {
			if got := tokens.Contrast(s.Selection.Background, back); got < 2.4 {
				t.Errorf("%s: selection on %s has contrast %.2f", s.ID, name, got)
			}
		}
	}
}

func TestInactiveTitleDiffers(t *testing.T) {
	for _, s := range schemes(t) {
		a := tokens.Contrast(s.Header.Text, s.Header.Background)
		i := tokens.Contrast(s.HeaderInactive.Text, s.HeaderInactive.Background)
		if a < 1.5*i {
			t.Errorf("%s: active title %.1f, inactive title %.1f: too close", s.ID, a, i)
		}
	}
}

var (
	group = regexp.MustCompile(`^(\[[A-Za-z: ]+\])+$`)
	entry = regexp.MustCompile(`^[A-Za-z]+(\[[a-z]+\])?=.+$`)
	color = regexp.MustCompile(`^\d{1,3},\d{1,3},\d{1,3}$`)
)

// The file must parse as KConfig and hold everything KColorScheme and KWin read.
func TestFile(t *testing.T) {
	for _, s := range schemes(t) {
		seen := map[string]bool{}
		current := ""
		sc := bufio.NewScanner(bytes.NewReader(s.File()))
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "" || strings.HasPrefix(line, "#"):
			case group.MatchString(line):
				if seen[line] {
					t.Errorf("%s: group %s twice", s.ID, line)
				}
				current = line
				seen[line] = true
			case entry.MatchString(line):
				key, value, _ := strings.Cut(line, "=")
				if seen[current+key] {
					t.Errorf("%s: %s in %s twice", s.ID, key, current)
				}
				seen[current+key] = true
				if strings.HasPrefix(current, "[Colors:") && !color.MatchString(value) {
					t.Errorf("%s: %s=%s is not a colour", s.ID, key, value)
				}
			default:
				t.Errorf("%s: cannot read %q", s.ID, line)
			}
		}
		for _, g := range []string{"Button", "Complementary", "Header", "Header][Inactive", "Selection", "Tooltip", "View", "Window"} {
			for _, k := range []string{"BackgroundNormal", "BackgroundAlternate", "DecorationFocus", "DecorationHover",
				"ForegroundNormal", "ForegroundInactive", "ForegroundActive", "ForegroundLink", "ForegroundVisited",
				"ForegroundNegative", "ForegroundNeutral", "ForegroundPositive"} {
				if !seen["[Colors:"+g+"]"+k] {
					t.Errorf("%s: %s of %s is missing", s.ID, k, g)
				}
			}
		}
		for _, k := range []string{"[General]ColorScheme", "[General]Name", "[KDE]contrast", "[KDE]frameContrast",
			"[WM]activeBackground", "[WM]inactiveForeground", "[ColorEffects:Disabled]ContrastEffect", "[ColorEffects:Inactive]Enable"} {
			if !seen[k] {
				t.Errorf("%s: %s is missing", s.ID, k)
			}
		}
	}
}
