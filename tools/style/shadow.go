package style

import (
	"fmt"
	"math"
	"strings"
)

// Shadow is the soft shadow of a sheet: a blurred black copy of it, moved down.
type Shadow struct {
	Blur    float64 // twice the standard deviation, as in CSS
	Down    float64
	Opacity float64
}

// The shadow is black at night and by day, as light does not follow the colour scheme.
const shadowColor = "#0b0c0e"

// Shadow adds the nine parts and the hints that tell how far the shadow reaches.
func (d *Doc) Shadow(prefix string, s Shadow) {
	sigma := s.Blur / 2
	out := math.Ceil(2.2 * sigma) // beyond this nothing can be seen
	in := math.Ceil(1.6 * sigma)  // the radius of a blurred corner; sheets are at least twice as large
	size := out + in
	// Under the sheet nothing is drawn, so that it does not shine through a translucent one. The
	// shadow starts a little inside the edge to leave no light seam.
	const under = 2
	side, top, bottom := out+under, out-s.Down+under, out+s.Down+under
	id := strings.TrimSuffix(prefix, "-")
	var b strings.Builder
	const steps = 12
	for n := range steps + 1 {
		t := float64(n) / steps
		dist := t*size - in // from the edge of the shadow outwards
		fmt.Fprintf(&b, `<stop offset="%s" stop-color="%s" stop-opacity="%s"/>`,
			num(t), shadowColor, num(s.Opacity*0.5*math.Erfc(dist/sigma/math.Sqrt2)*fade(dist, out)))
	}
	stops := b.String()
	corner := func(name string, right, low bool) {
		cx, cy, depth := size, size, top // the middle of the sheet lies towards this corner of the part
		if right {
			cx = 0
		}
		if low {
			cy, depth = 0, bottom
		}
		g := fmt.Sprintf("%s-g-%s", id, name)
		fmt.Fprintf(&d.defs, `<radialGradient id="%s" gradientUnits="userSpaceOnUse" cx="%s" cy="%s" r="%s">%s</radialGradient>`,
			g, num(cx), num(cy), num(size), stops)
		place := func(p point) string {
			if right {
				p.x = size - p.x
			}
			if low {
				p.y = size - p.y
			}
			return p.String()
		}
		const r = radius
		d.Element(prefix+name, size, size, fmt.Sprintf(`<path d="M%sL%sL%sL%sQ%s %sL%sL%sZ" fill="url(#%s)"/>`,
			place(point{0, 0}), place(point{size, 0}), place(point{size, depth}), place(point{side + r, depth}),
			place(point{side, depth}), place(point{side, depth + r}), place(point{side, size}), place(point{0, size}), g))
	}
	edge := func(name string, w, h, x, y, x1, y1, x2, y2 float64) {
		g := fmt.Sprintf("%s-g-%s", id, name)
		fmt.Fprintf(&d.defs, `<linearGradient id="%s" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s">%s</linearGradient>`,
			g, num(x1), num(y1), num(x2), num(y2), stops)
		partW, partH := size, size
		if y1 != y2 {
			partW = w
		} else {
			partH = h
		}
		d.Element(prefix+name, partW, partH,
			fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" fill="url(#%s)"/>`, num(x), num(y), num(w), num(h), g))
	}
	const mid = 8
	corner("topleft", false, false)
	corner("topright", true, false)
	corner("bottomleft", false, true)
	corner("bottomright", true, true)
	edge("top", mid, top, 0, 0, 0, size, 0, 0)
	edge("bottom", mid, bottom, 0, size-bottom, 0, 0, 0, size)
	edge("left", side, mid, 0, 0, size, 0, 0, 0)
	edge("right", side, mid, size-side, 0, 0, 0, size, 0)
	d.Element(prefix+"center", mid, mid)
	d.Margins(prefix, out-s.Down, out, out+s.Down, out)
}

// fade brings the shadow to nothing at its outer end, where the bell curve still has a little left.
func fade(dist, out float64) float64 {
	return math.Min(1, math.Max(0, (out-dist)/(out*0.35)))
}
