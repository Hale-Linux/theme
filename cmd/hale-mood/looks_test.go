package main

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nightLook, dayLook = "org.halelinux.gece.desktop", "org.halelinux.gunduz.desktop"

// wearing is a person whom 0.2.1 has given a look: what Plasma 6.8.4 had written for them after the first login.
func wearing(t *testing.T, id string) desk {
	t.Helper()
	d := at(t.TempDir())
	icons, scheme, pointer := "Hale-dark", "HaleGece", "Breeze_Light"
	if id == dayLook {
		icons, scheme, pointer = "Hale", "HaleGunduz", "breeze_cursors"
	}
	for file, text := range map[string]string{
		"package":    id,
		"kcminputrc": "[Mouse]\ncursorTheme=" + pointer + "\n",
		"kdeglobals": "[General]\nColorScheme=" + scheme + "\n\n[Icons]\nTheme=" + icons + "\n\n[KDE]\nwidgetStyle=Breeze\n",
		"ksplashrc":  "[KSplash]\nEngine=KSplashQML\nTheme=" + id + "\n",
		"kwinrc":     "[TabBox]\nLayoutName=hale\n\n[org.kde.kdecoration2]\nBorderSize=None\nNoPlugin=false\nlibrary=org.kde.breeze\ntheme=Breeze\n",
		"plasmarc":   "[Theme]\nname=hale\n",
	} {
		put(t, filepath.Join(d.config, "kdedefaults", file), text)
	}
	return d
}

// deliver puts the two looks into a folder like /usr/share, with some words changed.
func deliver(t *testing.T, change ...string) (shared string) {
	t.Helper()
	shared = t.TempDir()
	for _, id := range []string{nightLook, dayLook} {
		look, err := first.ReadFile("first/" + id)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(shared, "plasma/look-and-feel", id, "contents/defaults"), strings.NewReplacer(change...).Replace(string(look)))
	}
	return shared
}

// written collects what would be written into the files of Plasma, and does it.
type written map[place]string

func (w written) into(t *testing.T, d desk) func(place, string) error {
	return func(at place, value string) error {
		w[at] = value
		path := filepath.Join(d.config, "kdedefaults", at.file)
		text, was := get(t, path), at.key+"="+d.copied(at)+"\n"
		if is := at.key + "=" + value + "\n"; !strings.Contains(text, was) {
			text += "\n[" + at.group + "]\n" + is
		} else if value == "" {
			text = strings.Replace(text, was, "", 1)
		} else {
			text = strings.Replace(text, was, is, 1)
		}
		return os.WriteFile(path, []byte(text), 0o644)
	}
}

func (w written) want(t *testing.T, want map[place]string) {
	t.Helper()
	if !maps.Equal(w, want) {
		t.Errorf("written: %v\nwanted:  %v", map[place]string(w), want)
	}
	clear(w)
}

var (
	pointer  = place{"kcminputrc", "Mouse", "cursorTheme"}
	borders  = place{"kwinrc", "org.kde.kdecoration2", "BorderSize"}
	switcher = place{"kwinrc", "TabBox", "LayoutName"}
	icons    = place{"kdeglobals", "Icons", "Theme"}
)

// Plasma never copies a look again as long as its name stays, so a version with other values would never be seen.
func TestALookFollowsAnUpdate(t *testing.T) {
	for id, was := range map[string]string{nightLook: "Breeze_Light", dayLook: "breeze_cursors"} {
		d, w := wearing(t, id), written{}
		write := w.into(t, d)
		run := func(shared string) {
			t.Helper()
			if err := looks(d, shared, write); err != nil {
				t.Fatal(err)
			}
		}
		// 0.2.2 brings the same values as 0.2.1. Nothing may be written.
		run(deliver(t))
		w.want(t, nil)
		// Later ones change some.
		later := deliver(t, was, "Ring", "BorderSize=None", "BorderSize=Tiny", "LayoutName=hale", "LayoutName=rows")
		run(later)
		w.want(t, map[place]string{pointer: "Ring", borders: "Tiny", switcher: "rows"})
		run(later)
		w.want(t, nil)
		run(deliver(t, was, "Ring", "BorderSize=None", "BorderSize=Tiny"))
		w.want(t, map[place]string{switcher: "hale"})
	}
}

