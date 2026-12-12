// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Podatki za razrez iz ravne risbe: plošča, dolžina reza, luknje, površina ter napake,
// ki jih laser ali CNC ne prenese (nesklenjene konture, podvojene črte).

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Plate struct {
	C, U   P2 // središče in smer daljše osi pravokotnika
	W, H   float64
	DC     P2 // krog
	Dia    float64
	Round  bool // okrogel kos: krog porabi manj materiala
	Skewed bool
}

type Cut struct {
	Is     bool // risba je videti kot razrez, ne kot tehnična risba
	Len    float64
	Area   float64
	Loops  int
	Parts  int
	Holes  []hole
	Aux    int  // pomožne črte (upogibi, središčnice, proste črte)
	Gaps   []P2 // konci nesklenjenih kontur
	Double int

	of    map[*Path]int // kontura, ki ji pot pripada
	loops []loopT
}

type loopT struct {
	len, area float64
	open      bool
	pts       []P2
}

type hole struct {
	d float64
	n int
}

func dist(a, b P2) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

func pathLen(p []P2) (l float64) {
	for i := 1; i < len(p); i++ {
		l += dist(p[i-1], p[i])
	}
	return
}

func polyArea(p []P2) (a float64) {
	for i := range p {
		q := p[(i+1)%len(p)]
		a += (p[i].X-p[0].X)*(q.Y-p[0].Y) - (q.X-p[0].X)*(p[i].Y-p[0].Y)
	}
	return math.Abs(a) / 2
}

