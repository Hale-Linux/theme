package qml

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/theme/tools/tokens"
)

// The library must hold every colour of both moods in the form QML reads, #RRGGBB or #AARRGGBB.
func TestTokensHoldBothMoods(t *testing.T) {
	js, err := Tokens(tokens.Raw())
	if err != nil {
		t.Fatal(err)
	}
	text := string(js)
	if !strings.Contains(text, ".pragma library") {
		t.Error("the library would be loaded once per file")
	}
	colour := regexp.MustCompile(`^#([0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	for _, mood := range []string{"night", "day"} {
		m := constantOf[map[string]string](t, text, mood)
		for _, name := range []string{"sky", "text", "text2", "text3", "ring", "accent", "accentText", "red", "orange", "action", "onAction", "border"} {
			if !colour.MatchString(m[name]) {
				t.Errorf("%s.%s is %q", mood, name, m[name])
			}
		}
	}
	// 8 digits are RRGGBBAA in tokens.json and AARRGGBB in QML.
	if night := constantOf[map[string]string](t, text, "night"); len(night["selection"]) != 9 || !strings.EqualFold(night["selection"][3:], "B08D57") {
		t.Errorf("night.selection is %q", night["selection"])
	}
}

func TestTokensHoldSizes(t *testing.T) {
	js, err := Tokens(tokens.Raw())
	if err != nil {
		t.Fatal(err)
	}
	for name, keys := range map[string][]string{
		"type":   {"heading", "text", "mono", "tracking"},
		"line":   {"rest", "focus", "hairline"},
		"ring":   {"openAt", "openGap", "workingArc", "workingWeight", "turnSeconds", "brokenAngle", "brokenSlip", "brokenApart"},
		"motion": {"quick", "normal", "slow"},
	} {
		m := constantOf[map[string]any](t, string(js), name)
		for _, k := range keys {
			if m[k] == nil {
				t.Errorf("%s.%s is missing", name, k)
			}
		}
	}
}

func TestTokensRefuseBrokenInput(t *testing.T) {
	for _, raw := range []string{"", "{}", `{"moods":{"night":{"sky":"not a colour"}}}`} {
		if _, err := Tokens([]byte(raw)); err == nil {
			t.Errorf("no error for %q", raw)
		}
	}
}

func constantOf[T any](t *testing.T, js, name string) T {
	t.Helper()
	var v T
	_, rest, ok := strings.Cut(js, "const "+name+" = ")
	if !ok {
		t.Fatalf("no constant %q", name)
	}
	if err := json.NewDecoder(strings.NewReader(rest)).Decode(&v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}
