package main

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestSchemeFollowsTheColours(t *testing.T) {
	light, dark := settings{background: &[3]int{250, 247, 242}}, settings{background: &[3]int{37, 40, 45}}
	for _, c := range []struct {
		name string
		s    settings
		now  string
		want string // what is set, empty for nothing
	}{
		{"KDE noted the night before", light, "'prefer-dark'\n", "prefer-light"},
		{"KDE noted the day before", dark, "'prefer-light'\n", "prefer-dark"},
		{"nobody has set it", dark, "'default'\n", "prefer-dark"},
		{"right by day", light, "'prefer-light'\n", ""},
		{"right by night", dark, "'prefer-dark'\n", ""},
		{"no colours", settings{}, "'prefer-dark'\n", ""},
	} {
		var set []string
		run := func(args ...string) (string, error) {
			if args[0] == "set" {
				set = append(set, strings.Join(args[1:], " "))
				c.now = "'" + args[len(args)-1] + "'\n"
			}
			return c.now, nil
		}
		// Twice: the change starts hale-mood again, and then there must be nothing left to do.
		for range 2 {
			if err := follow(c.s, run); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		}
		var want []string
		if c.want != "" {
			want = []string{"org.gnome.desktop.interface color-scheme " + c.want}
		}
		if !slices.Equal(set, want) {
			t.Errorf("%s: set %q", c.name, set)
		}
	}
	if err := follow(light, func(...string) (string, error) { return "", errors.New("no such schema") }); err != nil {
		t.Errorf("without GNOME there is nothing to do: %v", err)
	}
}

// Colours that change while hale-mood is at work are not missed: systemd does not start it once more for them.
func TestColoursThatChangeMeanwhile(t *testing.T) {
	d := at(t.TempDir())
	put(t, d.settings[0], night)
	var seen []bool
	err := settle(d, func(s settings) error {
		seen = append(seen, s.light())
		if len(seen) == 1 {
			put(t, d.settings[0], day)
		}
		return nil
	})
	if err != nil || !slices.Equal(seen, []bool{false, true}) {
		t.Errorf("%v %v", seen, err)
	}
	// Somebody who changes them all the time does not hold it for ever.
	rounds := 0
	_ = settle(d, func(settings) error {
		put(t, d.settings[0], []string{day, night}[rounds%2])
		rounds++
		return nil
	})
	if rounds > 5 {
		t.Errorf("%d rounds", rounds)
	}
}

func TestThePathLooksWhereTheAnswerLies(t *testing.T) {
	raw, err := os.ReadFile("../../defaults/systemd/hale-mood.path")
	if err != nil || !strings.Contains(string(raw), "PathChanged=%E/dconf/user\n") {
		t.Error("a late answer of KDE would stay wrong", err)
	}
}
