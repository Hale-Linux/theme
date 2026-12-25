package main

import (
	"embed"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// first has the values of the two looks as they were up to 0.2.1, which left no note of what it had brought, and KDE's
// instructions up to 0.2.2, see instructions.go.
//
//go:embed first
var first embed.FS

// place is where Plasma keeps a value that came with a look.
type place struct{ file, group, key string }

// looks takes what an update has changed about the looks of Hale to the person. Plasma copies the values of a look into
// the home folder when the look is put on, and from then on reads only the copy, so they would stay old for good.
//
// Somebody can have put on a part of a look only. So a value follows just where the copy still is what Hale had brought.
// A note beside the other files of hale-mood keeps what that was.
func looks(d desk, shared string, write func(place, string) error) error {
	worn, err := os.ReadFile(filepath.Join(d.config, "kdedefaults/package"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var errs []error
	for _, id := range []string{"org.halelinux.gece.desktop", "org.halelinux.gunduz.desktop"} {
		name := filepath.Join("plasma/look-and-feel", id, "contents/defaults")
		now, err := os.ReadFile(filepath.Join(d.data, name)) // the one of a design goes first, as in Plasma
		if err != nil {
			now, err = os.ReadFile(filepath.Join(shared, name))
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		note := filepath.Join(d.home, ".local/state/hale/look-values", id)
		if string(worn) == id {
			before, err := os.ReadFile(note)
			if err != nil {
				before, _ = first.ReadFile("first/" + id)
			}
			if err := d.follow(values(before), values(now), write); err != nil {
				errs = append(errs, err)
				continue // without a new note it is tried again at the next login
			}
		}
		errs = append(errs, replace(note, now))
	}
	return errors.Join(errs...)
}

// follow writes what differs between two versions of a look. No value, "", is one as well.
func (d desk) follow(before, now map[place]string, write func(place, string) error) error {
	all := maps.Clone(before)
	maps.Copy(all, now)
	var errs []error
	for at := range all {
		if before[at] != now[at] && d.copied(at) == before[at] {
			errs = append(errs, write(at, now[at]))
		}
	}
	return errors.Join(errs...)
}

// copied returns the value that Plasma has in its copy.
func (d desk) copied(at place) string {
	data, _ := os.ReadFile(filepath.Join(d.config, "kdedefaults", at.file))
	return entries(data)[[2]string{at.group, at.key}]
}

// values reads what a look brings: "[kwinrc][Windows]" is the group Windows of the file kwinrc.
func values(look []byte) map[place]string {
	out := map[place]string{}
	for name, value := range entries(look) {
		file, group, _ := strings.Cut(name[0], "][")
		if file == "kwinrc" && group == "WindowSwitcher" {
			group = "TabBox" // the name that KWin has for it
		}
		out[place{file, group, name[1]}] = value
	}
	return out
}

// entries reads the values of a settings file by group and key.
func entries(data []byte) map[[2]string]string {
	out := map[[2]string]string{}
	var group string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			group = strings.TrimSuffix(line[1:], "]")
		} else if key, value, ok := strings.Cut(line, "="); ok && line[0] != '#' {
			out[[2]string{group, strings.TrimSpace(key)}] = strings.TrimSpace(value)
		}
	}
	return out
}

// kwriteconfig leaves the writing to KDE's own program for it.
func (d desk) kwriteconfig(at place, value string) error {
	args := []string{"--file", filepath.Join(d.config, "kdedefaults", at.file)}
	for group := range strings.SplitSeq(at.group, "][") {
		args = append(args, "--group", group)
	}
	args = append(args, "--key", at.key)
	if value == "" {
		args = append(args, "--delete")
	} else {
		args = append(args, "--", value)
	}
	if out, err := exec.Command("kwriteconfig6", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w: %.300s", at.file, err, strings.TrimSpace(string(out)))
	}
	return nil
}
