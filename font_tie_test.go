package canvas

import (
	"testing"

	"github.com/tdewolff/test"
)

func TestFontFamilyFaceTieIsDeterministic(t *testing.T) {
	// SemiBold is equally close to Regular and Bold (sub- and superscripts
	// request it); the choice must not depend on map iteration order, which
	// made the same document use different fonts from run to run.
	family := NewFontFamily("dejavu")
	if err := family.LoadFontFile("resources/DejaVuSerif.ttf", FontRegular); err != nil {
		test.Error(t, err)
	}
	if err := family.LoadFontFile("resources/DejaVuSerif.ttf", FontBold); err != nil {
		test.Error(t, err)
	}
	want := family.Face(12.0, Black, FontSemiBold).Font
	for i := 0; i < 50; i++ {
		test.T(t, family.Face(12.0, Black, FontSemiBold).Font == want, true, "same font every time")
	}
	test.T(t, want == family.fonts[FontRegular], true, "ties go to the lower style")
}
