// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Kretnje na zaslonu na dotik (brskalnik, Android):
//   - en prst vrti okoli središča modela, dva prsta povečata in premakneta (view.go);
//   - trije prsti vrtijo okoli ene osi modela: levo-desno X, gor-dol Y, poševno Z. Dovolj je,
//     da se premika en prst. Os gre skozi del modela na sredini slike, da pri povečanem
//     dolgem modelu gledani del ne odide z zaslona;
//   - štirje prsti z istimi smermi premikajo prerez po osi X, Y ali Z (rez.go);
//   - dvojni dotik poravna pogled pravokotno na ploskev, trojni ponastavi pogled.

import "math"

// Točka modela v smereh zaslona: x desno, y gor, z proti gledalcu.
func zavrti(R [9]float32, p P3) P3 {
	r := func(i int) float64 { return float64(R[i])*p.X + float64(R[i+1])*p.Y + float64(R[i+2])*p.Z }
	return P3{r(0), r(3), r(6)}
}

// zasuk zavrti pogled za q tako, da točka modela o ostane na istem mestu zaslona.
func (v *View) zasuk(q Quat, o P3) {
	a := zavrti(v.rot.mat(), o)
	v.rot = q.mul(v.rot)
	b := zavrti(v.rot.mat(), o)
	v.cx += b.X - a.X
	v.cy += b.Y - a.Y
}

func transp(R [9]float32) [9]float32 {
	return [9]float32{R[0], R[3], R[6], R[1], R[4], R[7], R[2], R[5], R[8]}
}

type kretnja struct {
	prsti  int     // 3: vrtenje, 4: prerez
	os     int     // 0 X, 1 Y, 2 Z; -1, dokler smer ni znana
	x, y   float64 // premik do določitve smeri, nato smer na zaslonu (y navzdol)
	faktor float64 // predznak (in pri prerezu merilo), da gre model za prstom
}

// srediSliko vrne središče vrtenja: na žarku skozi sredino slike, v globini na pol poti med
// prvo in zadnjo ploskvijo. Če tam ni modela, velja najbližji žarek mreže čez sliko; če
// modela ni na sliki, središče modela.
func (v *View) srediSliko() P3 {
	const n = 6 // žarki -n … n v vsaki smeri
	t, b := v.margins()
	k := v.ppu()
	dx, dy := float64(v.W)/k/(2*n+2), math.Max(20, float64(v.H)-t-b)/k/(2*n+2)
	var lo, hi [2*n + 1][2*n + 1]float64
	for i := range lo {
		for j := range lo[i] {
			lo[i][j], hi[i][j] = math.Inf(1), math.Inf(-1)
		}
	}
	m, R := v.Model.M, v.rot.mat()
	pr := func(i uint32) P3 {
		p := zavrti(R, p3(m.Pos[i]))
		return P3{(p.X - v.cx) / dx, (p.Y - v.cy) / dy, p.Z}
	}
	meje := func(a, b, c float64) (int, int) {
		return int(math.Ceil(math.Max(min(a, b, c), -n))), int(math.Floor(math.Min(max(a, b, c), n)))
	}
	for t := 0; t+2 < len(m.Tri); t += 3 {
		a, b, c := pr(uint32(m.Tri[t])), pr(uint32(m.Tri[t+1])), pr(uint32(m.Tri[t+2]))
		d := (b.Y-c.Y)*(a.X-c.X) + (c.X-b.X)*(a.Y-c.Y)
		if !(math.Abs(d) > 1e-12) {
			continue
		}
		x0, x1 := meje(a.X, b.X, c.X)
		y0, y1 := meje(a.Y, b.Y, c.Y)
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				l1 := ((b.Y-c.Y)*(float64(x)-c.X) + (c.X-b.X)*(float64(y)-c.Y)) / d
				l2 := ((c.Y-a.Y)*(float64(x)-c.X) + (a.X-c.X)*(float64(y)-c.Y)) / d
				if l1 < -1e-9 || l2 < -1e-9 || l1+l2 > 1+1e-9 {
					continue
				}
				if v.rez != nil && v.odrezan(l1, l2, m.Tri[t:t+3]) {
					continue
				}
				z := l1*a.Z + l2*b.Z + (1-l1-l2)*c.Z
				lo[x+n][y+n], hi[x+n][y+n] = min(lo[x+n][y+n], z), max(hi[x+n][y+n], z)
			}
		}
	}
	naj, p := math.Inf(1), P3{}
	for i := range lo {
		for j := range lo[i] {
			x, y := float64(i-n)*dx, float64(j-n)*dy
			if r := math.Hypot(x, y); hi[i][j] >= lo[i][j] && r < naj {
				naj, p = r, P3{v.cx + x, v.cy + y, (lo[i][j] + hi[i][j]) / 2}
			}
		}
	}
	if math.IsInf(naj, 1) {
		return P3{}
	}
	return zavrti(transp(R), p) // nazaj v smeri modela
}

// Kretnja začne kretnjo s tremi ali štirimi prsti; os določi smer prvega premika.
func (v *View) Kretnja(prsti int) bool {
	v.kret = nil
	if !v.is3D() || prsti < 3 || prsti > 4 || prsti == 4 && v.Zapis == nil {
		return false // prerez zna samo izris z grafičnim čipom
	}
	v.kret = &kretnja{prsti: prsti, os: -1}
	if prsti == 3 {
		v.os = v.srediSliko()
	}
	return true
}

