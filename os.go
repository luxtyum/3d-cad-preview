// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Središče vrtenja. Običajno je v središču modela; pri povečanem dolgem modelu bi del, ki
// ga gledamo, ob vrtenju odšel z zaslona. Kretnja s tremi prsti ga zato postavi na del
// modela na sredini slike; velja do ponastavitve pogleda.

import "math"

// Točka modela v smereh zaslona: x desno, y gor, z proti gledalcu.
func zavrti(R [9]float32, p P3) P3 {
	r := func(i int) float64 { return float64(R[i])*p.X + float64(R[i+1])*p.Y + float64(R[i+2])*p.Z }
	return P3{r(0), r(3), r(6)}
}

// zasuk zavrti pogled za q tako, da središče vrtenja ostane na istem mestu zaslona.
func (v *View) zasuk(q Quat) {
	a := zavrti(v.rot.mat(), v.os)
	v.rot = q.mul(v.rot)
	b := zavrti(v.rot.mat(), v.os)
	v.cx += b.X - a.X
	v.cy += b.Y - a.Y
}

// VrtiOd začne kretnjo s tremi prsti: središče vrtenja je na žarku skozi sredino slike,
// v globini na pol poti med prvo in zadnjo ploskvijo. Če tam ni modela, velja najbližji
// žarek mreže čez sliko; če modela ni na sliki, se središče ne spremeni.
func (v *View) VrtiOd() bool {
	if !v.is3D() {
		return false
	}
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
	if !math.IsInf(naj, 1) { // nazaj v smeri modela: obratni zasuk je transponirana matrika
		v.os = zavrti([9]float32{R[0], R[3], R[6], R[1], R[4], R[7], R[2], R[5], R[8]}, p)
	}
	v.kaziOs = true
	return true
}

// Vrti nadaljuje kretnjo s tremi prsti za (dx, dy) točk; risbo premakne.
func (v *View) Vrti(dx, dy float64) bool {
	if v.Model == nil {
		return false
	}
	if v.is3D() {
		v.zasuk(axisQ(dx*0.5/v.DPI, 0, 1, 0).mul(axisQ(dy*0.5/v.DPI, 1, 0, 0)))
		return true
	}
	k := v.ppu()
	v.cx -= dx / k
	v.cy += dy / k
	return true
}

// VrtiDo konča kretnjo: oznaka središča izgine, središče ostane.
func (v *View) VrtiDo() bool {
	d := v.kaziOs
	v.kaziOs = false
	return d
}

// Križec v središču vrtenja, dokler so prsti na zaslonu.
func (v *View) drawOs(im *Img, ppu, off float64) {
	if !v.kaziOs || !v.is3D() {
		return
	}
	p := zavrti(v.rot.mat(), v.os)
	x, y := float32(float64(im.W)/2+(p.X-v.cx)*ppu), float32(float64(im.H)/2+(v.cy+off-p.Y)*ppu)
	r, w := float32(9*v.DPI), float32(2*v.DPI)
	im.line(x-r, y, x+r, y, w, luxCyan, 1, 0, im.H)
	im.line(x, y-r, x, y+r, w, luxCyan, 1, 0, im.H)
}
