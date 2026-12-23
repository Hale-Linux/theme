package tokens

import (
	"math"
	"testing"
)

func TestKinKeepsLightness(t *testing.T) {
	k, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []Color{k.Moods.Night.Red, k.Moods.Night.Green, k.Moods.Day.Red, k.Moods.Day.Green} {
		want, _, _ := c.oklab()
		for hue := 0.0; hue < 360; hue += 30 {
			kin := Kin(c, hue)
			l, a, b := kin.oklab()
			if math.Abs(l-want) > 0.01 {
				t.Errorf("%s at %v is %s: lightness %.3f instead of %.3f", c.Hex(), hue, kin.Hex(), l, want)
			}
			if d := math.Remainder(math.Atan2(b, a)*180/math.Pi-hue, 360); math.Abs(d) > 6 {
				t.Errorf("%s at %v is %s, off by %.1f degrees", c.Hex(), hue, kin.Hex(), d)
			}
		}
	}
}
