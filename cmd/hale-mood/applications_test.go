package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplicationsAfterAnUpdate(t *testing.T) {
	d, release := at(t.TempDir()), filepath.Join(t.TempDir(), "os-release")
	turkish, english := filepath.Join(d.cache, "ksycoca6_tr_Fnb6gpWg="), filepath.Join(d.cache, "ksycoca6_en_Fnb6gpWg=")
	other := filepath.Join(d.cache, "memo/ksycoca6")
	login := func(version string, stays bool) {
		t.Helper()
		for _, path := range []string{turkish, english, other} {
			put(t, path, "a list")
		}
		put(t, release, "NAME=\"Hale\"\nVERSION=\""+version+"\"\n")
		if err := applications(d, release); err != nil {
			t.Fatal(err)
		}
		if exists(turkish) != stays || exists(english) != stays {
			t.Errorf("%s: KDE's two lists are still there: %v and %v, want %v", version, exists(turkish), exists(english), stays)
		}
		if !exists(other) {
			t.Errorf("%s: a file that is not KDE's is gone", version)
		}
	}
	login("0.2.2", false) // the list is from 0.2.1, which left no note
	login("0.2.2", true)
	login("0.2.3", false)
	login("0.2.2", false) // somebody went back
}

func TestApplicationsWithoutAList(t *testing.T) {
	d, release := at(t.TempDir()), filepath.Join(t.TempDir(), "os-release")
	put(t, release, "VERSION=\"0.2.2\"\n")
	if err := applications(d, release); err != nil {
		t.Error("the first login of somebody new:", err)
	}
}

// Where KDE could not write a new list, the old one stays.
func TestApplicationsOnAFullDisk(t *testing.T) {
	d, release := at(t.TempDir()), filepath.Join(t.TempDir(), "os-release")
	list := filepath.Join(d.cache, "ksycoca6_tr_Fnb6gpWg=")
	put(t, list, "a list")
	put(t, release, "VERSION=\"0.2.2\"\n")
	put(t, filepath.Join(d.home, ".local/state/hale"), "no folder, so nothing can be written there")
	if err := applications(d, release); err == nil || !exists(list) {
		t.Errorf("without a note: error %v, and the list is there: %v", err, exists(list))
	}
	if err := applications(d, filepath.Join(d.home, "nowhere")); !os.IsNotExist(err) || !exists(list) {
		t.Errorf("a system without a version: error %v, and the list is there: %v", err, exists(list))
	}
}
