// Command hale-mood tells programs that do not follow Plasma by themselves whether it is day or night.
// Today that is the terminal, which reloads its colours as soon as one small file changes.
//
// systemd starts it at login and when KDE's colours change (hale-mood.path). It looks, writes the file
// if something is different and ends; nothing stays in memory.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: hale-mood")
		os.Exit(64)
	}
	home, err := os.UserHomeDir()
	if err == nil {
		err = follow(home, places(home, os.Getenv))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hale-mood:", err)
		os.Exit(1)
	}
}

// places returns the files that can hold KDE's colours, the strongest first. The second is where
// Plasma keeps what a look-and-feel brings along.
func places(home string, env func(string) string) []string {
	config := env("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	dirs := []string{config, filepath.Join(config, "kdedefaults")}
	for dir := range strings.SplitSeq(env("XDG_CONFIG_DIRS"), ":") {
		if filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	dirs = append(dirs, "/etc/hale/xdg", "/usr/share/hale/xdg", "/etc/xdg")
	for i, dir := range dirs {
		dirs[i] = filepath.Join(dir, "kdeglobals")
	}
	return dirs
}

// follow writes the file for the mood of the colours in use.
func follow(home string, files []string) error {
	mood := "gece"
	for _, file := range files {
		light, found, err := isLight(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "hale-mood:", err) // the next file may still tell
			continue
		}
		if found {
			if light {
				mood = "gunduz"
			}
			break
		}
	}
	// The settings of the terminal name this place, so it does not depend on XDG_STATE_HOME.
	return replace(filepath.Join(home, ".local/state/hale/alacritty.toml"), fmt.Sprintf(
		"# Day or night, written by hale-mood when the colours of the desktop change.\n[general]\nimport = [\"/usr/share/hale/alacritty/%s.toml\"]\n", mood))
}

// isLight reads the background of windows from a KConfig file. The limit is the one that KDE's portal
// uses to answer "dark or light" for GTK programs and browsers, so everything changes together.
func isLight(file string) (light, found bool, err error) {
	f, err := os.Open(file)
	if os.IsNotExist(err) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	defer f.Close()
	inside := false
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "[") {
			inside = strings.TrimSuffix(line, "[$i]") == "[Colors:Window]"
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if name, _, _ := strings.Cut(key, "["); !inside || !ok || strings.TrimSpace(name) != "BackgroundNormal" {
			continue
		}
		r, g, b, err := colour(strings.TrimSpace(value))
		if err != nil {
			return false, false, fmt.Errorf("%s: %w", file, err)
		}
		return (r*11+g*16+b*5)/32 >= 192, true, nil
	}
	return false, false, lines.Err()
}

// colour reads r,g,b or #rrggbb, the two ways KConfig writes a colour.
func colour(s string) (r, g, b int, err error) {
	var part [3]int
	if hex, ok := strings.CutPrefix(s, "#"); ok && len(hex) == 6 {
		v, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("%q is not a colour", s)
		}
		return int(v >> 16), int(v >> 8 & 255), int(v & 255), nil
	}
	fields := strings.Split(s, ",")
	if len(fields) < 3 {
		return 0, 0, 0, fmt.Errorf("%q is not a colour", s)
	}
	for i := range part {
		v, err := strconv.Atoi(strings.TrimSpace(fields[i]))
		if err != nil || v < 0 || v > 255 {
			return 0, 0, 0, fmt.Errorf("%q is not a colour", s)
		}
		part[i] = v
	}
	return part[0], part[1], part[2], nil
}

// replace writes the file in one step, and only if its content changes: the terminal reloads on
// every write.
func replace(path, text string) error {
	if old, err := os.ReadFile(path); err == nil && string(old) == text {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".alacritty-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.WriteString(text); err == nil {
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
