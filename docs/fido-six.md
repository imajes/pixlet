# Fido Six in a Pixlet app

Use `render.FidoText` to fit a short English message into a pixel rectangle. The widget handles the spacing, line breaks, page breaks and individual dot intensities. An app chooses the box, color, page and timing. It needs only the built-in render module in a Pixlet build that includes this widget.

```python
load("render.star", "render")

def main():
    return render.Root(child = render.FidoText("Friday at gate 4. Bring your ticket."))
```

This is an opt-in widget. `Text`, `WrappedText` and the default fonts keep their existing behavior. A static BDF has fixed shapes and advances. The widget uses the full layout data directly, so there is no font file for an app to install and no new entry in `render.fonts`. Older Pixlet builds can still run the [self-contained Starlark example](https://github.com/imajes/fido-six/blob/497c68644ee48cab39fecb537bcbd74eff9c0e4b/pixlet/fido-six-127.star).

## A heading and a message

Run the [departure example](../examples/fido_text/fido_text.star) to see a six-row heading above a separate message. The heading stays on screen while the body advances every four seconds.

```zsh
pixlet render --output departure.webp examples/fido_text/fido_text.star
```

The widget defaults to 64 × 32. It always occupies the rectangle you request, including clear pixels. Text starts at the left edge. Use a six-pixel height for a label on the normal baseline. Taller boxes distribute the available space around the lines. Use a `Box` to set the background. A dark, mid-level or bright dot contributes 85, 170 or 255 out of 255 of the foreground color at full opacity. Unlit cells stay transparent.

| Argument | Behavior |
| --- | --- |
| `content` | Supply 1–200 printable ASCII characters, including at least one non-space. Leading and trailing spaces disappear. Internal runs of spaces become word boundaries. |
| `width` | 1–256 pixels, default 64. Every word must fit. |
| `height` | 6–128 pixels, default 32. Set the dimensions explicitly for larger displays. There is no automatic scaling. |
| `page` | One-based page number, default 1. An out-of-range page is an error. |
| `color` | A Pixlet color, white by default. |

The read-only `num_pages` attribute reports the page count for this text and box. Each widget paints one still page. The example reuses the first page and requests the remaining pages only if needed. Keep dimensions and content identical across those calls. Each Starlark constructor fits the message again. For long-lived layouts in Go, retain the fitted paragraph instead.

For labels with a fixed space budget, check `num_pages` before assuming the first page contains the entire label. The widget does not split overlong words, transliterate, substitute missing glyphs, select a font for another script or run a news ticker. Unsupported content, invalid dimensions and impossible fits return errors.

## What to look for

- In *Friday*, the F and r move together even when there is ample space. Additional reviewed pairs tighten only when fitting the line requires it.
- In *rerun*, the first r has a bright tip. The second has a softer tip before u. Both retain the same advance. In *before*, the small foot of f remains faint.
- The fitter minimizes the number of lines, then considers English phrases, units, short endings and unused space. It expands continuing lines only within the allowed word gaps. A page can take a fifth line when the ink permits it and doing so saves a page.
- After fitting, the renderer checks whether each g, j, p, q or y can move down one row as a unit. It checks dim and diagonal neighbors and the panel edge. Extra vertical space between thoughts can make another move possible.

The released 64 × 32 example is the reference for these choices. Smaller boxes and taller panels use the same spacing rules with a height-dependent page budget. They are extensions of the original format.

## Use the Go layout package

Import `github.com/tronbyt/pixlet/render/fidosix`. It needs no Starlark runtime, image encoder or network. A paragraph fits once. Each request for a mask returns a fresh `*image.Alpha` that a caller can tint with `draw.DrawMask`.

```go
paragraph, err := fidosix.Layout("A good dog jumps quietly by my rug.", 48, 14)
if err != nil {
    return err
}
for page := 1; page <= paragraph.PageCount(); page++ {
    mask, err := paragraph.Mask(page)
    if err != nil {
        return err
    }
    draw.DrawMask(dst, mask.Bounds(), ink, image.Point{}, mask, image.Point{}, draw.Over)
    // Present this frame and clear or replace dst before drawing the next page.
}
```

## Reproduce the reference tests

The [font tables](../render/fidosix/fido-six-127.json) are an unmodified copy of [Fido Six #127](https://github.com/imajes/fido-six/blob/497c68644ee48cab39fecb537bcbd74eff9c0e4b/font/fido-six-127.json). The [original algorithms](https://github.com/imajes/fido-six/blob/497c68644ee48cab39fecb537bcbd74eff9c0e4b/pixlet/fido-six-127.star.in) are implemented in Go. Update the data from a reviewed source revision and compare its complete frames before changing the fixture.

The [test pages](../render/fidosix/testdata/fido-six-127.json) come from the original app under stock Pixlet v0.56.0. Each page stores its first occupied row in `top` (zero-based) and uses `.`, `1`, `2` and `3` for coverage. Omitted edge cells are dark. Tests compare every cell of each 64 × 32 page, including the margins.

```zsh
go test ./render/fidosix ./runtime -run 'ReleasedPages|FidoText'
```

To regenerate the independent fixture, use a separate stock v0.56.0 binary and the original app linked above. Python 3 and WebP's `dwebp` are needed only for this step. The helper checks the app digest. Compare the result before updating any test data.

```zsh
python3 -B render/fidosix/testdata/regenerate.py /path/to/stock-pixlet /path/to/fido-six-127.star > reference.json
cmp reference.json render/fidosix/testdata/fido-six-127.json
```

## Credits

The drawings, spacing and metrics are © 2026 imajes under the [SIL Open Font License 1.1](../render/fidosix/OFL.txt), with Fido Six as a Reserved Font Name. The original layout code is under the [MIT license](../render/fidosix/MIT.txt). Both notices travel with the CLI. Run `pixlet version --fido-notices` to read them. Other hosts can show `fidosix.Notices()` or include the notice files with their distribution.
