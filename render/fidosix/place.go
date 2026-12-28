package fidosix

import (
	"fmt"
	"image"
	"regexp"
	"slices"
	"strings"
)

// paint keeps the fitted rows intact. Adding vertical space can free a tail,
// so repaint the original masks at their new positions before measuring again.
func paint(p page, width, height int, short bool) (*image.Alpha, error) {
	grid, err := placeOriginals(p, width, height)
	if err != nil || len(p) < 2 || len(p) > 4 {
		return grid, err
	}
	p = slices.Clone(p)
	targets := lineGaps(p, short)
	for range 2 {
		if !spaceLines(p, grid, targets) {
			break
		}
		// A row of lowered glyphs can appear to have a spare top pixel.
		// If the original masks would clip on repaint, keep the last
		// complete arrangement rather than forcing an optional pause.
		candidate, err := placeOriginals(p, width, height)
		if err != nil {
			break
		}
		grid = candidate
	}
	return grid, nil
}

type inkPoint struct {
	x, y  int
	alpha uint8
}

func placeOriginals(p page, width, height int) (*image.Alpha, error) {
	grid := image.NewAlpha(image.Rect(0, 0, width, height))
	var tails [][]inkPoint
	// Collect candidates from bottom to top, left to right. Every decision
	// sees the original ink and the final positions of earlier candidates.
	for _, row := range slices.Backward(p) {
		pen, space := 0, 0
		for k := range len(row.text) {
			if k < len(row.shifts) {
				pen += row.shifts[k]
			}
			c := row.text[k]
			if c == ' ' {
				if space >= len(row.gaps) {
					return nil, fmt.Errorf("missing word gap in %q", row.text)
				}
				pen += row.gaps[space]
				space++
				continue
			}

			g := glyphAt(row.text, k)
			movable := strings.IndexByte(face.Layout.Descenders, c) >= 0 && strings.Trim(g.Rows[5], ".") != ""
			var tail []inkPoint
			for dy, mask := range g.Rows {
				for dx := range len(mask) {
					if mask[dx] == '.' {
						continue
					}
					x, y := pen+g.Left+dx, row.top+dy
					// A dark border can be outside the panel. Ink cannot.
					if !image.Pt(x, y).In(grid.Rect) || grid.Pix[grid.PixOffset(x, y)] != 0 {
						return nil, fmt.Errorf("clipped or overlapping %q at (%d, %d)", c, x, y)
					}
					alpha := (mask[dx] - '0') * 85
					grid.Pix[grid.PixOffset(x, y)] = alpha
					if movable {
						tail = append(tail, inkPoint{x, y, alpha})
					}
				}
			}
			if movable {
				tails = append(tails, tail)
			}
			pen += g.Advance
		}
		if pen != row.advance {
			return nil, fmt.Errorf("advance of %q changed from %d to %d", row.text, row.advance, pen)
		}
	}

	for _, tail := range tails {
		for _, point := range tail {
			grid.Pix[grid.PixOffset(point.x, point.y)] = 0
		}
		down := 0
		if canLower(grid, tail) {
			down = 1
		}
		for _, point := range tail {
			grid.Pix[grid.PixOffset(point.x, point.y+down)] = point.alpha
		}
	}
	return grid, nil
}

// canLower requires a full pixel of clearance, including diagonals and dim
// neighbors, around every proposed point of the translated glyph.
func canLower(grid *image.Alpha, tail []inkPoint) bool {
	for _, point := range tail {
		x, y := point.x, point.y+1
		if y >= grid.Rect.Max.Y {
			return false
		}
		for yy := y - 1; yy <= min(y+1, grid.Rect.Max.Y-1); yy++ {
			for xx := max(0, x-1); xx <= min(x+1, grid.Rect.Max.X-1); xx++ {
				if grid.Pix[grid.PixOffset(xx, yy)] != 0 {
					return false
				}
			}
		}
	}
	return true
}

// These English cues affect pauses in short notices only.
var (
	titleEnding = regexp.MustCompile(`\b(?:Dr|Mr|Mrs|Ms|St|Prof)\.$`)
	detailStart = regexp.MustCompile(`^(?:at (?:[A-Z0-9]|gate\b)|(?:(?:begins|starts) )?in [0-9]+ (?:mins?|minutes?|hours?)\b)`)
)

func lineGaps(p page, short bool) []int {
	gaps := make([]int, len(p)-1)
	hasStop := false
	for i := range gaps {
		gaps[i] = 2
		if len(p) == 4 {
			gaps[i] = 1
			continue
		}
		if !short {
			continue
		}
		prev, next := p[i].text, p[i+1].text
		s := strings.TrimRight(prev, "\"')")
		stop := len(s) > 0 && strings.IndexByte(".!?", s[len(s)-1]) >= 0 && !titleEnding.MatchString(prev)
		hasStop = hasStop || stop
		if !strings.Contains(prev, " ") || !strings.Contains(next, " ") {
			continue
		}
		if stop {
			gaps[i] = 6
		} else if !hasStop && i == len(gaps)-1 && detailStart.MatchString(next) {
			gaps[i] = 4
		}
	}
	return gaps
}

func rowHasInk(grid *image.Alpha, y int) bool {
	for _, v := range grid.Pix[y*grid.Stride : y*grid.Stride+grid.Rect.Dx()] {
		if v != 0 {
			return true
		}
	}
	return false
}

// spaceLines distributes unused margins without closing any existing gaps.
// Measure actual illuminated rows, including lowered tails, rather than cells.
func spaceLines(p page, grid *image.Alpha, targets []int) bool {
	type span struct{ first, last int }
	spans := make([]span, len(p))
	height := grid.Rect.Dy()
	for i, row := range p {
		start, end := row.top, height
		if i+1 < len(p) {
			end = p[i+1].top
		}
		if start < 0 || end > height || start >= end {
			return false
		}
		for start < end && !rowHasInk(grid, start) {
			start++
		}
		if start == end {
			return false
		}
		for !rowHasInk(grid, end-1) {
			end--
		}
		spans[i] = span{start, end - 1}
	}

	outer := spans[0].first + height - 1 - spans[len(p)-1].last
	offsets := make([]int, len(p))
	// Try full sentence pauses first, then shorten them equally if needed.
	for _, limit := range []int{6, 4} {
		for i, target := range targets {
			gap := spans[i+1].first - spans[i].last - 1
			offsets[i+1] = offsets[i] + max(0, min(limit, target)-gap)
		}
		needed := offsets[len(p)-1]
		if needed > outer {
			continue
		}
		shift := (outer-needed)/2 - spans[0].first
		if needed == 0 && shift == 0 {
			return false
		}
		for i := range p {
			p[i].top += shift + offsets[i]
		}
		return true
	}
	return false
}
