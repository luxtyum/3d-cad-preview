// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Branje Parasolid XT (besedilno in binarno) in pretvorba v STEP, po vzoru bralnika
// src/xt iz projekta step-preview (licenca MIT), od koder je tudi tabela polj.
// Deli po step-preview (src/xt), Copyright (c) 2026 A3D (AlexPrint3D), licenca MIT –
// glej licence/MIT-step-preview.txt.

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

//go:embed assets/xt_schema.inc
var xtSchemaText string

type xtField struct {
	name string
	typ  byte
	n    int // 0 ena vrednost, 1 spremenljivo, sicer polje
	xmt  bool
}
type xtDef struct {
	typ      int
	name     string
	f        []xtField
	idx      map[string]int
	variable bool
}

func (d *xtDef) index() *xtDef {
	d.idx = map[string]int{}
	d.variable = false
	for i, f := range d.f {
		d.idx[f.name] = i
		d.variable = d.variable || f.n == 1
	}
	return d
}

type xtNode struct {
	id, typ int
	d       *xtDef
	v       []float64
	off     []int
}

var xtNull = math.NaN()

func (n *xtNode) num(name string, k int) float64 {
	if n == nil {
		return xtNull
	}
	i, ok := n.d.idx[name]
	if !ok || n.off[i]+k >= n.off[i+1] {
		return xtNull
	}
	return n.v[n.off[i]+k]
}
func (n *xtNode) count(name string) int {
	if n == nil {
		return 0
	}
	i, ok := n.d.idx[name]
	if !ok {
		return 0
	}
	return n.off[i+1] - n.off[i]
}
func (n *xtNode) ptr(name string) int { return n.ptrAt(name, 0) }
func (n *xtNode) ptrAt(name string, k int) int {
	v := n.num(name, k)
	if v != v {
		return 0
	}
	return int(v)
}
func (n *xtNode) neg(name string) bool { return n.num(name, 0) == '-' }
func (n *xtNode) vec(name string) (P3, bool) {
	p := P3{n.num(name, 0), n.num(name, 1), n.num(name, 2)}
	return p, p.X == p.X && p.Y == p.Y && p.Z == p.Z
}

type xtSchema struct {
	defs    []*xtDef
	base    []int
	patches []struct {
		ver int
		d   []int
	}
}

var xtTable = sync.OnceValue(func() *xtSchema {
	s := &xtSchema{}
	list := func(l string) (out []int) {
		for _, w := range strings.Split(l[strings.IndexByte(l, '{')+1:strings.IndexByte(l, '}')], ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(w)); err == nil {
				out = append(out, n)
			}
		}
		return
	}
	for _, l := range strings.Split(xtSchemaText, "\n") {
		l = strings.TrimRight(l, "\r")
		switch {
		case strings.HasPrefix(l, `    "`):
			l = l[5:strings.LastIndexByte(l, '"')]
			head, fields, _ := strings.Cut(l, "|")
			t, name, _ := strings.Cut(head, " ")
			d := &xtDef{typ: atoi(t), name: name}
			for _, w := range strings.Split(fields, ",") {
				n, t, ok := strings.Cut(w, ":")
				if !ok {
					continue
				}
				f := xtField{name: n, typ: t[0], xmt: !strings.HasSuffix(t, "!")}
				if i := strings.IndexByte(t, '['); i >= 0 {
					if t[i+1] == ']' {
						f.n = 1
					} else {
						f.n = atoi(t[i+1 : strings.IndexByte(t, ']')])
					}
				}
				d.f = append(d.f, f)
			}
			s.defs = append(s.defs, d.index())
		case strings.HasPrefix(l, "static const unsigned short kBaseDefs"):
			s.base = list(l)
		case strings.HasPrefix(l, "static const unsigned short kPatch"):
			r := l[len("static const unsigned short kPatch"):]
			s.patches = append(s.patches, struct {
				ver int
				d   []int
			}{atoi(r[:strings.IndexByte(r, '[')]), list(l)})
		}
	}
	return s
})

func xtSchemaFor(ver int) map[int]*xtDef {
	const base = 13006
	s := xtTable()
	m := map[int]*xtDef{}
	for _, i := range s.base {
		m[s.defs[i].typ] = s.defs[i]
	}
	if ver == base {
		return m
	}
	best := -1
	for i, p := range s.patches {
		if p.ver <= ver && (best < 0 || p.ver > s.patches[best].ver) {
			best = i
		}
	}
	if best < 0 && ver < base {
		best = 0
	}
	if best < 0 || ver > base && s.patches[best].ver < base {
		return m
	}
	for _, i := range s.patches[best].d {
		m[s.defs[i].typ] = s.defs[i]
	}
	return m
}

type xtIn struct {
	b    []byte
	p    int
	text bool
}

