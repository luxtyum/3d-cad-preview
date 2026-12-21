// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Klik na element ploske risbe: dolžina, premer, polmer, kot, kontura in razdalja do
// prejšnje izbire. Mere se berejo iz geometrije, zato delujejo enako za črte, polilinije
// in vstavljene bloke.

import (
	"math"
)

type Sel struct {
	P      *Path
	A, B   int    // prva in zadnja točka izbranega dela poti
	Kind   string // Črta, Lok, Krog, Krivulja, Točka
	C      P2
	R, Ang float64
	Len    float64
}

func circ3(a, b, c P2) (P2, float64, bool) {
	bx, by, cx, cy := b.X-a.X, b.Y-a.Y, c.X-a.X, c.Y-a.Y
	d := 2 * (bx*cy - by*cx)
	if d == 0 || math.Abs(d) < 1e-12*(bx*bx+by*by+cx*cx+cy*cy) {
		return P2{}, 0, false
	}
	ux, uy := (cy*(bx*bx+by*by)-by*(cx*cx+cy*cy))/d, (bx*(cx*cx+cy*cy)-cx*(bx*bx+by*by))/d
	return P2{a.X + ux, a.Y + uy}, math.Hypot(ux, uy), true
}

// Del poti ob odseku i, i+1. Loki so v risbi razdeljeni na enake korake do 2,9 stopinje;
// po tem se ločijo od pravih mnogokotnikov.
func feature(p *Path, i int) Sel {
	n := len(p.Pts)
	if n == 1 {
		return Sel{P: p, Kind: "Točka", C: p.Pts[0]}
	}
	for _, s := range [3]int{i - 1, i - 2, i} {
		if s < 0 || s+3 >= n {
			continue
		}
		q := p.Pts[s : s+4]
		c, r, ok := circ3(q[0], q[1], q[3])
		step := dist(q[0], q[1])
		if !ok || step == 0 {
			continue
		}
		on := func(a, b P2) bool {
			return math.Abs(dist(b, c)-r) < 1e-5*r && math.Abs(dist(a, b)-step) < 1e-3*step
		}
		if step/r > 0.0508 || !on(q[0], q[1]) || !on(q[1], q[2]) || !on(q[2], q[3]) {
			continue
		}
		a, b := s, s+3
		for a > 0 && on(p.Pts[a], p.Pts[a-1]) {
			a--
		}
		for b < n-1 && on(p.Pts[b], p.Pts[b+1]) {
			b++
		}
		// Središče iz oddaljenih točk je natančnejše.
		if c2, r2, ok := circ3(p.Pts[a], p.Pts[(2*a+b)/3], p.Pts[(a+2*b)/3]); ok {
			c, r = c2, r2
		}
		sl := Sel{P: p, A: a, B: b, Kind: "Lok", C: c, R: r}
		sl.Ang = float64(b-a) * 2 * math.Asin(min(1, step/(2*r)))
		sl.Len = sl.Ang * r
		if sl.Ang > 2*math.Pi-0.01 {
			sl.Kind, sl.Ang, sl.Len = "Krog", 2*math.Pi, 2*math.Pi*r
		}
		return sl
	}
	if p.Curved {
		return Sel{P: p, A: 0, B: n - 1, Kind: "Krivulja", Len: pathLen(p.Pts)}
	}
	// Ravna črta; vmesne točke na isti premici se združijo.
	a, b := i, i+1
	u := P2{p.Pts[b].X - p.Pts[a].X, p.Pts[b].Y - p.Pts[a].Y}
	l := math.Hypot(u.X, u.Y)
	same := func(f, t P2) bool {
		x, y := t.X-f.X, t.Y-f.Y
		d := math.Hypot(x, y)
		return l > 0 && d > 0 && math.Abs(x*u.Y-y*u.X) < 1e-6*d*l && x*u.X+y*u.Y > 0
	}
	for a > 0 && same(p.Pts[a-1], p.Pts[a]) {
		a--
	}
	for b < n-1 && same(p.Pts[b], p.Pts[b+1]) {
		b++
	}
	return Sel{P: p, A: a, B: b, Kind: "Črta", Len: dist(p.Pts[a], p.Pts[b])}
}

func segDist(q, a, b P2) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = min(1, max(0, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/l))
	}
	return math.Hypot(q.X-a.X-t*dx, q.Y-a.Y-t*dy)
}

// Element najbližje točki q, največ tol stran.
func (v *View) pickAt(q P2, tol float64) *Sel {
	d := v.Model.D
	best, bp, bi := tol, -1, 0
	for i := range d.Paths {
		p, b := &d.Paths[i], v.s2.pb[i]
		if p.Fill || q.X < b.x0-tol || q.X > b.x1+tol || q.Y < b.y0-tol || q.Y > b.y1+tol {
			continue
		}
		if len(p.Pts) == 1 {
			if x := dist(q, p.Pts[0]); x < best {
				best, bp, bi = x, i, 0
			}
			continue
		}
		for k := 0; k+1 < len(p.Pts); k++ {
			if x := segDist(q, p.Pts[k], p.Pts[k+1]); x < best {
				best, bp, bi = x, i, k
			}
		}
	}
	if bp < 0 {
		return nil
	}
	s := feature(&d.Paths[bp], bi)
	return &s
}

