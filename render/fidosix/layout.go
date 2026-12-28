package fidosix

import (
	"fmt"
	"image"
	"strings"
)

// Paragraph holds a fitted message. Pages share line-breaking decisions.
// A caller can request masks in any order, including from several goroutines.
type Paragraph struct {
	pages         []page
	width, height int
}

// Layout fits 1–200 printable ASCII characters in the requested pixel box.
// Whitespace is normalized to word boundaries. A word must fit on one line.
// Limits bound work for untrusted app inputs.
func Layout(text string, width, height int) (*Paragraph, error) {
	if width < 1 || width > 256 || height < 6 || height > 128 {
		return nil, fmt.Errorf("box must be 1–256 pixels wide and 6–128 high, got %d×%d", width, height)
	}
	if len(text) == 0 || len(text) > 200 || strings.Trim(text, " ") == "" {
		return nil, fmt.Errorf("expected 1–200 printable ASCII characters including a non-space")
	}
	for _, c := range text {
		if c < ' ' || c > '~' {
			return nil, fmt.Errorf("unsupported character %U (expected printable ASCII)", c)
		}
	}
	pages, err := fit(text, width, height)
	if err != nil {
		return nil, err
	}
	return &Paragraph{pages: pages, width: width, height: height}, nil
}

// PageCount reports how many pages the fitted message needs.
func (p *Paragraph) PageCount() int { return len(p.pages) }

// Mask returns a new coverage mask for the requested one-based page.
// The four coverage values are 0, 85, 170 and 255.
func (p *Paragraph) Mask(number int) (*image.Alpha, error) {
	if number < 1 || number > len(p.pages) {
		return nil, fmt.Errorf("page must be between 1 and %d, got %d", len(p.pages), number)
	}
	return paint(p.pages[number-1], p.width, p.height, len(p.pages) == 1)
}