func (r *xtIn) fail(s string) { panic(fmt.Errorf("Parasolid: %s pri %d", s, r.p)) }
func (r *xtIn) take(n int) []byte {
	if n < 0 || r.p+n > len(r.b) {
		r.fail("nepričakovan konec")
	}
	r.p += n
	return r.b[r.p-n : r.p]
}
func (r *xtIn) tok() string { // besedilno število
	for r.p < len(r.b) && r.b[r.p] == ' ' {
		r.p++
	}
	s := r.p
	if s < len(r.b) && r.b[s] == '?' {
		r.p++
		return "?"
	}
	for r.p < len(r.b) && strings.IndexByte("+-.eE0123456789", r.b[r.p]) >= 0 {
		r.p++
	}
	t := string(r.b[s:r.p])
	if t == "" {
		r.fail("pričakovano število")
	}
	if r.p < len(r.b) && r.b[r.p] == ' ' {
		r.p++
	}
	return t
}
func (r *xtIn) i16() int {
	if r.text {
		return atoi(r.tok())
	}
	return int(int16(binary.BigEndian.Uint16(r.take(2))))
}
func (r *xtIn) i32() int {
	if r.text {
		return atoi(r.tok())
	}
	return int(int32(binary.BigEndian.Uint32(r.take(4))))
}
func (r *xtIn) pointer() int {
	if r.text {
		return atoi(r.tok())
	}
	v, q := r.i16(), 0
	if v < 0 {
		q = r.i16()
		v = -v
	}
	return q*32767 + v - 1
}
func (r *xtIn) u8() int {
	if r.text {
		return atoi(r.tok())
	}
	return int(r.take(1)[0])
}
func (r *xtIn) chars(n int) string {
	if !r.text {
		return string(r.take(n))
	}
	var o []byte
	for len(o) < n {
		c := r.take(1)[0]
		if c != '\\' {
			o = append(o, c)
			continue
		}
		switch e := r.take(1)[0]; e {
		case 'n':
			o = append(o, '\n')
		case 'r':
			o = append(o, '\r')
		case '0':
			o = append(o, 0)
		case '9':
			o = append(o, "         "...)
		default:
			o = append(o, e)
		}
	}
	return string(o)
}
func (r *xtIn) logical() bool {
	if r.text {
		if c := r.b[min(r.p, len(r.b)-1)]; c == 'T' || c == 'F' {
			r.p++
			return c == 'T'
		}
		return r.i32() != 0
	}
	return r.take(1)[0] != 0
}
func (r *xtIn) float() float64 {
	if r.text {
		t := r.tok()
		if t == "?" {
			return xtNull
		}
		return atof(t)
	}
	v := math.Float64frombits(binary.BigEndian.Uint64(r.take(8)))
	if math.Abs(v+3.14158e13) < 1e7 {
		return xtNull
	}
	return v
}
func (r *xtIn) scalar(t byte) float64 {
	if r.text {
		switch t {
		case 'c':
			return float64(r.take(1)[0])
		case 'l':
			if r.logical() {
				return 1
			}
			return 0
		case 'f':
			return r.float()
		}
		s := r.tok()
		if s == "?" {
			return xtNull
		}
		return float64(atoi(s))
	}
	null := func(v int) float64 {
		if v == -32764 {
			return xtNull
		}
		return float64(v)
	}
	switch t {
	case 'c', 'u', 'l':
		return float64(r.take(1)[0])
	case 'n', 'w':
		return null(r.i16())
	case 'd':
		return null(r.i32())
	case 'p':
		return float64(r.pointer())
	case 'f':
		return r.float()
	}
	r.fail("neznana vrsta polja")
	return 0
}

type xtFile struct {
	n     map[int]*xtNode
	order []int
}

func isXT(d []byte) bool {
	h := string(d[:min(len(d), 4096)])
	return strings.HasPrefix(h, "PS\x00\x00") && strings.Contains(h[:min(len(h), 64)], "TRANSMIT") ||
		strings.Contains(h, "**PARASOLID") || strings.HasPrefix(h, "T51 : TRANSMIT FILE") ||
		strings.Contains(h, "**ABCDEFGHIJKLMNOPQRSTUVWXYZ") && strings.Contains(h, "**END_OF_HEADER")
}