// KretnjaPremik premakne prste za (dx, dy) točk; pri risbi in sliki premakne pogled.
func (v *View) KretnjaPremik(dx, dy float64) bool {
	k := v.kret
	if k == nil {
		if v.Model == nil || v.is3D() {
			return false
		}
		p := v.ppu()
		v.cx -= dx / p
		v.cy += dy / p
		return true
	}
	if k.os < 0 {
		k.x, k.y = k.x+dx, k.y+dy
		l := math.Hypot(k.x, k.y)
		if l < 10*v.DPI {
			return false
		}
		dx, dy = k.x, k.y
		switch t := math.Abs(k.y / l); {
		case t < 0.38: // do 22,5° od vodoravne
			k.os, k.x, k.y = 0, 1, 0
		case t > 0.92:
			k.os, k.x, k.y = 1, 0, -1
		default:
			k.os, k.x, k.y = 2, math.Sqrt2/2, math.Copysign(math.Sqrt2/2, k.x*k.y)
		}
		R := v.rot.mat()
		a := P3{float64(R[k.os]), float64(R[3+k.os]), float64(R[6+k.os])} // os na zaslonu
		if k.prsti == 3 {                                                 // ploskve pred osjo gredo za prstom
			s := a.Y*k.x + a.X*k.y
			if math.Abs(s) < 0.15 { // os kaže proti gledalcu: v desno je v smeri urinega kazalca
				s = -a.Z
			}
			k.faktor = math.Copysign(0.5, s) / v.DPI
		} else {
			s := a.X*k.x - a.Y*k.y
			k.faktor = math.Copysign(1/math.Max(math.Abs(s), 0.35), s)
		}
	}
	t := (dx*k.x + dy*k.y) * k.faktor
	if k.prsti == 3 {
		R := v.rot.mat()
		v.zasuk(axisQ(t, float64(R[k.os]), float64(R[3+k.os]), float64(R[6+k.os])), v.os)
	} else {
		v.premakniRez(k.os, t/v.ppu())
	}
	return true
}

func (v *View) KretnjaDo() bool {
	d := v.kret != nil
	v.kret = nil
	v.zakljuciRez()
	return d
}

// Dvotap (dvojni dotik) obrne ploskev pod prstom pravokotno proti gledalcu; dotaknjena
// točka ostane pod prstom, robovi modela pa se poravnajo z zaslonom.
func (v *View) Dvotap(x, y int) bool {
	if v.Model == nil || !v.is3D() || v.hit(x, y) >= 0 {
		return v.Down(1, x, y)
	}
	t, p := v.zadetek(x, y)
	if t < 0 {
		return false
	}
	R := v.rot.mat()
	n, _, ok := v.Model.M.facePlane(t)
	if v.naRezu(t) {
		n, ok = v.rez.normala(), true
	}
	if !ok {
		return false
	}
	N := zavrti(R, n)
	if N.Z < 0 {
		N = scale(N, -1)
	}
	q := Quat{1, 0, 0, 0}
	if l := math.Hypot(N.X, N.Y); l > 1e-9 {
		q = axisQ(math.Atan2(l, N.Z)*180/math.Pi, N.Y/l, -N.X/l, 0)
	}
	S := q.mul(v.rot).mat()
	naj, kot := 0.0, 0.0 // os modela, ki najbolj leži v ravnini zaslona, na najbližji kot 90°
	for i := 0; i < 3; i++ {
		if l := math.Hypot(float64(S[i]), float64(S[3+i])); l > naj+1e-6 {
			naj, kot = l, math.Atan2(float64(S[3+i]), float64(S[i]))*180/math.Pi
		}
	}
	v.zasuk(axisQ(math.Round(kot/90)*90-kot, 0, 0, 1).mul(q), zavrti(transp(R), p))
	return true
}

// Tritap (trojni dotik) prikaže cel model. Ploskev, ki jo je izbral šele prvi od treh
// dotikov, se sprosti.
func (v *View) Tritap(x, y int) bool {
	if v.Model == nil || v.hit(x, y) >= 0 {
		return v.Down(1, x, y)
	}
	if v.face != nil && !v.predFace {
		v.clearFace()
		v.Shape, v.Axis = v.predDot[0], v.predDot[1]
	}
	v.reset()
	return true
}

var imeOsi = [3]string{"X", "Y", "Z"}

// Med vrtenjem s tremi prsti je vidna os skozi središče vrtenja.
func (v *View) drawOs(im *Img, ppu, off float64) {
	k := v.kret
	if k == nil || k.prsti != 3 {
		return
	}
	R := v.rot.mat()
	p := zavrti(R, v.os)
	x, y := float64(im.W)/2+(p.X-v.cx)*ppu, float64(im.H)/2+(v.cy+off-p.Y)*ppu
	crta := func(dx, dy float64) {
		im.line(float32(x-dx), float32(y-dy), float32(x+dx), float32(y+dy), float32(2*v.DPI), luxCyan, 1, 0, im.H)
	}
	if k.os < 0 {
		r := 9 * v.DPI
		crta(r, 0)
		crta(0, r)
		return
	}
	dx, dy := float64(R[k.os])*90*v.DPI, -float64(R[3+k.os])*90*v.DPI
	crta(dx, dy)
	im.dot(float32(x), float32(y), float32(8*v.DPI), luxCyan, 1, 0, im.H)
	im.text(imeOsi[k.os], x+dx+8*v.DPI, y+dy, 13*v.DPI, luxCyan)
}
