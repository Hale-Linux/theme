package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// instructions lets KDE carry out what a new version wants to change in the settings of a person. Plasma and the programs
// bring files for that, /usr/share/kconf_update/*.upd, with an Id for each change. KDE looks through them at every login,
// but only through those with a new date, and in an installed Hale everything below /usr is from 1970: it would never
// carry out anything. A file that it is given by name it reads all the same.
//
// KDE's notes name for each file what has been done. Up to 0.2.2 they stayed empty, so what these versions had goes into
// them first: carried out now, it could take back what a person has set since. Without any notes somebody is new here, or
// has lost them. Then nothing counts as new.
func instructions(d desk, dir string, kde func(files ...string) error) error {
	path := filepath.Join(d.config, "kconf_updaterc")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	start, _ := first.ReadFile("first/kconf_updaterc")
	notes, old := entries(data), entries(start)
	known, all := map[string][]string{}, map[string][]string{}
	var changed []string
	files, _ := filepath.Glob(filepath.Join(dir, "*.upd"))
	for _, file := range files {
		at := [2]string{filepath.Base(file), "done"}
		done := cmp.Or(notes[at], old[at])
		ids := []string{done}
		text, _ := os.ReadFile(file)
		for line := range strings.Lines(string(text)) {
			if id, ok := strings.CutPrefix(strings.TrimSpace(line), "Id="); ok {
				ids = append(ids, inNotes.Replace(strings.TrimSpace(id)))
			}
		}
		known[at[0]], all[at[0]] = []string{done}, ids
		if add(done, ids) != done {
			changed = append(changed, file)
		}
	}
	if notes[mark] == "" {
		return note(path, all)
	}
	if err := note(path, known); err != nil || len(changed) == 0 {
		return err
	}
	if err := kde(changed...); err != nil {
		return err
	}
	return note(path, all) // KDE leaves out what hangs, and would try it at every login
}

// mark is what KDE writes into its notes at the first login.
var mark = [2]string{"", "updateInfoAdded"}

// inNotes writes an Id as KDE does in its notes. What is not found again there would be carried out at every login.
var inNotes = strings.NewReplacer(`\`, `\\\\`, `,`, `\\,`)

// add returns a list of KDE's notes with the Ids that it does not have yet.
func add(done string, ids []string) string {
	for _, id := range ids {
		if id != "" && !strings.Contains(","+done+",", ","+id+",") {
			done = strings.TrimPrefix(done+","+id, ",")
		}
	}
	return done
}

// note adds to KDE's notes what has been done of each file. For KDE a group that stands there twice is one.
func note(path string, done map[string][]string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	notes := entries(data)
	if notes[mark] == "" {
		data = append([]byte(mark[1]+"=true\n"), data...)
	}
	for _, file := range slices.Sorted(maps.Keys(done)) {
		had := notes[[2]string{file, "done"}]
		if now := add(had, done[file]); now != had {
			data = fmt.Appendf(data, "\n[%s]\ndone=%s\n", file, now)
		}
	}
	return replace(path, data)
}

// kconfUpdate gives files to KDE's own program. Some instructions ask the window manager about shortcuts, and systemd
// takes it for ready before it answers. It has read its settings by then, so it is told afterwards.
func kconfUpdate(files ...string) error {
	fmt.Println("new instructions of KDE:", strings.Join(files, " "))
	for _, command := range [][]string{
		{"gdbus", "wait", "--session", "--timeout=60", "org.kde.KWin"},
		append([]string{"/usr/libexec/kf6/kconf_update"}, files...),
	} {
		run := exec.Command(command[0], command[1:]...)
		run.Stderr = os.Stderr
		if err := run.Run(); err != nil {
			return fmt.Errorf("%s: %w", command[0], err)
		}
	}
	tellKWin()
	return nil
}
