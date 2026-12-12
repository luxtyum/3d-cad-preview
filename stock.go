// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Surovec: najmanjša škatla (in valj) okoli modela, povečana za dodatek za obdelavo.

import (
	"math"
	"math/rand"
	"sort"
)

// Stopnje dodatka na stran v desetinkah milimetra.
var allowances = []int{0, 5, 10, 15, 20, 30, 40, 50, 80, 100}

type cylT struct {
	C   P3
	Dia float64
}

type Box struct {
	Ax   [3]P3 // pravokotne osi
	C    P3    // središče (enote pripravljene mreže)
	D    [3]float64
	Skew bool // ni poravnana z osmi modela
	// Najmanjši valj: os (indeks Ax), središče in premer.
	CylAx int
	Cyl   [3]cylT // najmanjši krog okoli vsake osi; izbrani je prepisan v CylC in Dia
	CylC  P3
	Dia   float64
	Round bool // valj porabi manj materiala kot kvader
}

func p3(v Vec3) P3 { return P3{float64(v.X), float64(v.Y), float64(v.Z)} }

// Škatla v danih oseh, izmerjena po vseh točkah.
func (m *Mesh) boxIn(ax [3]P3) Box {
	lo := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	hi := [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, i := range m.Tri {
		p := p3(m.Pos[i])
		for k := range ax {
			d := dot(p, ax[k])
			lo[k], hi[k] = min(lo[k], d), max(hi[k], d)
		}
	}
	b := Box{Ax: ax}
	for k := range ax {
		b.D[k] = hi[k] - lo[k]
		b.C = add(b.C, scale(ax[k], (hi[k]+lo[k])/2))
	}
	return b
}

func (b Box) vol() float64 {
	const e = 1e-4 // da se tudi ravne ploskve primerjajo po površini
	return (b.D[0] + e) * (b.D[1] + e) * (b.D[2] + e)
}

// Smeri največjih ravnih ploskev; surovec skoraj vedno leži na eni od njih.
func (m *Mesh) flatDirs(n int) []P3 {
	type acc struct {
		v P3
		a float64
	}
	sum := map[[3]int]*acc{}
	for t := 0; t+2 < len(m.Tri); t += 3 {
		a, b, c := p3(m.Pos[m.Tri[t]]), p3(m.Pos[m.Tri[t+1]]), p3(m.Pos[m.Tri[t+2]])
		x := cross(sub(b, a), sub(c, a))
		l := math.Sqrt(dot(x, x))
		if l < 1e-14 {
			continue
		}
		u := scale(x, 1/l)
		if u.Z < -1e-6 || math.Abs(u.Z) <= 1e-6 && (u.Y < -1e-6 || math.Abs(u.Y) <= 1e-6 && u.X < 0) {
			u = scale(u, -1)
		}
		k := [3]int{int(math.Round(u.X * 200)), int(math.Round(u.Y * 200)), int(math.Round(u.Z * 200))}
		s := sum[k]
		if s == nil {
			s = &acc{}
			sum[k] = s
		}
		s.v = add(s.v, scale(u, l))
		s.a += l
	}
	l := make([]*acc, 0, len(sum))
	for _, s := range sum {
		l = append(l, s)
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].a != l[j].a {
			return l[i].a > l[j].a
		}
		return l[i].v.X+2*l[i].v.Y+3*l[i].v.Z > l[j].v.X+2*l[j].v.Y+3*l[j].v.Z
	})
	var out []P3
	for i := 0; i < len(l) && i < n; i++ {
		out = append(out, norm(l[i].v))
	}
	return out
}

func perp(n P3) (P3, P3) {
	a := P3{1, 0, 0}
	if math.Abs(n.X) > 0.9 {
		a = P3{0, 1, 0}
	}
	u := norm(cross(n, a))
	return u, cross(n, u)
}