func readXT(d []byte) (f *xtFile, err error) {
	defer func() {
		if r := recover(); r != nil {
			f, err = nil, fmt.Errorf("%v", r)
		}
	}()
	if i := strings.Index(string(d[:min(len(d), 1<<16)]), "**END_OF_HEADER"); i >= 0 {
		for i < len(d) && d[i] != '\n' {
			i++
		}
		d = d[min(i+1, len(d)):]
	}
	in := &xtIn{b: d}
	var schema string
	if strings.HasPrefix(string(d[:min(4, len(d))]), "PS\x00\x00") {
		in.p = 4
		in.chars(in.i16())
		schema = in.chars(in.i32())
	} else {
		var o []byte
		for _, l := range strings.Split(string(d), "\n") {
			o = append(o, strings.TrimRight(l, "\r ")...)
		}
		i := strings.IndexByte(string(o), 'T')
		if i < 0 {
			return nil, errors.New("to ni datoteka Parasolid")
		}
		in = &xtIn{b: o[i+1:], text: true}
		in.chars(in.i32())
		schema = in.chars(in.i32())
	}
	var ver []int
	for _, w := range strings.Split(schema, "_") {
		if n, err := strconv.Atoi(w); err == nil {
			ver = append(ver, n)
		}
	}
	if len(ver) < 2 {
		return nil, errors.New("neznana različica Parasolid " + schema)
	}
	base := ver[1]
	embedded := len(ver) >= 3
	if embedded {
		base = ver[2]
		in.i16()
	}
	user := in.i32()
	if user < 0 || user > 64 {
		in.fail("neveljavna glava")
	}
	sch := xtSchemaFor(base)
	defs := map[int]*xtDef{}
	f = &xtFile{n: map[int]*xtNode{}}
	spec := func() xtField {
		q := xtField{name: in.chars(in.u8()), xmt: true}
		cls := in.i16()
		q.n = in.pointer()
		if cls != 0 {
			q.typ = 'p'
		} else if t := in.chars(in.u8()); len(t) == 1 {
			q.typ = t[0]
		} else {
			in.fail("neveljavna shema")
		}
		if q.n == 1 {
			q.xmt = in.logical()
		}
		return q
	}
	for {
		t := in.i16()
		if t == 1 {
			if in.pointer() == 0 {
				break
			}
			in.fail("neveljavno vozlišče")
		}
		def := defs[t]
		if def == nil {
			b := sch[t]
			if !embedded {
				if b == nil {
					in.fail(fmt.Sprint("neznano vozlišče ", t))
				}
				def = b
			} else {
				n := in.u8()
				def = &xtDef{typ: t}
				if b == nil {
					def.name = in.chars(in.u8())
					in.chars(in.u8())
					for i := 0; i < n; i++ {
						def.f = append(def.f, spec())
					}
				} else {
					def.name = b.name
					if n == 255 {
						def.f = b.f
					} else {
						for k := 0; ; {
							c := in.take(1)[0]
							if c == 'Z' {
								break
							}
							switch c {
							case 'C':
								if k >= len(b.f) {
									in.fail("neveljavna shema")
								}
								def.f = append(def.f, b.f[k])
								k++
							case 'D':
								k++
							case 'I', 'A':
								def.f = append(def.f, spec())
							default:
								in.fail("neveljavna shema")
							}
						}
						if len(def.f) != n {
							in.fail("neveljavna shema")
						}
					}
				}
				def.index()
			}
			defs[t] = def
		}
		nd := &xtNode{typ: t, d: def}
		vl := 0
		if def.variable {
			vl = in.i32()
		}
		nd.id = in.pointer()
		nd.off = make([]int, 0, len(def.f)+1)
		for _, q := range def.f {
			nd.off = append(nd.off, len(nd.v))
			if !q.xmt {
				continue
			}
			n := q.n
			if n == 0 {
				n = 1
			} else if n == 1 {
				n = vl
			}
			if n < 0 || n > len(in.b) {
				in.fail("neveljavna dolžina")
			}
			if q.n == 1 && q.typ == 'c' {
				in.chars(n)
				continue
			}
			w := map[byte]int{'i': 2, 'v': 3, 'h': 3, 'b': 6}[q.typ]
			for i := 0; i < n; i++ {
				if w == 0 {
					nd.v = append(nd.v, in.scalar(q.typ))
					continue
				}
				if in.text && in.p < len(in.b) && in.b[in.p] == '?' {
					in.p++
					for j := 0; j < w; j++ {
						nd.v = append(nd.v, xtNull)
					}
					continue
				}
				for j := 0; j < w; j++ {
					nd.v = append(nd.v, in.float())
				}
			}
		}
		nd.off = append(nd.off, len(nd.v))
		if user > 0 && xtVisible(t) {
			for i := 0; i < user; i++ {
				in.i32()
			}
		}
		f.n[nd.id] = nd
		f.order = append(f.order, nd.id)
	}
	return f, nil
}

func xtVisible(t int) bool {
	return t >= 10 && t <= 19 || t >= 29 && t <= 32 || t == 38 || t >= 50 && t <= 56 ||
		strings.Contains(" 60 67 68 80 81 90 100 120 124 130 133 134 137 ", fmt.Sprintf(" %d ", t))
}

// ---- Krivulje in ploskve kot geometrija za vzorčenje

type xtCurve struct {
	line, circ bool
	c, x, y    P3 // točka in smer ali središče in polosi
	b          *bspline
	kn         []float64
}

func expand(k []float64, m []int) (o []float64) {
	for i := range k {
		for j := 0; j < m[i]; j++ {
			o = append(o, k[i])
		}
	}
	return
}

func (c *xtCurve) at(t float64) P3 {
	switch {
	case c.line:
		return add(c.c, scale(c.x, t))
	case c.circ:
		s, co := math.Sincos(t)
		return add(c.c, add(scale(c.x, co), scale(c.y, s)))
	}
	return deBoor(c.b.degU, c.kn, c.b.cp, c.b.w, t)
}

func (c *xtCurve) span() (a, b float64) {
	if c.circ {
		return 0, 2 * math.Pi
	}
	if c.line {
		return 0, 1
	}
	a, b = c.kn[c.b.degU], c.kn[len(c.b.cp)]
	return a, b - (b-a)*1e-12
}

type xtConv struct {
	f       *xtFile
	s       *stepOut
	cv      map[int]*xtCurve
	e       map[int]int
	v       map[int]int
	total   int
	patches [][][]P3 // ploskve, ki jih STEP ne pozna: zanke robov (mm)
	lost    int
}

func (x *xtConv) node(i int) *xtNode { return x.f.n[i] }

func (x *xtConv) knots(m, k *xtNode, n int) (kn []float64, mu []int) {
	c := min(m.count("mult"), k.count("knots"))
	if n > 0 {
		c = min(c, n)
	}
	for i := 0; i < c; i++ {
		a, b := k.num("knots", i), m.num("mult", i)
		if a != a || !(b >= 1) {
			break
		}
		kn, mu = append(kn, a), append(mu, int(b))
	}
	return
}

func sum(m []int) (s int) {
	for _, v := range m {
		s += v
	}
	return
}

