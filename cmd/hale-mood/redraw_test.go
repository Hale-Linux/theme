package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRedraw(t *testing.T) {
	d, dir := at(t.TempDir()), t.TempDir()
	played, fails := 0, error(nil)
	play := func(script string) error {
		played++
		if raw, err := os.ReadFile(script); err != nil || len(raw) == 0 {
			t.Error("KWin finds no script", err)
		}
		return fails
	}
	step := func(name, colours string, want int, bad bool) {
		t.Helper()
		played = 0
		put(t, filepath.Join(d.config, "kdeglobals"), colours)
		if err := redraw(d, read(d.settings), dir, play); (err != nil) != bad {
			t.Error(name, err)
		}
		if played != want {
			t.Errorf("%s: %d times instead of %d", name, played, want)
		}
		if _, err := os.Stat(filepath.Join(dir, "hale-mood.js")); !os.IsNotExist(err) {
			t.Error(name, "the script stays behind")
		}
	}
	step("the first time", night, 1, false)
	step("nothing new", night, 0, false)
	step("day", day, 1, false)
	fails = errors.New("no")
	step("KWin refuses", night, 1, true)
	fails = nil
	step("so it is tried again", night, 1, false)
	// the same colours with another line around windows
	put(t, filepath.Join(d.config, "kwinrulesrc"), "[General]\nrules=hale-line\n\n[hale-line]\ndecocolor=hale-line/gece-1\n")
	step("another line", night, 1, false)
	if err := redraw(d, read(d.settings), "", play); err != nil || played != 1 {
		t.Error("without a session there is nothing to do", err, played)
	}
}
