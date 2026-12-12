// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"fmt"
	"strings"
	"testing"
)

// Kvadrat 100 × 100 z luknjo 40 × 40 na sredini.
func kvadratZLuknjo() []byte {
	var b strings.Builder
	b.WriteString("0\nSECTION\n2\nENTITIES\n")
	for _, s := range []float64{50, 20} {
		fmt.Fprintf(&b, "0\nLWPOLYLINE\n8\n0\n90\n4\n70\n1\n")
		for _, p := range [][2]float64{{-s, -s}, {s, -s}, {s, s}, {-s, s}} {
			fmt.Fprintf(&b, "10\n%g\n20\n%g\n", p[0], p[1])
		}
	}
	b.WriteString("0\nENDSEC\n0\nEOF\n")
	return []byte(b.String())
}

func TestZapolniKonture(t *testing.T) {
	m, err := load(kvadratZLuknjo())
	if err != nil {
		t.Fatal(err)
	}
	v := newView(true, true)
	v.W, v.H = 800, 600
	v.SetModel(m, nil)
	if n := len(v.closedLoops()); n != 2 {
		t.Fatalf("sklenjenih kontur %d, pričakovani 2", n)
	}
	brez := v.Render(false)
	gumb := false
	for _, b := range v.btns {
		gumb = gumb || b.action == "fill"
	}
	if !gumb {
		t.Fatal("ni gumba Zapolni konture")
	}
	pred := append([]uint32(nil), brez.Pix...)
	v.Polni = true
	z := v.Render(false)
	razlik := 0
	for i := range pred {
		if pred[i] != z.Pix[i] {
			razlik++
		}
	}
	if razlik < 5000 {
		t.Errorf("zapolnjenih le %d slikovnih točk", razlik)
	}
	// Luknja (sredina risbe) mora ostati prazna.
	cx, cy := v.W/2, v.H/2
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			i := (cy+dy)*v.W + cx + dx
			if pred[i] != z.Pix[i] {
				t.Fatalf("luknja je zapolnjena pri %d,%d", cx+dx, cy+dy)
			}
		}
	}
}