// dim 3 za prostorske, 2 za krivulje v parametrih ploskve.
func (x *xtConv) nurbs(n *xtNode, dim int) *bspline {
	if n == nil {
		return nil
	}
	deg, np, vd := int(n.num("degree", 0)), int(n.num("n_vertices", 0)), int(n.num("vertex_dim", 0))
	rat := n.num("rational", 0) == 1
	if rat {
		vd--
	}
	bv := x.node(n.ptr("bspline_vertices"))
	st := vd
	if rat {
		st++
	}
	if vd != dim || deg < 1 || deg > 25 || np < 2 || bv.count("vertices") < np*st {
		return nil
	}
	b := &bspline{degU: deg, nu: np}
	for i := 0; i < np; i++ {
		w := 1.0
		if rat {
			if w = bv.num("vertices", i*st+st-1); !(w > 0) {
				return nil
			}
			b.w = append(b.w, w)
		}
		p := P3{bv.num("vertices", i*st) / w, bv.num("vertices", i*st+1) / w, 0}
		if dim == 3 {
			p.Z = bv.num("vertices", i*st+2) / w
		}
		b.cp = append(b.cp, p)
	}
	b.ku, b.mu = x.knots(x.node(n.ptr("knot_mult")), x.node(n.ptr("knots")), int(n.num("n_knots", 0)))
	if len(b.ku) < 2 || sum(b.mu) != np+deg+1 {
		return nil
	}
	return b
}

// Gladka krivulja skozi točke: zaporedje kubičnih Bezierjevih lokov.
func through(p []P3) *bspline {
	var q []P3
	for _, a := range p {
		if len(q) == 0 || dist3(q[len(q)-1], a) > 1e-9 {
			q = append(q, a)
		}
	}
	if len(q) < 2 {
		return nil
	}
	n := len(q)
	// Parametri po dolžini tetive, odvodi po Besslu.
	t := make([]float64, n)
	for i := 1; i < n; i++ {
		t[i] = t[i-1] + dist3(q[i], q[i-1])
	}
	der := make([]P3, n)
	sl := func(i int) P3 { return scale(sub(q[i+1], q[i]), 1/(t[i+1]-t[i])) }
	for i := range q {
		switch {
		case n == 2:
			der[i] = sl(0)
		case i == 0 || i == n-1:
		default:
			h0, h1 := t[i]-t[i-1], t[i+1]-t[i]
			der[i] = scale(add(scale(sl(i-1), h1), scale(sl(i), h0)), 1/(h0+h1))
		}
	}
	if n > 2 {
		der[0] = sub(scale(sl(0), 2), der[1])
		der[n-1] = sub(scale(sl(n-2), 2), der[n-2])
		if dist3(q[0], q[n-1]) < 1e-9 { // sklenjena
			h0, h1 := t[n-1]-t[n-2], t[1]-t[0]
			der[0] = scale(add(scale(sl(n-2), h1), scale(sl(0), h0)), 1/(h0+h1))
			der[n-1] = der[0]
		}
	}
	b := &bspline{degU: 3, cp: []P3{q[0]}, ku: []float64{0}, mu: []int{4}}
	for i := 0; i+1 < n; i++ {
		h := (t[i+1] - t[i]) / 3
		b.cp = append(b.cp, add(q[i], scale(der[i], h)), sub(q[i+1], scale(der[i+1], h)), q[i+1])
		b.ku, b.mu = append(b.ku, t[i+1]), append(b.mu, 3)
	}
	b.mu[n-1] = 4
	b.nu = len(b.cp)
	return b
}

func dist3(a, b P3) float64 { d := sub(a, b); return math.Sqrt(dot(d, d)) }

func (x *xtConv) curve(i int) *xtCurve {
	if c, ok := x.cv[i]; ok {
		return c
	}
	x.cv[i] = nil
	c := x.makeCurve(x.node(i))
	if c != nil && c.b != nil {
		c.kn = expand(c.b.ku, c.b.mu)
	}
	x.cv[i] = c
	return c
}

func (x *xtConv) makeCurve(n *xtNode) *xtCurve {
	if n == nil {
		return nil
	}
	switch n.typ {
	case 30:
		p, a := n.vec("pvec")
		d, b := n.vec("direction")
		if a && b {
			return &xtCurve{line: true, c: p, x: norm(d)}
		}
	case 31, 32:
		p, a := n.vec("centre")
		z, b := n.vec("normal")
		u, c := n.vec("x_axis")
		r, q := n.num("radius", 0), n.num("radius", 0)
		if n.typ == 32 {
			r, q = n.num("major_radius", 0), n.num("minor_radius", 0)
		}
		if a && b && c && r > 0 && q > 0 {
			u = norm(u)
			return &xtCurve{circ: true, c: p, x: scale(u, r), y: scale(cross(norm(z), u), q)}
		}
	case 133:
		return x.curve(n.ptr("basis_curve"))
	case 134:
		if b := x.nurbs(x.node(n.ptr("nurbs")), 3); b != nil {
			return &xtCurve{b: b}
		}
	case 38:
		var p []P3
		h := func(q *xtNode) (o []P3) {
			for k := 0; k+2 < q.count("hvec"); k += 3 {
				a := P3{q.num("hvec", k), q.num("hvec", k+1), q.num("hvec", k+2)}
				if a.X == a.X && a.Y == a.Y && a.Z == a.Z {
					o = append(o, a)
				}
			}
			return
		}
		p = h(x.node(n.ptr("chart")))
		if len(p) == 0 {
			return nil
		}
		if s := h(x.node(n.ptr("start"))); len(s) > 0 && dist3(s[0], p[0]) > 1e-9 && dist3(s[0], p[0]) < dist3(s[0], p[len(p)-1]) {
			p = append([]P3{s[0]}, p...)
		}
		if s := h(x.node(n.ptr("end"))); len(s) > 0 && dist3(s[0], p[len(p)-1]) > 1e-9 && dist3(s[0], p[len(p)-1]) < dist3(s[0], p[0]) {
			p = append(p, s[0])
		}
		if b := through(p); b != nil {
			return &xtCurve{b: b}
		}
	case 137:
		ev := x.eval(x.node(n.ptr("surface")))
		b := x.nurbs(x.node(x.node(n.ptr("b_curve")).ptr("nurbs")), 2)
		if ev == nil || b == nil {
			return nil
		}
		kn := expand(b.ku, b.mu)
		var p []P3
		for _, q := range nurbsPts(b.degU, kn, b.cp, b.w) {
			p = append(p, ev(q.X, q.Y))
		}
		if r := through(p); r != nil {
			return &xtCurve{b: r}
		}
	}
	return nil
}

