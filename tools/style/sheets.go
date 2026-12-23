package style

// Sheets are the surfaces content stands on: popups, notices, tips and widgets.

const radius = 5

func sheetFrame(fill Paint) Frame {
	return Frame{Corner: 8, Center: 8, Layers: []Layer{
		{Paint: fill, Radius: radius},
		{Paint: hairline, Radius: radius, Ring: 1},
	}}
}

func (d *Doc) sheet(fill Paint, margin float64, shadow Shadow) {
	d.Frame("", sheetFrame(fill))
	d.Hint("hint-stretch-borders", 4, 4)
	d.Margins("", margin, margin, margin, margin)
	d.Frame("mask-", Frame{Corner: 8, Center: 8, Layers: []Layer{{Paint: sheet, Radius: radius}}})
	d.Shadow("shadow-", shadow)
}

func dialog(d *Doc)  { d.sheet(sheet, 10, Shadow{Blur: 40, Down: 12, Opacity: 0.3}) }
func tooltip(d *Doc) { d.sheet(sheet, 8, Shadow{Blur: 14, Down: 4, Opacity: 0.24}) }

// widget is the background of a widget on the desktop. Its shadow is drawn by the style, inside the
// room that the insets give.
func widget(d *Doc) {
	d.sheet(sheet, 14, Shadow{Blur: 24, Down: 6, Opacity: 0.24})
}

func translucentWidget(d *Doc) {
	d.sheet(Paint{"TooltipBackground", 0.86}, 12, Shadow{Blur: 24, Down: 6, Opacity: 0.18})
}

// panel is invisible: the strip stands on the horizon line and has no background of its own.
func panel(d *Doc) {
	none := Frame{Corner: 1, Center: 4, Layers: []Layer{{Paint: clear}}}
	d.Frame("", none)
	d.Hint("hint-stretch-borders", 4, 4)
	d.Margins("", 0, 0, 0, 0)
	d.Frame("thick-", none)
	d.Margins("thick-", 0, 0, 0, 0)
	d.Frame("mask-", none)
}

// heading is the top or bottom row of a popup, set apart by a hairline.
func heading(d *Doc) {
	d.Frame("header-", Frame{Corner: 6, Center: 6, Layers: []Layer{{Paint: hairline, Side: "bottom", Width: 1}}})
	d.Frame("footer-", Frame{Corner: 6, Center: 6, Layers: []Layer{{Paint: hairline, Side: "top", Width: 1}}})
	d.Hint("hint-stretch-borders", 4, 4)
	d.Margins("", 6, 6, 6, 6)
}

func toolbar(d *Doc) {
	d.Frame("", Frame{Corner: 6, Center: 6, Layers: []Layer{{Paint: hairline, Side: "bottom", Width: 1}}})
	d.Hint("hint-stretch-borders", 4, 4)
	d.Margins("", 6, 6, 6, 6)
}

func groupFrame(d *Doc) {
	line := Layer{Paint: hairline, Radius: radius, Ring: 1}
	d.Frame("plain-", Frame{Corner: 6, Center: 6, Layers: []Layer{line}})
	d.Frame("raised-", Frame{Corner: 6, Center: 6, Layers: []Layer{{Paint: Paint{"Text", 0.04}, Radius: radius}, line}})
	d.Frame("sunken-", Frame{Corner: 6, Center: 6, Layers: []Layer{line}})
	d.Hint("hint-stretch-borders", 4, 4)
	for _, p := range []string{"plain-", "raised-", "sunken-"} {
		d.Margins(p, 8, 8, 8, 8)
	}
}

func scrollFrame(d *Doc) {
	d.Frame("border-", Frame{Corner: 2, Center: 6, Layers: []Layer{{Paint: hairline, Ring: 1}}})
	d.Hint("hint-stretch-borders", 4, 4)
}

func separator(d *Doc) {
	d.Element("vertical-line", 1, 16, Rect(0, 0, 1, 16, hairline))
	d.Element("horizontal-line", 16, 1, Rect(0, 0, 16, 1, hairline))
}
