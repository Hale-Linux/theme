// Package windows gives programs that open too small a better first size. KDE keeps the size of a window
// for every resolution on its own, mostly in files that know no defaults: new accounts get them filled in.
package windows

import (
	"bytes"
	"fmt"
	"math"
	"slices"
)

type size struct{ w, h float64 }

type program struct {
	File, Group string
	best        size // on a screen of 1920x1080
}

// Programs lists the files, seen from the root of the system.
var Programs = []program{
	{"etc/skel/.local/state/dolphinstaterc", "State", size{1080, 700}},
	{"etc/skel/.local/state/gwenviewstaterc", "MainWindow", size{1080, 740}},
	{"etc/skel/.local/state/okularstaterc", "MainWindow", size{1020, 840}},
	{"usr/share/hale/xdg/kwriterc", "MainWindow", size{900, 680}},
}

// The usual screens and the scales that people choose for them.
var screens = []struct {
	pixels size
	scales []float64
}{
	{size{1024, 768}, []float64{1}},
	{size{1280, 720}, []float64{1}},
	{size{1280, 800}, []float64{1}},
	{size{1280, 1024}, []float64{1}},
	{size{1360, 768}, []float64{1}},
	{size{1366, 768}, []float64{1}},
	{size{1440, 900}, []float64{1}},
	{size{1600, 900}, []float64{1}},
	{size{1680, 1050}, []float64{1}},
	{size{1920, 1080}, []float64{1, 1.25, 1.5}},
	{size{1920, 1200}, []float64{1, 1.25, 1.5}},
	{size{2160, 1440}, []float64{1.25, 1.5}},
	{size{2256, 1504}, []float64{1.25, 1.5}},
	{size{2560, 1080}, []float64{1}},
	{size{2560, 1440}, []float64{1, 1.25, 1.5, 2}},
	{size{2560, 1600}, []float64{1, 1.25, 1.5, 1.75, 2}},
	{size{2880, 1800}, []float64{1.5, 1.75, 2}},
	{size{3440, 1440}, []float64{1, 1.25}},
	{size{3840, 2160}, []float64{1, 1.25, 1.5, 1.75, 2, 2.5}},
	{size{3840, 2400}, []float64{1.75, 2, 2.5}},
}

// Sizes is the group for one program, to be added to its file.
func (p program) Sizes() []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "\n[%s]\n", p.Group)
	var done []size
	for _, s := range screens {
		for _, scale := range s.scales {
			seen := size{math.Round(s.pixels.w / scale), math.Round(s.pixels.h / scale)}
			if slices.Contains(done, seen) {
				continue
			}
			done = append(done, seen)
			w, h := p.on(seen)
			fmt.Fprintf(&out, "%[1]gx%[2]g screen: Width=%[3]g\n%[1]gx%[2]g screen: Height=%[4]g\n", seen.w, seen.h, w, h)
		}
	}
	// With more than one screen KDE only counts them.
	for n := 2; n <= 4; n++ {
		w, h := p.on(size{1366, 768})
		fmt.Fprintf(&out, "%[1]d screens: Width=%[2]g\n%[1]d screens: Height=%[3]g\n", n, w, h)
	}
	return out.Bytes()
}

// AddTo adds the sizes to the end of a file. The last group there may be the right one already.
func (p program) AddTo(file []byte) []byte {
	sizes, head := p.Sizes(), []byte("\n["+p.Group+"]\n")
	if at := bytes.LastIndex(file, []byte("\n[")); at >= 0 && bytes.HasPrefix(file[at:], head) {
		sizes = sizes[len(head):]
	}
	return append(file, sizes...)
}

// on is the size on a screen: larger with a larger one, and always with room around the window.
func (p program) on(screen size) (w, h float64) {
	w = min(max(p.best.w, p.best.w*screen.w/2300), screen.w*0.72)
	h = min(max(p.best.h, p.best.h*screen.h/1260), screen.h*0.76)
	return math.Round(w), math.Round(h)
}
