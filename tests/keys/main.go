// Command keys checks that the programs of a Plasma tree know the settings of defaults/xdg.
//
//	keys TREE FILE...
//
// KConfig says nothing about a key that nobody reads, so a renamed or misspelt one would stay unnoticed
// for years. Every group and key has to occur as a text in the programs, libraries, QML or kcfg files.
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

// Where Plasma and its programs keep the names of their settings.
var places = []string{
	"usr/bin", "usr/libexec", "usr/lib64", "usr/share/config.kcfg", "usr/share/plasma", "usr/share/kwin",
	"usr/share/kwin-wayland", "usr/share/kpackage",
}

// Names that programs put together at run time.
var built = regexp.MustCompile(`^(\d+x\d+ screen: (Width|Height)|.*Enabled|Toolbar .*|MainWindow\d+ Settings|Module-.*|Containments|\d+)$`)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: keys TREE FILE...")
		os.Exit(64)
	}
	wanted, err := read(os.Args[2:])
	if err == nil {
		err = search(os.Args[1], wanted)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "keys:", err)
		os.Exit(1)
	}
	bad := 0
	for name, w := range wanted {
		if !w.found && !built.MatchString(name) {
			fmt.Fprintf(os.Stderr, "%s: nobody reads %q\n", w.file, name)
			bad++
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
	fmt.Printf("keys: %d names, all known to %s\n", len(wanted), os.Args[1])
}

type name struct {
	file  string
	found bool
}

// read collects the groups and keys of KConfig files.
func read(files []string) (map[string]*name, error) {
	names := map[string]*name{}
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			return nil, err
		}
		lines := bufio.NewScanner(f)
		for lines.Scan() {
			line := strings.TrimSpace(lines.Text())
			switch {
			case line == "" || line[0] == '#':
			case line[0] == '[':
				for part := range strings.SplitSeq(strings.Trim(line, "[]"), "][") {
					names[part] = &name{file: file}
				}
			default:
				key, _, ok := strings.Cut(line, "=")
				if !ok {
					return nil, fmt.Errorf("%s: %q is not a setting", file, line)
				}
				key, _, _ = strings.Cut(key, "[") // options such as [$e]
				names[key] = &name{file: file}
			}
		}
		if err := lines.Err(); err != nil {
			return nil, err
		}
		f.Close()
	}
	return names, nil
}

// search goes through the tree once and marks the names it meets.
func search(tree string, wanted map[string]*name) error {
	// Linkers let a short text share the end of a longer one, so only the end of a text counts.
	ends := map[string][]string{}
	for n := range wanted {
		ends[tail(n)] = append(ends[tail(n)], n)
	}
	files := make(chan string)
	var wait sync.WaitGroup
	var lock sync.Mutex
	for range runtime.NumCPU() {
		wait.Go(func() {
			met := map[string]bool{}
			for file := range files {
				data, err := os.ReadFile(file)
				if err != nil {
					continue // a link to nowhere or a file for root only
				}
				texts(data, func(s string) {
					for _, n := range ends[tail(s)] {
						if strings.HasSuffix(s, n) {
							met[n] = true
						}
					}
				})
			}
			lock.Lock()
			defer lock.Unlock()
			for n := range met {
				wanted[n].found = true
			}
		})
	}
	seen := 0
	for _, place := range places {
		err := filepath.WalkDir(filepath.Join(tree, place), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // not every tree has every place
			}
			if d.Type().IsRegular() {
				seen++
				files <- path
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	close(files)
	wait.Wait()
	if seen < 1000 {
		return fmt.Errorf("%s holds only %d files, it is not a Plasma tree", tree, seen)
	}
	return nil
}

func tail(s string) string { return s[max(0, len(s)-4):] }

// texts calls yield for every run of letters in data, written with one or with two bytes each.
func texts(data []byte, yield func(string)) {
	for step := 1; step <= 2; step++ {
		for shift := range step {
			start := -1
			var run []byte
			for i := shift; i+step <= len(data); i += step {
				c := data[i]
				letter := c >= 0x20 && c < 0x7f && c != '"' && c != '\'' && c != '<' && c != '>' && (step == 1 || data[i+1] == 0)
				if letter {
					if start < 0 {
						start, run = i, run[:0]
					}
					run = append(run, c)
					continue
				}
				if start >= 0 && len(run) > 1 {
					yield(string(run))
				}
				start = -1
			}
			if start >= 0 && len(run) > 1 {
				yield(string(run))
			}
		}
	}
}
