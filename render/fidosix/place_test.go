package fidosix

import (
	"bytes"
	"slices"
	"testing"
)

func TestPaintContextAndCoverage(t *testing.T) {
	// Both r's have the same advance. Only the one before u softens.
	grid, err := paint(page{{text: "rerun f", gaps: []int{2}, advance: 27}}, 26, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, dot := range []struct {
		x, y int
		want uint8
	}{
		{2, 2, 255}, {10, 2, 170}, {23, 4, 85}, {23, 0, 0},
	} {
		if got := grid.AlphaAt(dot.x, dot.y).A; got != dot.want {
			t.Errorf("alpha at (%d, %d) = %d, want %d", dot.x, dot.y, got, dot.want)
		}
	}
}

func TestPaintMovesWholeDescenders(t *testing.T) {
	for _, c := range "gjpqy" {
		g := face.Glyphs[string(c)]
		p := page{{text: string(c), advance: g.Advance}}
		width := g.Advance - 1
		fixed, err := paint(p, width, 6, true)
		if err != nil {
			t.Fatal(err)
		}
		lowered, err := paint(p, width, 7, true)
		if err != nil {
			t.Fatal(err)
		}
		if rowHasInk(lowered, 0) || !rowHasInk(lowered, 6) || !bytes.Equal(fixed.Pix, lowered.Pix[width:]) {
			t.Errorf("%q did not translate by one complete row", c)
		}
	}
}

func TestTailClearance(t *testing.T) {
	p := page{{text: "g", advance: 4}, {text: "i", top: 7, advance: 2}}
	// The dim dot of i is diagonally adjacent to the proposed tail.
	grid, err := placeOriginals(p, 3, 14)
	if err != nil {
		t.Fatal(err)
	}
	if grid.AlphaAt(1, 5).A != 170 || rowHasInk(grid, 6) {
		t.Error("g dropped beside the dot of i")
	}

	// A j below can drop first. Its old position must no longer block g.
	p[1] = line{text: "j", top: 7, advance: 4}
	grid, err = placeOriginals(p, 3, 14)
	if err != nil {
		t.Fatal(err)
	}
	if grid.AlphaAt(1, 6).A != 170 || rowHasInk(grid, 7) || grid.AlphaAt(2, 8).A != 255 {
		t.Error("g did not use the space left by j")
	}
}

func TestPaintSpacesNotice(t *testing.T) {
	// Reference positions and expected blank rows from the #127 app.
	p := page{
		{text: "Train to Uptown", top: 10, shifts: []int{0, -1}, gaps: []int{3, 3}, advance: 55},
		{text: "in 7 min", top: 17, gaps: []int{2, 2}, advance: 26},
	}
	grid, err := paint(p, 64, 32, true)
	if err != nil {
		t.Fatal(err)
	}
	if p[0].top != 10 || p[1].top != 17 {
		t.Error("paint moved the caller's fitted lines")
	}
	for y := range 32 {
		want := (y >= 8 && y <= 14) || (y >= 19 && y <= 23)
		if rowHasInk(grid, y) != want {
			t.Errorf("unexpected ink distribution in row %d", y)
		}
	}
}

func TestNoticeGapRules(t *testing.T) {
	for _, tc := range []struct {
		lines []string
		short bool
		want  []int
	}{
		{[]string{"Meet Dr.", "Jones today"}, true, []int{2}},
		{[]string{"He left.)", "We stayed."}, true, []int{6}},
		{[]string{"He left.", "We stayed."}, false, []int{2}},
		{[]string{"The train", "at gate 9"}, true, []int{4}},
		{[]string{"The train", "at gateway 9"}, true, []int{2}},
		{[]string{"The film", "starts in 2 hours"}, true, []int{4}},
		{[]string{"She left.", "The film", "starts in 2 hours"}, true, []int{6, 2}},
		{[]string{"She left.", "The film", "starts in", "two hours."}, true, []int{1, 1, 1}},
	} {
		p := make(page, len(tc.lines))
		for i, s := range tc.lines {
			p[i].text = s
		}
		if got := lineGaps(p, tc.short); !slices.Equal(got, tc.want) {
			t.Errorf("gaps for %q = %v, want %v", tc.lines, got, tc.want)
		}
	}
}

func TestPaintValidatesInkAndMetrics(t *testing.T) {
	if _, err := paint(page{{text: "i", advance: 2}}, 1, 6, true); err != nil {
		t.Fatalf("dark right bearing should fit outside the panel: %v", err)
	}
	for _, p := range []page{
		{{text: "W", advance: 6}},
		{{text: "j", top: -1, advance: 4}},
		{{text: "f", advance: 4}, {text: "f", advance: 4}},
		{{text: "r", advance: 3}},
		{{text: "a b", advance: 10}},
	} {
		if _, err := paint(p, 3, 6, true); err == nil {
			t.Errorf("expected an error drawing %+v", p)
		}
	}
}

func TestRecenterKeepsOriginalsOnPanel(t *testing.T) {
	// Both q's can drop. Using their new top margin to center the page
	// would put ink from the original masks above this short viewport.
	p := page{
		{text: "q q", gaps: []int{2}, advance: 12},
		{text: "begins", top: 7, advance: 22},
	}
	before, err := placeOriginals(p, 30, 15)
	if err != nil {
		t.Fatal(err)
	}
	after, err := paint(p, 30, 15, false)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after.Pix, before.Pix) {
		t.Fatal("unsafe recentering changed a valid page")
	}
}