func inside(q P2, p []P2) bool {
	in := false
	b := p[len(p)-1]
	for _, a := range p {
		if (a.Y > q.Y) != (b.Y > q.Y) && q.X < (b.X-a.X)*(q.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
		b = a
	}
	return in
}

// Premer, kadar je zanka krog.
func circleDia(p []P2) (float64, bool) {
	if len(p) < 9 {
		return 0, false
	}
	// Središče iz težišča ploskve: ni občutljivo na razporeditev točk.
	var cx, cy, a float64
	o := p[0]
	for i := range p {
		q := p[(i+1)%len(p)]
		w := (p[i].X-o.X)*(q.Y-o.Y) - (q.X-o.X)*(p[i].Y-o.Y)
		a += w
		cx += w * (p[i].X + q.X - 2*o.X)
		cy += w * (p[i].Y + q.Y - 2*o.Y)
	}
	if a == 0 {
		return 0, false
	}
	c := P2{o.X + cx/(3*a), o.Y + cy/(3*a)}
	lo, hi := math.Inf(1), 0.0
	for _, q := range p {
		r := dist(c, q)
		lo, hi = min(lo, r), max(hi, r)
	}
	return 2 * hi, hi > 0 && (hi-lo)/hi < 0.004
}

func (d *Drawing) geometry() (l []*Path) {
	for i := range d.Paths {
		if p := &d.Paths[i]; !p.Note && !p.Fill && len(p.Pts) > 1 {
			l = append(l, p)
		}
	}
	return
}

func (d *Drawing) analyze() (pl, fit Plate, c Cut) {
	k := d.mm()
	if k == 0 {
		k = 1
	}
	notes := len(d.Texts)
	for i := range d.Paths {
		if d.Paths[i].Note {
			notes += 11
		}
	}
	geo := d.geometry()
	pl, fit, c = analyzePaths(geo, k)
	c.Is = c.Is && notes <= 10
	if len(geo) == 0 { // samo točke ali besedilo
		pl = Plate{C: P2{(d.Min.X + d.Max.X) / 2, (d.Min.Y + d.Max.Y) / 2}, U: P2{1, 0}, W: d.Max.X - d.Min.X, H: d.Max.Y - d.Min.Y}
		fit = pl
	}
	return
}

func analyzePaths(geo []*Path, k float64) (pl, fit Plate, c Cut) {
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	var pts []P2
	for _, p := range geo {
		q := boundsOf(p.Pts)
		b = box{min(b.x0, q.x0), min(b.y0, q.y0), max(b.x1, q.x1), max(b.y1, q.y1)}
		pts = append(pts, p.Pts...)
	}
	if len(pts) < 2 {
		return
	}
	size := max(b.x1-b.x0, b.y1-b.y0)
	if len(geo) <= 50000 && size > 0 {
		c = cutData(geo, max(0.02/k, size*1e-6), size)
	}
	pl = Plate{C: P2{(b.x0 + b.x1) / 2, (b.y0 + b.y1) / 2}, U: P2{1, 0}, W: b.x1 - b.x0, H: b.y1 - b.y0}
	fit = pl
	if len(pts) > 400000 {
		return
	}
	h := hull2(pts)
	if len(h) > 2 && c.Parts <= 1 { // več kosov je že razporejenih; en kos, narisan poševno, se zavrti na ploščo
		s, co := math.Sincos(minRect(h))
		x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range h {
			x, y := p.X*co+p.Y*s, -p.X*s+p.Y*co
			x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
		}
		if (x1-x0)*(y1-y0) < 0.995*pl.W*pl.H {
			x, y := (x0+x1)/2, (y0+y1)/2
			fit = Plate{C: P2{x*co - y*s, x*s + y*co}, U: P2{co, s}, W: x1 - x0, H: y1 - y0, Skewed: true}
		}
	}
	cc, r := enclosing(h)
	for _, p := range []*Plate{&pl, &fit} {
		p.DC, p.Dia = cc, 2*r
		p.Round = math.Pi*r*r < p.W*p.H
		if p.Round && min(p.W, p.H) > 0.985*p.Dia {
			p.W, p.H = p.Dia, p.Dia
		}
	}
	return
}

func cutData(geo []*Path, tol, size float64) (c Cut) {
	type cell [2]int64
	key := func(p P2) cell { return cell{int64(math.Floor(p.X / tol)), int64(math.Floor(p.Y / tol))} }
	grid := map[cell][]int{}
	var nodes []P2
	node := func(p P2) int {
		g := key(p)
		for dx := int64(-1); dx <= 1; dx++ {
			for dy := int64(-1); dy <= 1; dy++ {
				for _, n := range grid[cell{g[0] + dx, g[1] + dy}] {
					if dist(nodes[n], p) <= tol {
						return n
					}
				}
			}
		}
		nodes = append(nodes, p)
		grid[g] = append(grid[g], len(nodes)-1)
		return len(nodes) - 1
	}
	type edge struct {
		a, b int
		p    []P2
		src  *Path
		used bool
	}
	var edges []*edge
	var loops [][]P2
	c.of = map[*Path]int{}
	mark := func(pts []P2, l float64, open bool, src ...*Path) {
		c.loops = append(c.loops, loopT{l, polyArea(pts), open, pts})
		for _, p := range src {
			c.of[p] = len(c.loops) - 1
		}
	}
	seen := map[[6]int64]bool{}
	var total, closed float64
	for _, p := range geo {
		if p.Aux {
			c.Aux++
			continue
		}
		l := pathLen(p.Pts)
		if l <= tol {
			continue
		}
		a, b := p.Pts[0], p.Pts[len(p.Pts)-1]
		// Podvojena črta: enaki krajišči, dolžina in težišče.
		var m P2
		for i := 1; i < len(p.Pts); i++ {
			s := dist(p.Pts[i-1], p.Pts[i]) / l / 2
			m.X += s * (p.Pts[i-1].X + p.Pts[i].X)
			m.Y += s * (p.Pts[i-1].Y + p.Pts[i].Y)
		}
		q := func(x float64) int64 { return int64(math.Round(x / (tol * 5))) }
		isLoop := len(p.Pts) > 3 && dist(a, b) <= tol
		id := [6]int64{q(a.X + b.X), q(a.Y + b.Y), q(math.Abs(a.X - b.X)), q(m.X), q(m.Y), q(l)}
		if isLoop { // zanka se lahko začne kjerkoli
			id = [6]int64{0, 0, -1, q(m.X), q(m.Y), q(l)}
		}
		if seen[id] {
			c.Double++
			continue
		}
		seen[id] = true
		total += l
		if isLoop {
			loops = append(loops, p.Pts[:len(p.Pts)-1])
			mark(p.Pts[:len(p.Pts)-1], l, false, p)
			closed += l
			continue
		}
		edges = append(edges, &edge{a: node(a), b: node(b), p: p.Pts, src: p})
	}
	adj := make([][]int, len(nodes))
	for i, e := range edges {
		adj[e.a] = append(adj[e.a], i)
		adj[e.b] = append(adj[e.b], i)
	}
	var srcs []*Path
	walk := func(start int) (pts []P2, l float64, n, end int) {
		at := start
		srcs = nil
		for {
			next := -1
			for _, i := range adj[at] {
				if !edges[i].used {
					next = i
					break
				}
			}
			if next < 0 {
				return pts, l, n, at
			}
			e := edges[next]
			e.used = true
			srcs = append(srcs, e.src)
			n++
			l += pathLen(e.p)
			if e.a == at {
				pts = append(pts, e.p[:len(e.p)-1]...)
				at = e.b
			} else {
				for i := len(e.p) - 1; i > 0; i-- {
					pts = append(pts, e.p[i])
				}
				at = e.a
			}
			if at == start {
				return pts, l, n, at
			}
		}
	}
	// Najprej odprte verige (z lihimi vozlišči), nato sklenjene.
	for i := range nodes {
		for len(adj[i])%2 == 1 {
			pts, l, n, end := walk(i)
			if n == 0 {
				break
			}
			if end != i && len(pts) > 1 && dist(nodes[i], nodes[end]) < 0.1*l {
				// Skoraj sklenjena: mišljena je kontura, ki ji nekaj manjka.
				c.Gaps = append(c.Gaps, nodes[i], nodes[end])
				loops = append(loops, append(pts, nodes[end]))
				mark(loops[len(loops)-1], l, true, srcs...)
				closed += l
			} else { // prosta črta ni kontura in ne šteje v dolžino reza
				c.Aux++
				total -= l
			}
			break
		}
	}
	for i := range edges {
		if !edges[i].used {
			if pts, l, _, end := walk(edges[i].a); end == edges[i].a && len(pts) > 2 {
				loops = append(loops, pts)
				mark(pts, l, false, srcs...)
				closed += l
			}
		}
	}
	c.Len, c.Loops = total, len(loops)
	c.Is = len(loops) > 0 && closed >= 0.6*total && len(loops) <= 3000
	if !c.Is {
		return
	}
	area := make([]float64, len(loops))
	order := make([]int, len(loops))
	for i := range loops {
		area[i], order[i] = polyArea(loops[i]), i
	}
	sort.Slice(order, func(i, j int) bool { return area[order[i]] > area[order[j]] })
	cnt := map[int64]int{}
	for n, i := range order {
		depth := 0
		for _, j := range order[:n] {
			if inside(loops[i][0], loops[j]) {
				depth++
			}
		}
		if depth%2 == 0 {
			c.Parts++
			c.Area += area[i]
			continue
		}
		c.Area -= area[i]
		if d, ok := circleDia(loops[i]); ok {
			cnt[int64(math.Round(d/size*1e7))]++
		}
	}
	for d, n := range cnt {
		c.Holes = append(c.Holes, hole{float64(d) * size / 1e7, n})
	}
	sort.Slice(c.Holes, func(i, j int) bool { return c.Holes[i].d < c.Holes[j].d })
	return
}

// Slovenska sklanjatev ob številu: 1 kontura, 2 konturi, 3 konture, 5 kontur.
func count(n int, one, two, few, many string) string {
	w := many
	switch n % 100 {
	case 1:
		w = one
	case 2:
		w = two
	case 3, 4:
		w = few
	}
	if jezik != "sl" {
		return T(many) + ": " + fmt.Sprint(n)
	}
	return fmt.Sprintf("%d %s", n, w)
}

func (c *Cut) text(k float64) string {
	l := c.Len * k
	s := T("Rez {1} mm", ln(math.Round(l)))
	if l >= 10000 && !palci {
		s = T("Rez {1} m", num(l/1000))
	}
	t := []string{s, count(c.Loops, "kontura", "konturi", "konture", "kontur")}
	if c.Parts > 1 {
		t = append(t, count(c.Parts, "kos", "kosa", "kosi", "kosov"))
	}
	if len(c.Holes) > 0 {
		// Luknje z enakim izpisanim premerom so ena skupina (krogi iz mnogokotnikov se
		// razlikujejo v zadnjih decimalkah).
		var d []string
		var n []int
		all := 0
		for _, x := range c.Holes {
			all += x.n
			o := ln(math.Round(x.d*k*100) / 100)
			if i := len(d) - 1; i >= 0 && d[i] == o {
				n[i] += x.n
				continue
			}
			d, n = append(d, o), append(n, x.n)
		}
		var h []string
		for i := range d {
			if i < 5 {
				h = append(h, fmt.Sprintf("%d× Ø%s", n[i], d[i]))
			}
		}
		s := T("luknje {1}", strings.Join(h, ", "))
		if len(d) > 5 {
			s += " " + T("… (skupaj {1})", fmt.Sprint(all))
		}
		t = append(t, s)
	}
	a := c.Area * k * k // mm²
	if palci {
		t = append(t, T("površina {1}", num(math.Round(a/645.16*100)/100)+" in²"), T("jeklo {1} kg na mm debeline", sig(a*7.85e-6*25.4)))
	} else {
		t = append(t, T("površina {1}", num(a/100)+" cm²"), T("jeklo {1} kg na mm debeline", sig(a*7.85e-6)))
	}
	if c.Aux > 0 {
		t = append(t, count(c.Aux, "pomožna črta", "pomožni črti", "pomožne črte", "pomožnih črt"))
	}
	return strings.Join(t, "  ·  ")
}

// Tri pomembna mesta za majhna števila.
func sig(x float64) string {
	if x >= 10 {
		return num(math.Round(x*10) / 10)
	}
	if x <= 0 {
		return "0"
	}
	p := max(0, 2-int(math.Floor(math.Log10(x))))
	s := fmt.Sprintf("%.*f", min(p, 6), x)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if decimalnaPika() {
		return s
	}
	return strings.Replace(s, ".", ",", 1)
}

// Opozorila za razrez; nesklenjene konture le, če jih uporabnik želi videti.
func (c *Cut) warn(gaps bool) string {
	var w []string
	if n := len(c.Gaps) / 2; n > 0 && gaps {
		w = append(w, T("Pozor: {1} (rdeči krogi)", count(n, "nesklenjena kontura", "nesklenjeni konturi", "nesklenjene konture", "nesklenjenih kontur")))
	}
	if c.Double > 0 {
		w = append(w, count(c.Double, "podvojena črta", "podvojeni črti", "podvojene črte", "podvojenih črt"))
	}
	return strings.Join(w, "  ·  ")
}