// Točka na ploskvi v parametrih XT.
func (x *xtConv) eval(n *xtNode) func(u, v float64) P3 {
	if n == nil {
		return nil
	}
	p, ok := n.vec("pvec")
	if !ok {
		p, _ = n.vec("centre")
	}
	a, _ := n.vec("axis")
	if n.typ == 50 {
		a, _ = n.vec("normal")
	}
	a = norm(a)
	u0, _ := n.vec("x_axis")
	u0 = norm(u0)
	w0 := cross(a, u0)
	dir := func(u float64) P3 { s, c := math.Sincos(u); return add(scale(u0, c), scale(w0, s)) }
	r := n.num("radius", 0)
	switch n.typ {
	case 50:
		return func(u, v float64) P3 { return add(p, add(scale(u0, u), scale(w0, v))) }
	case 51:
		return func(u, v float64) P3 { return add(p, add(scale(dir(u), r), scale(a, v))) }
	case 52:
		t := n.num("sin_half_angle", 0) / n.num("cos_half_angle", 0)
		return func(u, v float64) P3 { return add(p, add(scale(dir(u), r+v*t), scale(a, v))) }
	case 53:
		return func(u, v float64) P3 {
			s, c := math.Sincos(v)
			return add(p, add(scale(dir(u), r*c), scale(a, r*s)))
		}
	case 54:
		R, q := n.num("major_radius", 0), n.num("minor_radius", 0)
		return func(u, v float64) P3 {
			s, c := math.Sincos(v)
			return add(p, add(scale(dir(u), R+q*c), scale(a, q*s)))
		}
	case 124:
		b := x.bsurf(n)
		if b == nil {
			return nil
		}
		ku, kv := expand(b.ku, b.mu), expand(b.kv, b.mv)
		return func(u, v float64) P3 {
			u = min(max(u, ku[b.degU]), ku[b.nu]-1e-12)
			v = min(max(v, kv[b.degV]), kv[b.nv]-1e-12)
			row, wr := make([]P3, b.nv), make([]float64, b.nv)
			for j := range row {
				var w []float64
				if b.w != nil {
					w = b.w[j*b.nu : (j+1)*b.nu]
					q := make([]P3, b.nu)
					for i := range q {
						q[i] = P3{X: w[i]}
					}
					wr[j] = deBoor(b.degU, ku, q, nil, u).X
				}
				row[j] = deBoor(b.degU, ku, b.cp[j*b.nu:(j+1)*b.nu], w, u)
			}
			if b.w == nil {
				wr = nil
			}
			return deBoor(b.degV, kv, row, wr, v)
		}
	}
	return nil
}

func (x *xtConv) bsurf(n *xtNode) *bspline {
	n = x.node(n.ptr("nurbs"))
	if n == nil {
		return nil
	}
	b := &bspline{degU: int(n.num("u_degree", 0)), degV: int(n.num("v_degree", 0)), nu: int(n.num("n_u_vertices", 0)), nv: int(n.num("n_v_vertices", 0))}
	vd := int(n.num("vertex_dim", 0))
	rat := n.num("rational", 0) == 1
	bv := x.node(n.ptr("bspline_vertices"))
	if b.nu < 2 || b.nv < 2 || b.degU < 1 || b.degU > 25 || b.degV < 1 || b.degV > 25 || rat && vd != 4 || !rat && vd != 3 || bv.count("vertices") < b.nu*b.nv*vd {
		return nil
	}
	b.ku, b.mu = x.knots(x.node(n.ptr("u_knot_mult")), x.node(n.ptr("u_knots")), int(n.num("n_u_knots", 0)))
	b.kv, b.mv = x.knots(x.node(n.ptr("v_knot_mult")), x.node(n.ptr("v_knots")), int(n.num("n_v_knots", 0)))
	if sum(b.mu) != b.nu+b.degU+1 || sum(b.mv) != b.nv+b.degV+1 {
		return nil
	}
	for j := 0; j < b.nv; j++ { // v XT teče najhitreje v
		for i := 0; i < b.nu; i++ {
			k := (i*b.nv + j) * vd
			w := 1.0
			if rat {
				if w = bv.num("vertices", k+3); !(w > 0) {
					return nil
				}
				b.w = append(b.w, w)
			}
			b.cp = append(b.cp, P3{bv.num("vertices", k) / w, bv.num("vertices", k+1) / w, bv.num("vertices", k+2) / w})
		}
	}
	return b
}

