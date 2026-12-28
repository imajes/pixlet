package fidosix

import (
	"slices"
	"strings"
	"testing"
)

func TestFitOpticalPairs(t *testing.T) {
	for _, tc := range []struct {
		text                  string
		width, shift, advance int
	}{
		{"Friday", 64, -1, 21}, // Use Fr even with room to spare.
		{"BT", 8, 0, 9},        // The final dark bearing can fall outside the panel.
		{"BT", 7, -1, 8},       // Use an additional safe pair only to prevent overflow.
	} {
		pages, err := fit(tc.text, tc.width, 6)
		if err != nil {
			t.Fatal(err)
		}
		row := pages[0][0]
		if row.shifts[1] != tc.shift || row.advance != tc.advance || row.top != 0 {
			t.Errorf("%q at width %d: got %+v", tc.text, tc.width, row)
		}
	}
	if _, err := fit("BT", 6, 6); err == nil {
		t.Fatal("split an overlong word or applied an unreviewed shift")
	}
}

func TestFitWords(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []string
	}{
		// A lone final word no more than 40% of the line is discouraged.
		{"We found the old garden.", []string{"We found the", "old garden."}},
		{"We found the old market.", []string{"We found the old", "market."}},
		{"I left my book on the train this morning.", []string{"I left my book on", "the train this", "morning."}},
		{"I have 32 minutes at gate 4. Meet me there at about 10 am.", []string{"I have 32 minutes", "at gate 4.", "Meet me there at", "about 10 am."}},
	} {
		pages, err := fit(tc.text, 64, 32)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range pages {
			for _, row := range p {
				got = append(got, row.text)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestFitJustification(t *testing.T) {
	pages, err := fit("The quick brown fox  jumps over the lazy dog.", 64, 32)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [][]int{{3, 3}, {3, 3}, {2, 2}} {
		got := pages[0][i]
		if !slices.Equal(got.gaps, want) {
			t.Errorf("%q: got gaps %v, want %v", got.text, got.gaps, want)
		}
	}
	// Check that number groups remain distinct even when space is tight.
	pages, err = fit("1 2", 7, 6)
	if err != nil || len(pages) != 2 {
		t.Fatalf("numeric gap became too narrow: %v, %v", pages, err)
	}
}

func TestFitPageBreaks(t *testing.T) {
	text := "It snowed all night. By dawn the road was gone. I found a line of tiny tracks " +
		"across the front steps. They led from the bird feeder to a hole in my left boot."
	pages, err := fit(text, 64, 32)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || len(pages[0]) != 4 || len(pages[1]) != 5 {
		t.Fatalf("expected four comfortable lines then five compact lines, got %v", pages)
	}
	if pages[0][3].text != "a line of tiny tracks" || pages[1][0].text != "across the front" {
		t.Fatalf("unexpected break %q / %q", pages[0][3].text, pages[1][0].text)
	}
	for i, tops := range [][]int{{2, 9, 16, 23}, {0, 6, 13, 19, 25}} {
		for j, want := range tops {
			if got := pages[i][j].top; got != want {
				t.Errorf("page %d line %d: top %d, want %d", i, j, got, want)
			}
		}
	}
}

func TestFitSubpanels(t *testing.T) {
	const text = "g zip at six I see my train. We go to town at 6 am. The dog is by a jet."
	for _, width := range []int{19, 32, 48, 64, 128, 256} {
		for _, height := range []int{6, 9, 10, 11, 12, 13, 16, 22, 28, 32, 48, 64, 128} {
			pages, err := fit(text, width, height)
			if err != nil {
				t.Fatalf("%dx%d: %v", width, height, err)
			}
			var lines []string
			for _, p := range pages {
				for _, row := range p {
					lines = append(lines, row.text)
					ink := inkEdges(row.text)
					if row.top < -1 || row.top+5 > height || (row.top < 0 && ink.top) || (row.top+5 == height && ink.bottom) {
						t.Fatalf("%dx%d: clipped vertical ink at %+v", width, height, row)
					}
					pen, gap := 0, 0
					for i := range len(row.text) {
						pen += row.shifts[i]
						if row.text[i] == ' ' {
							pen += row.gaps[gap]
							gap++
						} else {
							pen += glyphAt(row.text, i).Advance
						}
					}
					if pen != row.advance || pen-1 > width {
						t.Fatalf("%dx%d: advance %d doesn't match row %+v", width, height, pen, row)
					}
				}
			}
			if strings.Join(lines, " ") != text {
				t.Fatalf("%dx%d: lost or changed words in %q", width, height, lines)
			}
		}
	}
}
