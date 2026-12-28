package fidosix

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The bounds apply to the blank columns added at a word boundary. Account
// for the dark bearings already present on either side of the space.
type boundary struct {
	low, ideal, high int
	priority         int // shrink low priorities first, expand high ones first
}

func wordSpace(left, right string) boundary {
	a, b := left[len(left)-1:], right[:1]
	bearings := face.Layout.Bearings[a][1] + face.Layout.Bearings[b][0]
	single := len(left) == 1 || len(right) == 1
	stem := left == "i" || left == "I" || right == "i" || right == "I"
	pause := strings.Contains(".,!?;:", a)
	low, ideal, high, priority := 2, 3, 4, 3
	if strings.Contains("0123456789", a) && strings.Contains("0123456789", b) {
		low = 3
	}
	if single {
		high = 3
	}
	switch {
	case pause:
		priority = 4
	case stem:
		ideal, priority = 2, 0
	case single:
		priority = 1
	case strings.Contains(face.Layout.Openings[a], b):
		priority = 2
	}
	low = max(1, low-bearings)
	ideal = max(low, ideal-bearings)
	return boundary{low, ideal, max(ideal, high-bearings), priority}
}

// These English phrase preferences break ties between equally short
// settings. Avoid stranding articles, short subjects and units of measure.
func phraseCost(left, right string) int {
	end := left[len(left)-1:]
	switch {
	case strings.Contains(".?!", end):
		return -230
	case strings.Contains(",;", end):
		return -200
	case strings.Contains("0123456789", end):
		switch strings.Trim(strings.ToLower(right), ".,?!") {
		case "min", "sec", "am", "pm", "mi", "km", "mph", "ft", "inches", "cm", "mm", "oz",
			"degrees", "minutes", "hours", "days", "points", "point", "percent", "people":
			return 1000
		}
	}
	switch left {
	case "a", "an", "the", "my", "your", "our", "their":
		return 400
	case "by":
		return 300
	case "of", "to", "i", "he", "she", "it", "we", "they", "and", "or", "was", "had", "did":
		return 200
	case "in", "on", "for", "at", "from":
		return 100
	}
	return 0
}

// A line can use a reviewed pair adjustment at its normal width or spend
// one of the remaining safe one-column shifts to save a whole word.
type measure struct {
	advance, spare int
	low, ideal     int
	shrink         [5]int
}

func measureWord(word string) measure {
	var m measure
	for i := range len(word) {
		m.advance += face.Glyphs[word[i:i+1]].Advance
		if i > 0 {
			pair := word[i-1 : i+1]
			if adjustment, ok := face.Layout.Pairs[pair]; ok {
				m.advance += adjustment
			} else if face.Layout.Eligible[pair] < 0 {
				m.spare++
			}
		}
	}
	return m
}

type lineBreak struct {
	next, lines, cost int
	reach, tighten    int
}

// Extend a candidate one word at a time. Keep only totals in the search
// and allocate shifts and gaps once, when reconstructing the winning lines.
func (m *measure) add(word measure, gap boundary) {
	m.advance += word.advance
	m.spare += word.spare
	m.low += gap.low
	m.ideal += gap.ideal
	if gap.ideal > gap.low {
		m.shrink[gap.priority]++
	}
}

func (m measure) score(width, bearing int) (lineBreak, bool) {
	ink := m.advance - bearing
	need := max(0, ink+m.low-width)
	if need > m.spare {
		return lineBreak{}, false
	}
	reach := ink + m.ideal - need
	cost := 24 * need
	for priority, available := range m.shrink {
		if reach <= width {
			break
		}
		count := min(available, reach-width)
		reach -= count
		cost += 9 * priority * count
	}
	return lineBreak{reach: reach, tighten: need, cost: cost}, reach <= width
}

