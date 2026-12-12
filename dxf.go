// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Branje DXF (besedilni in binarni). Rezultat je ploska risba: poti, polnila in besedila,
// gledano od zgoraj. DWG se najprej pretvori v DXF (glej dwg.go) in gre skozi isto kodo.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

type P2 struct{ X, Y float64 }
type P3 struct{ X, Y, Z float64 }

const autoColor = 0xFF000000 // bela na temnem, črna na svetlem ozadju

type Path struct {
	Pts    []P2
	Holes  [][]P2 // pri polnilih: dodatne zanke (sodo-liho pravilo)
	Color  uint32
	Fill   bool
	Note   bool // kota ali oznaka; ne šteje v velikost kosa
	Aux    bool // upogib, središčnica ipd.; se ne reže
	Curved bool // krog, lok, elipsa ali zlepek
	Layer  string
}

type Text struct {
	Pos    P2
	Ux, Uy P2 // smer pisave in smer navzgor, dolžina = višina črk
	S      string
	Color  uint32
	HA, VA int // 0 levo/osnovna črta, 1 sredina, 2 desno/zgoraj, VA 3 = spodaj
}

type Drawing struct {
	Paths      []Path
	Texts      []Text
	Min, Max   P2
	PMin, PMax P2 // samo geometrija, za surovec
	Units      int
	Layers     int
}

type tag struct {
	c int
	v string
}

func atof(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}
func atoi(s string) int {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil {
		return int(atof(s))
	}
	return n
}

