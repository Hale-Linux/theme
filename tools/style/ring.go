package style

import (
	"fmt"
	"math"
	"strings"
)

// workingRing is the ring of the brand while something is going on: a thin circle with a heavy part
// that grows from a thin tail to a round head and stays inside the circle.
func workingRing(d, stroke float64, p Paint) []string {
	const (
		steps  = 32
		length = 150 // degrees
		head   = -40 // where it ends, up and to the right
	)
	c := d / 2
	full := stroke * 2.8
	at := func(r, deg float64) string {
		s, co := math.Sincos(deg * math.Pi / 180)
		return num(c+r*co) + " " + num(c+r*s)
	}
	weight := func(t float64) float64 { return stroke*.9 + (full-stroke*.9)*math.Pow(t, 1.15) }
	half := weight(1) / 2
	end := head - half/(c-half)*180/math.Pi
	var outer, inner []string
	for i := 0; i <= steps; i++ {
		t := float64(i) / steps
		a := end - length*(1-t)
		outer = append(outer, at(c, a))
		inner = append(inner, at(c-weight(t), a))
	}
	var b strings.Builder
	b.WriteString("M" + strings.Join(outer, "L"))
	fmt.Fprintf(&b, "A%s %s 0 0 1 %s", num(half), num(half), inner[steps])
	for i := steps - 1; i >= 0; i-- {
		b.WriteString("L" + inner[i])
	}
	b.WriteString("Z")
	thin := p
	thin.Opacity *= 0.45
	return []string{Circle(c, c, c, stroke, thin), Fill(b.String(), p)}
}
