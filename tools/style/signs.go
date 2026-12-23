package style

// Signs: switches, sliders, bars and marks.

// slider: the part that is reached is heavy, the rest thin.
func slider(d *Doc) {
	d.bar("groove-", border, 2)
	d.bar("groove-highlight-", focus, 4)
	d.Hint("hint-handle-size", 18, 18)
	for _, o := range []string{"horizontal-", "vertical-"} {
		d.Element(o+"slider-handle", 18, 18, Disc(9, 9, 7, ink))
		d.Element(o+"slider-hover", 18, 18, Disc(9, 9, 9, Paint{"Text", 0.18}))
		d.Element(o+"slider-focus", 24, 24, Circle(12, 12, 11, 2, focus))
		d.Element(o+"slider-shadow", 18, 18)
	}
	d.Hint("hint-stretch-borders", 4, 4)
}

// bar adds a frame that is 4 high (or wide) altogether with a line of the given weight in its middle.
func (d *Doc) bar(prefix string, p Paint, weight float64) {
	d.Frame(prefix, Frame{Corner: 2, Center: 2, Layers: []Layer{{Paint: p, Inset: (4 - weight) / 2}}})
}

func meter(d *Doc) {
	d.bar("bar-inactive-", border, 2)
	d.bar("bar-active-", focus, 4)
	d.Hint("hint-bar-size", 4, 4)
	d.Hint("hint-stretch-borders", 4, 4)
}

func scrollBar(d *Doc) {
	d.Frame("slider-", Frame{Corner: 2, Center: 4, Layers: []Layer{{Paint: Paint{"Text", 0.3}, Radius: 2}}})
	d.Frame("mouseover-slider-", Frame{Corner: 2, Center: 4, Layers: []Layer{{Paint: inkSoft, Radius: 2}}})
	d.Frame("background-horizontal-", Frame{Corner: 2, Center: 4, Layers: []Layer{{Paint: Paint{"Text", 0.08}, Radius: 2}}})
	d.Frame("background-vertical-", Frame{Corner: 2, Center: 4, Layers: []Layer{{Paint: Paint{"Text", 0.08}, Radius: 2}}})
	for _, p := range []string{"slider-", "mouseover-slider-", "background-horizontal-", "background-vertical-"} {
		d.Insets(p, 4)
	}
	d.Hint("hint-scrollbar-size", 4, 4)
	d.Hint("hint-stretch-borders", 4, 4)
}

// toggle is a switch: a disc on a line. Off it is hollow and at the left end, on it is full.
func toggle(d *Doc) {
	for _, s := range []struct {
		prefix string
		p      Paint
		w      float64
	}{{"inactive-", border, 2}, {"active-", focus, 2}} {
		y := (18 - s.w) / 2
		d.Element(s.prefix+"left", 4, 18, Rect(0, y, 4, s.w, s.p))
		d.Element(s.prefix+"center", 8, 18, Rect(0, y, 8, s.w, s.p))
		d.Element(s.prefix+"right", 4, 18, Rect(0, y, 4, s.w, s.p))
	}
	d.Hint("hint-stretch-borders", 4, 4)
	d.Hint("hint-bar-size", 36, 18)
	paper := Paint{"TooltipBackground", 1}
	d.Element("handle", 16, 16, Disc(8, 8, 7.5, paper), Circle(8, 8, 8, 2, inkSoft))
	d.Element("handle-hover", 16, 16, Disc(8, 8, 8, ink))
	d.Element("handle-pressed", 16, 16, Disc(8, 8, 8, ink))
	d.Element("handle-active", 16, 16, Disc(8, 8, 8, focus))
	d.Element("handle-focus", 24, 24, Circle(12, 12, 11, 2, focus))
	d.Element("handle-shadow", 16, 16)
}

func radio(d *Doc) {
	d.Hint("hint-size", 16, 16)
	d.Element("normal", 16, 16, Disc(8, 8, 8, block), Circle(8, 8, 8, 1, inkSoft))
	d.Element("shadow", 16, 16)
	d.Element("checked", 16, 16, Circle(8, 8, 8, 1.5, focus))
	d.Element("hover", 16, 16, Circle(8, 8, 8, 1.5, ink))
	d.Element("focus", 22, 22, Circle(11, 11, 11, 2, focus))
	d.Element("symbol", 16, 16, Disc(8, 8, 3.5, ink))
}

func marks(d *Doc) {
	d.Element("checkbox", 16, 16, Line(2, ink, 4, 8.5, 7, 11.5, 12.5, 4.5))
	d.Element("radiobutton", 16, 16, Disc(8, 8, 3.5, ink))
}

func roundButton(d *Doc) {
	for _, s := range []struct {
		prefix string
		size   float64
	}{{"", 32}, {"16-16-", 16}, {"22-22-", 22}, {"24-24-", 24}} {
		c := s.size / 2
		d.Element(s.prefix+"normal", s.size, s.size, Disc(c, c, c, block))
		d.Element(s.prefix+"hover", s.size, s.size, Disc(c, c, c, blockMid))
		d.Element(s.prefix+"pressed", s.size, s.size, Disc(c, c, c, chosen))
		d.Element(s.prefix+"focus", s.size, s.size, Circle(c, c, c, 2, focus))
	}
}

func arrows(d *Doc) {
	d.Element("down-arrow", 12, 12, Line(1.5, ink, 2.5, 4.25, 6, 7.75, 9.5, 4.25))
	d.Element("up-arrow", 12, 12, Line(1.5, ink, 2.5, 7.75, 6, 4.25, 9.5, 7.75))
	d.Element("left-arrow", 12, 12, Line(1.5, ink, 7.75, 2.5, 4.25, 6, 7.75, 9.5))
	d.Element("right-arrow", 12, 12, Line(1.5, ink, 4.25, 2.5, 7.75, 6, 4.25, 9.5))
}

func busy(d *Doc) {
	d.Element("busywidget", 48, 48, workingRing(48, 2, ring)...)
	d.Element("22-22-busywidget", 22, 22, workingRing(22, 1.5, ring)...)
	d.Element("16-16-busywidget", 16, 16, workingRing(16, 1.25, ring)...)
	d.Element("stopped", 48, 48, Circle(24, 24, 24, 2, ring))
}

// clock is the analogue clock: the ring and three hands, all pointing up as KDE turns them.
func clock(d *Doc) {
	const s, c = 200.0, 100.0
	face := []string{Disc(c, c, c, sheet), Circle(c, c, c-1, 3, ring)}
	d.Element("ClockFace", s, s, face...)
	d.Element("HourHand", 8, 58, Line(6, ink, 4, 4, 4, 54))
	d.Element("MinuteHand", 6, 88, Line(3, ink, 3, 3, 3, 85))
	d.Element("SecondHand", 4, 100, Line(1.5, focus, 2, 2, 2, 98))
	d.Element("HandCenterScrew", 10, 10, Disc(5, 5, 5, ink))
	d.Element("Glass", s, s)
}
