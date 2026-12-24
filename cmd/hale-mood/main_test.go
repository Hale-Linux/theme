package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hale-Linux/theme/tools/gtk"
)

const (
	night = "[General]\nColorScheme=HaleGece\n\n[Colors:Window]\nBackgroundNormal=37,40,45\n"
	day   = "[General]\nColorScheme=HaleGunduz\n\n[Colors:View]\nBackgroundNormal=1,1,1\n\n[Colors:Window][$i]\nBackgroundAlternate=1,1,1\nBackgroundNormal[$d]=#faf7f2\n"
	other = "[General]\nColorScheme=BreezeLight\n\n[Colors:Window]\nBackgroundNormal=239,240,241\n"
	css   = "/* mark */\n@media x {}\n@import 'colors.css';\n"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// at returns the places of a home whose system settings lie in the folder "system" beside it.
func at(home string) desk {
	d := find(home, func(name string) string {
		return map[string]string{"XDG_CONFIG_DIRS": filepath.Join(home, "system") + "::relative"}[name]
	})
	d.settings = d.settings[:3] // not those of the computer that runs the test
	return d
}

func TestTerminal(t *testing.T) {
	for _, c := range []struct{ name, own, look, shipped, want string }{
		{"nothing is known", "", "", "", "gece"},
		{"only the system", "", "", day, "gunduz"},
		{"the look is stronger than the system", "", day, night, "gunduz"},
		{"the person is strongest", night, day, day, "gece"},
		{"a file without colours is passed over", "[General]\nColorScheme=X\n", day, night, "gunduz"},
		{"a broken colour is passed over", "[Colors:Window]\nBackgroundNormal=red\n", day, night, "gunduz"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			for path, text := range map[string]string{
				".config/kdeglobals": c.own, ".config/kdedefaults/kdeglobals": c.look, "system/kdeglobals": c.shipped,
			} {
				if text != "" {
					put(t, filepath.Join(home, path), text)
				}
			}
			d := at(home)
			if err := terminal(d, read(d.settings)); err != nil {
				t.Fatal(err)
			}
			got := get(t, filepath.Join(home, ".local/state/hale/alacritty.toml"))
			if !strings.Contains(got, "\nimport = [\"/usr/share/hale/alacritty/"+c.want+".toml\"]\n") {
				t.Errorf("want %s, got:\n%s", c.want, got)
			}
		})
	}
}

