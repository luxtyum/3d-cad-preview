// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

func boxMesh(a, b, c float64, q Quat) *Mesh {
	m := &Mesh{}
	R := q.mat()
	for i := 0; i < 8; i++ {
		p := [3]float32{float32(a * float64(i&1)), float32(b * float64(i>>1&1)), float32(c * float64(i>>2&1))}
		m.Pos = append(m.Pos, Vec3{R[0]*p[0] + R[1]*p[1] + R[2]*p[2] + 7, R[3]*p[0] + R[4]*p[1] + R[5]*p[2] - 3, R[6]*p[0] + R[7]*p[1] + R[8]*p[2]})
	}
	m.Tri = []uint32{0, 1, 3, 0, 3, 2, 4, 5, 7, 4, 7, 6, 0, 1, 5, 0, 5, 4, 2, 3, 7, 2, 7, 6, 0, 2, 6, 0, 6, 4, 1, 3, 7, 1, 7, 5}
	return m
}

func cylMesh(r, h float64, n int) *Mesh {
	m := &Mesh{Pos: []Vec3{{0, 0, 0}, {float32(h), 0, 0}}}
	for i := 0; i < n; i++ {
		s, c := math.Sincos(2*math.Pi*float64(i)/float64(n) + 0.1)
		m.Pos = append(m.Pos, Vec3{0, float32(r * c), float32(r * s)}, Vec3{float32(h), float32(r * c), float32(r * s)})
		a, b := uint32(2+2*i), uint32(2+2*((i+1)%n))
		m.Tri = append(m.Tri, 0, a, b, 1, a+1, b+1, a, b, a+1, b, b+1, a+1)
	}
	return m
}

func TestSurovec(t *testing.T) {
	get := func(m *Mesh, allow int) (*View, string) {
		v := newView(true, true)
		v.W, v.H, v.Allow = 1150, 820, allow
		v.SetModel(&Model{Kind: "STEP", M: m}, nil)
		return v, v.stockText()
	}
	for _, c := range []struct {
		m     *Mesh
		allow int
		want  string
	}{
		{boxMesh(100, 50.2, 10, Quat{1, 0, 0, 0}), 0, "Surovec: kvader 100 × 51 × 10 mm  (ali valj Ø112 × 10 mm)  ·  brez dodatka"},
		{boxMesh(100, 50.2, 10, Quat{1, 0, 0, 0}), 20, "Surovec: kvader 104 × 55 × 14 mm  (ali valj Ø116 × 14 mm)  ·  dodatek 2 mm na stran"},
		{boxMesh(100, 50, 10, axisQ(33, 0, 0, 1)), 0, "Surovec: kvader 100 × 50 × 10 mm  (ali valj Ø112 × 10 mm)  ·  brez dodatka  ·  najmanjši, poševno na osi"},
		{boxMesh(100, 50, 10, axisQ(33, 0, 0, 1).mul(axisQ(21, 1, 0, 0))), 5, "Surovec: kvader 101 × 51 × 11 mm  (ali valj Ø113 × 11 mm)  ·  dodatek 0,5 mm na stran  ·  najmanjši, poševno na osi"},
		{cylMesh(20, 120, 37), 10, "Surovec: valj Ø42 × 122 mm  (ali kvader 122 × 42 × 42 mm)  ·  dodatek 1 mm na stran"},
	} {
		if _, s := get(c.m, c.allow); s != c.want {
			t.Errorf("\n dobil %s\n hočem %s", s, c.want)
		}
	}
	t0 := time.Now()
	m := torusMesh(1000)
	m.prepare()
	_, b := m.stockBoxes()
	fmt.Println("2M trikotnikov, izračun surovca:", time.Since(t0), b.D, b.Dia)
}

func dxfOf(ents ...string) string {
	s := "0\nSECTION\n2\nHEADER\n9\n$INSUNITS\n70\n4\n0\nENDSEC\n0\nSECTION\n2\nENTITIES\n"
	for _, e := range ents {
		s += e
	}
	return s + "0\nENDSEC\n0\nEOF\n"
}
func dl(x0, y0, x1, y1 float64, layer string) string {
	return fmt.Sprintf("0\nLINE\n8\n%s\n10\n%g\n20\n%g\n11\n%g\n21\n%g\n", layer, x0, y0, x1, y1)
}
func dc(x, y, r float64) string {
	return fmt.Sprintf("0\nCIRCLE\n8\n0\n10\n%g\n20\n%g\n40\n%g\n", x, y, r)
}

