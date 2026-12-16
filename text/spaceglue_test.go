package text

import (
	"testing"

	"github.com/go-fonts/latin-modern/lmmono10regular"
	"github.com/go-fonts/latin-modern/lmroman10regular"
	"github.com/tdewolff/font"
)

// A monospaced font's space is rigid, as in TeX's cmtt; a proportional
// font's space stretches and shrinks.
func TestSpaceGlueMonospace(t *testing.T) {
	for _, c := range []struct {
		name  string
		data  []byte
		rigid bool
	}{
		{"lmmono10", lmmono10regular.TTF, true},
		{"lmroman10", lmroman10regular.TTF, false},
	} {
		sfnt, err := font.ParseSFNT(c.data, 0)
		if err != nil {
			t.Fatal(err)
		}
		glyphs := []Glyph{
			{SFNT: sfnt, Size: 10, Text: "a", XAdvance: 500},
			{SFNT: sfnt, Size: 10, Text: " ", XAdvance: 500},
			{SFNT: sfnt, Size: 10, Text: "b", XAdvance: 500},
		}
		w, y, z := SpaceGlue(glyphs, 1)
		if w <= 0 {
			t.Fatalf("%s: space width %v", c.name, w)
		}
		if rigid := y == 0 && z == 0; rigid != c.rigid {
			t.Errorf("%s: stretch %v, shrink %v; want rigid=%v", c.name, y, z, c.rigid)
		}
	}
}
