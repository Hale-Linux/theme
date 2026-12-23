package style

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

func files(t *testing.T) map[string][]byte {
	t.Helper()
	tk, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	return Files(scheme.Both(tk)[0])
}

func TestFilesAreValid(t *testing.T) {
	colour := regexp.MustCompile(`#[0-9a-fA-F]{3,8}`)
	for name, data := range files(t) {
		ids := map[string]bool{}
		dec := xml.NewDecoder(bytes.NewReader(data))
		root := ""
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			el, ok := tok.(xml.StartElement)
			if !ok {
				continue
			}
			if root == "" {
				root = el.Name.Local
			}
			for _, a := range el.Attr {
				switch a.Name.Local {
				case "id":
					if ids[a.Value] {
						t.Errorf("%s: id %q is used twice", name, a.Value)
					}
					ids[a.Value] = true
				case "fill", "stroke", "stop-color":
					// Colours belong to the scheme; only shadows and the invisible bounds are fixed.
					if colour.MatchString(a.Value) && a.Value != "#000" && a.Value != shadowColor {
						t.Errorf("%s: fixed colour %s", name, a.Value)
					}
				}
				if strings.Contains(a.Value, "NaN") || strings.Contains(a.Value, "Inf") {
					t.Errorf("%s: %s is not a number", name, a.Name.Local)
				}
			}
		}
		if root != "svg" {
			t.Errorf("%s: root element %q", name, root)
		}
		// Every class that is used has a colour in the style sheet.
		for _, m := range regexp.MustCompile(`class="(ColorScheme-\w+)"`).FindAllSubmatch(data, -1) {
			if !bytes.Contains(data, []byte("."+string(m[1])+"{color:#")) {
				t.Errorf("%s: %s has no colour", name, m[1])
			}
		}
	}
}

func elements(data []byte) (ids []string) {
	for _, m := range regexp.MustCompile(`<g id="([^"]+)"`).FindAllSubmatch(data, -1) {
		ids = append(ids, string(m[1]))
	}
	return ids
}

// The names Plasma 6.8 asks for. A missing part shows up as a hole in a frame or as a shape of
// Plasma's own style.
func TestElementsPlasmaAsksFor(t *testing.T) {
	frames := map[string][]string{
		"dialogs/background":            {"", "mask-", "shadow-"},
		"solid/dialogs/background":      {"", "mask-", "shadow-"},
		"widgets/background":            {"", "mask-", "shadow-"},
		"widgets/translucentbackground": {"", "shadow-"},
		"widgets/tooltip":               {"", "mask-", "shadow-"},
		"widgets/panel-background":      {"", "mask-", "thick-"},
		"widgets/plasmoidheading":       {"header-", "footer-"},
		"widgets/button":                {"normal-", "hover-", "pressed-", "focus-", "toolbutton-hover-", "toolbutton-pressed-", "toolbutton-focus-"},
		"widgets/lineedit":              {"base-", "hover-", "focus-", "focusframe-"},
		"widgets/listitem":              {"normal-", "hover-", "pressed-", "section-"},
		"widgets/viewitem":              {"normal-", "hover-", "selected-", "selected+hover-"},
		"widgets/menubaritem":           {"normal-", "hover-", "pressed-"},
		"widgets/tabbar":                {"north-active-tab-", "south-active-tab-", "east-active-tab-", "west-active-tab-"},
		"widgets/tasks":                 {"normal-", "hover-", "focus-", "attention-", "minimized-", "progress-", "north-focus-", "west-focus-", "east-focus-"},
		"widgets/slider":                {"groove-", "groove-highlight-"},
		"widgets/scrollbar":             {"slider-", "mouseover-slider-", "background-vertical-", "background-horizontal-"},
		"widgets/bar_meter_horizontal":  {"bar-inactive-", "bar-active-"},
		"widgets/frame":                 {"plain-", "raised-", "sunken-"},
		"widgets/pager":                 {"normal-", "hover-", "active-"},
	}
	single := map[string][]string{
		"widgets/switch":       {"inactive-left", "inactive-center", "active-right", "handle", "handle-hover", "handle-focus", "hint-bar-size"},
		"widgets/slider":       {"horizontal-slider-handle", "vertical-slider-focus", "hint-handle-size"},
		"widgets/radiobutton":  {"normal", "checked", "hover", "focus", "symbol", "shadow", "hint-size"},
		"widgets/checkmarks":   {"checkbox", "radiobutton"},
		"widgets/busywidget":   {"busywidget", "stopped", "16-16-busywidget", "22-22-busywidget"},
		"widgets/arrows":       {"up-arrow", "down-arrow", "left-arrow", "right-arrow"},
		"widgets/line":         {"vertical-line", "horizontal-line"},
		"widgets/lineedit":     {"hint-focus-over-base"},
		"widgets/actionbutton": {"normal", "hover", "pressed", "focus"},
		"widgets/clock":        {"ClockFace", "HourHand", "MinuteHand", "SecondHand", "HandCenterScrew", "Glass"},
		"dialogs/background":   {"hint-top-margin", "shadow-hint-bottom-margin"},
	}
	all := files(t)
	for name, prefixes := range frames {
		have := elements(all[name+".svg"])
		for _, p := range prefixes {
			for _, part := range parts {
				if !slices.Contains(have, p+part.name) {
					t.Errorf("%s has no %s%s", name, p, part.name)
				}
			}
		}
	}
	for name, ids := range single {
		have := elements(all[name+".svg"])
		for _, id := range ids {
			if !slices.Contains(have, id) {
				t.Errorf("%s has no %s", name, id)
			}
		}
	}
}

func TestShadowEndsSoftly(t *testing.T) {
	var d Doc
	d.Shadow("shadow-", Shadow{Blur: 40, Down: 12, Opacity: 0.3})
	stops := regexp.MustCompile(`offset="1" stop-color="[^"]+" stop-opacity="([^"]+)"`).FindAllStringSubmatch(d.defs.String(), -1)
	if len(stops) != 8 {
		t.Fatalf("%d gradients, want 8", len(stops))
	}
	for _, s := range stops {
		if s[1] != "0" {
			t.Errorf("the shadow stops at %s instead of 0", s[1])
		}
	}
}
