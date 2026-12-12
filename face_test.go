// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"strings"
	"testing"
)

func TestSurovecNaPloskvi(t *testing.T) {
	v := newView(true, true)
	v.W, v.H, v.Allow = 900, 600, 0
	v.Fit = false // po oseh: poševni kos ima večji surovec
	v.SetModel(&Model{Kind: "STEP", M: boxMesh(100, 50, 10, axisQ(33, 0, 0, 1).mul(axisQ(21, 1, 0, 0)))}, nil)
	v.rot = viewTop
	v.Render(false)
	before := v.stock3()
	if before[0]*before[1]*before[2] <= 100*50*10*1.05 {
		t.Fatalf("surovec po oseh bi moral biti večji: %v", before)
	}
	// Klik sredi okna (miška se ne premakne) izbere ploskev.
	v.Down(1, v.W/2, v.H/2+20)
	v.Up()
	if v.face == nil {
		t.Fatal("ploskev ni izbrana")
	}
	s := v.stock3()
	sortFloats(s[:])
	if s != [3]float64{10, 50, 100} {
		t.Errorf("surovec na ploskvi %v, pričakovano 10 × 50 × 100", s)
	}
	if !strings.Contains(v.stockText(), T("na izbrani ploskvi")) {
		t.Error(v.stockText())
	}
	modra := 0
	for _, c := range v.Model.M.Col {
		if c == luxCyan {
			modra++
		}
	}
	if modra != 6 || len(v.Model.M.Pos) != 8+6 {
		t.Errorf("obarvanih oglišč %d, vseh %d (ploskev sta 2 trikotnika z novimi oglišči)", modra, len(v.Model.M.Pos))
	}
	v.Render(false)
	gumb := false
	for _, b := range v.btns {
		gumb = gumb || b.action == "face"
	}
	if !gumb {
		t.Error("ni gumba »Po ploskvi«")
	}
	// Vlečenje vrti in ne izbira.
	v.Down(1, 5, v.H/2)
	v.Move(60, v.H/2+40)
	v.Up()
	if v.face == nil {
		t.Error("vlečenje je izbrisalo izbiro")
	}
	// Klik mimo modela izklopi izbiro in vrne barve.
	v.rot = viewTop
	v.Down(1, 3, v.H-60)
	v.Up()
	if v.face != nil || v.Model.M.Col != nil || len(v.Model.M.Pos) != 8 {
		t.Error("klik mimo modela ni izklopil izbire")
	}
	if v.stock3() != before {
		t.Error("surovec se ni vrnil", v.stock3(), before)
	}
	// Gumb »Po ploskvi« izklopi izbiro.
	v.Down(1, v.W/2, v.H/2+20)
	v.Up()
	v.do("face")
	if v.face != nil {
		t.Error("gumb ni izklopil izbire")
	}
	// Brez surovca klik ne izbira.
	v.Stock = false
	v.Down(1, v.W/2, v.H/2+20)
	v.Up()
	if v.face != nil {
		t.Error("izbira brez surovca")
	}
}
