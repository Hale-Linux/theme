// Command props helps the scenes of tests/session: it makes files to look at, waits and weighs.
//
//	props files FOLDER PICTURES   an archive in the one directory, four pictures in the other
//	props settle                  waits until the programs of this session have nothing to do, 60 s at most
//	props memory                  memory of every program of this session, as proportional set size
package main

import (
	"archive/zip"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 3 && args[0] == "files":
		err = files(args[1], args[2])
	case len(args) == 1 && args[0] == "settle":
		err = settle(time.Second, time.Minute)
	case len(args) == 1 && args[0] == "memory":
		err = memory(os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, "usage: props files FOLDER PICTURES | props settle | props memory")
		os.Exit(64)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "props:", err)
		os.Exit(1)
	}
}

func files(folder, pictures string) error {
	if err := archive(filepath.Join(folder, "arşiv.zip"), folder, "Kira sözleşmesi.pdf", "Eşya listesi.ods", "taşınma notları.txt"); err != nil {
		return err
	}
	for name, c := range map[string][2]color.RGBA{
		"Akşam.png": {{200, 120, 60, 255}, {30, 30, 60, 255}},
		"Bahçe.png": {{220, 230, 190, 255}, {40, 90, 50, 255}},
		"Deniz.png": {{180, 210, 230, 255}, {20, 80, 120, 255}},
		"Işık.png":  {{250, 240, 220, 255}, {160, 120, 70, 255}},
	} {
		if err := picture(filepath.Join(pictures, name), c[0], c[1]); err != nil {
			return err
		}
	}
	return nil
}

func archive(path, folder string, names ...string) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	z := zip.NewWriter(out)
	for _, name := range names {
		file := filepath.Join(folder, name)
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: info.ModTime()})
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return z.Close()
}

// picture paints a sky: one colour at the top, the other at the bottom.
func picture(path string, top, bottom color.RGBA) error {
	const w, h = 320, 214
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	mix := func(a, b uint8, y int) uint8 { return uint8(int(a) + (int(b)-int(a))*y/h) }
	for y := range h {
		c := color.RGBA{mix(top.R, bottom.R, y), mix(top.G, bottom.G, y), mix(top.B, bottom.B, y), 255}
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	return png.Encode(out, img)
}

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
