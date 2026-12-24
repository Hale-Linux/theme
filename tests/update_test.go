package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// What a computer that already has Hale gets from an update. /usr comes new every time, /var and the home folders never.

const rights = "var/lib/flatpak/overrides/global"

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// install puts the files about Flatpaks into the /usr of a computer.
func install(t *testing.T, root string) {
	t.Helper()
	files, err := filepath.Glob("../defaults/flatpak/*")
	if err != nil || len(files) == 0 {
		t.Fatal("no files", err)
	}
	for _, file := range files {
		to := map[string]string{".conf": "usr/lib/tmpfiles.d", ".service": "usr/lib/systemd/system"}[filepath.Ext(file)]
		if to == "" {
			to = "usr/share/hale/flatpak"
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		// Whoever runs the test can be anybody.
		write(t, filepath.Join(root, to, filepath.Base(file)), strings.ReplaceAll(string(data), " root root ", " - - "))
	}
}

// start does what systemd does with these files when the computer starts.
func start(t *testing.T, root string) {
	t.Helper()
	if out, err := exec.Command("systemd-tmpfiles", "--create", "--root="+root, "hale-flatpak.conf").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	unit, err := os.ReadFile(filepath.Join(root, "usr/lib/systemd/system/hale-flatpak.service"))
	if os.IsNotExist(err) {
		return
	}
	for line := range strings.Lines(string(unit)) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch name {
		case "ConditionPathIsSymbolicLink":
			path, not := strings.CutPrefix(value, "!")
			info, err := os.Lstat(filepath.Join(root, path))
			if is := err == nil && info.Mode()&os.ModeSymlink != 0; is == not {
				return
			}
		case "ExecCondition", "ExecStart":
			args := strings.Fields(value)
			for i, arg := range args {
				if i > 0 && strings.HasPrefix(arg, "/") {
					args[i] = root + arg
				}
			}
			if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
				if name == "ExecCondition" {
					return
				}
				t.Fatalf("%s: %v: %s", value, err, out)
			}
		}
	}
}

// read returns what Flatpak finds.
func read(t *testing.T, root string) string {
	t.Helper()
	path := filepath.Join(root, rights)
	if to, err := os.Readlink(path); err == nil && !strings.HasPrefix(to, root) {
		path = filepath.Join(root, to)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The common rights of Flatpaks lie in /var. A file that is copied there once would keep its first words for good.
func TestRightsOfFlatpaksFollowAnUpdate(t *testing.T) {
	if _, err := exec.LookPath("systemd-tmpfiles"); err != nil {
		t.Skip("there is no systemd-tmpfiles")
	}
	const up021 = "[Context]\nfilesystems=xdg-config/gtk-3.0:ro;xdg-config/gtk-4.0:ro;\n"
	const later = up021 + "sockets=x11;\n"
	for _, c := range []struct {
		name   string
		before *string // what lies in /var before the update to this version
		want   string  // what counts after the update that follows
	}{
		{"a new computer", nil, later},
		{"the copy of 0.2.1", new(up021), later},
		{"changed by the person", new(up021 + "devices=!all;\n"), up021 + "devices=!all;\n"},
		{"emptied by the person", new(""), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			install(t, root)
			if c.before != nil {
				write(t, filepath.Join(root, rights), *c.before)
			}
			start(t, root)
			if c.before != nil && read(t, root) != *c.before {
				t.Error("this version changes nothing about the rights, but they are different")
			}
			write(t, filepath.Join(root, "usr/share/hale/flatpak/global"), later)
			for range 2 {
				start(t, root)
				if got := read(t, root); got != c.want {
					t.Errorf("got %q, want %q", got, c.want)
				}
			}
		})
	}
}

// startplasma waits for this script. A program that it calls may be missing or hang, the login goes on, with everything
// that the script says about the session.
func TestStartScript(t *testing.T) {
	data, err := os.ReadFile("../defaults/plasma-env/00-hale.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, program string }{
		{"the program is missing", ""},
		{"it hangs", "#!/bin/sh\necho \"$@\" > \"$HOME/called\"\nexec sleep 60\n"},
		{"it fails and talks", "#!/bin/sh\necho \"$@\" | tee \"$HOME/called\"\nexit 1\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			script := strings.Replace(string(data), "timeout 5 /usr/libexec/hale/", "timeout 0.3 "+home+"/", 1)
			write(t, filepath.Join(home, "env.sh"), script)
			if c.program != "" {
				write(t, filepath.Join(home, "hale-mood"), c.program)
				if err := os.Chmod(filepath.Join(home, "hale-mood"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			// The same words as in Plasma's plasma-sourceenv.sh.
			cmd := exec.Command("/bin/sh", "-c", `. "$HOME/env.sh" >/dev/null; env -0`)
			cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"XDG_CONFIG_DIRS=/etc/hale/xdg:/usr/share/hale/xdg:", "QSG_DISTANCEFIELD_ANTIALIASING=gray\x00"} {
				if !strings.Contains("\x00"+string(out), "\x00"+want) {
					t.Errorf("%s is missing in %q", want, out)
				}
			}
			if c.program != "" {
				if called, _ := os.ReadFile(filepath.Join(home, "called")); string(called) != "looks\n" {
					t.Errorf("hale-mood was called with %q", called)
				}
			}
		})
	}
}
