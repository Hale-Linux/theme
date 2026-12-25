package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// applications lets KDE make its list of all applications anew after an update. KDE goes by the dates of files, and in an
// installed Hale everything below /usr is from 1970: the search would not find what an update brought, and would still
// offer what it took away. release is the file that names the version.
func applications(d desk, release string) error {
	now, err := os.ReadFile(release)
	if err != nil {
		return err
	}
	note := filepath.Join(d.home, ".local/state/hale/release")
	if before, _ := os.ReadFile(note); bytes.Equal(bytes.TrimSpace(before), bytes.TrimSpace(now)) {
		return nil
	}
	// The note comes first: where not even that can be written, KDE could not write a new list, and an old one is better
	// than none.
	if err := replace(note, now); err != nil {
		return err
	}
	files, err := os.ReadDir(d.cache)
	if os.IsNotExist(err) {
		return nil
	}
	errs := []error{err}
	for _, file := range files {
		if strings.HasPrefix(file.Name(), "ksycoca") { // one for each language
			if err := os.Remove(filepath.Join(d.cache, file.Name())); !os.IsNotExist(err) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
