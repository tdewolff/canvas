package canvas

import (
	"math"
	"testing"
)

// An accent sits over its nucleus. TeX's accent characters were drawn from
// Unicode combining marks, which have no advance and lie left of the origin,
// so \hat a put the hat to the left of the a.
func TestLaTeXAccentOverNucleus(t *testing.T) {
	for _, acc := range []string{`\hat`, `\tilde`, `\bar`, `\dot`, `\ddot`, `\check`, `\breve`, `\acute`, `\grave`, `\vec`} {
		p, err := ParseLaTeX(acc + ` a`)
		if err != nil {
			t.Fatal(err)
		}
		// Split the ink: the a sits on the baseline, the accent above it.
		all := p.Bounds()
		var nucleus, accent Rect
		var haveN, haveA bool
		for _, part := range p.Split() {
			b := part.Bounds()
			if b.Y0 < all.Y0+0.2*all.H() {
				nucleus, haveN = union(nucleus, b, haveN), true
			} else {
				accent, haveA = union(accent, b, haveA), true
			}
		}
		if !haveN || !haveA {
			t.Fatalf("%s a: couldn't find both the a and the accent", acc)
		}
		if cx := (accent.X0 + accent.X1) / 2; cx < nucleus.X0 || nucleus.X1 < cx {
			t.Errorf("%s a: accent centred at x=%.2f, outside the a's [%.2f, %.2f]", acc, cx, nucleus.X0, nucleus.X1)
		}
	}
}

// Extensible parenthesis pieces grow in height only: their advance stays the
// TFM width (0.875 em), so they don't reach into what they enclose.
func TestLaTeXParenPieceWidth(t *testing.T) {
	fonts := newFonts()
	f := fonts.Get("cmex10", 1.0)
	em := 10.0 * mmPerPt // 1 em of a 10 pt font, in mm
	for _, c := range []uint32{0x30, 0x31, 0x40, 0x41, 0x42, 0x43} {
		p := &Path{}
		adv := f.Draw(p, 0, 0, c)
		if want := 0.875 * em; math.Abs(adv-want) > 0.02*want {
			t.Errorf("cmex %#x: advance %.3f mm, want the TFM width %.3f", c, adv, want)
		}
		if b := p.Bounds(); b.X1 > adv*1.01 {
			t.Errorf("cmex %#x: ink reaches %.3f mm, past the advance %.3f", c, b.X1, adv)
		}
	}
}

func union(r, b Rect, have bool) Rect {
	if !have {
		return b
	}
	return r.Add(b)
}