// Whoever skips the versions in between has no note yet. What 0.2.1 brought is known all the same.
func TestALookFollowsFromTheFirstVersion(t *testing.T) {
	d, w := wearing(t, nightLook), written{}
	if err := looks(d, deliver(t, "Breeze_Light", "Ring"), w.into(t, d)); err != nil {
		t.Fatal(err)
	}
	w.want(t, map[place]string{pointer: "Ring"})
}

// System Settings can put on a part of a look. What was left out keeps the value from before, and it stays.
func TestWhatAPersonLeftOutStays(t *testing.T) {
	d, w := wearing(t, nightLook), written{}
	path := filepath.Join(d.config, "kdedefaults/kdeglobals")
	put(t, path, strings.Replace(get(t, path), "Theme=Hale-dark", "Theme=breeze-dark", 1))
	put(t, filepath.Join(d.config, "kdedefaults/kcminputrc"), "")
	for _, change := range []string{"Night", "Moon"} {
		shared := deliver(t, "Theme=Hale-dark", "Theme="+change, "Breeze_Light", change, "BorderSize=None", "BorderSize="+change)
		if err := looks(d, shared, w.into(t, d)); err != nil {
			t.Fatal(err)
		}
		w.want(t, map[place]string{borders: change})
	}
}

func TestValuesCanComeAndGo(t *testing.T) {
	d, w := wearing(t, nightLook), written{}
	shared := deliver(t, "BorderSize=None\n", "", "[plasmarc][Theme]", "[kwinrc][Windows]\nPlacement=Smart\n\n[plasmarc][Theme]")
	if err := looks(d, shared, w.into(t, d)); err != nil {
		t.Fatal(err)
	}
	w.want(t, map[place]string{borders: "", {"kwinrc", "Windows", "Placement"}: "Smart"})
}

// Another look, or none yet, is not our business. The notes are made all the same, for the day it is put on.
func TestOtherLooksAreLeftAlone(t *testing.T) {
	for _, worn := range []string{"org.kde.breezedark.desktop", dayLook, ""} {
		d, w := wearing(t, nightLook), written{}
		put(t, filepath.Join(d.config, "kdedefaults/package"), worn)
		if worn == "" {
			if err := os.RemoveAll(filepath.Join(d.config, "kdedefaults")); err != nil {
				t.Fatal(err)
			}
		}
		shared := deliver(t, "Breeze_Light", "Ring")
		if err := looks(d, shared, w.into(t, d)); err != nil {
			t.Fatal(err)
		}
		w.want(t, nil)
		for _, id := range []string{nightLook, dayLook} {
			if get(t, filepath.Join(d.home, ".local/state/hale/look-values", id)) != get(t, filepath.Join(shared, "plasma/look-and-feel", id, "contents/defaults")) {
				t.Errorf("no note of %s", id)
			}
		}
	}
}

// hale-design lays a look of the same name into the home folder. That is the one Plasma reads.
func TestTheLookOfADesignCounts(t *testing.T) {
	d, w := wearing(t, nightLook), written{}
	look, _ := first.ReadFile("first/" + nightLook)
	put(t, filepath.Join(d.data, "plasma/look-and-feel", nightLook, "contents/defaults"), strings.Replace(string(look), "Hale-dark", "Papirus-Dark", 1))
	if err := looks(d, deliver(t, "Breeze_Light", "Ring"), w.into(t, d)); err != nil {
		t.Fatal(err)
	}
	w.want(t, map[place]string{icons: "Papirus-Dark"})
}

func TestWhatFailsIsTriedAgain(t *testing.T) {
	d, w := wearing(t, nightLook), written{}
	shared := deliver(t, "Breeze_Light", "Ring")
	if err := looks(d, shared, func(place, string) error { return errors.New("the disk is full") }); err == nil {
		t.Error("nobody heard of it")
	}
	if err := looks(d, shared, w.into(t, d)); err != nil {
		t.Fatal(err)
	}
	w.want(t, map[place]string{pointer: "Ring"})
}
