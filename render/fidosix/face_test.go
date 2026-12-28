package fidosix

import (
	"strings"
	"testing"
)

func TestEmbeddedFace(t *testing.T) {
	if len(face.Glyphs) != 95 || len(face.Context.Triggers) != 9 || len(face.Layout.Pairs) != 6 || len(face.Layout.Eligible) != 102 {
		t.Fatal("unexpected #127 inventory")
	}
	check := func(name string, g glyph) {
		t.Helper()
		if g.Advance < 1 || g.Left < 0 || len(g.Rows[0])+g.Left > g.Advance {
			t.Fatalf("invalid metrics for %q", name)
		}
		ink := false
		for _, row := range g.Rows {
			if row == "" || len(row) != len(g.Rows[0]) || strings.Trim(row, ".123") != "" {
				t.Fatalf("bad mask row %q for %q", row, name)
			}
			ink = ink || strings.ContainsAny(row, "123")
		}
		if ink == (name == " ") {
			t.Fatalf("wrong ink for %q", name)
		}
	}
	for c := ' '; c <= '~'; c++ {
		key := string(c)
		g := face.Glyphs[key]
		check(key, g)
		if _, ok := face.Layout.Bearings[key]; c != ' ' && !ok {
			t.Errorf("missing bearings for %q", key)
		}
	}
	for name, g := range face.Context.Forms {
		check(name, g)
		if g.Advance != face.Glyphs["r"].Advance {
			t.Errorf("context changes advance for %q", name)
		}
	}
	for _, c := range "bhklmptuw" {
		if g := glyphAt("r"+string(c), 0); g.Rows[2] != "3.2" {
			t.Errorf("wrong form before %q", c)
		}
	}
	if glyphAt("r", 0).Rows[2] != "3.3" {
		t.Error("missing default context")
	}
	for pair, delta := range face.Layout.Pairs {
		if delta >= 0 || face.Layout.Eligible[pair] != delta {
			t.Errorf("unreviewed pair %q", pair)
		}
	}
}