// Price the end of this line given the best setting of the remaining text.
func breakCost(words []string, i, j, reach, width int, best []lineBreak) int {
	n := len(words)
	last := strings.ToLower(words[j-1])
	free := width - reach
	cost := free * free
	if j == n {
		cost /= 5
	} else {
		if strings.Contains(".?!", last[len(last)-1:]) {
			cost /= 2
		}
		cost += phraseCost(last, words[j])
	}
	if j == i+1 && n > 1 {
		if j < n {
			cost += 1500
		} else if 5*reach <= 2*width {
			cost += 5200
		}
	}
	// A substantial lone word can close a three-line note. Favor a smooth taper.
	if i == 0 && best[j].lines == 2 && best[j].next == n-1 && 5*best[n-1].reach > 2*width {
		taper := 2*best[j].reach - reach - best[n-1].reach
		cost += taper * taper / 4
	}
	return cost
}

func makeLine(words []string, spaces []boundary, choice lineBreak) line {
	text := strings.Join(words, " ")
	row := line{text: text, shifts: make([]int, len(text)), gaps: make([]int, len(spaces))}
	for i := range len(text) {
		if text[i] != ' ' {
			row.advance += face.Glyphs[text[i:i+1]].Advance
		}
		if i > 0 {
			pair := text[i-1 : i+1]
			if delta, ok := face.Layout.Pairs[pair]; ok {
				row.shifts[i] = delta
			} else if choice.tighten > 0 && face.Layout.Eligible[pair] < 0 {
				row.shifts[i] = -1
				choice.tighten--
			}
			row.advance += row.shifts[i]
		}
	}
	for i, space := range spaces {
		row.gaps[i] = space.ideal
		row.advance += space.ideal
	}
	target := choice.reach + face.Layout.Bearings[text[len(text)-1:]][1]
	for priority := 0; row.advance > target && priority <= 4; priority++ {
		for i, space := range spaces {
			if row.advance > target && space.priority == priority && row.gaps[i] > space.low {
				row.gaps[i]--
				row.advance--
			}
		}
	}
	return row
}

// fit chooses the fewest whole-word lines and then the lowest total cost.
// At equal cost the earlier line break wins, matching the reference fitter.
func fit(text string, width, height int) ([]page, error) {
	words := strings.Fields(text)
	n := len(words)
	if n == 0 {
		return nil, errors.New("empty text")
	}
	metrics := make([]measure, n)
	before := make([]boundary, n)
	for i, word := range words {
		metrics[i] = measureWord(word)
		if i > 0 {
			before[i] = wordSpace(words[i-1], word)
		}
	}
	best := make([]lineBreak, n+1)
	for i := n - 1; i >= 0; i-- {
		m := metrics[i]
		for j := i + 1; j <= n; j++ {
			if j > i+1 {
				m.add(metrics[j-1], before[j-1])
			}
			end := words[j-1]
			candidate, ok := m.score(width, face.Layout.Bearings[end[len(end)-1:]][1])
			if !ok {
				break
			}
			candidate.next = j
			candidate.lines = 1 + best[j].lines
			candidate.cost += best[j].cost + breakCost(words, i, j, candidate.reach, width, best)
			prev := best[i]
			if prev.lines == 0 || candidate.lines < prev.lines || (candidate.lines == prev.lines && candidate.cost < prev.cost) {
				best[i] = candidate
			}
		}
		if best[i].lines == 0 {
			return nil, fmt.Errorf("word does not fit in %d columns", width)
		}
	}
	rows := make([]line, 0, best[0].lines)
	for i := 0; i < n; i = best[i].next {
		j := best[i].next
		rows = append(rows, makeLine(words[i:j], before[i+1:j], best[i]))
	}
	pages := paginate(rows, height)
	for i, p := range pages {
		if i == len(pages)-1 {
			p = p[:len(p)-1] // Keep the paragraph's final line at its natural width.
		}
		justify(p, width)
	}
	return pages, nil
}

// fit uses horizontal advances, but pagination can safely use a cell's
// unoccupied top or bottom row. Any amount of coverage counts as ink.
type edges struct{ top, bottom bool }

func inkEdges(text string) edges {
	var e edges
	for i := range len(text) {
		rows := face.Glyphs[text[i:i+1]].Rows
		e.top = e.top || strings.ContainsAny(rows[0], "123")
		e.bottom = e.bottom || strings.ContainsAny(rows[5], "123")
	}
	return e
}