func TestGTK(t *testing.T) {
	const own = "window { color: red }\n"
	for _, c := range []struct{ name, colours, before, want string }{
		{"new account", night, "", css},
		{"an older file of ours", day, "/* mark */\nold\n", css},
		{"a file of the person stays", night, own, own},
		{"a file made by KDE alone", night, "\n@import 'colors.css';", css},
		{"KDE cut the end of ours", night, strings.TrimSpace(css), strings.TrimSpace(css)},
		{"other colours, no file", other, "", ""},
		{"other colours take ours away", other, css, "/* mark */\n@import 'colors.css';\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, shared := t.TempDir(), t.TempDir()
			path := filepath.Join(home, ".config/gtk-4.0/gtk.css")
			put(t, filepath.Join(shared, "gtk-4.0/gtk.css"), css)
			put(t, filepath.Join(home, ".config/kdeglobals"), c.colours)
			if c.before != "" {
				put(t, path, c.before)
			}
			d := at(home)
			if err := gtk4(d, read(d.settings), shared); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); c.want == "" {
				if !os.IsNotExist(err) {
					t.Error("a file was written")
				}
			} else if got := get(t, path); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// The terminal reloads whenever the file is written, so nothing may happen without a change.
func TestWritesOnlyChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new/file")
	var before os.FileInfo
	for i, text := range []string{"a", "a", "b"} {
		if err := replace(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
		now, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if i > 0 && os.SameFile(before, now) != (i == 1) {
			t.Errorf("step %d: the file was written without a change, or not written with one", i)
		}
		before = now
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestFind(t *testing.T) {
	d := find("/home/x", func(string) string { return "" })
	s := d.settings
	if s[0] != "/home/x/.config/kdeglobals" || s[1] != "/home/x/.config/kdedefaults/kdeglobals" || s[len(s)-1] != "/etc/xdg/kdeglobals" {
		t.Errorf("unexpected order: %v", s)
	}
	if d = find("/home/x", func(string) string { return "/c" }); d.config != "/c" {
		t.Errorf("XDG_CONFIG_HOME is ignored: %v", d.config)
	}
}

func TestColour(t *testing.T) {
	for _, bad := range []string{"", "1,2", "1,2,300", "-1,2,3", "#12345", "#gggggg", "a,b,c"} {
		if _, err := colour(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if c, err := colour("250, 247,242,255"); err != nil || c != [3]int{250, 247, 242} {
		t.Errorf("got %v %v", c, err)
	}
}

// What hale-design made for a person goes before what Hale delivers.
func TestDesignOfAPerson(t *testing.T) {
	home, shared := t.TempDir(), t.TempDir()
	d := at(home)
	put(t, filepath.Join(shared, "gtk-4.0/gtk.css"), gtk.Mark+"\nhale\n")
	put(t, filepath.Join(home, ".config/kdeglobals"), day)
	put(t, d.own("gunduz.toml"), "")
	put(t, d.own("gtk.css"), gtk.Mark+"\nmine\n")
	s := read(d.settings)
	if err := errors.Join(terminal(d, s), gtk4(d, s, shared)); err != nil {
		t.Fatal(err)
	}
	want := "import = [\"/usr/share/hale/alacritty/gunduz.toml\", \"" + d.own("gunduz.toml") + "\"]"
	if got := get(t, filepath.Join(home, ".local/state/hale/alacritty.toml")); !strings.Contains(got, want) {
		t.Errorf("%s", got)
	}
	if got := get(t, filepath.Join(home, ".config/gtk-4.0/gtk.css")); got != gtk.Mark+"\nmine\n" {
		t.Errorf("%s", got)
	}
	// Taken back, everything is as delivered.
	for _, name := range []string{"gunduz.toml", "gtk.css"} {
		if err := os.Remove(d.own(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(terminal(d, s), gtk4(d, s, shared)); err != nil {
		t.Fatal(err)
	}
	if got := get(t, filepath.Join(home, ".local/state/hale/alacritty.toml")); strings.Contains(got, "look/") {
		t.Errorf("%s", got)
	}
	if got := get(t, filepath.Join(home, ".config/gtk-4.0/gtk.css")); got != gtk.Mark+"\nhale\n" {
		t.Errorf("%s", got)
	}
}

func TestWallpaperPage(t *testing.T) {
	d := at(t.TempDir())
	const kde, hale = "plasma-org.kde.plasma.desktop-appletsrc", "plasma-org.halelinux.desktop-appletsrc"
	for range 2 {
		if err := wallpapers(d); err != nil {
			t.Fatal(err)
		}
	}
	if to, err := os.Readlink(filepath.Join(d.config, kde)); err != nil || to != hale {
		t.Errorf("%s %v", to, err)
	}
	d = at(t.TempDir())
	put(t, filepath.Join(d.config, kde), "mine")
	if err := wallpapers(d); err != nil || get(t, filepath.Join(d.config, kde)) != "mine" {
		t.Error("a file of the person was touched", err)
	}
}

func TestTwoAtATimeWaitForEachOther(t *testing.T) {
	dir := t.TempDir()
	done := alone(dir)
	second := make(chan struct{})
	go func() {
		defer close(second)
		alone(dir)()
	}()
	select {
	case <-second:
		t.Fatal("it did not wait")
	case <-time.After(100 * time.Millisecond):
	}
	done()
	select {
	case <-second:
	case <-time.After(5 * time.Second):
		t.Fatal("it waits for ever")
	}
	alone("")() // no such folder, no waiting
}