func (x *xtConv) stepCurve(i int) int {
	n := x.node(i)
	for n != nil && n.typ == 133 {
		n = x.node(n.ptr("basis_curve"))
	}
	c := x.curve(i)
	if c == nil || n == nil {
		return 0
	}
	switch {
	case c.line:
		return x.s.add("LINE('',#%d,#%d)", x.s.point(c.c), x.s.add("VECTOR('',#%d,1.)", x.s.dir(c.x)))
	case c.circ:
		z := cross(c.x, c.y)
		r, q := math.Sqrt(dot(c.x, c.x)), math.Sqrt(dot(c.y, c.y))
		a := x.s.axis(c.c, z, c.x)
		if n.typ == 31 {
			return x.s.add("CIRCLE('',#%d,%s)", a, sf(r*x.s.k))
		}
		return x.s.add("ELLIPSE('',#%d,%s,%s)", a, sf(r*x.s.k), sf(q*x.s.k))
	}
	return x.s.bsCurve(c.b)
}

// Ploskev STEP; flip pove nasprotno naravno normalo.
func (x *xtConv) surface(n *xtNode) (id int, flip bool) {
	if n == nil {
		return 0, false
	}
	s := x.s
	p, ok := n.vec("pvec")
	if !ok {
		p, ok = n.vec("centre")
	}
	a, ok2 := n.vec("axis")
	if n.typ == 50 {
		a, ok2 = n.vec("normal")
	}
	u, ok3 := n.vec("x_axis")
	if n.typ >= 50 && n.typ <= 54 && !(ok && ok2 && ok3) {
		return 0, false
	}
	r := n.num("radius", 0)
	switch n.typ {
	case 50:
		return s.add("PLANE('',#%d)", s.axis(p, a, u)), false
	case 51:
		return s.add("CYLINDRICAL_SURFACE('',#%d,%s)", s.axis(p, a, u), sf(r*s.k)), false
	case 52:
		sn, cs := n.num("sin_half_angle", 0), n.num("cos_half_angle", 0)
		if !(cs > 1e-12) {
			return 0, false
		}
		ang := math.Atan2(sn, cs)
		if ang < 0 {
			a, ang = scale(a, -1), -ang
		}
		return s.add("CONICAL_SURFACE('',#%d,%s,%s)", s.axis(p, a, u), sf(r*s.k), sf(ang)), false
	case 53:
		return s.add("SPHERICAL_SURFACE('',#%d,%s)", s.axis(p, a, u), sf(r*s.k)), false
	case 54:
		R, q := n.num("major_radius", 0), n.num("minor_radius", 0)
		if R < 0 {
			return s.add("DEGENERATE_TOROIDAL_SURFACE('',#%d,%s,%s,.F.)", s.axis(p, a, u), sf(-R*s.k), sf(q*s.k)), true
		}
		if q > R {
			return s.add("DEGENERATE_TOROIDAL_SURFACE('',#%d,%s,%s,.T.)", s.axis(p, a, u), sf(R*s.k), sf(q*s.k)), false
		}
		return s.add("TOROIDAL_SURFACE('',#%d,%s,%s)", s.axis(p, a, u), sf(R*s.k), sf(q*s.k)), false
	case 60:
		b := x.node(n.ptr("surface"))
		id, fl := x.surface(b)
		if id == 0 {
			return 0, false
		}
		o := n.num("offset", 0)
		if b.neg("sense") != fl {
			o = -o
		}
		return s.add("OFFSET_SURFACE('',#%d,%s,.F.)", id, sf(o*s.k)), fl
	case 67:
		c := x.stepCurve(n.ptr("section"))
		d, ok := n.vec("sweep")
		if c == 0 || !ok {
			return 0, false
		}
		return s.add("SURFACE_OF_LINEAR_EXTRUSION('',#%d,#%d)", c, s.add("VECTOR('',#%d,1.)", s.dir(d))), false
	case 68:
		c := x.stepCurve(n.ptr("profile"))
		o, ok := n.vec("base")
		if c == 0 || !ok || !ok2 {
			return 0, false
		}
		return s.add("SURFACE_OF_REVOLUTION('',#%d,#%d)", c, s.add("AXIS1_PLACEMENT('',#%d,#%d)", s.point(o), s.dir(a))), true
	case 124:
		if b := x.bsurf(n); b != nil {
			return s.bsSurface(b), false
		}
	}
	return 0, false
}

func (x *xtConv) vpos(i int) (P3, bool) {
	n := x.node(i)
	if n == nil {
		return P3{}, false
	}
	return x.node(n.ptr("point")).vec("pvec")
}

func (x *xtConv) vertex(i int) int {
	if id, ok := x.v[i]; ok {
		return id
	}
	if p, ok := x.vpos(i); ok {
		x.v[i] = x.s.add("VERTEX_POINT('',#%d)", x.s.point(p))
	}
	return x.v[i]
}

// Krivulja in krajišči roba v smeri roba.
func (x *xtConv) edgeData(i int) (ci, vs, ve int, fwd bool) {
	e := x.node(i)
	fp := x.node(e.ptr("halfedge"))
	fo := x.node(fp.ptr("other"))
	for _, c := range []int{e.ptr("curve"), fp.ptr("curve"), fo.ptr("curve")} {
		if c != 0 && x.curve(c) != nil {
			ci = c
			break
		}
	}
	ve, vs = fp.ptr("vertex"), fo.ptr("vertex")
	if vs == 0 {
		vs = ve
	}
	if ve == 0 {
		ve = vs
	}
	return ci, vs, ve, ci == 0 || !x.node(ci).neg("sense")
}