func (s *Sel) pts() []P2 {
	if s.Kind == "Točka" {
		return s.P.Pts
	}
	return s.P.Pts[s.A : s.B+1]
}

func (s *Sel) round() bool { return s.Kind == "Krog" || s.Kind == "Lok" || s.Kind == "Točka" }

func (s *Sel) same(o *Sel) bool { return s.P == o.P && s.A == o.A && s.B == o.B }

// Razdalja med izbirama: med središčema, pravokotno med vzporednima črtama, sicer najkrajša.
func between(a, b *Sel) (text string, d float64, p, q P2) {
	if a.round() && b.round() {
		return "Med središčema", dist(a.C, b.C), a.C, b.C
	}
	A, B := a.pts(), b.pts()
	if a.Kind == "Črta" && b.Kind == "Črta" {
		u := P2{A[len(A)-1].X - A[0].X, A[len(A)-1].Y - A[0].Y}
		w := P2{B[len(B)-1].X - B[0].X, B[len(B)-1].Y - B[0].Y}
		l, m := math.Hypot(u.X, u.Y), math.Hypot(w.X, w.Y)
		if l > 0 && m > 0 && math.Abs(u.X*w.Y-u.Y*w.X) < 1e-4*l*m {
			// Nožišče sredine druge črte na premici prve.
			q = P2{(B[0].X + B[len(B)-1].X) / 2, (B[0].Y + B[len(B)-1].Y) / 2}
			t := ((q.X-A[0].X)*u.X + (q.Y-A[0].Y)*u.Y) / (l * l)
			p = P2{A[0].X + t*u.X, A[0].Y + t*u.Y}
			return "Med vzporednicama", dist(p, q), p, q
		}
	}
	// Središče kroga do črte je uporabnejše od razdalje do oboda.
	if a.round() != b.round() {
		c, l := a, B
		if b.round() {
			c, l = b, A
		}
		p, d = c.C, math.Inf(1)
		q = p
		for i := 0; i+1 < len(l); i++ {
			if f := foot(c.C, l[i], l[i+1]); dist(f, c.C) < d {
				d, q = dist(f, c.C), f
			}
		}
		return "Od središča do črte", d, p, q
	}
	d = math.Inf(1)
	try := func(x, y P2) {
		if e := dist(x, y); e < d {
			d, p, q = e, x, y
		}
	}
	for i := 0; i+1 < len(A); i++ {
		for j := 0; j+1 < len(B); j++ {
			if crosses(A[i], A[i+1], B[j], B[j+1]) {
				return "Najkrajša razdalja", 0, A[i], A[i]
			}
			try(A[i], foot(A[i], B[j], B[j+1]))
			try(A[i+1], foot(A[i+1], B[j], B[j+1]))
			try(foot(B[j], A[i], A[i+1]), B[j])
			try(foot(B[j+1], A[i], A[i+1]), B[j+1])
		}
	}
	return "Najkrajša razdalja", d, p, q
}

func foot(q, a, b P2) P2 {
	dx, dy := b.X-a.X, b.Y-a.Y
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = min(1, max(0, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/l))
	}
	return P2{a.X + t*dx, a.Y + t*dy}
}

func crosses(a, b, c, d P2) bool {
	s := func(p, q, r P2) float64 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	return s(a, b, c)*s(a, b, d) < 0 && s(c, d, a)*s(c, d, b) < 0
}

// click izbere element pod kazalcem; prejšnja izbira ostane za merjenje razdalje.
func (v *View) click(x, y int) {
	k := v.ppu()
	s := v.pickAt(v.world(x, y), v.doseg()/k)
	switch {
	case s == nil:
		v.sel, v.prev, v.grp = nil, nil, nil
	case v.sel != nil && v.sel.same(s):
		v.prev = nil // drugi klik na isti element začne merjenje znova
	default:
		v.prev, v.sel = v.sel, s
	}
}

func signed(x float64) string {
	if math.Abs(x) < 0.005 {
		return "0"
	}
	if x < 0 {
		return "−" + num(-x)
	}
	return num(x)
}

