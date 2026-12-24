package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFrame(t *testing.T) {
	d := at(t.TempDir())
	globals := filepath.Join(d.config, "kdeglobals")
	now := map[string]string{}
	writes := 0
	old := writeSetting
	t.Cleanup(func() { writeSetting = old })
	in := night
	save := func() {
		text := in + "\n[WM]\n"
		for k, v := range now {
			text += k + "=" + v + "\n"
		}
		put(t, globals, text)
	}
	writeSetting = func(key, value string) error {
		writes++
		now[key] = value
		if value == "" {
			delete(now, key)
		}
		save()
		return nil
	}
	step := func(name, colours, active, inactive string, count int) {
		t.Helper()
		in, writes = colours, 0
		save()
		if err := frame(d, read(d.settings)); err != nil {
			t.Fatal(name, err)
		}
		if now["frame"] != active || now["inactiveFrame"] != inactive || writes != count {
			t.Errorf("%s: %v, %d writes", name, now, writes)
		}
	}
	step("no design", night, "", "", 0)
	put(t, d.own("frame"), "gece 1,2,3 4,5,6\ngunduz 7,8,9 1,1,1\n")
	step("night", night, "1,2,3", "4,5,6", 2)
	step("again", night, "1,2,3", "4,5,6", 0)
	step("day", day, "7,8,9", "1,1,1", 2)
	step("the colours of somebody else", other, "", "", 2)
	step("back", night, "1,2,3", "4,5,6", 2)
	now["frame"] = "9,9,9"
	step("chosen elsewhere", day, "9,9,9", "1,1,1", 1)
	if err := os.Remove(d.own("frame")); err != nil {
		t.Fatal(err)
	}
	step("the design is gone", day, "9,9,9", "", 1)
	if _, err := os.Stat(filepath.Join(d.home, ".local/state/hale/frame")); !os.IsNotExist(err) {
		t.Error("the note is left behind")
	}
	step("and nothing after that", night, "9,9,9", "", 0)
}
