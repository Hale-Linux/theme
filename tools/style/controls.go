package style

// Controls: weight speaks. What rests is thin, what has the focus is heavy.

func flat(l ...Layer) Frame { return Frame{Corner: 6, Center: 6, Layers: l} }

// button is a quiet block. It has no outline: a box around a word is a key of the keyboard.
func button(d *Doc) {
	d.Frame("normal-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("mask-normal-", flat(Layer{Paint: ink, Radius: radius}))
	d.Frame("hover-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("pressed-", flat(Layer{Paint: chosen, Radius: radius}, Layer{Paint: Paint{"ViewFocus", 0.6}, Radius: radius, Ring: 1}))
	d.Frame("toolbutton-hover-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("toolbutton-pressed-", flat(Layer{Paint: blockMid, Radius: radius}))
	d.Hint("hint-stretch-borders", 4, 4)
	for _, p := range []string{"normal-", "pressed-"} {
		d.Margins(p, 6, 10, 6, 10)
	}
	d.Margins("toolbutton-hover-", 6, 6, 6, 6)
	d.Margins("toolbutton-pressed-", 6, 6, 6, 6)
	d.Margins("hover-", 0, 0, 0, 0)
	// The focus ring lies one pixel outside the button, so that it does not touch what is in it.
	for _, p := range []string{"focus-", "toolbutton-focus-"} {
		d.Frame(p, Frame{Corner: 8, Center: 6, Layers: []Layer{{Paint: focus, Radius: radius + 1, Ring: 2}}})
		d.Margins(p, 1, 1, 1, 1)
	}
}

// field is a line to write on.
func field(d *Doc) {
	line := func(p Paint, w float64) Frame {
		return Frame{Corner: 6, Center: 6, Layers: []Layer{{Paint: clear}, {Paint: p, Side: "bottom", Width: w}}}
	}
	d.Frame("base-", line(border, 2))
	d.Frame("hover-", line(border, 2))
	d.Frame("focus-", line(focus, 4))
	d.Frame("focusframe-", line(focus, 4))
	d.Hint("hint-stretch-borders", 4, 4)
	d.Hint("hint-focus-over-base", 4, 4)
	d.Margins("base-", 4, 4, 8, 4)
	for _, p := range []string{"hover-", "focus-", "focusframe-"} {
		d.Margins(p, 0, 0, 0, 0)
	}
}

func row(d *Doc) {
	d.Frame("normal-", flat(Layer{Paint: clear}))
	d.Frame("hover-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("pressed-", flat(Layer{Paint: chosen, Radius: radius}))
	d.Frame("section-", flat(Layer{Paint: clear}))
	d.Element("separator", 16, 1, Rect(0, 0, 16, 1, hairline))
	d.Hint("hint-stretch-borders", 4, 4)
	for _, p := range []string{"normal-", "hover-", "pressed-", "section-"} {
		d.Margins(p, 6, 8, 6, 8)
	}
}

func item(d *Doc) {
	d.Frame("normal-", flat(Layer{Paint: clear}))
	d.Frame("hover-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("selected-", flat(Layer{Paint: chosen, Radius: radius}))
	d.Frame("selected+hover-", flat(Layer{Paint: chosen, Radius: radius}, Layer{Paint: Paint{"Text", 0.05}, Radius: radius}))
	d.Hint("hint-stretch-borders", 4, 4)
}

func menuItem(d *Doc) {
	d.Frame("normal-", flat(Layer{Paint: clear}))
	d.Frame("hover-", flat(Layer{Paint: block, Radius: radius}))
	d.Frame("pressed-", flat(Layer{Paint: chosen, Radius: radius}))
	d.Hint("hint-stretch-borders", 4, 4)
	for _, p := range []string{"normal-", "hover-", "pressed-"} {
		d.Margins(p, 4, 10, 4, 10)
	}
}

// tabs: the chosen word is underlined, wherever the tabs are.
func tabs(d *Doc) {
	d.Frame("north-active-tab-", flat(Layer{Paint: clear}, Layer{Paint: focus, Side: "bottom", Width: 3}))
	d.Margins("north-active-tab-", 8, 10, 8, 10)
	// The others also mark the open sheet of the tray in a strip at the bottom, left or right. While
	// nothing is open Plasma can leave the mark there without a length, so its corners stay empty.
	for _, t := range []struct{ prefix, side string }{{"south-", "bottom"}, {"west-", "right"}, {"east-", "left"}} {
		p := t.prefix + "active-tab-"
		d.Frame(p, Frame{Corner: 3, Center: 6, Layers: []Layer{{Paint: clear}, {Paint: focus, Side: t.side, Width: 3, Radius: 3}}})
		if t.side == "bottom" {
			d.Margins(p, 8, 0, 8, 0)
		} else {
			d.Margins(p, 0, 10, 0, 10)
		}
	}
	d.Hint("hint-stretch-borders", 4, 4)
}

// tasks: the program in use stands on a heavy line, the others on a thin one. The line is on the
// side of the screen's edge.
func tasks(d *Doc) {
	for _, t := range []struct{ prefix, side string }{{"", "bottom"}, {"north-", "top"}, {"west-", "left"}, {"east-", "right"}} {
		under := func(p Paint, w float64) Layer { return Layer{Paint: p, Side: t.side, Width: w} }
		d.Frame(t.prefix+"normal-", flat(Layer{Paint: clear}, under(border, 2)))
		d.Frame(t.prefix+"hover-", flat(Layer{Paint: block, Radius: radius}, under(inkSoft, 2)))
		d.Frame(t.prefix+"focus-", flat(Layer{Paint: clear}, under(focus, 4)))
		d.Frame(t.prefix+"attention-", flat(Layer{Paint: Paint{"NeutralText", 0.14}}, under(notice, 4)))
		d.Frame(t.prefix+"minimized-", flat(Layer{Paint: clear}))
		d.Frame(t.prefix+"progress-", flat(Layer{Paint: chosen}))
	}
	d.Hint("hint-stretch-borders", 4, 4)
	d.Margins("normal-", 4, 4, 4, 4)
	d.Element("group-expander-top", 8, 8, Line(1.5, inkSoft, 2, 5.5, 4, 3, 6, 5.5))
	d.Element("group-expander-bottom", 8, 8, Line(1.5, inkSoft, 2, 2.5, 4, 5, 6, 2.5))
	d.Element("group-expander-left", 8, 8, Line(1.5, inkSoft, 5.5, 2, 3, 4, 5.5, 6))
	d.Element("group-expander-right", 8, 8, Line(1.5, inkSoft, 2.5, 2, 5, 4, 2.5, 6))
}

func pager(d *Doc) {
	f := func(fill, line Paint) Frame {
		return Frame{Corner: 4, Center: 6, Layers: []Layer{{Paint: fill, Radius: 2}, {Paint: line, Radius: 2, Ring: 1}}}
	}
	d.Frame("normal-", f(clear, border))
	d.Frame("hover-", f(block, inkSoft))
	d.Frame("active-", f(chosen, focus))
	d.Hint("hint-stretch-borders", 4, 4)
}
