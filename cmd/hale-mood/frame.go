package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// lineRule is the name of our rule for windows, and of the folder with the two schemes it uses.
const lineRule = "hale-line"

// writeRule writes a setting into kwinrulesrc; an empty value takes it away. tellKWin lets the window manager read it.
var (
	writeRule = func(group, key, value string) error {
		args := []string{"--file", "kwinrulesrc", "--group", group, "--key", key}
		if value == "" {
			args = append(args, "--delete", "x")
		} else {
			args = append(args, value)
		}
		if out, err := exec.Command("kwriteconfig6", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("kwriteconfig6: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	// settled is how long KWin gathers such calls before it follows them (200 ms), with some room.
	settled  = 350 * time.Millisecond
	tellKWin = func() {
		// Without a window manager there is nobody to tell: it reads the rules when it starts.
		_ = exec.Command("busctl", "--user", "--auto-start=no", "call", "org.kde.KWin", "/KWin", "org.kde.KWin", "reconfigure").Run()
	}
)

// frame gives the line around windows the colour of the design. KWin draws it in the colour of the title line whenever
// a colour scheme has colours for headers, as ours have. So a design with a coloured line brings two schemes without
// them, color-schemes/hale-line/{gece,gunduz}-*.colors, and a rule for all windows makes KWin use the one of the mood.
// Other rules of the person stay as they are.
func frame(d desk, s settings) error {
	mood := "gece"
	if s.light() {
		mood = "gunduz"
	}
	// KWin keeps what it has read of a scheme, so each has its own name: gece-1a2b3c4d.colors.
	want := ""
	if found, _ := filepath.Glob(filepath.Join(d.data, "color-schemes", lineRule, mood+"-*.colors")); len(found) > 0 && s.hale() {
		want = lineRule + "/" + strings.TrimSuffix(filepath.Base(found[0]), ".colors")
	}
	order, have := rules(filepath.Join(d.config, "kwinrulesrc"))
	listed := slices.Contains(order, lineRule)
	if want == have && listed == (want != "") {
		return nil
	}
	order = slices.DeleteFunc(order, func(r string) bool { return r == lineRule })
	about, force := "", ""
	if want != "" {
		order = append(order, lineRule)
		about, force = "Hale: pencerelerin çizgisi / the line around windows", "2" // 2: always
	}
	err := errors.Join(
		writeRule(lineRule, "Description", about), writeRule(lineRule, "decocolor", want),
		writeRule(lineRule, "decocolorrule", force), writeRule("General", "rules", strings.Join(order, ",")))
	tellKWin()
	// KWin draws the thin outline first and reads the rules after that, so the outline follows with the second call.
	time.Sleep(settled)
	tellKWin()
	return err
}

// rules reads the names of the rules for windows, in order, and which scheme ours uses.
func rules(path string) (order []string, ours string) {
	raw, _ := os.ReadFile(path)
	group := ""
	for line := range strings.Lines(string(raw)) {
		line = strings.TrimSpace(line)
		key, value, _ := strings.Cut(line, "=")
		switch {
		case strings.HasPrefix(line, "["):
			group = line
		case group == "[General]" && key == "rules" && value != "":
			order = strings.Split(value, ",")
		case group == "["+lineRule+"]" && key == "decocolor":
			ours = value
		}
	}
	return order, ours
}
