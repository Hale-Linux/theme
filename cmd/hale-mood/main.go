// Command hale-mood hands the colours of the desktop to programs that do not follow Plasma by
// themselves: the terminal, which reloads as soon as one small file changes, and programs made with
// GTK 4, which read gtk.css when they start.
//
// systemd starts it at login and when KDE's colours change (hale-mood.path). It looks, writes what is
// different and ends; nothing stays in memory.
//
// "hale-mood looks" is for the moment before Plasma starts, see looks.go and applications.go, and "hale-mood instructions"
// for the one between the window manager and the rest of Plasma, see instructions.go.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Hale-Linux/theme/tools/gtk"
)

// shared is where Hale keeps its own data.
const shared = "/usr/share/hale"

func main() {
	word := strings.Join(os.Args[1:], " ")
	if word != "" && word != "looks" && word != "instructions" {
		fmt.Fprintln(os.Stderr, "usage: hale-mood [looks | instructions]")
		os.Exit(64)
	}
	home, err := os.UserHomeDir()
	d := find(home, os.Getenv)
	switch {
	case err != nil:
	case word == "looks":
		err = errors.Join(looks(d, filepath.Dir(shared), d.kwriteconfig), applications(d, "/usr/lib/os-release"))
	case word == "instructions":
		err = instructions(d, "/usr/share/kconf_update", kconfUpdate)
	default:
		session := os.Getenv("XDG_RUNTIME_DIR")
		defer alone(session)()
		err = settle(d, func(s settings) error {
			return errors.Join(terminal(d, s), gtk4(d, s, shared), wallpapers(d), frame(d, s), follow(s, gsettings),
				redraw(d, s, session, playInKWin))
		})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hale-mood:", err)
		os.Exit(1) // which lets go of the lock as well
	}
}

// settle does the work, and again when the colours have changed meanwhile: systemd does not start hale-mood once more for
// a change that falls into its work.
func settle(d desk, work func(settings) error) error {
	var err error
	for range 5 {
		s := read(d.settings)
		if err = work(s); s.same(read(d.settings)) {
			break
		}
	}
	return err
}

// alone waits until no other hale-mood is at work: its unit and hale-design start it at the same moment. Whoever comes
// second then sees everything done, and can rely on it.
func alone(dir string) (done func()) {
	nothing := func() {}
	if !filepath.IsAbs(dir) {
		return nothing
	}
	f, err := os.OpenFile(filepath.Join(dir, "hale-mood.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nothing
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		fmt.Fprintln(os.Stderr, "hale-mood:", err)
	}
	return func() { f.Close() }
}

// desk is where the settings of one person lie.
type desk struct {
	home, config string
	data, cache  string
	settings     []string // the files that can hold KDE's colours, the strongest first
}

func find(home string, env func(string) string) desk {
	d := desk{home: home, config: env("XDG_CONFIG_HOME")}
	if !filepath.IsAbs(d.config) {
		d.config = filepath.Join(home, ".config")
	}
	if d.data = env("XDG_DATA_HOME"); !filepath.IsAbs(d.data) {
		d.data = filepath.Join(home, ".local/share")
	}
	if d.cache = env("XDG_CACHE_HOME"); !filepath.IsAbs(d.cache) {
		d.cache = filepath.Join(home, ".cache")
	}
	// The second is where Plasma keeps what a look-and-feel brings along.
	dirs := []string{d.config, filepath.Join(d.config, "kdedefaults")}
	for dir := range strings.SplitSeq(env("XDG_CONFIG_DIRS"), ":") {
		if filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	for _, dir := range append(dirs, "/etc/hale/xdg", "/usr/share/hale/xdg", "/etc/xdg") {
		d.settings = append(d.settings, filepath.Join(dir, "kdeglobals"))
	}
	return d
}

// terminal writes the file that the settings of Alacritty import. They name this place, so it does not
// depend on XDG_STATE_HOME.
func terminal(d desk, s settings) error {
	mood := "gece"
	if s.light() {
		mood = "gunduz"
	}
	files := fmt.Sprintf("%q", shared+"/alacritty/"+mood+".toml")
	// The terminal of the design of a person comes last, so it wins. hale-design writes it.
	if own := d.own(mood + ".toml"); exists(own) {
		files += fmt.Sprintf(", %q", own)
	}
	return replace(filepath.Join(d.home, ".local/state/hale/alacritty.toml"), fmt.Appendf(nil,
		"# Day or night, written by hale-mood when the colours of the desktop change.\n[general]\nimport = [%s]\n", files))
}

// own is where hale-design puts what belongs to the design of the person.
func (d desk) own(name string) string { return filepath.Join(d.home, ".local/state/hale/look", name) }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// wallpapers helps the page "Wallpaper" of the system settings. It reads which wallpaper there is from the settings of
// KDE's own shell package, by name, but those of Hale have another name: the page stayed empty. Plasma does not use
// the file as long as the shell of Hale runs, so the name can point to the settings that are in use. A file that is
// there already belongs to the person.
func wallpapers(d desk) error {
	path := filepath.Join(d.config, "plasma-org.kde.plasma.desktop-appletsrc")
	if err := os.MkdirAll(d.config, 0o700); err != nil {
		return err
	}
	if err := os.Symlink("plasma-org.halelinux.desktop-appletsrc", path); err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}

// gtk4 gives programs made with GTK 4 the colours of Hale, both moods at once, and takes them away when
// the person has chosen other colours: then these programs keep their own.
func gtk4(d desk, s settings, shared string) error {
	ours, err := os.ReadFile(filepath.Join(shared, "gtk-4.0/gtk.css"))
	if err != nil {
		return err
	}
	// A design has its own colours in the same form, with the same first line.
	if own, err := os.ReadFile(d.own("gtk.css")); err == nil && bytes.HasPrefix(own, []byte(gtk.Mark)) {
		ours = own
	}
	mark, _, _ := bytes.Cut(ours, []byte("\n"))
	path := filepath.Join(d.config, "gtk-4.0/gtk.css")
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		// KDE puts the import into every gtk.css, so a file with nothing else is not one of the person.
		first, _, _ := bytes.Cut(old, []byte("\n"))
		if !bytes.Equal(first, mark) && string(bytes.TrimSpace(old)) != gtk.Import {
			return nil
		}
	case !os.IsNotExist(err):
		return err
	case !s.hale():
		return nil
	}
	if !s.hale() {
		ours = fmt.Appendf(nil, "%s\n%s\n", mark, gtk.Import)
	}
	return replace(path, ours)
}

// replace writes the file in one step, and only if its content changes: the terminal reloads on
// every write. KDE cuts the empty end of gtk.css, which is no change.
func replace(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(bytes.TrimSpace(old), bytes.TrimSpace(data)) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hale-mood-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Chmod(0o644)
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
