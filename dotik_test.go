// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"math"
	"os"
	"testing"
)

// Pogled za zaslon na dotik: na ozkem zaslonu so dosegljivi vsi gumbi, ščip poveča okoli
// prstov, prekinjen dotik ne šteje kot klik.
func TestDotik(t *testing.T) {
	d, err := os.ReadFile("docs/slike/modeli/zobnik.3mf")
	if err != nil {
		t.Fatal(err)
	}
	m, err := load(d)
	if err != nil {
		t.Fatal(err)
	}
	v := newView(true, true)
	v.W, v.H = 400, 700
	v.SetModel(m, nil)
	v.Render(true)
	n := len(v.btns)
	v.Dotik = true
	v.Render(true)
	if len(v.btns) <= n || v.btns[len(v.btns)-1].action != "theme" {
		t.Fatalf("gumbov %d (prej %d), zadnji ni tema", len(v.btns), n)
	}
	for i, b := range v.btns {
		if b.x0 < 0 || b.x1 > v.W || b.y1-b.y0 < 30 || v.hit((b.x0+b.x1)/2, (b.y0+b.y1)/2) != i {
			t.Errorf("gumb %q: %d,%d–%d,%d", b.label, b.x0, b.y0, b.x1, b.y1)
		}
	}
	if top, _ := v.margins(); top <= float64(v.btns[len(v.btns)-1].y1) {
		t.Errorf("slika pod gumbi: %v", top)
	}
	// točka modela pod prsti ostane pod prsti
	tocka := func(x, y float64) (float64, float64) {
		k := v.ppu()
		return v.cx + (x-float64(v.W)/2)/k, v.cy + (float64(v.H)/2+v.offset()-y)/k
	}
	x0, y0 := tocka(100, 500)
	z := v.zoom
	v.Pinch(2, 130, 480, 30, -20)
	x1, y1 := tocka(130, 480)
	if math.Abs(v.zoom/z-2) > 1e-6 || math.Hypot(x1-x0, y1-y0) > 1e-6*v.size[0] {
		t.Errorf("ščip: povečava %v, premik %v %v", v.zoom/z, x1-x0, y1-y0)
	}
	for _, f := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if v.Pinch(f, 1, 1, 0, 0) {
			t.Errorf("ščip %v sprejet", f)
		}
	}
	v.Down(1, 200, 400)
	if !v.Cancel() || v.Up() || v.face != nil {
		t.Error("prekinjen dotik je izbral ploskev")
	}
	// dvojni dotik pusti obliko surovca, kot je bila pred prvim dotikom
	v.Double(200, 400)
	v.Down(1, 200, 400)
	v.Up()
	if v.face == nil {
		t.Fatal("dotik ni izbral ploskve")
	}
	if v.Double(200, 400); v.face != nil || v.Shape != 0 {
		t.Errorf("po dvojnem dotiku: ploskev %v, oblika %d", v.face != nil, v.Shape)
	}
}
