package runtime

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tronbyt/pixlet/render"
	"github.com/tronbyt/pixlet/runtime/modules/render_runtime"
)

func TestFidoText(t *testing.T) {
	const src = `
load("render.star", "render")
load("assert.star", "assert")
notice = render.FidoText("We left on Friday.")
assert.eq(notice.size(), (64, 32))
assert.eq(notice.page, 1)
assert.eq(notice.num_pages, 1)
label = render.FidoText("f f", width = 4, height = 6, color = "#0f0", page = 2)
assert.eq(label.size(), (4, 6))
assert.eq(label.frame_count(), 1)
assert.eq(label.num_pages, 2)
assert.eq(label.page, 2)
def main():
    return render.Root(child = render.Box(width = 4, height = 6, color = "#000", child = label))
`
	app, err := NewApplet(t.Context(), "fido.star", []byte(src), WithTests(t))
	require.NoError(t, err)
	roots, err := app.Run(t.Context())
	require.NoError(t, err)
	require.Len(t, roots, 1)
	label, ok := app.Globals["fido.star"]["label"].(*render_runtime.FidoText)
	require.True(t, ok)
	rect := image.Rect(0, 0, 4, 6)
	fg := render.PaintWidget(label.AsRenderWidget(), rect, 0)
	require.Equal(t, rect, fg.Bounds())
	require.Equal(t, color.RGBA{}, color.RGBAModel.Convert(fg.At(0, 0)))
	require.Equal(t, color.RGBA{G: 85, A: 85}, color.RGBAModel.Convert(fg.At(0, 4)))
	out := render.PaintWidget(roots[0].Child, rect, 0)
	require.Equal(t, color.RGBA{G: 85, A: 255}, color.RGBAModel.Convert(out.At(0, 4)))
}

func TestFidoTextErrors(t *testing.T) {
	for _, args := range []string{
		`"f", page = 0`, `"f", page = 2`, `"f", page = True`,
		`"f", width = 0`, `"f", height = 0`, `"f", width = 4294967360`,
		`"f", num_pages = 2`, `"é"`, `"f", width = 2`, `"  "`,
	} {
		src := fmt.Sprintf("load(\"render.star\", \"render\")\nw = render.FidoText(%s)\ndef main():\n    return render.Root(child = w)\n", args)
		_, err := NewApplet(t.Context(), "invalid.star", []byte(src), WithTests(t))
		require.Error(t, err, "accepted %s", args)
	}
}
