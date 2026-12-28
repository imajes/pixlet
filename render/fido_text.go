package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/tronbyt/gg"
	"github.com/tronbyt/pixlet/render/fidosix"
	"go.starlark.net/starlark"
)

// FidoText fits a message into a fixed pixel box using Fido Six. It keeps
// whole words together, adjusts pair and word spacing, chooses the form of
// r from the next character and lowers descenders when the final grid is clear.
// The background is transparent. Use num_pages to build an animation or
// choose a page yourself. See [Fido Six](fido-six.md) for examples.
type FidoText struct {
	// Message of 1–200 printable ASCII characters. Each word must fit the width.
	Content string `starlark:"content,required"`
	// Width in pixels (1–256, default 64)
	Width int32 `starlark_default:"64"`
	// Height in pixels (6–128, default 32)
	Height int32 `starlark_default:"32"`
	// One-based page to draw (defaults to the first page)
	Page int32 `starlark_default:"1"`
	// Foreground color, white by default
	Color color.Color
	// Total number of pages after fitting (read-only)
	NumPages int `starlark:"num_pages,readonly"`

	img *image.RGBA
}

func (t *FidoText) Init(_ *starlark.Thread) error {
	layout, err := fidosix.Layout(t.Content, int(t.Width), int(t.Height))
	if err != nil {
		return fmt.Errorf("FidoText: %w", err)
	}
	mask, err := layout.Mask(int(t.Page))
	if err != nil {
		return fmt.Errorf("FidoText: %w", err)
	}
	t.NumPages = layout.PageCount()
	ink := t.Color
	if ink == nil {
		ink = DefaultFontColor
	}
	t.img = image.NewRGBA(mask.Bounds())
	draw.DrawMask(t.img, mask.Bounds(), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Src)
	return nil
}

func (t *FidoText) Size() (int, int) {
	return int(t.Width), int(t.Height)
}

func (t *FidoText) PaintBounds(_ image.Rectangle, _ int) image.Rectangle {
	return t.img.Bounds()
}

func (t *FidoText) Paint(dc *gg.Context, _ image.Rectangle, _ int) {
	dc.DrawImage(t.img, 0, 0)
}

func (t *FidoText) FrameCount(_ image.Rectangle) int {
	return 1
}
