package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// version writes the instructions of a Hale: those of 0.2 to 0.2.2, and what this one has besides them.
func version(t *testing.T, more map[string][]string) string {
	t.Helper()
	dir := t.TempDir()
	start, err := first.ReadFile("first/kconf_updaterc")
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{}
	for at, list := range entries(start) {
		texts[at[0]] = list
	}
	for file, ids := range more {
		texts[file] = strings.Trim(texts[file]+","+strings.Join(ids, ","), ",")
	}
	for file, list := range texts {
		put(t, filepath.Join(dir, file), "# Id=comment\nVersion=6\n\nId="+strings.ReplaceAll(list, ",", "\nScript=x\n\n Id=")+"\nScript=x,python3\n")
	}
	return dir
}

// guest is a person who logs in, with a made-up kconf_update that does what the one of KConfig 6.33 does.
type guest struct {
	t     *testing.T
	desk  desk
	notes string
	did   []string
	fails error
}

// comes makes somebody new, or with notes somebody who was here before.
func comes(t *testing.T, notes ...string) *guest {
	p := &guest{t: t, desk: at(t.TempDir())}
	p.notes = filepath.Join(p.desk.config, "kconf_updaterc")
	for _, text := range notes {
		put(t, p.notes, text)
	}
	return p
}

// kde carries out what its notes do not have, and notes it, but not what hangs.
func (p *guest) kde(files ...string) error {
	if p.fails != nil {
		return p.fails
	}
	written := strings.NewReplacer(`\`, `\\\\`, `,`, `\\,`)
	for _, file := range files {
		text := get(p.t, p.notes)
		at := [2]string{filepath.Base(file), "done"}
		done := entries([]byte(text))[at]
		for line := range strings.Lines(get(p.t, file)) {
			id, ok := strings.CutPrefix(strings.TrimSpace(line), "Id=")
			if ok && (id == "" || !strings.Contains(","+done+",", ","+written.Replace(id)+",")) {
				p.did = append(p.did, id)
				if !strings.Contains(id, "hangs") {
					done = strings.Trim(done+","+written.Replace(id), ",")
				}
			}
		}
		put(p.t, p.notes, fmt.Sprintf("%s\n[%s]\ndone=%s\nmtime=0\n", text, at[0], done))
	}
	return nil
}

// login fails unless just these instructions are carried out.
func (p *guest) login(name, dir string, want ...string) {
	p.t.Helper()
	p.did = nil
	if err := instructions(p.desk, dir, p.kde); !errors.Is(err, p.fails) {
		p.t.Error(name, err)
	}
	if !slices.Equal(p.did, want) {
		p.t.Errorf("%s: carried out %q, want %q", name, p.did, want)
	}
}

// What KDE has written at the first login up to 0.2.2, and nothing after that.
const upTo022 = "updateInfoAdded=true\n"

func TestInstructions(t *testing.T) {
	now := version(t, nil)
	next := version(t, map[string][]string{"kwin.upd": {"kwin-6.9"}, "new.upd": {"one", "two"}})
	later := version(t, map[string][]string{"kwin.upd": {"kwin-6.9", "kwin-6.10"}, "new.upd": {"two"}})

	p := comes(t, upTo022)
	p.login("the same instructions as in 0.2.2", now)
	p.login("a new version", next, "kwin-6.9", "one", "two")
	p.login("the login after that", next)
	p.login("back again", now)
	p.login("and forth", next)
	p.login("a known file with something new", later, "kwin-6.10")

	comes(t, upTo022).login("a version was left out", later, "kwin-6.9", "kwin-6.10", "two")
	comes(t, upTo022+"\n[kwin.upd]\ndone=\n").login("a list that is empty", now)

	p = comes(t)
	p.login("somebody new", next)
	p.login("the second login", next)
	p.login("a version that is new to them", later, "kwin-6.10")

	for _, notes := range []string{"", "\x00\x00[kwin.upd", "[kwin.upd]\ndone=\n"} {
		p = comes(t, notes)
		p.login("broken notes", next)
		p.login("broken notes, a version later", later, "kwin-6.10")
	}

	p = comes(t, upTo022+"\n[kwin.upd]\nctime=1\ndone=kwin-6.0-reset-active-mouse-screen,kwin-6.5-showpaint-changes\nmtime=1\n")
	p.login("a home folder from another system", now,
		"kwin-6.0-delete-desktop-switching-shortcuts", "kwin-6.0-remove-breeze-tabbox-default", "kwin-6.1-remove-gridview-expose-shortcuts")
}

// KDE leaves no note about an instruction that hangs, and would try it at every login.
func TestInstructionThatHangs(t *testing.T) {
	next := version(t, map[string][]string{"kwin.upd": {"hangs", "kwin-6.9"}})
	p := comes(t, upTo022)
	p.login("the first time", next, "hangs", "kwin-6.9")
	p.login("the second time", next)
}

// KDE writes some characters of an Id into its notes in a way of its own, and never notes an empty one.
func TestInstructionsWithStrangeIds(t *testing.T) {
	next := version(t, map[string][]string{"empty.upd": {""}, "space.upd": {" e"}})
	strange := filepath.Join(next, "strange.upd")
	put(t, strange, "Version=6\nId=a,b\nId=c\\d\nId=hangs, too\n")
	p, q := comes(t, upTo022), comes(t)
	p.login("the first time", next, " e", "a,b", `c\d`, "hangs, too")
	p.login("the second time", next)
	q.login("somebody new", next)
	q.login("the second login", next)

	put(t, strange, get(t, strange)+"Id=a\n")
	p.login("one more in the same file", next, "a")
	q.login("one more in the same file, for somebody new", next, "a")
}

func TestInstructionsWithoutKDE(t *testing.T) {
	next := version(t, map[string][]string{"kwin.upd": {"kwin-6.9"}})
	p := comes(t, upTo022)
	p.fails = errors.New("there is no window manager")
	p.login("nothing can be carried out", next)
	p.fails = nil
	p.login("so it is tried again", next, "kwin-6.9")
}

// Where nothing can be noted, KDE would carry out everything that there ever was, at every login.
func TestInstructionsWithoutNotes(t *testing.T) {
	next := version(t, map[string][]string{"kwin.upd": {"kwin-6.9"}})
	p := comes(t)
	if err := os.MkdirAll(p.notes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := instructions(p.desk, next, p.kde); err == nil || p.did != nil {
		t.Errorf("notes that cannot be read: error %v, carried out %q", err, p.did)
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write everywhere")
	}
	p = comes(t, upTo022)
	if err := os.Chmod(p.desk.config, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(p.desk.config, 0o755)
	if err := instructions(p.desk, next, p.kde); err == nil || p.did != nil {
		t.Errorf("notes that cannot be written: error %v, carried out %q", err, p.did)
	}
}
