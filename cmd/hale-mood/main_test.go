package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	night = "[Colors:Window]\nBackgroundNormal=37,40,45\n"
	day   = "[General]\nColorScheme=HaleGunduz\n\n[Colors:View]\nBackgroundNormal=1,1,1\n\n[Colors:Window][$i]\nBackgroundAlternate=1,1,1\nBackgroundNormal[$d]=#faf7f2\n"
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

func mood(t *testing.T, home string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, ".local/state/hale/alacritty.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"gece", "gunduz"} {
		if strings.Contains(string(b), "\nimport = [\"/usr/share/hale/alacritty/"+m+".toml\"]\n") {
			return m
		}
	}
	t.Fatalf("unexpected file:\n%s", b)
	return ""
}

func TestFollow(t *testing.T) {
	for _, c := range []struct {
		name                     string
		own, look, shipped, want string
	}{
		{"nothing is known", "", "", "", "gece"},
		{"only the system", "", "", day, "gunduz"},
		{"the look is stronger than the system", "", day, night, "gunduz"},
		{"the person is strongest", night, day, day, "gece"},
		{"a file without colours is passed over", "[General]\nColorScheme=X\n", day, night, "gunduz"},
		{"a broken colour is passed over", "[Colors:Window]\nBackgroundNormal=red\n", day, night, "gunduz"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			files := places(home, func(name string) string {
				return map[string]string{"XDG_CONFIG_DIRS": filepath.Join(home, "system") + "::relative"}[name]
			})
			for path, text := range map[string]string{
				".config/kdeglobals": c.own, ".config/kdedefaults/kdeglobals": c.look, "system/kdeglobals": c.shipped,
			} {
				if text != "" {
					put(t, filepath.Join(home, path), text)
				}
			}
			if err := follow(home, files[:3]); err != nil {
				t.Fatal(err)
			}
			if got := mood(t, home); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

// The terminal reloads whenever the file is written, so nothing may happen without a change.
func TestWritesOnlyChanges(t *testing.T) {
	home := t.TempDir()
	put(t, filepath.Join(home, ".config/kdeglobals"), day)
	files := []string{filepath.Join(home, ".config/kdeglobals")}
	path := filepath.Join(home, ".local/state/hale/alacritty.toml")
	if err := follow(home, files); err != nil {
		t.Fatal(err)
	}
	first, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := follow(home, files); err != nil {
		t.Fatal(err)
	}
	second, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(first, second) || !first.ModTime().Equal(second.ModTime()) {
		t.Error("the file was written again without a change")
	}
	if left, _ := filepath.Glob(filepath.Join(home, ".local/state/hale/.*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestPlaces(t *testing.T) {
	got := places("/home/x", func(string) string { return "" })
	if got[0] != "/home/x/.config/kdeglobals" || got[1] != "/home/x/.config/kdedefaults/kdeglobals" || got[len(got)-1] != "/etc/xdg/kdeglobals" {
		t.Errorf("unexpected order: %v", got)
	}
}

func TestColour(t *testing.T) {
	for _, bad := range []string{"", "1,2", "1,2,300", "-1,2,3", "#12345", "#gggggg", "a,b,c"} {
		if _, _, _, err := colour(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if r, g, b, err := colour("250, 247,242,255"); err != nil || r != 250 || g != 247 || b != 242 {
		t.Errorf("got %d %d %d %v", r, g, b, err)
	}
}
