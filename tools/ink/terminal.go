package ink

import (
	"bytes"
	"fmt"

	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Colours of the terminal in the order the standard gives them.
var ansi = []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

// table returns the eight normal and the eight bright colours.
func (i Inks) table() (normal, bright [8]tokens.Color) {
	normal = [8]tokens.Color{{}, i.Red, i.Green, i.Yellow, i.Blue, i.Magenta, i.Cyan, {}}
	for n := 1; n < 7; n++ {
		bright[n] = i.strong(normal[n])
	}
	// Bright black is the grey of comments and suggestions, so it must be readable like the others.
	bright[0] = i.Quiet
	if i.dark {
		normal[0], normal[7], bright[7] = i.wash(i.Text, 0.12), i.Text2, i.Text
		return normal, bright
	}
	// By day programs that write in white expect a dark window; a grey keeps their text visible.
	normal[0], normal[7], bright[7] = i.Text, scheme.Readable(i.wash(i.Text, 0.4), i.Paper, i.Text, scheme.TextContrast), i.Quiet
	return normal, bright
}

// Terminal writes the colours for Alacritty.
func (i Inks) Terminal() []byte {
	var b bytes.Buffer
	line := func(key string, c tokens.Color) { fmt.Fprintf(&b, "%s = \"%s\"\n", key, c.Hex()) }
	pair := func(group string, fg, bg tokens.Color) {
		fmt.Fprintf(&b, "\n[colors.%s]\nforeground = \"%s\"\nbackground = \"%s\"\n", group, fg.Hex(), bg.Hex())
	}
	fmt.Fprintf(&b, "# %s. Generated from tokens.json by tools/halegen. Do not edit.\n\n[colors.primary]\n", i.Name)
	line("background", i.Paper)
	line("foreground", i.Text)
	line("dim_foreground", i.Quiet)

	fmt.Fprintf(&b, "\n[colors.cursor]\ntext = \"%s\"\ncursor = \"%s\"\n", i.Paper.Hex(), i.Accent.Hex())
	fmt.Fprintf(&b, "\n[colors.vi_mode_cursor]\ntext = \"%s\"\ncursor = \"%s\"\n", i.Paper.Hex(), i.Text2.Hex())
	fmt.Fprintf(&b, "\n[colors.selection]\ntext = \"CellForeground\"\nbackground = \"%s\"\n", i.wash(i.Accent, 0.3).Hex())
	pair("search.matches", i.Text, i.wash(i.Accent, 0.3))
	pair("search.focused_match", i.Paper, i.Accent)
	pair("hints.start", i.Paper, i.Accent)
	pair("hints.end", i.Text, i.wash(i.Accent, 0.3))
	pair("line_indicator", i.Paper, i.Text2)
	pair("footer_bar", i.Text, i.wash(i.Text, 0.1))

	normal, bright := i.table()
	for _, set := range []struct {
		name    string
		colours [8]tokens.Color
	}{{"normal", normal}, {"bright", bright}} {
		fmt.Fprintf(&b, "\n[colors.%s]\n", set.name)
		for n, c := range set.colours {
			line(ansi[n], c)
		}
	}
	return b.Bytes()
}