// Konveksna ovojnica projekcije. Pri veliko točkah ostaneta v vsakem stolpcu le skrajni;
// končne mere se vedno izmerijo znova po vseh točkah.
func (m *Mesh) hull(u, v P3) []P2 {
	const cols = 4096
	var pts []P2
	if len(m.Pos) <= 2*cols {
		for _, i := range m.Pos {
			p := p3(i)
			pts = append(pts, P2{dot(p, u), dot(p, v)})
		}
	} else {
		lo, hi := make([]P2, cols), make([]P2, cols)
		for i := range lo {
			lo[i].Y, hi[i].Y = math.Inf(1), math.Inf(-1)
		}
		l, r := P2{math.Inf(1), 0}, P2{math.Inf(-1), 0}
		for _, i := range m.Pos {
			p := p3(i)
			q := P2{dot(p, u), dot(p, v)}
			k := min(max(int((q.X+1.01)/2.02*cols), 0), cols-1)
			if q.Y < lo[k].Y {
				lo[k] = q
			}
			if q.Y > hi[k].Y {
				hi[k] = q
			}
			if q.X < l.X {
				l = q
			}
			if q.X > r.X {
				r = q
			}
		}
		pts = append(pts, l, r)
		for i := range lo {
			if !math.IsInf(lo[i].Y, 0) {
				pts = append(pts, lo[i], hi[i])
			}
		}
	}
	return hull2(pts)
}

func hull2(pts []P2) []P2 {
	sort.Slice(pts, func(i, j int) bool {
		return pts[i].X < pts[j].X || pts[i].X == pts[j].X && pts[i].Y < pts[j].Y
	})
	half := func(p []P2) []P2 {
		var h []P2
		for _, q := range p {
			for len(h) > 1 {
				a, b := h[len(h)-2], h[len(h)-1]
				if (b.X-a.X)*(q.Y-a.Y)-(b.Y-a.Y)*(q.X-a.X) > 1e-13 {
					break
				}
				h = h[:len(h)-1]
			}
			h = append(h, q)
		}
		return h
	}
	a := half(pts)
	for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
		pts[i], pts[j] = pts[j], pts[i]
	}
	b := half(pts)
	if len(a) < 2 || len(b) < 2 {
		return a
	}
	return append(a[:len(a)-1], b[:len(b)-1]...)
}

// Kot najmanjšega pravokotnika okoli ovojnice (ena stranica leži na stranici ovojnice).
func minRect(h []P2) float64 {
	best, ang := math.Inf(1), 0.0
	if len(h) > 720 { // okrogel obris: redčenje ne vpliva na rezultat
		s := len(h)/720 + 1
		var r []P2
		for i := 0; i < len(h); i += s {
			r = append(r, h[i])
		}
		h = r
	}
	for i := range h {
		q := h[(i+1)%len(h)]
		dx, dy := q.X-h[i].X, q.Y-h[i].Y
		l := math.Hypot(dx, dy)
		if l < 1e-9 {
			continue
		}
		dx, dy = dx/l, dy/l
		x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range h {
			x, y := p.X*dx+p.Y*dy, -p.X*dy+p.Y*dx
			x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
		}
		if a := (x1 - x0) * (y1 - y0); a < best*(1-1e-9) {
			best, ang = a, math.Atan2(dy, dx)
		}
	}
	return ang
}

// Najmanjši očrtani krog (Welzl, zaporedna oblika).
func minCircle(p []P2) (c P2, r float64) {
	in := func(q P2) bool { return math.Hypot(q.X-c.X, q.Y-c.Y) <= r*(1+1e-10)+1e-12 }
	two := func(a, b P2) { c = P2{(a.X + b.X) / 2, (a.Y + b.Y) / 2}; r = math.Hypot(a.X-b.X, a.Y-b.Y) / 2 }
	for i := range p {
		if i > 0 && in(p[i]) {
			continue
		}
		c, r = p[i], 0
		for j := 0; j < i; j++ {
			if in(p[j]) {
				continue
			}
			two(p[i], p[j])
			for k := 0; k < j; k++ {
				if in(p[k]) {
					continue
				}
				bx, by, cx, cy := p[j].X-p[i].X, p[j].Y-p[i].Y, p[k].X-p[i].X, p[k].Y-p[i].Y
				d := 2 * (bx*cy - by*cx)
				if math.Abs(d) < 1e-18 {
					continue
				}
				ux, uy := (cy*(bx*bx+by*by)-by*(cx*cx+cy*cy))/d, (bx*(cx*cx+cy*cy)-cx*(bx*bx+by*by))/d
				c, r = P2{p[i].X + ux, p[i].Y + uy}, math.Hypot(ux, uy)
			}
		}
	}
	return
}

// Polmer očrtanega kroga ovojnice. Krog se išče na razredčenih in premešanih točkah
// (hitro), polmer pa se izmeri po vseh.
func enclosing(h []P2) (P2, float64) {
	s := len(h)/600 + 1
	var p []P2
	for i := 0; i < len(h); i += s {
		p = append(p, h[i])
	}
	rand.New(rand.NewSource(1)).Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	c, r := minCircle(p)
	for _, q := range h {
		r = max(r, math.Hypot(q.X-c.X, q.Y-c.Y))
	}
	return c, r
}