func (x *xtConv) edge(i int) int {
	if id, ok := x.e[i]; ok {
		return id
	}
	x.e[i] = 0
	ci, vs, ve, fwd := x.edgeData(i)
	a, b := x.vertex(vs), x.vertex(ve)
	if ci == 0 {
		pa, ok1 := x.vpos(vs)
		pb, ok2 := x.vpos(ve)
		if !ok1 || !ok2 || vs == ve {
			return 0
		}
		l := x.s.add("LINE('',#%d,#%d)", x.s.point(pa), x.s.add("VECTOR('',#%d,1.)", x.s.dir(sub(pb, pa))))
		x.e[i] = x.s.add("EDGE_CURVE('',#%d,#%d,#%d,.T.)", a, b, l)
		return x.e[i]
	}
	c := x.stepCurve(ci)
	if c == 0 {
		return 0
	}
	if a == 0 || b == 0 { // obroč brez oglišč
		t, _ := x.curve(ci).span()
		a = x.s.add("VERTEX_POINT('',#%d)", x.s.point(x.curve(ci).at(t)))
		b = a
	}
	x.e[i] = x.s.add("EDGE_CURVE('',#%d,#%d,#%d,%s)", a, b, c, tf(fwd))
	return x.e[i]
}

// Točke roba v smeri roba (v enotah XT).
func (x *xtConv) sample(i int) []P3 {
	ci, vs, ve, fwd := x.edgeData(i)
	a, ok1 := x.vpos(vs)
	b, ok2 := x.vpos(ve)
	if ci == 0 {
		if ok1 && ok2 {
			return []P3{a, b}
		}
		return nil
	}
	c := x.curve(ci)
	if c.line {
		return []P3{a, b}
	}
	t0, t1 := c.span()
	closed := !ok1 || !ok2 || vs == ve
	if !fwd {
		a, b = b, a
	}
	if !closed {
		near := func(p P3) float64 {
			if c.circ {
				d := sub(p, c.c)
				return math.Atan2(dot(d, c.y)/dot(c.y, c.y), dot(d, c.x)/dot(c.x, c.x))
			}
			best, bt := math.Inf(1), t0
			const n = 400
			for k := 0; k <= n; k++ {
				t := t0 + (t1-t0)*float64(k)/n
				if d := dist3(c.at(t), p); d < best {
					best, bt = d, t
				}
			}
			for h := (t1 - t0) / n; h > (t1-t0)*1e-9; h /= 2 {
				for _, t := range [2]float64{bt - h, bt + h} {
					if t >= t0 && t <= t1 {
						if d := dist3(c.at(t), p); d < best {
							best, bt = d, t
						}
					}
				}
			}
			return bt
		}
		p, q := near(a), near(b)
		if c.circ {
			for q <= p+1e-9 {
				q += 2 * math.Pi
			}
		}
		t0, t1 = p, q
	}
	const n = 24
	o := make([]P3, n+1)
	for k := range o {
		o[k] = c.at(t0 + (t1-t0)*float64(k)/n)
	}
	if !closed {
		o[0], o[n] = a, b
	}
	if !fwd {
		for i, j := 0, n; i < j; i, j = i+1, j-1 {
			o[i], o[j] = o[j], o[i]
		}
	}
	return o
}

func (x *xtConv) face(n *xtNode) int {
	sn := x.node(n.ptr("surface"))
	x.total++
	var bounds []int
	var sides [][]P3
	nLoops, bad := 0, false
	id, flip := x.surface(sn)
	for li, g := n.ptr("loop"), 0; li != 0 && g < 100000; g++ {
		l := x.node(li)
		nLoops++
		var ring []int
		vtx := 0
		f0 := l.ptr("halfedge")
		for fi, g2 := f0, 0; fi != 0 && g2 < 1000000; g2++ {
			fin := x.node(fi)
			if fin == nil {
				break
			}
			if e := fin.ptr("edge"); e != 0 {
				if id == 0 {
					p := x.sample(e)
					if fin.neg("sense") {
						for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
							p[i], p[j] = p[j], p[i]
						}
					}
					if len(p) > 1 && nLoops == 1 {
						for k := range p {
							p[k] = x.s.m.pt(p[k])
						}
						sides = append(sides, p)
					}
				} else if c := x.edge(e); c != 0 {
					ring = append(ring, x.s.add("ORIENTED_EDGE('',*,*,#%d,%s)", c, tf(!fin.neg("sense"))))
				} else {
					bad = true
				}
			} else {
				vtx = fin.ptr("vertex")
			}
			if fi = fin.ptr("forward"); fi == f0 {
				break
			}
		}
		if len(ring) > 0 {
			bounds = append(bounds, x.s.add("FACE_BOUND('',#%d,.T.)", x.s.add("EDGE_LOOP('',(%s))", ids(ring))))
		} else if vtx != 0 && id != 0 {
			bounds = append(bounds, x.s.add("FACE_BOUND('',#%d,.T.)", x.s.add("VERTEX_LOOP('',#%d)", x.vertex(vtx))))
		}
		li = l.ptr("next")
	}
	if id == 0 {
		if len(sides) >= 2 {
			x.patches = append(x.patches, sides)
		} else {
			x.lost++
		}
		return 0
	}
	if bad && len(bounds) == 0 {
		x.lost++
		return 0
	}
	if nLoops == 0 {
		if sn.typ != 53 && sn.typ != 54 {
			x.lost++
			return 0
		}
		ev := x.eval(sn)
		v := math.Pi / 2
		if sn.typ == 54 {
			v = 0
		}
		bounds = append(bounds, x.s.add("FACE_BOUND('',#%d,.T.)", x.s.add("VERTEX_LOOP('',#%d)", x.s.add("VERTEX_POINT('',#%d)", x.s.point(ev(0, v))))))
	}
	same := (n.neg("sense") == sn.neg("sense")) != flip
	return x.s.add("ADVANCED_FACE('',(%s),#%d,%s)", ids(bounds), id, tf(same))
}

