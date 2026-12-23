package style

import (
	"fmt"
	"slices"
	"strings"
)

// Layer is one shape that runs through all nine parts of a frame.
type Layer struct {
	Paint
	// Inset is the distance of the shape from the outer edge of the frame.
	Inset float64
	// Radius is the corner radius.
	Radius float64
	// Ring is the width of the line around the shape; 0 fills the shape.
	Ring float64
	// Side, if set, makes the layer a straight line of Width on that side: top, right, bottom, left.
	Side  string
	Width float64
}

// Frame is a nine-part frame.
type Frame struct {
	// Corner is the size of the corner parts, Center that of the middle part.
	Corner, Center float64
	Layers         []Layer
}

type point struct{ x, y float64 }

// parts lists the nine elements in KSvg's names with their place in a 3x3 grid.
var parts = []struct {
	name     string
	col, row int
}{
	{"topleft", 0, 0}, {"top", 1, 0}, {"topright", 2, 0},
	{"left", 0, 1}, {"center", 1, 1}, {"right", 2, 1},
	{"bottomleft", 0, 2}, {"bottom", 1, 2}, {"bottomright", 2, 2},
}

// Frame adds the nine parts of f. The prefix is "" or ends with "-".
func (d *Doc) Frame(prefix string, f Frame) {
	size := func(i int) float64 {
		if i == 1 {
			return f.Center
		}
		return f.Corner
	}
	for _, p := range parts {
		w, h := size(p.col), size(p.row)
		var shapes []string
		for _, l := range f.Layers {
			if s := l.part(p.col, p.row, f.Corner, w, h); s != "" {
				shapes = append(shapes, s)
			}
		}
		d.Element(prefix+p.name, w, h, shapes...)
	}
}

func (l Layer) part(col, row int, c, w, h float64) string {
	if l.Side != "" {
		return l.side(col, row, w, h)
	}
	if col == 1 && row == 1 {
		if l.Ring > 0 {
			return ""
		}
		return Rect(0, 0, w, h, l.Paint)
	}
	// Everything is worked out for the top left corner and the top edge, then turned into place.
	place := func(p point) point { return p }
	switch {
	case col == 1 && row == 2:
		place = func(p point) point { return point{p.x, h - p.y} }
	case row == 1 && col == 0:
		place = func(p point) point { return point{p.y, p.x} }
	case row == 1 && col == 2:
		place = func(p point) point { return point{w - p.y, p.x} }
	case col != 1 && row != 1:
		place = func(p point) point {
			if col == 2 {
				p.x = w - p.x
			}
			if row == 2 {
				p.y = h - p.y
			}
			return p
		}
	}
	i, r := l.Inset, l.Radius
	if col == 1 || row == 1 {
		long := max(w, h)
		if col == 1 {
			long = w
		} else {
			long = h
		}
		depth := c
		if l.Ring > 0 {
			depth = i + l.Ring
		}
		return Fill(polygon(place, point{0, i}, point{long, i}, point{long, depth}, point{0, depth}), l.Paint)
	}
	var b strings.Builder
	b.WriteString(curve(place, i, r, c, false))
	if l.Ring > 0 {
		b.WriteString(curve(place, i+l.Ring, max(r-l.Ring, 0), c, true))
	} else {
		fmt.Fprintf(&b, "L%s", place(point{c, c}))
	}
	b.WriteString("Z")
	return Fill(b.String(), l.Paint)
}

// curve goes along the rounded top left corner, from (i, c) to (c, i) or back.
func curve(place func(point) point, i, r, c float64, back bool) string {
	const k = 0.5523
	ps := []point{{i, c}, {i, i + r}, {i, i + r - k*r}, {i + r - k*r, i}, {i + r, i}, {c, i}}
	first := "M"
	if back {
		slices.Reverse(ps)
		first = "L"
	}
	for n := range ps {
		ps[n] = place(ps[n])
	}
	return fmt.Sprintf("%s%sL%sC%s %s %sL%s", first, ps[0], ps[1], ps[2], ps[3], ps[4], ps[5])
}

func polygon(place func(point) point, ps ...point) string {
	var b strings.Builder
	for n, p := range ps {
		if n == 0 {
			b.WriteString("M")
		} else {
			b.WriteString("L")
		}
		b.WriteString(place(p).String())
	}
	b.WriteString("Z")
	return b.String()
}

func (p point) String() string { return num(p.x) + " " + num(p.y) }

// side draws a straight line along one side. Inset is its distance from the edge, Radius cuts its
// ends so that it stays inside rounded corners.
func (l Layer) side(col, row int, w, h float64) string {
	t, i, cut := l.Width, l.Inset, l.Radius
	switch {
	case l.Side == "bottom" && row == 2, l.Side == "top" && row == 0:
		y := i
		if row == 2 {
			y = h - i - t
		}
		switch col {
		case 0:
			return Rect(cut, y, w-cut, t, l.Paint)
		case 2:
			return Rect(0, y, w-cut, t, l.Paint)
		}
		return Rect(0, y, w, t, l.Paint)
	case l.Side == "left" && col == 0, l.Side == "right" && col == 2:
		x := i
		if col == 2 {
			x = w - i - t
		}
		switch row {
		case 0:
			return Rect(x, cut, t, h-cut, l.Paint)
		case 2:
			return Rect(x, 0, t, h-cut, l.Paint)
		}
		return Rect(x, 0, t, h, l.Paint)
	}
	return ""
}
