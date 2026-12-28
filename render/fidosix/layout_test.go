package fidosix

import (
	"bytes"
	"encoding/json"
	"image"
	"os"
	"strings"
	"testing"
)

// These are decoded stock Pixlet v0.56.0 frames from the published Starlark
// example. They exercise the complete layout without a second implementation
// of the fitter in the tests. See docs/fido-six.md for the encoding.
func TestReleasedPages(t *testing.T) {
	data, err := os.ReadFile("testdata/fido-six-127.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Name, Text string
		Pages      []struct {
			Top  int
			Rows []string
		}
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatal("empty reference set")
	}
	for _, tc := range fixtures {
		t.Run(tc.Name, func(t *testing.T) {
			layout, err := Layout(tc.Text, 64, 32)
			if err != nil {
				t.Fatal(err)
			}
			if layout.PageCount() != len(tc.Pages) {
				t.Fatalf("got %d pages, want %d", layout.PageCount(), len(tc.Pages))
			}
			for i, page := range tc.Pages {
				want := image.NewAlpha(image.Rect(0, 0, 64, 32))
				for dy, row := range page.Rows {
					for x, cell := range row {
						level := strings.IndexRune(".123", cell)
						y := page.Top + dy
						if level < 0 || !image.Pt(x, y).In(want.Rect) {
							t.Fatalf("invalid sample at (%d, %d)", x, y)
						}
						want.Pix[want.PixOffset(x, y)] = uint8(85 * level)
					}
				}
				got, err := layout.Mask(i + 1)
				if err != nil {
					t.Fatal(err)
				}
				if got.Rect != want.Rect || !bytes.Equal(got.Pix, want.Pix) {
					t.Errorf("page %d differs from the released frame", i+1)
				}
			}
		})
	}
}

func TestLayoutLimits(t *testing.T) {
	for _, text := range []string{"", "    ", "a\nb", "é", "\x7f", strings.Repeat("i ", 100) + "i", strings.Repeat("M", 16)} {
		if _, err := Layout(text, 64, 32); err == nil {
			t.Errorf("accepted unsupported text %q", text)
		}
	}
	for _, size := range [][2]int{{0, 32}, {257, 32}, {64, 5}, {64, 129}} {
		if _, err := Layout("i", size[0], size[1]); err == nil {
			t.Errorf("accepted invalid size %v", size)
		}
	}
	p, err := Layout(strings.Repeat("i ", 100), 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	if p.PageCount() != 100 {
		t.Fatalf("got %d single-letter pages", p.PageCount())
	}
	for _, number := range []int{0, 101} {
		if _, err := p.Mask(number); err == nil {
			t.Errorf("accepted page %d", number)
		}
	}
}

// An app can request several pages concurrently or recolor a returned mask.
func TestIndependentMasks(t *testing.T) {
	p, err := Layout("When the rain stopped, we went outside to play.", 40, 14)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= p.PageCount(); i++ {
		first, err := p.Mask(i)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			t.Run("read", func(t *testing.T) {
				t.Parallel()
				mask, err := p.Mask(i)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(mask.Pix, first.Pix) {
					t.Error("request changed the fitted page")
				}
				clear(mask.Pix)
			})
		}
	}
}

func FuzzLayout(f *testing.F) {
	f.Add(strings.Repeat("q ", 2)+"begins", uint8(30), uint8(15))
	f.Add(strings.Repeat("j ", 5), uint8(3), uint8(14))
	f.Add("We left at gate 4. Is Friday too late?", uint8(64), uint8(32))
	f.Fuzz(func(t *testing.T, s string, width, height uint8) {
		p, err := Layout(s, int(width), int(height))
		if err != nil {
			return
		}
		if p.PageCount() < 1 || p.PageCount() > len(s) {
			t.Fatal("invalid page count")
		}
		for i := 1; i <= p.PageCount(); i++ {
			mask, err := p.Mask(i)
			if err != nil {
				t.Fatal(err)
			}
			if mask.Rect != image.Rect(0, 0, int(width), int(height)) {
				t.Fatal("invalid mask size")
			}
			if bytes.Count(mask.Pix, []byte{0}) == len(mask.Pix) {
				t.Fatal("empty page")
			}
		}
	})
}