// Glavne smeri razporeditve točk, za kose brez ravnih ploskev.
func (m *Mesh) mainDirs() []P3 {
	var c P3
	n := float64(len(m.Tri))
	for _, i := range m.Tri {
		c = add(c, scale(p3(m.Pos[i]), 1/n))
	}
	var a [3][3]float64
	for _, i := range m.Tri {
		p := sub(p3(m.Pos[i]), c)
		v := [3]float64{p.X, p.Y, p.Z}
		for j := range v {
			for k := range v {
				a[j][k] += v[j] * v[k] / n
			}
		}
	}
	var out []P3
	for round := 0; round < 2; round++ { // potenčna metoda: največja, nato druga smer
		v := P3{0.3, 0.5, 0.8}
		for i := 0; i < 200; i++ {
			for _, o := range out {
				v = sub(v, scale(o, dot(v, o)))
			}
			v = norm(P3{a[0][0]*v.X + a[0][1]*v.Y + a[0][2]*v.Z, a[1][0]*v.X + a[1][1]*v.Y + a[1][2]*v.Z, a[2][0]*v.X + a[2][1]*v.Y + a[2][2]*v.Z})
		}
		out = append(out, v)
	}
	return append(out, norm(cross(out[0], out[1])))
}

// Najmanjša škatla, ki ima eno os v smeri n.
func (m *Mesh) boxAlong(n P3) Box {
	u, v := perp(n)
	s, c := math.Sincos(minRect(m.hull(u, v)))
	x := add(scale(u, c), scale(v, s))
	return m.boxIn([3]P3{x, cross(n, x), n})
}

// Škatla po oseh modela in najmanjša možna. Kadar poševna ne prihrani niti 0,5 %,
// sta enaki.
func (m *Mesh) stockBoxes() (axis, fit Box) {
	axis = m.boxIn([3]P3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}})
	fit = axis
	best := axis
	for _, n := range append(m.flatDirs(12), m.mainDirs()...) {
		if b := m.boxAlong(n); b.vol() < best.vol()*(1-1e-6) {
			best = b
		}
	}
	for i := 0; i < 6; i++ { // izboljšava po oseh trenutno najboljše
		better := false
		for _, n := range best.Ax {
			if b := m.boxAlong(n); b.vol() < best.vol()*(1-1e-5) {
				best, better = b, true
			}
		}
		if !better {
			break
		}
	}
	if best.vol() < axis.vol()*0.995 {
		fit = best
		fit.Skew = true
	}
	m.cylinders(&axis)
	if fit.Skew {
		m.cylinders(&fit)
	} else {
		fit = axis
	}
	return
}

func (m *Mesh) cylinders(b *Box) {
	bv := math.Inf(1)
	for k := 0; k < 3; k++ {
		u, v := b.Ax[(k+1)%3], b.Ax[(k+2)%3]
		c, r := enclosing(m.hull(u, v))
		b.Cyl[k] = cylT{add(add(scale(u, c.X), scale(v, c.Y)), scale(b.Ax[k], dot(b.C, b.Ax[k]))), 2 * r}
		if w := r * r * (b.D[k] + 1e-4); w < bv {
			bv, b.CylAx = w, k
		}
	}
	b.CylC, b.Dia = b.Cyl[b.CylAx].C, b.Cyl[b.CylAx].Dia
	// Valj se predlaga, kadar porabi manj materiala kot kvader.
	b.Round = math.Pi*b.Dia*b.Dia/4*b.D[b.CylAx] < b.D[0]*b.D[1]*b.D[2]
	// Mreža kroga je mnogokotnik, zato je širina okroglega kosa za malenkost premajhna.
	if x, y := (b.CylAx+1)%3, (b.CylAx+2)%3; b.Round && min(b.D[x], b.D[y]) > 0.985*b.Dia {
		b.D[x], b.D[y] = b.Dia, b.Dia
	}
}

// Zaokrožitev navzgor na cel milimeter; 1 µm rezerve za napake računanja.
func ceilMM(x float64) float64 { return math.Ceil(x - 1e-3) }

// Mere surovca v mm za dano mero kosa in dodatek na stran.
func stockSize(part, allow float64) float64 { return ceilMM(part + 2*allow) }