func dxfTags(data []byte) ([]tag, error) {
	if bytes.HasPrefix(data, []byte("AutoCAD Binary DXF\r\n\x1a\x00")) {
		return binTags(data[22:])
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	tags := make([]tag, 0, len(data)/12)
	line := func() (string, bool) {
		if len(data) == 0 {
			return "", false
		}
		i := bytes.IndexByte(data, '\n')
		var l []byte
		if i < 0 {
			l, data = data, nil
		} else {
			l, data = data[:i], data[i+1:]
		}
		return string(bytes.TrimRight(l, "\r")), true
	}
	for {
		a, ok := line()
		if !ok {
			break
		}
		c, err := strconv.Atoi(strings.TrimSpace(a))
		if err != nil {
			if strings.TrimSpace(a) == "" && len(data) == 0 {
				break
			}
			if len(tags) < 4 {
				return nil, errors.New("to ni veljavna datoteka DXF")
			}
			continue // zamik vrstic: poskusi z naslednjo
		}
		b, ok := line()
		if !ok {
			break
		}
		tags = append(tags, tag{c, b})
	}
	if len(tags) < 4 {
		return nil, errors.New("to ni veljavna datoteka DXF")
	}
	return tags, nil
}

func binTags(d []byte) ([]tag, error) {
	var tags []tag
	two := len(d) > 2 && d[0] == 0 && d[1] == 0 // od R13 so kode dvobajtne
	le := binary.LittleEndian
	for len(d) > 2 {
		var c int
		if two {
			c, d = int(int16(le.Uint16(d))), d[2:]
		} else if d[0] == 255 {
			c, d = int(le.Uint16(d[1:])), d[3:]
		} else {
			c, d = int(d[0]), d[1:]
		}
		need := 0
		kind := 's'
		switch {
		case c >= 10 && c < 60, c >= 110 && c < 150, c >= 210 && c < 240, c >= 460 && c < 470, c >= 1010 && c < 1060:
			need, kind = 8, 'd'
		case c >= 60 && c < 80, c >= 170 && c < 180, c >= 270 && c < 290, c >= 370 && c < 390, c >= 400 && c < 410, c >= 1060 && c < 1071:
			need, kind = 2, 'h'
		case c >= 90 && c < 100, c >= 420 && c < 430, c >= 440 && c < 460, c == 1071:
			need, kind = 4, 'i'
		case c >= 160 && c < 170:
			need, kind = 8, 'q'
		case c >= 290 && c < 300:
			need, kind = 1, 'b'
		case c >= 310 && c < 320, c == 1004:
			if len(d) < 1 || len(d) < 1+int(d[0]) {
				return tags, nil
			}
			const hexd = "0123456789ABCDEF"
			n := int(d[0])
			sb := make([]byte, 0, 2*n)
			for _, x := range d[1 : 1+n] {
				sb = append(sb, hexd[x>>4], hexd[x&15])
			}
			tags = append(tags, tag{c, string(sb)})
			d = d[1+n:]
			continue
		}
		if len(d) < need {
			break
		}
		var v string
		switch kind {
		case 'd':
			v = strconv.FormatFloat(math.Float64frombits(le.Uint64(d)), 'g', -1, 64)
		case 'h':
			v = strconv.Itoa(int(int16(le.Uint16(d))))
		case 'i':
			v = strconv.Itoa(int(int32(le.Uint32(d))))
		case 'q':
			v = strconv.FormatInt(int64(le.Uint64(d)), 10)
		case 'b':
			v = strconv.Itoa(int(d[0]))
		default:
			i := bytes.IndexByte(d, 0)
			if i < 0 {
				return tags, nil
			}
			v, need = string(d[:i]), i+1
		}
		d = d[need:]
		tags = append(tags, tag{c, v})
	}
	return tags, nil
}

// ---- Matrika 3x4

type Mat struct{ X, Y, Z, O P3 }

var ident = Mat{P3{1, 0, 0}, P3{0, 1, 0}, P3{0, 0, 1}, P3{}}

func (m Mat) vec(p P3) P3 {
	return P3{m.X.X*p.X + m.Y.X*p.Y + m.Z.X*p.Z, m.X.Y*p.X + m.Y.Y*p.Y + m.Z.Y*p.Z, m.X.Z*p.X + m.Y.Z*p.Y + m.Z.Z*p.Z}
}
func (m Mat) pt(p P3) P3 { v := m.vec(p); return P3{v.X + m.O.X, v.Y + m.O.Y, v.Z + m.O.Z} }
func (m Mat) mul(n Mat) Mat {
	return Mat{m.vec(n.X), m.vec(n.Y), m.vec(n.Z), m.pt(n.O)}
}
func cross(a, b P3) P3    { return P3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X} }
func dot(a, b P3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func add(a, b P3) P3      { return P3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func sub(a, b P3) P3      { return P3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func scale(a P3, s float64) P3 {
	return P3{a.X * s, a.Y * s, a.Z * s}
}
func norm(a P3) P3 {
	l := math.Sqrt(dot(a, a))
	if l < 1e-300 {
		return P3{0, 0, 1}
	}
	return scale(a, 1/l)
}

// Koordinatni sistem entitete (OCS) iz vektorja izvleka.
func ocs(n P3) Mat {
	if n == (P3{}) || (n.X == 0 && n.Y == 0 && n.Z > 0) {
		return ident
	}
	n = norm(n)
	a := P3{0, 0, 1}
	if math.Abs(n.X) < 1.0/64 && math.Abs(n.Y) < 1.0/64 {
		a = P3{0, 1, 0}
	}
	x := norm(cross(a, n))
	return Mat{x, cross(n, x), n, P3{}}
}

// ---- Branje entitet

type entity struct {
	typ  string
	tags []tag
	sub  []entity // VERTEX pri POLYLINE, ATTRIB pri INSERT
}

func (e *entity) s(c int) string {
	for _, t := range e.tags {
		if t.c == c {
			return t.v
		}
	}
	return ""
}
func (e *entity) has(c int) bool {
	for _, t := range e.tags {
		if t.c == c {
			return true
		}
	}
	return false
}
func (e *entity) f(c int) float64 { return atof(e.s(c)) }
func (e *entity) fd(c int, d float64) float64 {
	if e.has(c) {
		return e.f(c)
	}
	return d
}
func (e *entity) i(c int) int { return atoi(e.s(c)) }
func (e *entity) p(c int) P3  { return P3{e.f(c), e.f(c + 10), e.f(c + 20)} }
func (e *entity) ocs() Mat {
	if !e.has(230) && !e.has(210) {
		return ident
	}
	return ocs(P3{e.f(210), e.f(220), e.fd(230, 1)})
}

type block struct {
	base P3
	ents []entity
}
type layer struct {
	color uint32
	off   bool
	ltype string
}

type dxfCtx struct {
	blocks map[string]*block
	layers map[string]layer
	d      *Drawing
	count  int
	depth  int
	note   int
	aux    bool
	curved bool
	lname  string
}

const maxPaths = 3000000

type style struct {
	byBlock uint32
	layer   string
}

func parseEntities(tags []tag) []entity {
	var out []entity
	for i := 0; i < len(tags); {
		if tags[i].c != 0 {
			i++
			continue
		}
		j := i + 1
		for j < len(tags) && tags[j].c != 0 {
			j++
		}
		e := entity{typ: strings.TrimSpace(tags[i].v), tags: tags[i+1 : j]}
		i = j
		switch e.typ {
		case "VERTEX", "ATTRIB":
			if n := len(out); n > 0 && (out[n-1].typ == "POLYLINE" || out[n-1].typ == "INSERT") {
				out[n-1].sub = append(out[n-1].sub, e)
				continue
			}
		case "SEQEND", "ATTDEF":
			continue
		}
		out = append(out, e)
	}
	return out
}

func readDXF(data []byte) (*Drawing, error) {
	tags, err := dxfTags(data)
	if err != nil {
		return nil, err
	}
	return readDXFTags(tags)
}

// Risba iz oznak DXF (iz datoteke DXF ali iz lastnega bralnika DWG).
func readDXFTags(tags []tag) (*Drawing, error) {
	c := &dxfCtx{blocks: map[string]*block{}, layers: map[string]layer{}, d: &Drawing{}}
	var model, paper []entity
	utf := false
	for i := 0; i < len(tags); i++ {
		if tags[i].c == 9 && tags[i].v == "$ACADVER" && i+1 < len(tags) {
			utf = strings.TrimSpace(tags[i+1].v) >= "AC1021"
		}
		if tags[i].c == 9 && tags[i].v == "$INSUNITS" && i+1 < len(tags) {
			c.d.Units = atoi(tags[i+1].v)
		}
		if tags[i].c != 0 || strings.TrimSpace(tags[i].v) != "SECTION" || i+1 >= len(tags) {
			continue
		}
		name := strings.TrimSpace(tags[i+1].v)
		if name == "HEADER" {
			continue
		}
		j := i + 2
		for j < len(tags) && !(tags[j].c == 0 && strings.TrimSpace(tags[j].v) == "ENDSEC") {
			j++
		}
		sec := tags[i+2 : j]
		switch name {
		case "TABLES":
			for _, e := range parseEntities(sec) {
				if e.typ == "LAYER" {
					col := e.i(62)
					l := layer{off: col < 0 || e.i(70)&1 != 0, ltype: e.s(6)}
					if col < 0 {
						col = -col
					}
					l.color = aci(col)
					if e.has(420) {
						l.color = uint32(e.i(420)) & 0xFFFFFF
					}
					c.layers[strings.ToUpper(e.s(2))] = l
				}
			}
		case "BLOCKS":
			var b *block
			start := 0
			for k := 0; k <= len(sec); k++ {
				if k < len(sec) && sec[k].c != 0 {
					continue
				}
				t := ""
				if k < len(sec) {
					t = strings.TrimSpace(sec[k].v)
				}
				if t == "BLOCK" {
					e := k + 1
					for e < len(sec) && sec[e].c != 0 {
						e++
					}
					h := entity{tags: sec[k+1 : e]}
					b = &block{base: h.p(10)}
					c.blocks[strings.ToUpper(h.s(2))] = b
					start = e
				} else if t == "ENDBLK" && b != nil {
					if start <= k {
						b.ents = parseEntities(sec[start:k])
					}
					b = nil
				}
			}
		case "ENTITIES":
			for _, e := range parseEntities(sec) {
				if e.i(67) == 1 {
					paper = append(paper, e)
				} else {
					model = append(model, e)
				}
			}
		}
		i = j
	}
	c.d.Layers = len(c.layers)
	if len(tags) > 0 && len(model) == 0 {
		if b := c.blocks["*MODEL_SPACE"]; b != nil {
			model = b.ents
		}
	}
	c.draw(model, ident, style{byBlock: autoColor, layer: "0"})
	if len(c.d.Paths)+len(c.d.Texts) == 0 {
		c.draw(paper, ident, style{byBlock: autoColor, layer: "0"})
	}
	for i := range c.d.Texts {
		t := &c.d.Texts[i]
		t.S = decodeText(t.S, utf)
	}
	if len(c.d.Paths)+len(c.d.Texts) == 0 {
		return nil, errors.New("v risbi ni prikazljivih elementov")
	}
	c.d.bounds()
	return c.d, nil
}

func (d *Drawing) bounds() {
	mn, mx := P2{math.Inf(1), math.Inf(1)}, P2{math.Inf(-1), math.Inf(-1)}
	ext := func(p P2) {
		mn.X, mn.Y, mx.X, mx.Y = min(mn.X, p.X), min(mn.Y, p.Y), max(mx.X, p.X), max(mx.Y, p.Y)
	}
	for _, p := range d.Paths {
		for _, q := range p.Pts {
			ext(q)
		}
	}
	for _, t := range d.Texts {
		w := textWidth(t.S)
		x0, y0 := textOrigin(t, w)
		for _, c := range [4][2]float64{{0, 0}, {w, 0}, {0, 1}, {w, 1}} {
			x, y := x0+c[0], y0+c[1]
			ext(P2{t.Pos.X + t.Ux.X*x + t.Uy.X*y, t.Pos.Y + t.Ux.Y*x + t.Uy.Y*y})
		}
	}
	d.Min, d.Max = mn, mx
	// Velikost kosa: brez kot, oznak, besedil in samostojnih točk.
	pn, px := P2{math.Inf(1), math.Inf(1)}, P2{math.Inf(-1), math.Inf(-1)}
	for _, p := range d.Paths {
		if p.Note || len(p.Pts) < 2 {
			continue
		}
		for _, q := range p.Pts {
			pn, px = P2{min(pn.X, q.X), min(pn.Y, q.Y)}, P2{max(px.X, q.X), max(px.Y, q.Y)}
		}
	}
	if pn.X > px.X {
		pn, px = mn, mx
	}
	d.PMin, d.PMax = pn, px
}

func textOrigin(t Text, w float64) (x, y float64) {
	switch t.HA {
	case 1:
		x = -w / 2
	case 2:
		x = -w
	}
	switch t.VA {
	case 1:
		y = -0.5
	case 2:
		y = -1
	case 3:
		y = 0.25
	}
	return
}

func (c *dxfCtx) color(e *entity, st style) (uint32, string, bool) {
	ln := strings.ToUpper(e.s(8))
	if ln == "0" || ln == "" {
		ln = st.layer
	}
	l, ok := c.layers[ln]
	if !ok {
		l.color = autoColor
	}
	if e.i(60) == 1 {
		return 0, ln, false
	}
	if e.has(420) {
		return uint32(e.i(420)) & 0xFFFFFF, ln, !l.off
	}
	if e.has(62) {
		switch n := e.i(62); {
		case n == 0:
			return st.byBlock, ln, !l.off
		case n > 0 && n < 256:
			return aci(n), ln, !l.off
		}
	}
	return l.color, ln, !l.off
}

func (c *dxfCtx) add(p Path) {
	if len(c.d.Paths) >= maxPaths || len(p.Pts) == 0 {
		return
	}
	for _, q := range p.Pts {
		if math.Abs(q.X) > 1e15 || math.Abs(q.Y) > 1e15 {
			return
		}
	}
	p.Note, p.Aux, p.Curved, p.Layer = c.note > 0, c.aux, c.curved, c.lname
	c.d.Paths = append(c.d.Paths, p)
}

func (c *dxfCtx) line(m Mat, col uint32, pts ...P3) {
	p := Path{Color: col, Pts: make([]P2, len(pts))}
	for i, q := range pts {
		r := m.pt(q)
		p.Pts[i] = P2{r.X, r.Y}
	}
	c.add(p)
}

func arcPts(cx, cy, z, rx float64, a0, a1 float64) []P3 {
	n := int(math.Ceil(math.Abs(a1-a0) / (2 * math.Pi) * 128))
	n = max(n, 4)
	out := make([]P3, n+1)
	for i := range out {
		s, co := math.Sincos(a0 + (a1-a0)*float64(i)/float64(n))
		out[i] = P3{cx + rx*co, cy + rx*s, z}
	}
	return out
}

// Lok med dvema točkama polilinije, podan z izbočenostjo (bulge).
func bulge(out []P3, a, b P3, bg float64) []P3 {
	dx, dy := b.X-a.X, b.Y-a.Y
	if bg == 0 || (dx == 0 && dy == 0) {
		return append(out, b)
	}
	ang := 4 * math.Atan(bg)
	k := (1/bg - bg) / 4
	cx, cy := (a.X+b.X)/2-dy*k, (a.Y+b.Y)/2+dx*k
	r := math.Hypot(a.X-cx, a.Y-cy)
	a0 := math.Atan2(a.Y-cy, a.X-cx)
	ps := arcPts(cx, cy, a.Z, r, a0, a0+ang)
	ps[len(ps)-1] = b
	return append(out, ps[1:]...)
}

type vtx struct {
	p    P3
	b, w float64
	wEnd float64
}

func (c *dxfCtx) poly(m Mat, col uint32, vs []vtx, closed bool) {
	if len(vs) == 0 {
		return
	}
	n := len(vs)
	if closed {
		vs = append(vs, vs[0])
	}
	pts := []P3{vs[0].p}
	width := vs[0].w
	same := true
	for i := 0; i+1 < len(vs); i++ {
		if vs[i].w != width || vs[i].wEnd != width {
			same = false
		}
		pts = bulge(pts, vs[i].p, vs[i+1].p, vs[i].b)
	}
	_ = n
	if width > 0 || !same {
		// Široka polilinija: vsak odsek je štirikotnik.
		for i := 0; i+1 < len(vs); i++ {
			seg := bulge([]P3{vs[i].p}, vs[i].p, vs[i+1].p, vs[i].b)
			if vs[i].w == 0 && vs[i].wEnd == 0 {
				c.line(m, col, seg...)
				continue
			}
			for j := 0; j+1 < len(seg); j++ {
				w0 := vs[i].w + (vs[i].wEnd-vs[i].w)*float64(j)/float64(len(seg)-1)
				w1 := vs[i].w + (vs[i].wEnd-vs[i].w)*float64(j+1)/float64(len(seg)-1)
				a, b := seg[j], seg[j+1]
				l := math.Hypot(b.X-a.X, b.Y-a.Y)
				if l == 0 {
					continue
				}
				nx, ny := -(b.Y-a.Y)/l/2, (b.X-a.X)/l/2
				c.fill(m, col, []P3{{a.X + nx*w0, a.Y + ny*w0, a.Z}, {b.X + nx*w1, b.Y + ny*w1, b.Z}, {b.X - nx*w1, b.Y - ny*w1, b.Z}, {a.X - nx*w0, a.Y - ny*w0, a.Z}})
			}
		}
		return
	}
	c.line(m, col, pts...)
}

func (c *dxfCtx) fill(m Mat, col uint32, loops ...[]P3) {
	p := Path{Color: col, Fill: true}
	for i, l := range loops {
		q := make([]P2, len(l))
		for k, v := range l {
			r := m.pt(v)
			q[k] = P2{r.X, r.Y}
		}
		if i == 0 {
			p.Pts = q
		} else {
			p.Holes = append(p.Holes, q)
		}
	}
	c.add(p)
}

func rad(d float64) float64 { return d * math.Pi / 180 }

func (c *dxfCtx) draw(ents []entity, m Mat, st style) {
	for i := range ents {
		c.entity(&ents[i], m, st)
	}
}

// Črte, ki se ne režejo, prepoznane po imenu sloja ali vrsti črte.
func auxLine(layer, lt, layerLt string) bool {
	if u := strings.ToUpper(strings.TrimSpace(lt)); u == "" || u == "BYLAYER" {
		lt = layerLt
	}
	for _, w := range []string{"CENTER", "DASH", "HIDDEN", "PHANTOM", "DOT"} {
		if strings.Contains(strings.ToUpper(lt), w) {
			return true
		}
	}
	for _, w := range []string{"BEND", "UPOG", "FOLD", "BIEGE", "KNICK", "CENTERLINE", "DEFPOINTS", "GRAV", "ENGRAV"} {
		if strings.Contains(layer, w) {
			return true
		}
	}
	return false
}

func (c *dxfCtx) entity(e *entity, m Mat, st style) {
	col, ln, vis := c.color(e, st)
	if !vis && e.typ != "INSERT" {
		return
	}
	c.curved = e.typ == "CIRCLE" || e.typ == "ARC" || e.typ == "ELLIPSE" || e.typ == "SPLINE"
	c.lname = ln
	c.aux = auxLine(ln, e.s(6), c.layers[ln].ltype)
	switch e.typ {
	case "LINE":
		c.line(m, col, e.p(10), e.p(11))
	case "POINT":
		c.line(m, col, e.p(10))
	case "CIRCLE":
		p := e.p(10)
		c.line(m.mul(e.ocs()), col, arcPts(p.X, p.Y, p.Z, e.f(40), 0, 2*math.Pi)...)
	case "ARC":
		p := e.p(10)
		a0, a1 := rad(e.f(50)), rad(e.f(51))
		for a1 <= a0 {
			a1 += 2 * math.Pi
		}
		c.line(m.mul(e.ocs()), col, arcPts(p.X, p.Y, p.Z, e.f(40), a0, a1)...)
	case "ELLIPSE":
		n := P3{e.f(210), e.f(220), e.fd(230, 1)}
		c.line(m, col, ellipsePts(e.p(10), e.p(11), n, e.f(40), e.f(41), e.fd(42, 2*math.Pi))...)
	case "LWPOLYLINE":
		var vs []vtx
		w := e.f(43)
		z := e.f(38)
		for _, t := range e.tags {
			k := len(vs) - 1
			switch t.c {
			case 10:
				vs = append(vs, vtx{p: P3{atof(t.v), 0, z}, w: w, wEnd: w})
			case 20:
				if k >= 0 {
					vs[k].p.Y = atof(t.v)
				}
			case 42:
				if k >= 0 {
					vs[k].b = atof(t.v)
				}
			case 40:
				if k >= 0 {
					vs[k].w = atof(t.v)
				}
			case 41:
				if k >= 0 {
					vs[k].wEnd = atof(t.v)
				}
			}
		}
		c.poly(m.mul(e.ocs()), col, vs, e.i(70)&1 != 0)
	case "POLYLINE":
		c.polyline(e, m, col)
	case "SPLINE":
		c.spline(e, m, col)
	case "TEXT", "ATTRIB":
		if e.typ == "ATTRIB" && e.i(70)&1 != 0 {
			return
		}
		c.text(e, m, col)
	case "MTEXT":
		c.mtext(e, m, col)
	case "SOLID", "TRACE", "3DFACE":
		a, b, d, f := e.p(10), e.p(11), e.p(12), e.p(13)
		if !e.has(13) {
			f = d
		}
		if e.typ == "3DFACE" {
			c.line(m, col, a, b, d, f, a)
			return
		}
		c.fill(m.mul(e.ocs()), col, []P3{a, b, f, d})
	case "HATCH":
		c.hatch(e, m, col)
	case "LEADER":
		c.note++
		defer func() { c.note-- }()
		var pts []P3
		for _, t := range e.tags {
			k := len(pts) - 1
			switch t.c {
			case 10:
				pts = append(pts, P3{X: atof(t.v)})
			case 20:
				if k >= 0 {
					pts[k].Y = atof(t.v)
				}
			case 30:
				if k >= 0 {
					pts[k].Z = atof(t.v)
				}
			}
		}
		if len(pts) > 1 {
			c.line(m, col, pts...)
			if e.fd(71, 1) != 0 { // puščica; velikost ni zapisana v entiteti, zato ocena
				d := sub(pts[1], pts[0])
				l := math.Sqrt(dot(d, d))
				s := min(l/3, max(e.f(40), 2.5))
				u := scale(norm(d), s)
				v := P3{-u.Y / 6, u.X / 6, 0}
				c.fill(m, col, []P3{pts[0], add(add(pts[0], u), v), sub(add(pts[0], u), v)})
			}
		}
	case "MLINE":
		var pts []P3
		for _, t := range e.tags {
			k := len(pts) - 1
			switch t.c {
			case 11:
				pts = append(pts, P3{X: atof(t.v)})
			case 21:
				if k >= 0 {
					pts[k].Y = atof(t.v)
				}
			}
		}
		c.line(m, col, pts...)
	case "DIMENSION", "ARC_DIMENSION", "ACAD_TABLE":
		if b := c.blocks[strings.ToUpper(e.s(2))]; b != nil && c.depth < 16 {
			c.depth++
			c.note++
			c.draw(b.ents, m, style{col, ln})
			c.note--
			c.depth--
		}
	case "INSERT":
		b := c.blocks[strings.ToUpper(e.s(2))]
		if b == nil || c.depth >= 16 || len(c.d.Paths) >= maxPaths {
			return
		}
		// Izklopljen sloj skrije vstavek samo, če je zamrznjen; poenostavljeno: skrij ga.
		if !vis {
			return
		}
		c.depth++
		sx, sy, sz := e.fd(41, 1), e.fd(42, 1), e.fd(43, 1)
		s, co := math.Sincos(rad(e.f(50)))
		o := e.ocs()
		nc, nr := min(max(1, e.i(70)), 500), min(max(1, e.i(71)), 500)
		for r := 0; r < nr; r++ {
			for k := 0; k < nc; k++ {
				dx, dy := float64(k)*e.f(44), float64(r)*e.f(45)
				p := e.p(10)
				p.X += dx*co - dy*s
				p.Y += dx*s + dy*co
				t := Mat{P3{co * sx, s * sx, 0}, P3{-s * sy, co * sy, 0}, P3{0, 0, sz}, p}
				t.O = add(t.O, t.vec(scale(b.base, -1)))
				c.draw(b.ents, m.mul(o).mul(t), style{col, ln})
			}
		}
		c.depth--
		c.draw(e.sub, m, style{col, ln})
	}
}

func ellipsePts(ctr, major, n P3, ratio, a0, a1 float64) []P3 {
	minor := scale(cross(norm(n), major), ratio)
	for a1 <= a0 {
		a1 += 2 * math.Pi
	}
	ps := arcPts(0, 0, 0, 1, a0, a1)
	for i, q := range ps {
		ps[i] = add(ctr, add(scale(major, q.X), scale(minor, q.Y)))
	}
	return ps
}

func (c *dxfCtx) polyline(e *entity, m Mat, col uint32) {
	fl := e.i(70)
	if fl&16 != 0 || fl&64 != 0 { // mreža
		var pts []P3
		for i := range e.sub {
			v := &e.sub[i]
			if fl&64 != 0 && v.i(70)&128 != 0 && v.i(70)&64 == 0 {
				var idx []int
				for code := 71; code <= 74; code++ {
					if n := v.i(code); n != 0 {
						idx = append(idx, n)
					}
				}
				for k, n := range idx {
					a, b := max(n, -n)-1, idx[(k+1)%len(idx)]
					b = max(b, -b) - 1
					if n > 0 && a < len(pts) && b < len(pts) {
						c.line(m, col, pts[a], pts[b])
					}
				}
				continue
			}
			pts = append(pts, v.p(10))
		}
		if fl&16 != 0 {
			M, N := e.i(71), e.i(72)
			if M > 0 && N > 0 && M*N <= len(pts) {
				for i := 0; i < M; i++ {
					c.line(m, col, pts[i*N:(i+1)*N]...)
				}
				for j := 0; j < N; j++ {
					var l []P3
					for i := 0; i < M; i++ {
						l = append(l, pts[i*N+j])
					}
					c.line(m, col, l...)
				}
			}
		}
		return
	}
	var vs []vtx
	w0, w1 := e.f(40), e.f(41)
	for i := range e.sub {
		v := &e.sub[i]
		if v.i(70)&16 != 0 { // kontrolna točka zlepka
			continue
		}
		q := vtx{p: v.p(10), b: v.f(42), w: v.fd(40, w0), wEnd: v.fd(41, w1)}
		if fl&8 == 0 {
			q.p.Z = e.f(30)
		}
		vs = append(vs, q)
	}
	if fl&8 != 0 {
		c.poly(m, col, vs, fl&1 != 0)
	} else {
		c.poly(m.mul(e.ocs()), col, vs, fl&1 != 0)
	}
}

// Točka na NURBS krivulji (de Boor v homogenih koordinatah).
func deBoor(deg int, kn []float64, cp []P3, w []float64, t float64) P3 {
	n := len(cp)
	k := deg
	for k < n-1 && t >= kn[k+1] {
		k++
	}
	type h struct{ x, y, z, w float64 }
	var buf [26]h
	d := buf[:deg+1]
	for j := range d {
		i := j + k - deg
		ww := 1.0
		if w != nil {
			ww = w[i]
		}
		d[j] = h{cp[i].X * ww, cp[i].Y * ww, cp[i].Z * ww, ww}
	}
	for r := 1; r <= deg; r++ {
		for j := deg; j >= r; j-- {
			i := j + k - deg
			den := kn[i+deg-r+1] - kn[i]
			a := 0.0
			if den != 0 {
				a = (t - kn[i]) / den
			}
			p, q := d[j-1], d[j]
			d[j] = h{p.x + a*(q.x-p.x), p.y + a*(q.y-p.y), p.z + a*(q.z-p.z), p.w + a*(q.w-p.w)}
		}
	}
	r := d[deg]
	if r.w == 0 {
		r.w = 1
	}
	return P3{r.x / r.w, r.y / r.w, r.z / r.w}
}

func nurbsPts(deg int, kn []float64, cp []P3, w []float64) []P3 {
	if deg < 1 || deg > 25 || len(cp) <= deg || len(kn) < len(cp)+deg+1 {
		return cp
	}
	if len(w) != len(cp) {
		w = nil
	}
	var out []P3
	for i := deg; i < len(cp); i++ {
		a, b := kn[i], kn[i+1]
		if b <= a {
			continue
		}
		n := 8
		if len(cp)-deg <= 4 {
			n = 32
		} else if len(cp) > 400 {
			n = 4
		}
		if deg == 1 {
			n = 1
		}
		for k := 0; k < n; k++ {
			out = append(out, deBoor(deg, kn, cp, w, a+(b-a)*float64(k)/float64(n)))
		}
	}
	if len(out) == 0 {
		return cp
	}
	end := kn[len(cp)]
	return append(out, deBoor(deg, kn, cp, w, end-(end-kn[deg])*1e-12))
}

func (c *dxfCtx) spline(e *entity, m Mat, col uint32) {
	var kn, w []float64
	var cp, fit []P3
	for _, t := range e.tags {
		switch t.c {
		case 40:
			kn = append(kn, atof(t.v))
		case 41:
			w = append(w, atof(t.v))
		case 10:
			cp = append(cp, P3{X: atof(t.v)})
		case 20:
			if len(cp) > 0 {
				cp[len(cp)-1].Y = atof(t.v)
			}
		case 30:
			if len(cp) > 0 {
				cp[len(cp)-1].Z = atof(t.v)
			}
		case 11:
			fit = append(fit, P3{X: atof(t.v)})
		case 21:
			if len(fit) > 0 {
				fit[len(fit)-1].Y = atof(t.v)
			}
		case 31:
			if len(fit) > 0 {
				fit[len(fit)-1].Z = atof(t.v)
			}
		}
	}
	if len(cp) == 0 {
		c.line(m, col, catmull(fit)...)
		return
	}
	c.line(m, col, nurbsPts(e.i(71), kn, cp, w)...)
}

// Gladka krivulja skozi točke, kadar zlepek nima kontrolnih točk.
func catmull(p []P3) []P3 {
	if len(p) < 3 {
		return p
	}
	out := []P3{p[0]}
	at := func(i int) P3 { return p[min(max(i, 0), len(p)-1)] }
	for i := 0; i+1 < len(p); i++ {
		a, b, d, e := at(i-1), p[i], p[i+1], at(i+2)
		for k := 1; k <= 12; k++ {
			t := float64(k) / 12
			h := func(a, b, d, e float64) float64 {
				return 0.5 * (2*b + (d-a)*t + (2*a-5*b+4*d-e)*t*t + (3*b-a-3*d+e)*t*t*t)
			}
			out = append(out, P3{h(a.X, b.X, d.X, e.X), h(a.Y, b.Y, d.Y, e.Y), h(a.Z, b.Z, d.Z, e.Z)})
		}
	}
	return out
}

// ---- Besedila

func (c *dxfCtx) addText(m Mat, p P3, rot, h, wf float64, s string, ha, va int, col uint32) {
	if h <= 0 || strings.TrimSpace(s) == "" || len(c.d.Texts) > 200000 {
		return
	}
	sn, cs := math.Sincos(rot)
	q := m.pt(p)
	x := m.vec(P3{cs * h * wf, sn * h * wf, 0})
	y := m.vec(P3{-sn * h, cs * h, 0})
	c.d.Texts = append(c.d.Texts, Text{P2{q.X, q.Y}, P2{x.X, x.Y}, P2{y.X, y.Y}, s, col, ha, va})
}

func (c *dxfCtx) text(e *entity, m Mat, col uint32) {
	p := e.p(10)
	ha, va := e.i(72), e.i(73)
	if e.typ == "ATTRIB" {
		va = e.i(74)
	}
	rot := rad(e.f(50))
	wf := e.fd(41, 1)
	if wf == 0 {
		wf = 1
	}
	h := e.f(40)
	s := controlCodes(e.s(1))
	if (ha != 0 || va != 0) && e.has(11) {
		q := e.p(11)
		if ha == 3 || ha == 5 { // poravnano med dve točki
			d := sub(q, p)
			l := math.Hypot(d.X, d.Y)
			if w := textWidth(decodeText(s, true)); w > 0 && l > 0 && h > 0 {
				rot = math.Atan2(d.Y, d.X)
				wf = l / (w * h)
			}
			c.addText(m.mul(e.ocs()), p, rot, h, wf, s, 0, 0, col)
			return
		}
		p = q
	}
	vmap := [4]int{0, 3, 1, 2}
	if ha == 4 {
		ha, va = 1, 2
	}
	if e.i(71)&2 != 0 {
		wf = -wf
	}
	c.addText(m.mul(e.ocs()), p, rot, h, wf, s, min(ha, 2), vmap[va&3], col)
}

func controlCodes(s string) string {
	if !strings.Contains(s, "%%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && s[i+1] == '%' {
			switch c := s[i+2] | 32; {
			case c == 'd':
				b.WriteString(`\U+00B0`)
			case c == 'p':
				b.WriteString(`\U+00B1`)
			case c == 'c':
				b.WriteString(`\U+2300`)
			case c == 'u', c == 'o', c == 'k':
			case s[i+2] == '%':
				b.WriteByte('%')
			case s[i+2] >= '0' && s[i+2] <= '9' && i+4 < len(s):
				b.WriteByte(byte(atoi(s[i+2 : i+5])))
				i += 2
			}
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Ubežna zaporedja \U+XXXX in kodna stran 1250 za starejše datoteke.
func decodeText(s string, utf bool) string {
	var b strings.Builder
	// Pred AutoCAD 2007 so besedila v kodni strani; nekateri programi vseeno pišejo UTF-8.
	valid := utf8.ValidString(s)
	if valid && !utf {
		for _, r := range s {
			valid = valid && r < 0x250
		}
	}
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+7 <= len(s) && (s[i+1] == 'U' || s[i+1] == 'u') && s[i+2] == '+' {
			if n, err := strconv.ParseUint(s[i+3:i+7], 16, 32); err == nil {
				if n == 0x2205 || n == 0x2300 {
					n = 0xD8
				}
				b.WriteRune(rune(n))
				i += 7
				continue
			}
		}
		if s[i] < 128 {
			b.WriteByte(s[i])
			i++
			continue
		}
		if valid {
			r, n := utf8.DecodeRuneInString(s[i:])
			b.WriteRune(r)
			i += n
			continue
		}
		b.WriteRune(cp1250(s[i]))
		i++
	}
	return b.String()
}

func cp1250(c byte) rune {
	switch c {
	case 0x8A:
		return 'Š'
	case 0x9A:
		return 'š'
	case 0x8E:
		return 'Ž'
	case 0x9E:
		return 'ž'
	case 0xC8:
		return 'Č'
	case 0xE8:
		return 'č'
	case 0xC6:
		return 'Ć'
	case 0xE6:
		return 'ć'
	case 0xD0:
		return 'Đ'
	case 0xF0:
		return 'đ'
	}
	return rune(c)
}

// Odstrani oblikovanje MTEXT in vrne vrstice.
func mtextLines(s string) []string {
	var lines []string
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '{' || ch == '}' {
			continue
		}
		if ch == '^' && i+1 < len(s) {
			if s[i+1] == 'J' {
				lines = append(lines, b.String())
				b.Reset()
			} else if s[i+1] == 'I' {
				b.WriteString("  ")
			}
			i++
			continue
		}
		if ch != '\\' || i+1 >= len(s) {
			b.WriteByte(ch)
			continue
		}
		i++
		switch s[i] {
		case 'P', 'X', 'N':
			lines = append(lines, b.String())
			b.Reset()
		case '~':
			b.WriteByte(' ')
		case '\\', '{', '}':
			b.WriteByte(s[i])
		case 'U', 'u':
			if i+1 < len(s) && s[i+1] == '+' {
				b.WriteString(`\U`)
			}
		case 'S': // ulomek ali toleranca
			j := strings.IndexByte(s[i:], ';')
			if j < 0 {
				j = len(s) - i
			}
			fr := s[i+1 : i+j]
			fr = strings.NewReplacer("^ ", "/", "^", "/", "#", "/").Replace(fr)
			b.WriteString(fr)
			i += j
		case 'L', 'l', 'O', 'o', 'K', 'k':
		case 'f', 'F', 'H', 'h', 'C', 'c', 'T', 't', 'Q', 'q', 'W', 'w', 'A', 'a', 'p':
			j := strings.IndexByte(s[i:], ';')
			if j < 0 {
				j = len(s) - i - 1
			}
			i += j
		}
	}
	return append(lines, b.String())
}

func (c *dxfCtx) mtext(e *entity, m Mat, col uint32) {
	var s strings.Builder
	for _, t := range e.tags {
		if t.c == 3 {
			s.WriteString(t.v)
		}
	}
	s.WriteString(e.s(1))
	h := e.f(40)
	rot := rad(e.f(50))
	o := e.ocs()
	if e.has(11) {
		rot = math.Atan2(e.f(21), e.f(11))
		if o != ident {
			d := P3{e.f(11), e.f(21), e.f(31)}
			rot = math.Atan2(dot(d, o.Y), dot(d, o.X))
		}
	}
	var lines []string
	width := e.f(41)
	for _, l := range mtextLines(controlCodes(s.String())) {
		lines = append(lines, wrap(decodeText(l, true), width, h)...)
	}
	att := e.i(71)
	if att < 1 || att > 9 {
		att = 1
	}
	step := h * 5 / 3 * e.fd(44, 1)
	total := h + step*float64(len(lines)-1)
	y0 := -h
	switch (att - 1) / 3 {
	case 1:
		y0 = total/2 - h
	case 2:
		y0 = total - h
	}
	p := e.p(10)
	sn, cs := math.Sincos(rot)
	t := Mat{o.X, o.Y, o.Z, p} // vstavna točka je v WCS
	for i, l := range lines {
		y := y0 - float64(i)*step
		c.addText(m.mul(t), P3{-sn * y, cs * y, 0}, rot, h, 1, l, (att-1)%3, 0, col)
	}
}

func wrap(s string, width, h float64) []string {
	if width <= 0 || h <= 0 || textWidth(s)*h <= width*1.05 {
		return []string{s}
	}
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		t := w
		if cur != "" {
			t = cur + " " + w
		}
		if cur != "" && textWidth(t)*h > width*1.05 {
			out = append(out, cur)
			t = w
		}
		cur = t
	}
	return append(out, cur)
}

// ---- Šrafure

type hatchLine struct {
	ang    float64
	base   P2
	off    P2
	dashes []float64
}

func (c *dxfCtx) hatch(e *entity, m Mat, col uint32) {
	o := m.mul(e.ocs())
	z := e.f(30)
	var loops [][]P3
	var pat []hatchLine
	t := e.tags
	i := 0
	for i < len(t) && t[i].c != 91 {
		i++
	}
	if i >= len(t) {
		return
	}
	n := atoi(t[i].v)
	i++
	next := func(code int) float64 {
		for i < len(t) && t[i].c != code {
			i++
		}
		if i < len(t) {
			i++
			return atof(t[i-1].v)
		}
		return 0
	}
	opt := func(code int) (float64, bool) {
		if i < len(t) && t[i].c == code {
			i++
			return atof(t[i-1].v), true
		}
		return 0, false
	}
	for l := 0; l < n && i < len(t); l++ {
		fl := int(next(92))
		if fl&2 != 0 { // polilinija
			hasB := next(72) != 0
			next(73)
			k := int(next(93))
			var vs []vtx
			for j := 0; j < k && i < len(t); j++ {
				v := vtx{p: P3{next(10), next(20), z}}
				if hasB {
					v.b, _ = opt(42)
				}
				vs = append(vs, v)
			}
			if len(vs) > 1 {
				vs = append(vs, vs[0])
				pts := []P3{vs[0].p}
				for j := 0; j+1 < len(vs); j++ {
					pts = bulge(pts, vs[j].p, vs[j+1].p, vs[j].b)
				}
				loops = append(loops, pts)
			}
		} else {
			k := int(next(93))
			var pts []P3
			for j := 0; j < k && i < len(t); j++ {
				switch int(next(72)) {
				case 1:
					pts = append(pts, P3{next(10), next(20), z}, P3{next(11), next(21), z})
				case 2:
					cx, cy, r, a0, a1 := next(10), next(20), next(40), rad(next(50)), rad(next(51))
					ccw := next(73) != 0
					if a1 <= a0 {
						a1 += 2 * math.Pi
					}
					if !ccw {
						a0, a1 = -a0, -a1
					}
					pts = append(pts, arcPts(cx, cy, z, r, a0, a1)...)
				case 3:
					ct := P3{next(10), next(20), z}
					mj := P3{next(11), next(21), 0}
					ra, a0, a1 := next(40), rad(next(50)), rad(next(51))
					ccw := next(73) != 0
					mi := scale(P3{-mj.Y, mj.X, 0}, ra)
					if a1 <= a0 {
						a1 += 2 * math.Pi
					}
					if !ccw {
						a0, a1 = -a0, -a1
					}
					for _, q := range arcPts(0, 0, 0, 1, a0, a1) {
						pts = append(pts, add(ct, add(scale(mj, q.X), scale(mi, q.Y))))
					}
				case 4:
					deg, ra := int(next(94)), next(73) != 0
					next(74)
					nk, nc := int(next(95)), int(next(96))
					var kn, w []float64
					var cp []P3
					for a := 0; a < nk && i < len(t); a++ {
						kn = append(kn, next(40))
					}
					for a := 0; a < nc && i < len(t); a++ {
						cp = append(cp, P3{next(10), next(20), z})
						if v, ok := opt(42); ok && ra {
							w = append(w, v)
						}
					}
					pts = append(pts, nurbsPts(deg, kn, cp, w)...)
				}
			}
			if len(pts) > 2 {
				loops = append(loops, pts)
			}
		}
	}
	if len(loops) == 0 {
		return
	}
	if e.i(70) == 1 || e.has(450) && e.i(450) == 1 {
		c.fill(o, col, loops...)
		return
	}
	for i < len(t) && t[i].c != 78 {
		i++
	}
	if i < len(t) {
		k := atoi(t[i].v)
		i++
		for j := 0; j < k && i < len(t); j++ {
			h := hatchLine{ang: rad(next(53)), base: P2{next(43), next(44)}, off: P2{next(45), next(46)}}
			nd := int(next(79))
			for a := 0; a < nd && i < len(t); a++ {
				h.dashes = append(h.dashes, next(49))
			}
			pat = append(pat, h)
		}
	}
	for _, h := range pat {
		c.hatchLines(o, col, z, loops, h)
	}
}

func (c *dxfCtx) hatchLines(o Mat, col uint32, z float64, loops [][]P3, h hatchLine) {
	s, co := math.Sincos(h.ang)
	// Sistem, v katerem so črte vodoravne.
	tx := func(x, y float64) (float64, float64) {
		x, y = x-h.base.X, y-h.base.Y
		return x*co + y*s, -x*s + y*co
	}
	dx, dy := h.off.X*co+h.off.Y*s, -h.off.X*s+h.off.Y*co
	if math.Abs(dy) < 1e-12 {
		return
	}
	type seg struct{ x0, y0, x1, y1 float64 }
	var segs []seg
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, l := range loops {
		for i := range l {
			a, b := l[i], l[(i+1)%len(l)]
			x0, y0 := tx(a.X, a.Y)
			x1, y1 := tx(b.X, b.Y)
			lo, hi = min(lo, y0), max(hi, y0)
			segs = append(segs, seg{x0, y0, x1, y1})
		}
	}
	k0, k1 := lo/dy, hi/dy
	if k0 > k1 {
		k0, k1 = k1, k0
	}
	if k1-k0 > 4000 {
		return
	}
	total := 0.0
	for _, d := range h.dashes {
		total += math.Abs(d)
	}
	back := func(x, y float64) P3 { return P3{x*co - y*s + h.base.X, x*s + y*co + h.base.Y, z} }
	for k := math.Ceil(k0); k <= k1; k++ {
		y := k * dy
		var xs []float64
		for _, g := range segs {
			if (g.y0 <= y) != (g.y1 <= y) {
				xs = append(xs, g.x0+(y-g.y0)/(g.y1-g.y0)*(g.x1-g.x0))
			}
		}
		sortFloats(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			a, b := xs[i], xs[i+1]
			if total <= 0 || (b-a)/total > 2000 {
				c.line(o, col, back(a, y), back(b, y))
				continue
			}
			org := k * dx
			x := org + math.Floor((a-org)/total)*total
			for x < b {
				for _, d := range h.dashes {
					if d >= 0 {
						p, q := max(x, a), min(x+d, b)
						if q > p {
							c.line(o, col, back(p, y), back(q, y))
						} else if d == 0 && x >= a && x <= b {
							c.line(o, col, back(x, y))
						}
					}
					x += math.Abs(d)
				}
			}
		}
	}
}

// ---- Barve AutoCAD (ACI)

func aci(n int) uint32 {
	switch n {
	case 1:
		return 0xFF0000
	case 2:
		return 0xFFFF00
	case 3:
		return 0x00FF00
	case 4:
		return 0x00FFFF
	case 5:
		return 0x0000FF
	case 6:
		return 0xFF00FF
	case 8:
		return 0x808080
	case 9:
		return 0xC0C0C0
	case 250, 251, 252, 253, 254, 255:
		g := [6]uint32{0x33, 0x50, 0x69, 0x82, 0xBE, 0xFF}[n-250]
		return g<<16 | g<<8 | g
	}
	if n < 10 || n > 255 {
		return autoColor
	}
	h := float64(n/10-1) * 15 / 60
	v := [5]float64{1, 0.74, 0.505, 0.408, 0.31}[n%10/2]
	s := 1.0
	if n%2 == 1 {
		s = 0.5
	}
	x := math.Abs(math.Mod(h, 2) - 1)
	var r, g, b float64
	switch int(h) {
	case 0:
		r, g, b = 0, x, 1
	case 1:
		r, g, b = x, 0, 1
	case 2:
		r, g, b = 1, 0, x
	case 3:
		r, g, b = 1, x, 0
	case 4:
		r, g, b = x, 1, 0
	default:
		r, g, b = 0, 1, x
	}
	q := func(c float64) uint32 { return uint32(255 * v * (1 - s*c)) }
	return q(r)<<16 | q(g)<<8 | q(b)
}