func TestRazrez(t *testing.T) {
	q := func(a float64, gap float64) (s string) { // pravokotnik 200 x 100, zavrten za a
		sn, c := math.Sincos(a)
		p := func(x, y float64) (float64, float64) { return x*c - y*sn, x*sn + y*c }
		pt := [][2]float64{{0, 0}, {200, 0}, {200, 100}, {0, 100}, {0, gap}}
		for i := 0; i < 4; i++ {
			x0, y0 := p(pt[i][0], pt[i][1])
			x1, y1 := p(pt[i+1][0], pt[i+1][1])
			s += dl(x0, y0, x1, y1, "0")
		}
		return
	}
	run := func(name, d string) *View {
		m, err := load([]byte(d))
		if err != nil {
			t.Fatal(err)
		}
		v := newView(true, true)
		v.W, v.H = 900, 560
		v.SetModel(m, nil)
		savePNG("/tmp/o/"+name+".png", v.Render(false))
		return v
	}
	holes := dc(20, 20, 4) + dc(180, 20, 4) + dc(20, 80, 4) + dc(180, 80, 4) + dc(100, 50, 20)
	v := run("r1", dxfOf(q(0, 0), holes, dl(60, 0, 60, 100, "BEND")))
	c := &v.Model.cut
	if !c.Is || c.Loops != 6 || c.Parts != 1 || len(c.Gaps) != 0 || c.Double != 0 || c.Aux != 1 || len(c.Holes) != 2 || c.Holes[0].n != 4 {
		t.Errorf("%+v", c)
	}
	if a, l := 20000-math.Pi*(4*16+400), 600+math.Pi*(4*8+40); math.Abs(c.Area-a) > 5 || math.Abs(c.Len-l) > 0.5 {
		t.Error("površina ali dolžina", c.Area, a, c.Len, l)
	}
	fmt.Println(v.stockText(), "|", c.text(1))
	v = run("r2", dxfOf(q(0, 3), dc(100, 50, 20), dc(100, 50, 20)))
	if c := &v.Model.cut; !c.Is || c.Parts != 1 || len(c.Gaps) != 2 || c.Double != 1 {
		t.Errorf("napake niso najdene: %+v", c)
	}
	fmt.Println(v.Model.cut.Is, v.Model.cut.warn(true))
	// Gumb »Nesklenjene« skrije opozorilo o nesklenjenih konturah (podvojene črte ostanejo).
	gumb := func() bool {
		v.Render(false)
		for _, b := range v.btns {
			if b.action == "gaps" {
				return b.on
			}
		}
		t.Fatal("ni gumba za nesklenjene konture")
		return false
	}
	vse, brez := v.Model.cut.warn(true), v.Model.cut.warn(false)
	if !gumb() || v.Model.cut.warn(v.Gaps) != vse {
		t.Error("nesklenjene konture morajo biti privzeto prikazane")
	}
	v.do("gaps")
	if gumb() || v.Model.cut.warn(v.Gaps) != brez || brez == "" || len(brez) >= len(vse) {
		t.Errorf("po preklopu: %q (prej %q)", brez, vse)
	}
	v = run("r3", dxfOf(q(0.5, 0)))
	if w, h, _ := v.stock2(); w != 204 && h != 204 || min(w, h) != 104 {
		t.Error("poševen kos", w, h)
	}
	v = run("r4", dxfOf(dc(0, 0, 50), dc(0, 0, 10), dc(30, 0, 3), dc(-30, 0, 3)))
	if !v.cyl() || v.dia2() != 104 {
		t.Error("okrogel kos", v.dia2())
	}
}

func TestPreklop(t *testing.T) {
	v := newView(true, true)
	v.W, v.H, v.Allow = 1000, 620, 0
	v.SetModel(&Model{Kind: "STEP", M: boxMesh(100, 50, 10, axisQ(30, 0, 0, 1))}, nil)
	vol := func() float64 { s := v.stock3(); return s[0] * s[1] * s[2] }
	if vol() != 50000 {
		t.Error(v.stock3())
	}
	savePNG("/tmp/o/p1.png", v.Render(false))
	v.Key('M')
	if s := v.stock3(); s != [3]float64{112, 94, 10} { // 100cos30+50sin30, 100sin30+50cos30
		t.Error("po oseh", s)
	}
	if v.cyl() {
		t.Error("preklop škatle je zamenjal obliko")
	}
	savePNG("/tmp/o/p2.png", v.Render(false))
	// Valj po vseh treh oseh: premer je diagonala druge dvojice mer.
	v = newView(true, true)
	v.W, v.H, v.Allow = 1000, 620, 0
	v.SetModel(&Model{Kind: "STEP", M: boxMesh(100, 50, 10, Quat{1, 0, 0, 0})}, nil)
	v.Key('V')
	got := map[string]bool{}
	for i := 0; i < 3; i++ {
		d, l := v.cyl3()
		got[fmt.Sprint(v.axisName(), " ", d, "x", l)] = true
		savePNG(fmt.Sprintf("/tmp/o/o%d.png", i), v.Render(false))
		v.Key('O')
	}
	for _, w := range []string{"Os X 51x100", "Os Y 101x50", "Os Z 112x10"} {
		if !got[w] {
			t.Error(w, got)
		}
	}
}

