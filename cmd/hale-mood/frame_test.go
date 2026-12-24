package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFrame(t *testing.T) {
	d := at(t.TempDir())
	now := map[string]string{"General/rules": "1f-2e", "1f-2e/above": "true"}
	told := 0
	write, tell, wait := writeRule, tellKWin, settled
	t.Cleanup(func() { writeRule, tellKWin, settled = write, tell, wait })
	settled = 0
	tellKWin = func() { told++ }
	writeRule = func(group, key, value string) error {
		now[group+"/"+key] = value
		text := "[General]\nrules=" + now["General/rules"] + "\n\n[1f-2e]\nabove=true\n"
		if s := now["hale-line/decocolor"]; s != "" {
			text += "\n[hale-line]\ndecocolor=" + s + "\ndecocolorrule=" + now["hale-line/decocolorrule"] + "\n"
		}
		put(t, filepath.Join(d.config, "kwinrulesrc"), text)
		return nil
	}
	put(t, filepath.Join(d.config, "kwinrulesrc"), "[General]\nrules=1f-2e\n\n[1f-2e]\nabove=true\n")
	// news: how often the scheme changed. KWin hears it twice, because it draws the outline before it reads the rules.
	step := func(name, colours, scheme, order string, news int) {
		t.Helper()
		told = 0
		put(t, filepath.Join(d.config, "kdeglobals"), colours)
		if err := frame(d, read(d.settings)); err != nil {
			t.Fatal(name, err)
		}
		if now["hale-line/decocolor"] != scheme || now["General/rules"] != order || told != 2*news {
			t.Errorf("%s: %v, told %d times", name, now, told)
		}
	}
	step("no design", night, "", "1f-2e", 0)
	dir := filepath.Join(d.data, "color-schemes/hale-line")
	put(t, filepath.Join(dir, "gece-1.colors"), "x")
	put(t, filepath.Join(dir, "gunduz-2.colors"), "x")
	step("night", night, "hale-line/gece-1", "1f-2e,hale-line", 1)
	step("again", night, "hale-line/gece-1", "1f-2e,hale-line", 0)
	step("day", day, "hale-line/gunduz-2", "1f-2e,hale-line", 1)
	step("the colours of somebody else", other, "", "1f-2e", 1)
	step("back", night, "hale-line/gece-1", "1f-2e,hale-line", 1)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	step("the design is gone", day, "", "1f-2e", 1)
	step("and nothing after that", night, "", "1f-2e", 0)
}