func xtToSTEP(d []byte) ([]byte, *xtConv, error) {
	f, err := readXT(d)
	if err != nil {
		return nil, nil, err
	}
	s, ps, cx := newStep("Parasolid")
	s.m, s.k = Mat{P3{1000, 0, 0}, P3{0, 1000, 0}, P3{0, 0, 1000}, P3{}}, 1000 // XT je v metrih
	x := &xtConv{f: f, s: s, cv: map[int]*xtCurve{}, e: map[int]int{}, v: map[int]int{}}
	byBody := map[int][]int{}
	var bodies []int
	for _, i := range f.order {
		n := f.n[i]
		if n.typ != 14 {
			continue
		}
		b := x.node(n.ptr("shell")).ptr("body")
		if _, ok := byBody[b]; !ok {
			bodies = append(bodies, b)
		}
		byBody[b] = append(byBody[b], i)
	}
	var shells []int
	for _, b := range bodies {
		var fc []int
		for _, i := range byBody[b] {
			if id := x.face(f.n[i]); id != 0 {
				fc = append(fc, id)
			}
		}
		if len(fc) > 0 {
			shells = append(shells, s.add("OPEN_SHELL('',(%s))", ids(fc)))
		}
	}
	if len(shells) == 0 {
		return nil, x, errors.New("v datoteki ni ploskev")
	}
	s.finish(shells, ps, cx)
	return s.b.Bytes(), x, nil
}

// Zaokrožitev spremenljive oblike ("rolling ball") STEP nima. Ploskev se napne med robovi
// (Coons), kar je za predogled dovolj; robovi ostanejo točni.
func (m *Mesh) addPatch(sides [][]P3) {
	// Na štiri stranice: odveč kratke se spojijo, manjkajoča je točka.
	for len(sides) > 4 {
		bi, bl := 0, math.Inf(1)
		for i, s := range sides {
			l := 0.0
			for k := 1; k < len(s); k++ {
				l += dist3(s[k-1], s[k])
			}
			if l < bl {
				bi, bl = i, l
			}
		}
		j := (bi + 1) % len(sides)
		if bi == len(sides)-1 {
			sides = append([][]P3{append(append([]P3(nil), sides[bi]...), sides[0][1:]...)}, sides[1:bi]...)
			continue
		}
		sides[bi] = append(append([]P3(nil), sides[bi]...), sides[j][1:]...)
		sides = append(sides[:j:j], sides[j+1:]...)
	}
	end := func(s []P3) P3 { return s[len(s)-1] }
	if len(sides) == 3 {
		sides = append(sides, []P3{end(sides[2]), end(sides[2])})
	} else if len(sides) == 2 {
		sides = [][]P3{sides[0], {end(sides[0]), end(sides[0])}, sides[1], {end(sides[1]), end(sides[1])}}
	}
	const n = 12
	res := func(s []P3) (o [n + 1]P3) { // enakomerno po dolžini
		t := make([]float64, len(s))
		for i := 1; i < len(s); i++ {
			t[i] = t[i-1] + dist3(s[i], s[i-1])
		}
		k := 0
		for i := range o {
			w := t[len(s)-1] * float64(i) / n
			for k < len(s)-2 && t[k+1] < w {
				k++
			}
			a := 0.0
			if d := t[k+1] - t[k]; d > 0 {
				a = min(1, (w-t[k])/d)
			}
			o[i] = add(scale(s[k], 1-a), scale(s[k+1], a))
		}
		return
	}
	b, r, t, l := res(sides[0]), res(sides[1]), res(sides[2]), res(sides[3])
	base := uint32(len(m.Pos))
	for j := 0; j <= n; j++ {
		for i := 0; i <= n; i++ {
			u, v := float64(i)/n, float64(j)/n
			B, T, L, R := b[i], t[n-i], l[n-j], r[j]
			p := add(add(scale(B, 1-v), scale(T, v)), add(scale(L, 1-u), scale(R, u)))
			c := add(add(scale(b[0], (1-u)*(1-v)), scale(b[n], u*(1-v))), add(scale(t[0], u*v), scale(t[n], (1-u)*v)))
			p = sub(p, c)
			m.Pos = append(m.Pos, Vec3{float32(p.X), float32(p.Y), float32(p.Z)})
			m.Nor = append(m.Nor, Vec3{})
			if m.Col != nil {
				m.Col = append(m.Col, defaultColor)
			}
		}
	}
	g := func(i, j int) P3 {
		return p3(m.Pos[base+uint32(min(max(j, 0), n)*(n+1)+min(max(i, 0), n))])
	}
	for j := 0; j <= n; j++ {
		for i := 0; i <= n; i++ {
			q := norm(cross(sub(g(i+1, j), g(i-1, j)), sub(g(i, j+1), g(i, j-1))))
			m.Nor[base+uint32(j*(n+1)+i)] = Vec3{float32(q.X), float32(q.Y), float32(q.Z)}
			if i < n && j < n {
				k := base + uint32(j*(n+1)+i)
				m.Tri = append(m.Tri, k, k+1, k+n+2, k, k+n+2, k+n+1)
			}
		}
	}
	for _, s := range sides {
		for k := 1; k < len(s); k++ {
			m.Edges = append(m.Edges, Vec3{float32(s[k-1].X), float32(s[k-1].Y), float32(s[k-1].Z)}, Vec3{float32(s[k].X), float32(s[k].Y), float32(s[k].Z)})
		}
	}
}
