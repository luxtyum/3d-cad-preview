// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"math"
	"testing"
)

// Dolg model, povečan na enem koncu: kretnja s tremi prsti ga vrti okoli dela na sredini
// slike, z enim prstom pa brez nje okoli središča modela.
func TestSredisceVrtenja(t *testing.T) {
	kvader := func() *Model {
		m := &Mesh{}
		for i := 0; i < 8; i++ {
			p := Vec3{float32(i&1) * 1000, float32(i>>1&1) * 20, float32(i>>2&1) * 20}
			m.Pos = append(m.Pos, p)
		}
		m.Tri = append(m.Tri, 0, 1, 3, 0, 3, 2, 4, 5, 7, 4, 7, 6, 0, 1, 5, 0, 5, 4, 2, 3, 7, 2, 7, 6, 0, 2, 6, 0, 6, 4, 1, 3, 7, 1, 7, 5)
		return &Model{Kind: "STL", M: m}
	}
	nov := func() *View {
		v := newView(true, true)
		v.W, v.H, v.Dotik, v.Stock = 1080, 2000, true, false
		v.SetModel(kvader(), nil)
		v.Render(true)
		v.zoom = 20
		p := zavrti(v.rot.mat(), P3{0.97, 0, 0}) // konec palice na sredino slike
		v.cx, v.cy = p.X, p.Y
		return v
	}
	odmik := func(v *View, p P3) float64 {
		q := zavrti(v.rot.mat(), p)
		return math.Hypot(q.X-v.cx, q.Y-v.cy) * v.ppu()
	}
	v := nov()
	if !v.VrtiOd() || v.os.X < 0.9 || math.Hypot(v.os.Y, v.os.Z) > 0.03 {
		t.Fatalf("središče vrtenja %v ni na koncu palice", v.os)
	}
	for i := 0; i < 200; i++ {
		v.Vrti(7, 3)
		if d := odmik(v, v.os); d > 0.5 {
			t.Fatalf("središče je ušlo za %.2f točke", d)
		}
	}
	os := v.os
	v.VrtiDo()
	v.Down(1, 500, 1500) // en prst nadaljuje okoli istega središča
	v.Move(700, 1500)
	v.Cancel()
	if d := odmik(v, os); v.os != os || v.kaziOs || d > 0.5 {
		t.Errorf("en prst: središče %v, odmik %.2f", v.os, d)
	}
	v.cx += 1e3 // modela ni na sliki
	if v.VrtiOd(); v.os != os {
		t.Error("prazna slika je spremenila središče")
	}
	v.Double(540, 1500)
	if v.os != (P3{}) {
		t.Error("ponastavitev je pustila središče")
	}

	w := nov()
	x, y := w.cx, w.cy
	w.Down(1, 500, 1500)
	w.Move(700, 1500)
	if w.cx != x || w.cy != y {
		t.Error("vrtenje brez kretnje je premaknilo pogled")
	}
	if (&View{}).VrtiOd() || (&View{}).Vrti(1, 1) {
		t.Error("kretnja brez modela")
	}
}