func TestIzbira(t *testing.T) {
	// Plošča z zaobljenim vogalom (polilinija z lokom R10), luknjami in vstavljenim krogom.
	lw := "0\nLWPOLYLINE\n8\nOBRIS\n90\n5\n70\n1\n10\n0\n20\n0\n10\n200\n20\n0\n10\n200\n20\n90\n42\n0.41421356237309503\n10\n190\n20\n100\n10\n0\n20\n100\n"
	m, err := load([]byte(dxfOf(lw, dc(20, 20, 4), dc(80, 20, 4), dc(100, 60, 20), dl(40, 80, 60, 80, "0"))))
	if err != nil {
		t.Fatal(err)
	}
	v := newView(true, true)
	v.W, v.H = 1000, 620
	v.SetModel(m, nil)
	v.Render(false)
	tap := func(x, y float64) []string {
		k := v.ppu()
		px, py := int(math.Round((x-v.cx)*k+float64(v.W)/2)), int(math.Round(float64(v.H)/2+v.offset()-(y-v.cy)*k))
		v.Down(1, px, py)
		v.Move(px+1, py)
		v.Up()
		if v.sel == nil {
			return nil
		}
		return v.selText()
	}
	has := func(got []string, want ...string) {
		t.Helper()
		for _, w := range want {
			ok := false
			for _, g := range got {
				ok = ok || g == w
			}
			if !ok {
				t.Errorf("manjka %q v %q", w, got)
			}
		}
	}
	has(tap(24, 20), "Krog  Ø8 mm", "Polmer 4 mm", "Obseg 25,13 mm", "Središče  X 20  ·  Y 20")
	has(tap(84, 20), "Krog  Ø8 mm", "Med središčema: 60 mm", "ΔX 60 mm  ·  ΔY 0 mm")
	savePNG("/tmp/o/i1.png", v.Render(false))
	has(tap(100, 0), "Črta  200 mm", "Od središča do črte: 20 mm", "Sloj OBRIS", "ΔX 200 mm  ·  ΔY 0 mm  ·  kot 0°")
	has(tap(100, 100), "Črta  190 mm", "Med vzporednicama: 100 mm")
	s45 := 10 * math.Sqrt2 / 2
	has(tap(190+s45, 90+s45), "Lok  R10 mm", "Dolžina loka 15,71 mm  ·  kot 90°", "Središče  X 190  ·  Y 90")
	savePNG("/tmp/o/i2.png", v.Render(false))
	if tap(150, 40) != nil {
		t.Error("klik v prazno mora počistiti izbiro")
	}
	cx := v.cx
	v.Down(1, 300, 300)
	v.Move(340, 300)
	v.Up()
	if v.sel != nil || v.cx == cx {
		t.Error("vlečenje mora premakniti risbo in ne izbirati")
	}
}

// Gumb mm/in preklopi enoto izpisa.
func TestEnotaGumb(t *testing.T) {
	d, _ := os.ReadFile("../paket/datoteke/vzorci/vzorec.dxf")
	if d == nil {
		t.Skip()
	}
	m, err := load(d)
	if err != nil {
		t.Fatal(err)
	}
	v := newView(true, true)
	v.SetModel(m, nil)
	v.Stock = true
	v.Render(false)
	a := v.stockText()
	v.do("unit")
	defer func() { palci = false }()
	v.Render(false)
	b := v.stockText()
	if !strings.Contains(a, " mm") || !strings.Contains(b, " in") || strings.Contains(b, "104") {
		t.Fatal(a, "|", b)
	}
}

// Krogi iz mnogokotnikov imajo malo različne premere; izpis jih združi v eno skupino.
func TestLuknjeEnakegaPremera(t *testing.T) {
	c := &Cut{Is: true, Loops: 9, Parts: 1, Holes: []hole{{14, 4}, {14.0000003, 4}, {70, 1}}}
	if s := c.text(1); !strings.Contains(s, "8× Ø14") || strings.Contains(s, "4× Ø14") {
		t.Fatalf("luknje niso združene: %q", s)
	}
}
