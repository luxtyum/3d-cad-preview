// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"math"
	"testing"
)

// Palica 1000 × 20 × 40 mm, povečana na enem koncu.
func palica(t *testing.T) *View {
	t.Helper()
	m := &Mesh{}
	for i := 0; i < 8; i++ {
		m.Pos = append(m.Pos, Vec3{float32(i&1) * 1000, float32(i>>1&1) * 20, float32(i>>2&1) * 40})
	}
	m.Tri = []uint32{0, 3, 1, 0, 2, 3, 4, 5, 7, 4, 7, 6, 0, 1, 5, 0, 5, 4, 2, 7, 3, 2, 6, 7, 0, 6, 2, 0, 4, 6, 1, 3, 7, 1, 7, 5}
	v := newView(true, true)
	v.W, v.H, v.Dotik, v.Stock, v.Zapis = 1080, 2000, true, false, &Zapis{}
	v.SetModel(&Model{Kind: "STL", M: m}, nil)
	v.Render(true)
	v.zoom = 20
	p := zavrti(v.rot.mat(), P3{0.97, 0, 0})
	v.cx, v.cy = p.X, p.Y
	return v
}

func (v *View) naZaslonu(p P3) (float64, float64) {
	q := zavrti(v.rot.mat(), p)
	return float64(v.W)/2 + (q.X-v.cx)*v.ppu(), float64(v.H)/2 + v.offset() + (v.cy-q.Y)*v.ppu()
}

func (v *View) osZaslona(i int) P3 {
	R := v.rot.mat()
	return P3{float64(R[i]), float64(R[3+i]), float64(R[6+i])}
}

// Trije prsti: levo-desno vrti okoli X, gor-dol okoli Y, poševno okoli Z; os vrtenja miruje,
// gledani konec palice ostane na sliki.
func TestKretnjaVrtenje(t *testing.T) {
	for i, d := range [][2]float64{{9, 1}, {-1, 9}, {7, -7}, {-9, 2}, {0, -9}, {-6, -7}} {
		os := i % 3
		v := palica(t)
		if !v.Kretnja(3) || v.os.X < 0.9 || math.Hypot(v.os.Y, v.os.Z) > 0.05 {
			t.Fatalf("središče vrtenja %v ni na koncu palice", v.os)
		}
		a, b := v.osZaslona(os), v.osZaslona((os+1)%3)
		x0, y0 := v.naZaslonu(v.os)
		for k := 0; k < 40; k++ {
			v.KretnjaPremik(d[0], d[1])
		}
		if v.kret.os != os {
			t.Errorf("smer %v: os %d", d, v.kret.os)
		}
		if a1 := v.osZaslona(os); math.Hypot(a1.X-a.X, a1.Y-a.Y) > 1e-4 {
			t.Errorf("smer %v: os vrtenja se je premaknila %v → %v", d, a, a1)
		}
		if b1 := v.osZaslona((os + 1) % 3); dot(b, b1) > 0.9 {
			t.Errorf("smer %v: model se ni zavrtel", d)
		}
		if x, y := v.naZaslonu(v.os); math.Hypot(x-x0, y-y0) > 0.5 {
			t.Errorf("smer %v: središče je ušlo za %.2f, %.2f", d, x-x0, y-y0)
		}
		v.KretnjaDo()
		// en prst vrti okoli središča modela
		x0, y0 = v.naZaslonu(P3{})
		v.Down(1, 500, 1500)
		v.Move(700, 1450)
		v.Cancel()
		if x, y := v.naZaslonu(P3{}); math.Hypot(x-x0, y-y0) > 1e-6 {
			t.Error("en prst ne vrti okoli središča modela")
		}
	}
	// ploskev pred osjo gre za prstom
	v := palica(t)
	v.Kretnja(3)
	p := zavrti(transp(v.rot.mat()), add(zavrti(v.rot.mat(), v.os), P3{0, 0, 0.1}))
	x0, _ := v.naZaslonu(p)
	v.KretnjaPremik(12, 0)
	if x, _ := v.naZaslonu(p); x <= x0 {
		t.Error("vrtenje gre v nasprotno smer od prsta")
	}
	if (&View{}).Kretnja(3) || (&View{}).KretnjaPremik(1, 1) || v.Kretnja(5) {
		t.Error("neveljavna kretnja sprejeta")
	}
}

