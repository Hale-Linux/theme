package tokens

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	k, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if k.Radius != 5 || k.Line.Focus != 4 || k.Moods.Night.Text.Hex() != "#ece9e3" {
		t.Errorf("unexpected values: %+v", k)
	}
}

// The brand repository owns the file. When it lies next to this one the copies must be the same.
func TestSameAsBrand(t *testing.T) {
	theirs, err := os.ReadFile("../../../brand/tokens.json")
	if err != nil {
		t.Skip("the brand repository is not next to this one")
	}
	if !bytes.Equal(theirs, raw) {
		t.Error("tools/tokens/tokens.json differs from ../brand/tokens.json; copy it again")
	}
}

func TestColors(t *testing.T) {
	c, err := Parse("#B08D5742")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Over(Color{30, 32, 36, 255}).Hex(); got != "#443c31" {
		t.Errorf("selection over base = %s", got)
	}
	white, black := Color{255, 255, 255, 255}, Color{0, 0, 0, 255}
	if r := Contrast(white, black); math.Abs(r-21) > 0.01 {
		t.Errorf("white on black = %v", r)
	}
	for _, bad := range []string{"", "#12", "123456", "#GG0000", "#1234567"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if got := Number(0.30000001); got != "0.3" {
		t.Errorf("Number = %s", got)
	}
}