func (v *View) selText() []string {
	s, d := v.sel, v.Model.D
	k, u := d.mm(), " "+T("mm")
	if k == 0 {
		k, u = 1, ""
	}
	n := func(x float64) string {
		if u == "" {
			return num(x * k)
		}
		return ln(x*k) + u
	}
	deg := func(a float64) string { return signed(math.Round(a*18000/math.Pi)/100) + "°" }
	var t []string
	switch s.Kind {
	case "Krog":
		t = []string{T("Krog  Ø{1}", n(2*s.R)), T("Polmer {1}", n(s.R)), T("Obseg {1}", n(s.Len))}
	case "Lok":
		t = []string{T("Lok  R{1}", n(s.R)), T("Premer Ø{1}", n(2*s.R)), T("Dolžina loka {1}", n(s.Len)) + "  ·  " + T("kot {1}", deg(s.Ang))}
	case "Črta":
		a, b := s.P.Pts[s.A], s.P.Pts[s.B]
		dx, dy := b.X-a.X, b.Y-a.Y
		ang := math.Atan2(dy, dx)
		if ang < -1e-9 { // smer risanja ni pomembna
			ang += math.Pi
		}
		if ang > math.Pi-1e-9 {
			ang = 0
		}
		t = []string{T("Črta  {1}", n(s.Len)), "ΔX " + n(math.Abs(dx)) + "  ·  ΔY " + n(math.Abs(dy)) + "  ·  " + T("kot {1}", deg(ang))}
	case "Krivulja":
		t = []string{T("Krivulja  {1}", n(s.Len))}
	case "Točka":
		t = []string{T("Točka")}
	}
	if s.round() {
		name := T("Središče")
		if s.Kind == "Točka" {
			name = T("Lega")
		}
		t = append(t, name+"  X "+signed(s.C.X*k)+"  ·  Y "+signed(s.C.Y*k))
	}
	if i, ok := v.Model.cut.of[s.P]; ok {
		l := v.Model.cut.loops[i]
		if l.open {
			t = append(t, T("Kontura ni sklenjena, dolžina {1}", n(l.len)))
		} else {
			a := num(l.area*k*k/100) + " cm²"
			if u == "" {
				a = num(l.area)
			}
			t = append(t, T("Kontura: obseg {1}", n(l.len))+"  ·  "+T("površina {1}", a))
		}
	}
	if s.P.Layer != "" {
		t = append(t, T("Sloj {1}", decodeText(s.P.Layer, true)))
	}
	if v.prev != nil {
		name, x, p, q := between(v.prev, s)
		t = append(t, T(name)+": "+n(x))
		if name == "Med središčema" {
			t = append(t, "ΔX "+n(math.Abs(p.X-q.X))+"  ·  ΔY "+n(math.Abs(p.Y-q.Y)))
		}
	}
	return t
}

const selColor = luxCyan

func (v *View) drawSel(im *Img, ppu, off float64) {
	if v.sel == nil || v.is3D() || v.isImg() {
		return
	}
	ox, oy := float64(im.W)/2-v.cx*ppu, float64(im.H)/2+(v.cy+off)*ppu
	X := func(q P2) (float32, float32) {
		f := func(x float64) float32 { return float32(min(max(x, -1e7), 1e7)) }
		return f(ox + q.X*ppu), f(oy - q.Y*ppu)
	}
	line := func(a, b P2, w, al float32) {
		ax, ay := X(a)
		bx, by := X(b)
		im.line(ax, ay, bx, by, w*float32(v.DPI), selColor, al, 0, im.H)
	}
	draw := func(s *Sel, w, al float32) {
		p := s.pts()
		for i := 1; i < len(p); i++ {
			line(p[i-1], p[i], w, al)
		}
		if s.round() { // križec v središču
			r := 6 * v.DPI / ppu
			line(P2{s.C.X - r, s.C.Y}, P2{s.C.X + r, s.C.Y}, 1.5, al)
			line(P2{s.C.X, s.C.Y - r}, P2{s.C.X, s.C.Y + r}, 1.5, al)
		}
	}
	draw(v.sel, 3.5, 1)
	if v.prev != nil {
		draw(v.prev, 2.5, 0.65)
		_, _, p, q := between(v.prev, v.sel)
		line(p, q, 1.3, 0.9)
	}
	// Okvirček z merami pod gumbi.
	_, fg, _, panel := v.colors()
	t := v.selText()
	th := 9 * v.DPI
	w := 0.0
	for i, s := range t {
		f := th
		if i == 0 {
			f *= 1.35
		}
		w = max(w, textWidth(s)*f)
	}
	x0, y0, step := 8*v.DPI, 38*v.DPI, 19*v.DPI
	// Če je izbrani element pod okvirčkom, gre okvirček na desno stran.
	if float64(v.dnX) < x0+w+40*v.DPI && float64(v.dnY) < y0+step*float64(len(t))+30*v.DPI {
		x0 = max(x0, float64(im.W)-w-28*v.DPI)
	}
	im.rect(int(x0), int(y0), int(x0+w+20*v.DPI), int(y0+step*float64(len(t))+14*v.DPI), panel, 0.94)
	im.rect(int(x0), int(y0), int(x0+3*v.DPI), int(y0+step*float64(len(t))+14*v.DPI), selColor, 1)
	y := y0 + 21*v.DPI
	for i, s := range t {
		f := th
		if i == 0 {
			f *= 1.35
		}
		im.text(s, x0+11*v.DPI, y, f, fg)
		y += step
	}
}