// Štirje prsti: prerez se začne na robu, gre za prstom in se na robu tudi konča.
func TestKretnjaPrerez(t *testing.T) {
	v := palica(t)
	v.reset()
	R := v.rot.mat()
	d := math.Copysign(12, float64(R[0])) // v smeri, kamor na zaslonu kaže X
	v.Kretnja(4)
	v.KretnjaPremik(d, 0)
	r := v.rez
	if r == nil || r.os != 0 || r.znak != -1 {
		t.Fatalf("prerez %+v", r)
	}
	h := v.polRazpon(0)
	if want := -h + 12/v.ppu()/math.Abs(float64(R[0])); math.Abs(r.d-want) > 1e-6 {
		t.Errorf("lega %v, pričakovana %v", r.d, want)
	}
	v.KretnjaPremik(20*d, 0)
	v.KretnjaDo()
	v.Kretnja(4) // ista os: nadaljevanje
	prej := r.d
	v.KretnjaPremik(d, 0)
	if v.rez != r || !(r.d > prej) {
		t.Error("prerez se ni nadaljeval")
	}
	// odrezani del ni več dosegljiv, ostali je
	v.Stock = false
	for _, c := range []struct {
		x  float64
		ok bool
	}{{r.d - 0.1, false}, {r.d + 0.1, true}} {
		x, y := v.naZaslonu(P3{c.x, 0, 0})
		if n, _ := v.zadetek(int(x), int(y)); (n >= 0) != c.ok {
			t.Errorf("zadetek pri %v: %d", c.x, n)
		}
	}
	v.Render(false)
	gumb := -1
	for i, b := range v.btns {
		if b.action == "rez" {
			gumb = i
		}
	}
	if gumb < 0 || v.Zapis.Scena.Rez != r {
		t.Fatal("ni gumba ali prereza v prizoru")
	}
	v.Tritap(540, 1900)
	if v.rez == nil {
		t.Error("prikaz celega modela je izklopil prerez")
	}
	v.do("rez")
	if v.rez != nil {
		t.Error("gumb ni izklopil prereza")
	}
	v.Kretnja(4)
	v.KretnjaPremik(-d, 0)
	if v.rez == nil || v.rez.znak != 1 {
		t.Fatal("prerez z druge strani")
	}
	v.KretnjaPremik(3*d, 0)
	v.KretnjaDo()
	if v.rez != nil {
		t.Error("prerez na robu modela ni izginil")
	}
	v.Zapis = nil
	if v.Kretnja(4) {
		t.Error("programski izris nima prereza")
	}
}

// Dvojni dotik poravna ploskev pravokotno na pogled in jo pusti pod prstom, trojni pokaže
// cel model in vrne stanje pred dotiki.
func TestDvotapTritap(t *testing.T) {
	v := palica(t)
	v.Stock = true
	v.reset()
	x, y := v.W/2, int(float64(v.H)/2+v.offset())
	for _, zasuk := range []Quat{viewIso, axisQ(33, 0.6, 0.8, 0).mul(viewIso), axisQ(170, 0, 0.6, 0.8), axisQ(100, 1, 0, 0)} {
		v.reset()
		v.rot = zasuk
		n0, p := v.zadetek(x, y)
		if n0 < 0 {
			t.Fatal("mimo modela")
		}
		v.Down(1, x, y)
		v.Up()
		if v.face == nil {
			t.Fatal("prvi dotik ni izbral ploskve")
		}
		m := zavrti(transp(v.rot.mat()), p)
		if !v.Dvotap(x, y) {
			t.Fatal("ni poravnal")
		}
		for i := 0; i < 3; i++ { // kvader: vsaka os leži natanko ob osi zaslona
			a := v.osZaslona(i)
			if max(math.Abs(a.X), math.Abs(a.Y), math.Abs(a.Z)) < 1-1e-5 {
				t.Errorf("os %d po poravnavi %v", i, a)
			}
		}
		if n, _, _ := v.Model.M.triPlane(n0); math.Abs(zavrti(v.rot.mat(), n).Z) < 1-1e-5 {
			t.Error("ploskev ni pravokotna na pogled")
		}
		if x1, y1 := v.naZaslonu(m); math.Hypot(x1-float64(x)-0.5, y1-float64(y)-0.5) > 0.5 {
			t.Errorf("točka pod prstom je ušla na %.1f, %.1f", x1, y1)
		}
		if v.Tritap(x, y); v.face != nil || v.Shape != 0 || v.rot != viewIso || v.zoom != 1 {
			t.Error("trojni dotik ni povrnil pogleda")
		}
	}
	if v.Dvotap(5, v.H-200) {
		t.Error("dvojni dotik mimo modela")
	}
	// prej izbrana ploskev ostane
	v.Down(1, x, y)
	v.Up()
	v.Down(1, x, y)
	v.Up()
	if v.Tritap(x, y); v.face == nil {
		t.Error("trojni dotik je sprostil prej izbrano ploskev")
	}
}
