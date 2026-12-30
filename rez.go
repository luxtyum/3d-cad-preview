// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Prerez modela z ravnino, pravokotno na os X, Y ali Z (kretnja s štirimi prsti). Riše ga
// web/izris.js; programski izris (Windows) prereza nima.

import "math"

type Rez struct {
	os   int
	d    float64 // lega ravnine v modelu
	znak float64 // odrezano je, kjer je znak·(p[os]-d) > 0
}

func os3(p Vec3, i int) float64 { return float64([3]float32{p.X, p.Y, p.Z}[i]) }

// normala kaže v odrezano stran.
func (r *Rez) normala() P3 {
	n := [3]float64{}
	n[r.os] = r.znak
	return P3{n[0], n[1], n[2]}
}

func (v *View) polRazpon(os int) float64 { return v.size[os] / 2 / v.Model.unit }

// premakniRez premakne ravnino; nov prerez se začne na tisti strani modela, od katere se
// prst odmika.
func (v *View) premakniRez(os int, t float64) {
	h := v.polRazpon(os)
	if v.rez == nil || v.rez.os != os {
		if t == 0 {
			return
		}
		z := -math.Copysign(1, t)
		v.rez = &Rez{os, z * h, z}
	}
	v.rez.d = min(max(v.rez.d+t, -h), h)
}

// zakljuciRez odstrani prerez, ki je potisnjen nazaj na rob modela.
func (v *View) zakljuciRez() {
	if r := v.rez; r != nil && r.znak*r.d >= v.polRazpon(r.os)*0.999 {
		v.rez = nil
	}
}

// Oznaka na gumbu, ki prerez izklopi: os in razdalja od začetka modela.
func (v *View) rezNapis() string {
	r, u := v.rez, " mm"
	if palci {
		u = " in"
	}
	return imeOsi[r.os] + " " + ln(r.d*v.Model.unit+v.size[r.os]/2) + u + "  ×"
}

// odrezan pove, ali je točka trikotnika (l1, l2, 1-l1-l2) v odrezanem delu.
func (v *View) odrezan(l1, l2 float64, t []uint32) bool {
	m, r := v.Model.M, v.rez
	p := l1*os3(m.Pos[t[0]], r.os) + l2*os3(m.Pos[t[1]], r.os) + (1-l1-l2)*os3(m.Pos[t[2]], r.os)
	return r.znak*(p-r.d) > 0
}

// naRezu: skozi prerez se vidi notranja stran trikotnika t, torej je na sliki rezna ploskev.
func (v *View) naRezu(t int) bool {
	if v.rez == nil {
		return false
	}
	R := v.rot.mat()
	n, _, ok := v.Model.M.triPlane(t)
	if v.Model.M.navznoter() {
		n = scale(n, -1)
	}
	return ok && zavrti(R, n).Z < 0 && zavrti(R, v.rez.normala()).Z > 0
}

// navznoter: trikotniki so obrnjeni v notranjost (prostornina je negativna).
func (m *Mesh) navznoter() bool {
	s := 0.0
	for t := 0; t+2 < len(m.Tri); t += 3 {
		s += dot(p3(m.Pos[m.Tri[t]]), cross(p3(m.Pos[m.Tri[t+1]]), p3(m.Pos[m.Tri[t+2]])))
	}
	return s < 0
}
