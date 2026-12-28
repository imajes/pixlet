// Package fidosix lays out Fido Six text on a pixel grid. The embedded data
// comes from the #127 release. See OFL.txt for the face and MIT.txt for the
// original layout algorithms.
package fidosix

import (
	_ "embed"
	"encoding/json"
)

//go:embed fido-six-127.json
var source []byte

//go:embed OFL.txt
var fontNotice string

//go:embed MIT.txt
var codeNotice string

// Notices returns the redistribution terms for the face and original layout
// code. Hosts that distribute an embedded copy can expose this in their UI.
func Notices() string {
	return "Fido Six font data\n\n" + fontNotice + "\nFido Six layout code\n\n" + codeNotice
}

type glyph struct {
	Advance int
	Left    int
	Rows    [6]string
}

type typeface struct {
	Glyphs  map[string]glyph
	Context struct {
		Character string
		Default   string
		Forms     map[string]glyph
		Triggers  map[string]string
	} `json:"contextual_forms"`
	Layout struct {
		Pairs      map[string]int `json:"pair_adjustments"`
		Eligible   map[string]int `json:"eligible_pair_adjustments"`
		Bearings   map[string][2]int
		Openings   map[string]string `json:"border_openings"`
		Descenders string
	}
}

// The data is embedded at build time and never supplied by an app.
var face = loadFace()

func loadFace() *typeface {
	var f typeface
	if err := json.Unmarshal(source, &f); err != nil {
		panic(err)
	}
	return &f
}

// Text is printable ASCII. Look ahead inside the fitted line, using the
// contextual default even at a line ending. The fixed BDF uses another r.
func glyphAt(text string, index int) glyph {
	c := text[index : index+1]
	ctx := &face.Context
	if c != ctx.Character {
		return face.Glyphs[c]
	}
	if index+1 < len(text) {
		if key, ok := ctx.Triggers[text[index+1:index+2]]; ok {
			return ctx.Forms[key]
		}
	}
	return ctx.Forms[ctx.Default]
}

type line struct {
	text    string
	shifts  []int // indexed by byte of text
	gaps    []int // indexed by word boundary
	advance int
	top     int
}

type page []line