func lineStep(prev, next edges, compact bool) int {
	if !compact || (prev.bottom && next.top) {
		return 7
	}
	return 6
}

// Favor fewer pages, then fewer tightly packed pages, fewer singletons,
// sentence boundaries and balanced lengths, in that order. At 32 pixels
// four lines are comfortable and a fifth can fit by spending blank edges.
func paginate(rows []line, height int) []page {
	n := len(rows)
	ink := make([]edges, n)
	for i, row := range rows {
		ink[i] = inkEdges(row.text)
	}
	comfortable := (height + 1) / 7
	type pageBreak struct {
		rank      [5]int
		next, top int
	}
	best := make([]pageBreak, n+1)
	for i := n - 1; i >= 0; i-- {
		for j := min(n, i+(height+2)/6); j > i; j-- {
			count := j - i
			compact := count > comfortable
			used := 6
			for k := i + 1; k < j; k++ {
				used += lineStep(ink[k-1], ink[k], compact)
			}
			first := 0
			if !ink[i].top {
				first = 1
				used--
			}
			if !ink[j-1].bottom {
				used--
			}
			if used > height {
				continue
			}
			rank := best[j].rank
			rank[0]++
			if compact {
				rank[1]++
			}
			if count == 1 {
				rank[2]++
			}
			last := rows[j-1].text
			if j < n && !strings.Contains(".?!", last[len(last)-1:]) {
				rank[3]++
			}
			rank[4] += (comfortable - count) * (comfortable - count)
			if best[i].next == 0 || slices.Compare(rank[:], best[i].rank[:]) < 0 {
				best[i] = pageBreak{rank, j, (height-used)/2 - first}
			}
		}
	}
	pages := make([]page, 0, best[0].rank[0])
	for i := 0; i < n; i = best[i].next {
		j := best[i].next
		rows[i].top = best[i].top
		if height == 6 {
			rows[i].top = 0 // A single six-row label retains its own baseline.
		}
		for k := i + 1; k < j; k++ {
			rows[k].top = rows[k-1].top + lineStep(ink[k-1], ink[k], j-i > comfortable)
		}
		pages = append(pages, rows[i:j:j])
	}
	return pages
}

type gapChange struct {
	round, priority, index int
}

type adjustments struct {
	reach          int
	expand, shrink []gapChange
}

func gapOrder(a, b gapChange) int {
	return cmp.Or(cmp.Compare(a.round, b.round), cmp.Compare(a.priority, b.priority), cmp.Compare(a.index, b.index))
}

// Find a common right edge within natural spacing limits. If the lines
// cannot agree, leave short ones alone and expand only the strongest joins.
func justify(body page, width int) {
	plans := make([]adjustments, len(body))
	lower, upper := 0, width
	for i, row := range body {
		words := strings.Fields(row.text)
		plan := &plans[i]
		plan.reach = row.advance - face.Layout.Bearings[row.text[len(row.text)-1:]][1]
		for k, gap := range row.gaps {
			space := wordSpace(words[k], words[k+1])
			for step := 0; step < space.high-gap; step++ {
				plan.expand = append(plan.expand, gapChange{step, -space.priority, k})
			}
			if gap > space.low {
				plan.shrink = append(plan.shrink, gapChange{0, space.priority, k})
			}
		}
		lower = max(lower, plan.reach-len(plan.shrink))
		upper = min(upper, plan.reach+len(plan.expand))
	}
	goal := width
	if upper >= lower && len(body) > 1 {
		goal = upper
	}
	for i, plan := range plans {
		extra := goal - plan.reach
		if extra > len(plan.expand) {
			extra = 0
			if plan.reach*5 >= 4*width {
				for _, change := range plan.expand {
					if change.priority <= -2 {
						extra++
					}
				}
			}
		}
		body[i].advance += extra
		if extra > 0 {
			slices.SortFunc(plan.expand, gapOrder)
			for _, change := range plan.expand[:extra] {
				body[i].gaps[change.index]++
			}
		} else if extra < 0 {
			slices.SortFunc(plan.shrink, gapOrder)
			for _, change := range plan.shrink[:-extra] {
				body[i].gaps[change.index]--
			}
		}
	}
}
