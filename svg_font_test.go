package canvas

import (
	"strings"
	"testing"

	"github.com/tdewolff/test"
)

func TestParseFontFamilyList(t *testing.T) {
	var tests = []struct {
		list  string
		names []string
	}{
		{"serif", []string{"serif"}},
		{"Helvetica,sans-Serif", []string{"Helvetica", "sans-Serif"}},
		{`"Helvetica Neue", 'Arial' , sans-serif`, []string{"Helvetica Neue", "Arial", "sans-serif"}},
		{" , ,", nil},
	}
	for _, tt := range tests {
		t.Run(tt.list, func(t *testing.T) {
			test.T(t, parseFontFamilyList(tt.list), tt.names)
		})
	}
}

// A font that can't be found is an error, not a panic, and the rest of the
// drawing survives.
func TestParseSVGMissingFont(t *testing.T) {
	svg := `<svg width="100" height="20"><rect width="10" height="10"/><text x="0" y="15" font-family="No Such Font Anywhere">hi</text></svg>`
	c, err := ParseSVG(strings.NewReader(svg))
	if err == nil || !strings.Contains(err.Error(), "No Such Font Anywhere") {
		t.Fatalf("err = %v, want one naming the font", err)
	}
	if c == nil || c.Empty() {
		t.Fatal("the shapes before the text should still be drawn")
	}
}

// SVGOptions.Font is asked for each name of the list in order, unquoted, and
// the first family it returns draws the text.
func TestParseSVGWithFont(t *testing.T) {
	family := NewFontFamily("dejavu")
	if err := family.LoadFontFile("resources/DejaVuSerif.ttf", FontRegular); err != nil {
		t.Fatal(err)
	}
	var asked []string
	opts := SVGOptions{Font: func(name string) *FontFamily {
		asked = append(asked, name)
		if name == "sans-serif" {
			return family
		}
		return nil
	}}
	svg := `<svg width="100" height="20"><text x="0" y="15" font-family="'No Such Font', sans-serif">hi</text><text x="0" y="15" font-family="'No Such Font', sans-serif">again</text></svg>`
	c, err := ParseSVGWith(strings.NewReader(svg), opts)
	test.Error(t, err)
	test.T(t, asked, []string{"No Such Font", "sans-serif"}) // the second text reuses the lookup
	if c.Empty() {
		t.Fatal("no text drawn")
	}
}
