package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// writeSetting writes into kdeglobals with KDE's own program, which also tells the window manager. An empty value
// takes the setting away.
var writeSetting = func(key, value string) error {
	args := []string{"--notify", "--file", "kdeglobals", "--group", "WM", "--key", key}
	if value == "" {
		args = append(args, "--delete", "x")
	} else {
		args = append(args, value)
	}
	out, err := exec.Command("kwriteconfig6", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("kwriteconfig6: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

var frameKeys = [2]string{"frame", "inactiveFrame"}

// frame gives the line around windows its colour. It stands in the colour scheme, but KDE does not bring it from there
// to where the window manager looks. A design with a coloured line has the file "frame", a line for each mood:
//
//	gece 255,126,147 90,60,80
//
// What was written is noted, so that only this is taken away again.
func frame(d desk, s settings) error {
	mood := "gece"
	if s.light() {
		mood = "gunduz"
	}
	want := [2]string{}
	raw, _ := os.ReadFile(d.own("frame"))
	for line := range strings.Lines(string(raw)) {
		if f := strings.Fields(line); len(f) == 3 && f[0] == mood && s.hale() {
			want = [2]string{f[1], f[2]}
		}
	}
	note := filepath.Join(d.home, ".local/state/hale/frame")
	was, err := os.ReadFile(note)
	ours := strings.Fields(string(was))
	if want[0] == "" && err != nil {
		return nil
	}
	have := frameNow(filepath.Join(d.config, "kdeglobals"))
	for i, key := range frameKeys {
		mine := i < len(ours) && ours[i] == have[i]
		if have[i] == want[i] || have[i] != "" && !mine {
			continue // it is right already, or somebody else has chosen it
		}
		if err := writeSetting(key, want[i]); err != nil {
			return err
		}
	}
	if want[0] == "" {
		return os.Remove(note)
	}
	return replace(note, []byte(want[0]+" "+want[1]+"\n"))
}

// frameNow reads the two colours from the settings of the person.
func frameNow(path string) (out [2]string) {
	raw, _ := os.ReadFile(path)
	group := ""
	for line := range strings.Lines(string(raw)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			group = line
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		for i, k := range frameKeys {
			if group == "[WM]" && key == k {
				out[i] = value
			}
		}
	}
	return out
}
