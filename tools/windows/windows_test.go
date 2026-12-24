package windows

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestSizesFitTheScreen(t *testing.T) {
	for _, p := range Programs {
		widths, heights := map[string]int{}, map[string]int{}
		lines := bufio.NewScanner(bytes.NewReader(p.Sizes()))
		group := ""
		for lines.Scan() {
			line := lines.Text()
			if strings.HasPrefix(line, "[") {
				group = line
			}
			screen, rest, ok := strings.Cut(line, ": ")
			if !ok {
				continue
			}
			var n int
			switch {
			case scan(rest, "Width=%d", &n):
				widths[screen] = n
			case scan(rest, "Height=%d", &n):
				heights[screen] = n
			default:
				t.Errorf("%s: %q is not a size", p.File, line)
			}
			var w, h int
			if _, err := fmt.Sscanf(screen, "%dx%d screen", &w, &h); err != nil {
				continue // several screens
			}
			if widths[screen] > w*3/4 || heights[screen] > h*4/5 {
				t.Errorf("%s: %q leaves no room on a screen of %dx%d", p.File, rest, w, h)
			}
		}
		if group != "["+p.Group+"]" {
			t.Errorf("%s: the group is %q", p.File, group)
		}
		if len(widths) < 30 || len(widths) != len(heights) {
			t.Errorf("%s: %d widths and %d heights", p.File, len(widths), len(heights))
		}
		// The two screens that everything is looked at on, and 2560x1440 with a scale of 1.5.
		for _, screen := range []string{"1366x768 screen", "1920x1080 screen", "1707x960 screen", "2 screens"} {
			if widths[screen] < 800 || heights[screen] < 560 {
				t.Errorf("%s: %dx%d for %s", p.File, widths[screen], heights[screen], screen)
			}
		}
	}
}

func TestSizesJoinTheLastGroup(t *testing.T) {
	p := Programs[0]
	for file, groups := range map[string]int{
		"":                                       1,
		"# a note\n[" + p.Group + "]\nState=A\n": 1,
		"\n[" + p.Group + "]\nState=A\n[Other]\nB=1\n": 2,
	} {
		got := string(p.AddTo([]byte(file)))
		if !strings.HasPrefix(got, file) || strings.Count(got, "["+p.Group+"]\n") != groups {
			t.Errorf("%q became %.120q", file, got)
		}
	}
}

func scan(s, format string, n *int) bool {
	_, err := fmt.Sscanf(s, format, n)
	return err == nil
}
