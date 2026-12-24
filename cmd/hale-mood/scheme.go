package main

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// The answer to "dark or light" for programs of GNOME that do not ask KDE's portal.
var scheme = []string{"org.gnome.desktop.interface", "color-scheme"}

// follow sets that answer. KDE does it too, but its service reads the colours while the new ones are still being
// written, and then notes the mood that was there before. So the right one is set after that, and only when the present
// one is wrong. hale-mood.path also looks at the place where these settings lie: when KDE is later than hale-mood, it
// runs once more. KDE does not listen to this setting, so the two never answer each other.
func follow(s settings, gsettings func(...string) (string, error)) error {
	if s.background == nil {
		return nil // nobody knows
	}
	now, err := gsettings(append([]string{"get"}, scheme...)...)
	if err != nil { // a system without programs of GNOME
		return nil
	}
	want := "prefer-dark"
	if s.light() {
		want = "prefer-light"
	}
	if strings.Trim(strings.TrimSpace(now), "'") == want {
		return nil
	}
	_, err = gsettings(slices.Concat([]string{"set"}, scheme, []string{want})...)
	return err
}

func gsettings(args ...string) (string, error) {
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	out, err := exec.CommandContext(ctx, "gsettings", args...).Output()
	return string(out), err
}

// same tells whether two readings found the same.
func (s settings) same(t settings) bool {
	if s.background == nil || t.background == nil {
		return s.scheme == t.scheme && s.background == t.background
	}
	return s.scheme == t.scheme && *s.background == *t.background
}
