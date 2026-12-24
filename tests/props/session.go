package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// What runs only because of the test.
var helpers = []string{"bash", "sleep", "timeout", "dbus-run-session", "env", "setpriv", "props", "hands"}

type program struct {
	name string
	dir  string // in /proc
}

// session lists the programs of this session. proot runs all of them, so they share a tracer; other
// sessions on the same computer have another one.
func session() ([]program, error) {
	tracer := field("/proc/self/status", "TracerPid")
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var found []program
	for _, e := range entries {
		dir := filepath.Join("/proc", e.Name())
		if _, err := strconv.Atoi(e.Name()); err != nil || field(dir+"/status", "TracerPid") != tracer {
			continue
		}
		line, err := os.ReadFile(dir + "/cmdline")
		if err != nil {
			continue // ended meanwhile
		}
		first, _, _ := strings.Cut(string(line), "\x00")
		if name := filepath.Base(first); !slices.Contains(helpers, name) {
			found = append(found, program{name, dir})
		}
	}
	return found, nil
}

// settle waits until the programs of this session are at rest in three spells one after another. A
// blinking cursor keeps some of them busy for moments, a program that starts does so nearly all the time.
func settle(spell, limit time.Duration) error {
	const looks = 10
	calm := 0
	for end := time.Now().Add(limit); time.Now().Before(end) && calm < 3; {
		all, err := session()
		if err != nil {
			return err
		}
		busy := 0
		for range looks {
			if slices.ContainsFunc(all, func(p program) bool { return working(p.dir) }) {
				busy++
			}
			time.Sleep(spell / looks)
		}
		calm++
		if busy > looks/2 {
			calm = 0
		}
	}
	return nil
}

// working tells whether the program uses the processor, waits for it, for the disk or for proot.
func working(dir string) bool {
	line, err := os.ReadFile(dir + "/stat")
	if err != nil {
		return false // ended meanwhile
	}
	// The name in brackets may hold blanks, the letter behind it is the state.
	_, rest, _ := strings.Cut(string(line), ") ")
	return rest != "" && strings.ContainsRune("RDt", rune(rest[0]))
}

func memory(out io.Writer) error {
	all, err := session()
	if err != nil {
		return err
	}
	used, total := map[program]float64{}, 0.0
	for _, p := range all {
		used[p] = float64(field(p.dir+"/smaps_rollup", "Pss")) / 1024
		total += used[p]
	}
	slices.SortFunc(all, func(a, b program) int { return int(used[b]*10 - used[a]*10) })
	for _, p := range all {
		if used[p] > 0 {
			fmt.Fprintf(out, "RESULT %7.1f MB  %s\n", used[p], p.name)
		}
	}
	fmt.Fprintf(out, "RESULT %7.1f MB  together\n", total)
	return nil
}

func field(path, name string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	m := regexp.MustCompile(`(?m)^` + name + `:\s*(\d+)`).FindSubmatch(data)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}
