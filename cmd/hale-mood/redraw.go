package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed redraw.js
var redrawScript []byte

// grown is how long KWin and the script need for their work, with some room, so that the next change does not cut it off.
const grown = 700 * time.Millisecond

// redraw makes the windows take over the outline of new colours, see redraw.js. It is the last step, after KWin knows
// the colours and the rule, and runs once for every change: dir, which goes with the session, holds for which colours
// it was done.
func redraw(d desk, s settings, dir string, play func(script string) error) error {
	if !filepath.IsAbs(dir) {
		return nil
	}
	_, line := rules(filepath.Join(d.config, "kwinrulesrc"))
	now := s.scheme + " " + line
	if s.background != nil {
		now += fmt.Sprint(" ", *s.background)
	}
	done := filepath.Join(dir, "hale-mood.outline")
	if old, err := os.ReadFile(done); err == nil && string(old) == now {
		return nil
	}
	script := filepath.Join(dir, "hale-mood.js")
	if err := replace(script, redrawScript); err != nil {
		return err
	}
	defer os.Remove(script)
	if err := play(script); err != nil {
		return err
	}
	return replace(done, []byte(now))
}

// playInKWin lets KWin run a script, which then does nothing more but stays until the next one comes.
func playInKWin(script string) error {
	const name = "hale-mood-redraw"
	call := func(path, face, method string, args ...string) (string, error) {
		out, err := exec.Command("busctl", append([]string{"--user", "--auto-start=no", "call", "org.kde.KWin", path,
			"org.kde.kwin." + face, method}, args...)...).Output()
		return strings.TrimSpace(string(out)), err
	}
	// The one of the last time goes now and not when its work should be done: a busy KWin may need longer for it.
	_, _ = call("/Scripting", "Scripting", "unloadScript", "s", name)
	answer, err := call("/Scripting", "Scripting", "loadScript", "ss", script, name)
	if err != nil {
		return nil // without a window manager there is no outline
	}
	number, err := strconv.Atoi(strings.TrimPrefix(answer, "i "))
	if err != nil || number < 0 {
		return fmt.Errorf("KWin does not take the script: %q", answer)
	}
	if _, err = call("/Scripting/Script"+strconv.Itoa(number), "Script", "run"); err != nil {
		return err
	}
	tellKWin()
	time.Sleep(grown)
	return nil
}
