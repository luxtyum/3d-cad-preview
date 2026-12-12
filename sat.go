// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Branje ACIS (.sat besedilno, .sab binarno). Topologija in ploskve se prepišejo v STEP,
// ki ga nato prebere jedro Open CASCADE. Podprte so ravnina, valj, stožec, krogla, torus
// in zlepki, ki imajo v datoteki zapisan približek NURBS. Česar ni mogoče prepisati, se
// prešteje in pove uporabniku, ne zamolči.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type satRec struct {
	name string
	t    []string
}

type satFile struct {
	recs    []satRec
	scale   float64
	subs    [][]string // tabela podtipov { ... } za sklice "ref n"
	skipped int
	faces   int
	old     bool
}

func readSATTokens(data []byte) (*satFile, error) {
	f := &satFile{scale: 1}
	if bytes.HasPrefix(data, []byte("ACIS BinaryFile")) || bytes.HasPrefix(data, []byte("ASM BinaryFile")) {
		return f, f.binary(data)
	}
	// Glava: tri vrstice (pred različico 2 samo ena).
	lines, want := 0, 3
	pos := 0
	version := 0
	for lines < want {
		i := bytes.IndexByte(data[pos:], '\n')
		if i < 0 {
			return nil, errors.New("to ni veljavna datoteka SAT")
		}
		l := strings.Fields(string(data[pos : pos+i]))
		pos += i + 1
		if len(l) == 0 {
			continue
		}
		if lines == 0 {
			version = atoi(l[0])
			if version < 200 {
				want, f.old = 1, true
			}
		}
		if lines == 2 {
			if s := atof(l[0]); s > 0 {
				f.scale = s
			}
		}
		lines++
	}
	if version < 100 {
		return nil, errors.New("to ni veljavna datoteka SAT")
	}
	d := data[pos:]
	// Novejši SolidWorks (ACIS 33) doda za glavo še vrstico "T @77 <oznaka>" brez znaka #.
	if t := bytes.TrimLeft(d, " \t\r\n"); bytes.HasPrefix(t, []byte("T @")) {
		if i := bytes.IndexByte(t, '\n'); i >= 0 {
			d = t[i+1:]
		}
	}
	var cur []string
	flush := func() bool {
		if len(cur) == 0 {
			return true
		}
		// Zapis ima lahko spredaj svojo zaporedno številko "-12".
		idx := len(f.recs)
		if c := cur[0]; len(c) > 1 && c[0] == '-' && len(cur) > 1 {
			if n, err := strconv.Atoi(c[1:]); err == nil {
				idx = n
				cur = cur[1:]
			}
		}
		if strings.HasPrefix(cur[0], "End-of-ACIS") || strings.HasPrefix(cur[0], "End-of-ASM") || strings.HasPrefix(cur[0], "Begin-of-ACIS-History") {
			return false
		}
		if idx > len(f.recs)+1000000 {
			return false
		}
		for len(f.recs) <= idx {
			f.recs = append(f.recs, satRec{})
		}
		f.recs[idx] = satRec{cur[0], cur[1:]}
		cur = nil
		return true
	}
	for i := 0; i < len(d); {
		for i < len(d) && d[i] <= ' ' {
			i++
		}
		j := i
		for j < len(d) && d[j] > ' ' {
			j++
		}
		if i == j {
			break
		}
		w := string(d[i:j])
		i = j
		if w == "#" {
			if !flush() {
				break
			}
			continue
		}
		if strings.HasPrefix(w, "End-of-A") {
			break
		}
		if len(w) > 1 && w[0] == '@' { // niz z dolžino
			if n, err := strconv.Atoi(w[1:]); err == nil && n >= 0 && i+1+n <= len(d) {
				cur = append(cur, "\""+string(d[i+1:i+1+n]))
				i += 1 + n
				continue
			}
		}
		cur = append(cur, w)
	}
	flush()
	return f, f.index()
}

// Vsi podtipi { ime ... } po vrsti; "ref n" kaže v to tabelo.
func (f *satFile) index() error {
	for _, r := range f.recs {
		for i, w := range r.t {
			if w == "{" && i+1 < len(r.t) && r.t[i+1] != "ref" {
				depth := 0
				for j := i; j < len(r.t); j++ {
					if r.t[j] == "{" {
						depth++
					} else if r.t[j] == "}" {
						if depth--; depth == 0 {
							f.subs = append(f.subs, r.t[i+1:j])
							break
						}
					}
				}
			}
		}
	}
	if len(f.recs) == 0 {
		return errors.New("datoteka ACIS je prazna")
	}
	return nil
}

func (f *satFile) binary(data []byte) error {
	wide := 4
	p := 15
	if bytes.HasPrefix(data, []byte("ASM BinaryFile")) {
		p = 15
		if data[14] == '8' {
			wide = 8
		}
	} else if len(data) > 15 && data[15] == '8' {
		p, wide = 16, 8
	}
	le := binary.LittleEndian
	p += 4 * wide // različica, število zapisov, teles, zastavice
	num := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	head := 0 // vrednosti glave pred prvim zapisom: 3 nizi in 3 števila
	var cur []string
	var name string
	named := false
	for p < len(data) {
		t := data[p]
		p++
		need := map[byte]int{2: 1, 3: 2, 4: wide, 5: 4, 6: 8, 7: 1, 8: 2, 9: 4, 12: wide, 13: 1, 14: 1, 18: 4, 19: 24, 20: 24, 21: wide, 22: 16, 23: 8}[t]
		if p+need > len(data) {
			break
		}
		b := data[p : p+need]
		p += need
		str := func(n int) string {
			if n < 0 || p+n > len(data) {
				n = len(data) - p
			}
			s := string(data[p : p+n])
			p += n
			return s
		}
		integer := func() int64 {
			if wide == 8 {
				return int64(le.Uint64(b))
			}
			return int64(int32(le.Uint32(b)))
		}
		w := ""
		switch t {
		case 2:
			w = strconv.Itoa(int(int8(b[0])))
		case 3:
			w = strconv.Itoa(int(int16(le.Uint16(b))))
		case 4, 21:
			w = strconv.FormatInt(integer(), 10)
		case 23:
			w = strconv.FormatInt(int64(le.Uint64(b)), 10)
		case 5:
			w = num(float64(math.Float32frombits(le.Uint32(b))))
		case 6:
			w = num(math.Float64frombits(le.Uint64(b)))
			if head == 3 && !named {
				if s := atof(w); s > 0 {
					f.scale = s
				}
			}
		case 7:
			w = "\"" + str(int(b[0]))
		case 8:
			w = "\"" + str(int(le.Uint16(b)))
		case 9, 18:
			w = "\"" + str(int(le.Uint32(b)))
		case 10:
			w = "#T"
		case 11:
			w = "#F"
		case 12:
			w = "$" + strconv.FormatInt(integer(), 10)
		case 13, 14:
			s := str(int(b[0]))
			if len(cur) == 0 && !hasBrace(cur) {
				name += s
				named = true
				if t == 14 {
					name += "-"
				}
				continue
			}
			w = s
		case 15:
			w = "{"
		case 16:
			w = "}"
		case 17:
			if strings.HasPrefix(name, "End-of-A") || strings.HasPrefix(name, "Begin-of-A") {
				p = len(data)
				break
			}
			f.recs = append(f.recs, satRec{name, cur})
			name, cur = "", nil
			continue
		case 19, 20:
			for k := 0; k < 3; k++ {
				cur = append(cur, num(math.Float64frombits(le.Uint64(b[8*k:]))))
			}
			continue
		case 22:
			cur = append(cur, num(math.Float64frombits(le.Uint64(b))), num(math.Float64frombits(le.Uint64(b[8:]))))
			continue
		default:
			return fmt.Errorf("neznana oznaka %d v datoteki SAB", t)
		}
		if !named {
			head++
			continue
		}
		if w != "" {
			cur = append(cur, w)
		}
	}
	return f.index()
}

func hasBrace(t []string) bool {
	for _, w := range t {
		if w == "{" {
			return true
		}
	}
	return false
}

// ---- Dostop do zapisov

func (f *satFile) rec(ref string) *satRec {
	if len(ref) < 2 || ref[0] != '$' {
		return nil
	}
	n, err := strconv.Atoi(ref[1:])
	if err != nil || n < 0 || n >= len(f.recs) || f.recs[n].name == "" {
		return nil
	}
	return &f.recs[n]
}

func (r *satRec) base() string {
	if i := strings.LastIndexByte(r.name, '-'); i >= 0 {
		return r.name[i+1:]
	}
	return r.name
}

// Sklici zapisa na entitete dane vrste (zadnji del imena).
func (f *satFile) refs(r *satRec, kind string) []string {
	var out []string
	for _, w := range r.t {
		if q := f.rec(w); q != nil && q.base() == kind {
			out = append(out, w)
		}
	}
	return out
}

func isRev(w string) (rev, ok bool) {
	switch w {
	case "reversed", "#T":
		return true, true
	case "forward", "#F":
		return false, true
	}
	return false, false
}

func (r *satRec) sense() bool {
	for _, w := range r.t {
		if v, ok := isRev(w); ok {
			return v
		}
	}
	for _, w := range r.t { // ACIS pred različico 2: 0 ali 1
		if w == "0" || w == "1" {
			return w == "1"
		}
	}
	return false
}

// Geometrijski podatki za uvodnimi sklici.
func (r *satRec) geom() []string {
	last := -1
	for i := 0; i < len(r.t) && i < 6; i++ {
		if r.t[i][0] == '$' {
			last = i
		}
	}
	return r.t[last+1:]
}

func nums(t []string, n int) ([]float64, bool) {
	out := make([]float64, n)
	if len(t) < n {
		return nil, false
	}
	for i := range out {
		v, err := strconv.ParseFloat(t[i], 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
		out[i] = v
	}
	return out, true
}

// ---- Pisanje STEP

type stepOut struct {
	b   bytes.Buffer
	n   int
	f   *satFile
	m   Mat     // preoblikovanje telesa (vključno z merilom v mm)
	k   float64 // merilo dolžin
	v   map[string]int
	vp  map[string]P3
	e   map[string]int
	old bool // ACIS pred različico 2 piše logične vrednosti kot 0 in 1
}

func (s *stepOut) add(format string, a ...any) int {
	s.n++
	fmt.Fprintf(&s.b, "#%d=", s.n)
	fmt.Fprintf(&s.b, format, a...)
	s.b.WriteString(";\n")
	return s.n
}

func sf(v float64) string {
	t := strconv.FormatFloat(v, 'E', 15, 64)
	if !strings.Contains(t, ".") {
		t = strings.Replace(t, "E", ".E", 1)
	}
	return t
}

func (s *stepOut) pointRaw(p P3) int {
	return s.add("CARTESIAN_POINT('',(%s,%s,%s))", sf(p.X), sf(p.Y), sf(p.Z))
}
func (s *stepOut) point(p P3) int { return s.pointRaw(s.m.pt(p)) }
func (s *stepOut) dirRaw(p P3) int {
	p = norm(p)
	return s.add("DIRECTION('',(%s,%s,%s))", sf(p.X), sf(p.Y), sf(p.Z))
}
func (s *stepOut) dir(p P3) int { return s.dirRaw(s.m.vec(p)) }

func (s *stepOut) axis(o, z, x P3) int {
	z = norm(s.m.vec(z))
	x = s.m.vec(x)
	x = sub(x, scale(z, dot(x, z)))
	if dot(x, x) < 1e-20 {
		a := P3{1, 0, 0}
		if math.Abs(z.X) > 0.9 {
			a = P3{0, 1, 0}
		}
		x = cross(z, a)
	}
	return s.add("AXIS2_PLACEMENT_3D('',#%d,#%d,#%d)", s.point(o), s.dirRaw(z), s.dirRaw(x))
}

func ids(l []int) string {
	var b strings.Builder
	for i, n := range l {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "#%d", n)
	}
	return b.String()
}
func tf(b bool) string {
	if b {
		return ".T."
	}
	return ".F."
}

type bspline struct {
	degU, degV int
	ku, kv     []float64
	mu, mv     []int
	nu, nv     int
	cp         []P3
	w          []float64
}

func knots(t []string, n, deg int) (k []float64, m []int, np int, ok bool) {
	if n < 2 || n > 100000 || len(t) < 2*n {
		return
	}
	for i := 0; i < n; i++ {
		v, good := nums(t[2*i:], 2)
		if !good || v[1] < 1 || v[1] > float64(deg+1) {
			return
		}
		k = append(k, v[0])
		m = append(m, int(v[1]))
	}
	// ACIS zapiše skrajna vozla z večkratnostjo "stopnja"; STEP zahteva eno več.
	m[0], m[n-1] = deg+1, deg+1
	for _, x := range m {
		np += x
	}
	return k, m, np - deg - 1, true
}

func parseCurveBS(t []string) *bspline {
	if len(t) < 4 || (t[0] != "nubs" && t[0] != "nurbs") {
		return nil
	}
	d, n := atoi(t[1]), atoi(t[3])
	if d < 1 || d > 25 {
		return nil
	}
	k, m, np, ok := knots(t[4:], n, d)
	if !ok || np < 2 {
		return nil
	}
	b := &bspline{degU: d, ku: k, mu: m, nu: np}
	return b.poles(t[4+2*n:], np, t[0] == "nurbs")
}

func (b *bspline) poles(t []string, n int, rat bool) *bspline {
	c := 3
	if rat {
		c = 4
	}
	v, ok := nums(t, n*c)
	if !ok {
		return nil
	}
	for i := 0; i < n; i++ {
		b.cp = append(b.cp, P3{v[c*i], v[c*i+1], v[c*i+2]})
		if rat {
			b.w = append(b.w, v[c*i+3])
		}
	}
	return b
}

func parseSurfBS(t []string) *bspline {
	if len(t) < 9 || (t[0] != "nubs" && t[0] != "nurbs") {
		return nil
	}
	du, dv := atoi(t[1]), atoi(t[2])
	if du < 1 || du > 25 || dv < 1 || dv > 25 {
		return nil
	}
	rat := t[0] == "nurbs"
	i := 7
	if rat {
		i = 8
	}
	if len(t) < i+2 {
		return nil
	}
	a, c := atoi(t[i]), atoi(t[i+1])
	ku, mu, nu, ok := knots(t[i+2:], a, du)
	if !ok {
		return nil
	}
	kv, mv, nv, ok := knots(t[min(len(t), i+2+2*a):], c, dv)
	if !ok || nu < 2 || nv < 2 || nu*nv > 4000000 {
		return nil
	}
	b := &bspline{degU: du, degV: dv, ku: ku, mu: mu, kv: kv, mv: mv, nu: nu, nv: nv}
	return b.poles(t[i+2+2*a+2*c:], nu*nv, rat)
}

func ints(m []int) string {
	s := make([]string, len(m))
	for i, v := range m {
		s[i] = strconv.Itoa(v)
	}
	return strings.Join(s, ",")
}
func floats(m []float64) string {
	s := make([]string, len(m))
	for i, v := range m {
		s[i] = sf(v)
	}
	return strings.Join(s, ",")
}

func (s *stepOut) bsCurve(b *bspline) int {
	pts := make([]int, len(b.cp))
	for i, p := range b.cp {
		pts[i] = s.point(p)
	}
	if b.w == nil {
		return s.add("B_SPLINE_CURVE_WITH_KNOTS('',%d,(%s),.UNSPECIFIED.,.F.,.F.,(%s),(%s),.UNSPECIFIED.)", b.degU, ids(pts), ints(b.mu), floats(b.ku))
	}
	return s.add("(BOUNDED_CURVE() B_SPLINE_CURVE(%d,(%s),.UNSPECIFIED.,.F.,.F.) B_SPLINE_CURVE_WITH_KNOTS((%s),(%s),.UNSPECIFIED.) CURVE() GEOMETRIC_REPRESENTATION_ITEM() RATIONAL_B_SPLINE_CURVE((%s)) REPRESENTATION_ITEM(''))",
		b.degU, ids(pts), ints(b.mu), floats(b.ku), floats(b.w))
}

func (s *stepOut) bsSurface(b *bspline) int {
	var rows, wr []string
	for u := 0; u < b.nu; u++ {
		r := make([]int, b.nv)
		w := make([]float64, b.nv)
		for v := 0; v < b.nv; v++ {
			r[v] = s.point(b.cp[v*b.nu+u])
			if b.w != nil {
				w[v] = b.w[v*b.nu+u]
			}
		}
		rows = append(rows, "("+ids(r)+")")
		wr = append(wr, "("+floats(w)+")")
	}
	cp := strings.Join(rows, ",")
	if b.w == nil {
		return s.add("B_SPLINE_SURFACE_WITH_KNOTS('',%d,%d,(%s),.UNSPECIFIED.,.F.,.F.,.F.,(%s),(%s),(%s),(%s),.UNSPECIFIED.)",
			b.degU, b.degV, cp, ints(b.mu), ints(b.mv), floats(b.ku), floats(b.kv))
	}
	return s.add("(BOUNDED_SURFACE() B_SPLINE_SURFACE(%d,%d,(%s),.UNSPECIFIED.,.F.,.F.,.F.) B_SPLINE_SURFACE_WITH_KNOTS((%s),(%s),(%s),(%s),.UNSPECIFIED.) GEOMETRIC_REPRESENTATION_ITEM() RATIONAL_B_SPLINE_SURFACE((%s)) REPRESENTATION_ITEM('') SURFACE())",
		b.degU, b.degV, cp, ints(b.mu), ints(b.mv), floats(b.ku), floats(b.kv), strings.Join(wr, ","))
}

// Telo podtipa { ... }; sklice "ref n" razreši prek tabele.
func (f *satFile) subtype(t []string) []string {
	for i, w := range t {
		if w != "{" {
			continue
		}
		depth := 0
		for j := i; j < len(t); j++ {
			if t[j] == "{" {
				depth++
			} else if t[j] == "}" {
				if depth--; depth == 0 {
					b := t[i+1 : j]
					if len(b) >= 2 && b[0] == "ref" {
						if n := atoi(b[1]); n >= 0 && n < len(f.subs) {
							return f.subs[n]
						}
						return nil
					}
					return b
				}
			}
		}
	}
	return nil
}

func (f *satFile) splineCurve(t []string) *bspline {
	b := f.subtype(t)
	for i := 1; i < len(b) && i < 6; i++ {
		if c := parseCurveBS(b[i:]); c != nil {
			return c
		}
	}
	return nil
}

func (f *satFile) splineSurface(t []string) *bspline {
	b := f.subtype(t)
	depth := 0
	var best *bspline
	for i, w := range b {
		switch w {
		case "{":
			depth++
		case "}":
			depth--
		case "nubs", "nurbs":
			if depth == 0 {
				if c := parseSurfBS(b[i:]); c != nil {
					best = c
				}
			}
		}
	}
	return best
}

// Krivulja roba. rev pove, da krivulja v STEP teče nasprotno od krivulje v ACIS.
func (s *stepOut) curve(r *satRec) (id int, rev, ok bool) {
	g := r.geom()
	switch {
	case strings.HasPrefix(r.name, "straight"):
		if v, k := nums(g, 6); k {
			d := P3{v[3], v[4], v[5]}
			return s.add("LINE('',#%d,#%d)", s.point(P3{v[0], v[1], v[2]}), s.add("VECTOR('',#%d,1.)", s.dir(d))), false, true
		}
	case strings.HasPrefix(r.name, "ellipse"):
		if v, k := nums(g, 10); k {
			c, n, mj := P3{v[0], v[1], v[2]}, P3{v[3], v[4], v[5]}, P3{v[6], v[7], v[8]}
			rmaj := math.Sqrt(dot(mj, mj))
			ratio := math.Abs(v[9])
			if rmaj == 0 || ratio == 0 {
				return 0, false, false
			}
			if v[9] < 0 {
				n = scale(n, -1)
			}
			a := s.axis(c, n, mj)
			if math.Abs(ratio-1) < 1e-9 {
				return s.add("CIRCLE('',#%d,%s)", a, sf(rmaj*s.k)), false, true
			}
			return s.add("ELLIPSE('',#%d,%s,%s)", a, sf(rmaj*s.k), sf(rmaj*ratio*s.k)), false, true
		}
	case strings.Contains(r.name, "intcurve"):
		if b := s.f.splineCurve(g); b != nil {
			rv := (&satRec{t: g[:1]}).sense()
			return s.bsCurve(b), rv, true
		}
	}
	return 0, false, false
}

func first(t []string) string {
	if len(t) > 0 {
		return t[0]
	}
	return ""
}

// Ploskev. flip pove, da je normala v STEP nasprotna normali v ACIS.
func (s *stepOut) surface(r *satRec) (id int, flip, ok bool) {
	g := r.geom()
	switch {
	case strings.HasPrefix(r.name, "plane"):
		if v, k := nums(g, 6); k {
			return s.add("PLANE('',#%d)", s.axis(P3{v[0], v[1], v[2]}, P3{v[3], v[4], v[5]}, P3{})), false, true
		}
	case strings.HasPrefix(r.name, "sphere"):
		if v, k := nums(g, 10); k {
			return s.add("SPHERICAL_SURFACE('',#%d,%s)", s.axis(P3{v[0], v[1], v[2]}, P3{v[7], v[8], v[9]}, P3{v[4], v[5], v[6]}), sf(math.Abs(v[3])*s.k)), v[3] < 0, true
		}
	case strings.HasPrefix(r.name, "torus"):
		if v, k := nums(g, 11); k {
			ma, mi := math.Abs(v[6]), math.Abs(v[7])
			a := s.axis(P3{v[0], v[1], v[2]}, P3{v[3], v[4], v[5]}, P3{v[8], v[9], v[10]})
			if mi > ma || v[6] < 0 {
				return s.add("DEGENERATE_TOROIDAL_SURFACE('',#%d,%s,%s,%s)", a, sf(ma*s.k), sf(mi*s.k), tf(v[6] > 0)), v[7] < 0, true
			}
			return s.add("TOROIDAL_SURFACE('',#%d,%s,%s)", a, sf(ma*s.k), sf(mi*s.k)), v[7] < 0, true
		}
	case strings.HasPrefix(r.name, "cone"):
		v, k := nums(g, 10)
		if !k {
			break
		}
		// Za razmerjem sta meji območja (različno zapisani po različicah), nato sinus in
		// kosinus; prepozna se po tem, da je vsota kvadratov 1.
		var sc []float64
		k2 := false
		for i := 10; i < len(g) && !k2; i++ {
			sc, k2 = nums(g[i:], 2)
			k2 = k2 && math.Abs(sc[0]*sc[0]+sc[1]*sc[1]-1) < 1e-6
		}
		if !k2 {
			break
		}
		c, z, mj := P3{v[0], v[1], v[2]}, P3{v[3], v[4], v[5]}, P3{v[6], v[7], v[8]}
		rr := math.Sqrt(dot(mj, mj))
		sin, cos := sc[0], sc[1]
		if math.Abs(math.Abs(v[9])-1) > 1e-9 {
			if math.Abs(sin) > 1e-9 || rr == 0 {
				break // eliptični stožec ni podprt
			}
			el := s.add("ELLIPSE('',#%d,%s,%s)", s.axis(c, z, mj), sf(rr*s.k), sf(rr*math.Abs(v[9])*s.k))
			return s.add("SURFACE_OF_LINEAR_EXTRUSION('',#%d,#%d)", el, s.add("VECTOR('',#%d,1.)", s.dir(z))), cos < 0, true
		}
		if math.Abs(sin) < 1e-9 {
			return s.add("CYLINDRICAL_SURFACE('',#%d,%s)", s.axis(c, z, mj), sf(rr*s.k)), cos < 0, true
		}
		if cos == 0 {
			break
		}
		t := sin / cos
		if t < 0 {
			z, t = scale(z, -1), -t
		}
		return s.add("CONICAL_SURFACE('',#%d,%s,%s)", s.axis(c, z, mj), sf(rr*s.k), sf(math.Atan(t))), cos < 0, true
	case strings.HasPrefix(r.name, "spline"):
		if b := s.f.splineSurface(g); b != nil {
			rv := (&satRec{t: g[:1]}).sense()
			return s.bsSurface(b), rv, true
		}
	}
	return 0, false, false
}

func (s *stepOut) vertex(ref string) (int, P3, bool) {
	if id, ok := s.v[ref]; ok {
		return id, s.vp[ref], id > 0
	}
	s.v[ref] = 0
	r := s.f.rec(ref)
	if r == nil {
		return 0, P3{}, false
	}
	for _, p := range s.f.refs(r, "point") {
		if v, ok := nums(s.f.rec(p).geom(), 3); ok {
			q := s.m.pt(P3{v[0], v[1], v[2]})
			id := s.add("VERTEX_POINT('',#%d)", s.pointRaw(q))
			s.v[ref], s.vp[ref] = id, q
			return id, q, true
		}
	}
	return 0, P3{}, false
}

// Rob; 0 pomeni izrojen rob (npr. vrh stožca), ki se izpusti.
func (s *stepOut) edge(ref string) (int, bool) {
	if id, ok := s.e[ref]; ok {
		return id, id >= 0
	}
	s.e[ref] = -1
	r := s.f.rec(ref)
	vs := s.f.refs(r, "vertex")
	if len(vs) == 0 {
		return 0, false
	}
	a, pa, ok1 := s.vertex(vs[0])
	b, pb, ok2 := s.vertex(vs[len(vs)-1])
	if !ok1 || !ok2 {
		return 0, false
	}
	rev := r.sense()
	cv := s.f.refs(r, "curve")
	if len(cv) == 0 {
		if a == b {
			s.e[ref] = 0
			return 0, true
		}
		return s.lineEdge(ref, a, b, pa, pb), true
	}
	c, flip, ok := s.curve(s.f.rec(cv[0]))
	if !ok {
		if a == b {
			return 0, false
		}
		return s.lineEdge(ref, a, b, pa, pb), true
	}
	s.e[ref] = s.add("EDGE_CURVE('',#%d,#%d,#%d,%s)", a, b, c, tf(rev == flip))
	return s.e[ref], true
}

func (s *stepOut) lineEdge(ref string, a, b int, pa, pb P3) int {
	l := s.add("LINE('',#%d,#%d)", s.pointRaw(pa), s.add("VECTOR('',#%d,1.)", s.dirRaw(sub(pb, pa))))
	s.e[ref] = s.add("EDGE_CURVE('',#%d,#%d,#%d,.T.)", a, b, l)
	return s.e[ref]
}

func (s *stepOut) face(r *satRec) (int, bool) {
	sr := s.f.refs(r, "surface")
	if len(sr) == 0 {
		return 0, false
	}
	surf := s.f.rec(sr[0])
	sid, flip, ok := s.surface(surf)
	if !ok {
		return 0, false
	}
	var bounds []int
	seen := map[string]bool{}
	lp := first(s.f.refs(r, "loop"))
	for lp != "" && !seen[lp] {
		seen[lp] = true
		l := s.f.rec(lp)
		var ring []int
		var apex string
		start := first(s.f.refs(l, "coedge"))
		used := map[string]bool{}
		for c := start; c != "" && !used[c]; {
			used[c] = true
			cr := s.f.rec(c)
			e := first(s.f.refs(cr, "edge"))
			if e == "" {
				return 0, false
			}
			id, ok := s.edge(e)
			if !ok {
				return 0, false
			}
			if id > 0 {
				ring = append(ring, s.add("ORIENTED_EDGE('',*,*,#%d,%s)", id, tf(!cr.sense())))
			} else {
				apex = first(s.f.refs(s.f.rec(e), "vertex"))
			}
			c = first(s.f.refs(cr, "coedge"))
		}
		if len(ring) > 0 {
			bounds = append(bounds, s.add("FACE_BOUND('',#%d,.T.)", s.add("EDGE_LOOP('',(%s))", ids(ring))))
		} else if v, _, ok := s.vertex(apex); ok {
			bounds = append(bounds, s.add("FACE_BOUND('',#%d,.T.)", s.add("VERTEX_LOOP('',#%d)", v)))
		}
		next := ""
		for _, n := range s.f.refs(l, "loop") {
			next = n
			break
		}
		lp = next
	}
	if len(bounds) == 0 { // cela krogla ali torus brez robov
		g, ok := nums(surf.geom(), 11)
		if !ok {
			g, ok = nums(surf.geom(), 10)
		}
		if !ok || !(strings.HasPrefix(surf.name, "sphere") || strings.HasPrefix(surf.name, "torus")) {
			return 0, false
		}
		p := P3{g[0], g[1], g[2]}
		if strings.HasPrefix(surf.name, "sphere") {
			p = add(p, scale(norm(P3{g[7], g[8], g[9]}), math.Abs(g[3])))
		} else {
			p = add(p, scale(norm(P3{g[8], g[9], g[10]}), math.Abs(g[6])+math.Abs(g[7])))
		}
		v := s.add("VERTEX_POINT('',#%d)", s.point(p))
		bounds = append(bounds, s.add("FACE_BOUND('',#%d,.T.)", s.add("VERTEX_LOOP('',#%d)", v)))
	}
	return s.add("ADVANCED_FACE('',(%s),#%d,%s)", ids(bounds), sid, tf(r.sense() == flip)), true
}

func satToSTEP(data []byte) ([]byte, *satFile, error) {
	f, err := readSATTokens(data)
	if err != nil {
		return nil, nil, err
	}
	s, ps, cx := newStep("ACIS")
	s.f, s.old = f, f.old
	var shells []int
	seen := map[string]bool{}
	walkFaces := func(ref string) []int {
		var out []int
		for ref != "" && !seen[ref] {
			seen[ref] = true
			r := f.rec(ref)
			f.faces++
			if id, ok := s.face(r); ok {
				out = append(out, id)
			} else {
				f.skipped++
			}
			ref = first(f.refs(r, "face"))
		}
		return out
	}
	var walkShell func(ref string)
	walkShell = func(ref string) {
		for ref != "" && !seen[ref] {
			seen[ref] = true
			r := f.rec(ref)
			if fc := walkFaces(first(f.refs(r, "face"))); len(fc) > 0 {
				shells = append(shells, s.add("OPEN_SHELL('',(%s))", ids(fc)))
			}
			for _, sb := range f.refs(r, "subshell") {
				walkShell(sb)
			}
			ref = first(f.refs(r, "shell"))
		}
	}
	for i := range f.recs {
		r := &f.recs[i]
		if r.name != "body" {
			continue
		}
		s.m, s.k = ident, 1
		if tr := f.rec(first(f.refs(r, "transform"))); tr != nil {
			g := tr.geom()
			e := 0 // 13 števil tik pred besedami "rotate", "reflect" ...
			for e < len(g) {
				if _, ok := nums(g[e:], 1); !ok {
					break
				}
				e++
			}
			if s.old && e >= 16 {
				e = 13
			}
			if v, ok := nums(g[max(0, e-13):], 13); ok {
				s.k = v[12]
				s.m = Mat{scale(P3{v[0], v[1], v[2]}, s.k), scale(P3{v[3], v[4], v[5]}, s.k), scale(P3{v[6], v[7], v[8]}, s.k), P3{v[9], v[10], v[11]}}
			}
		}
		s.k = math.Abs(s.k * f.scale)
		s.m = Mat{scale(s.m.X, f.scale), scale(s.m.Y, f.scale), scale(s.m.Z, f.scale), scale(s.m.O, f.scale)}
		s.v, s.vp, s.e = map[string]int{}, map[string]P3{}, map[string]int{}
		for lump := first(f.refs(r, "lump")); lump != "" && !seen[lump]; {
			seen[lump] = true
			l := f.rec(lump)
			walkShell(first(f.refs(l, "shell")))
			lump = first(f.refs(l, "lump"))
		}
	}
	if len(shells) == 0 {
		return nil, f, errors.New("v datoteki ACIS ni podprtih ploskev")
	}
	s.finish(shells, ps, cx)
	return s.b.Bytes(), f, nil
}

// Uvodni in končni zapisi STEP, skupni za ACIS in Parasolid.
func newStep(name string) (*stepOut, int, int) {
	var ps, cx int
	s := &stepOut{}
	s.b.WriteString("ISO-10303-21;\nHEADER;\nFILE_DESCRIPTION((''),'2;1');\nFILE_NAME('','',(''),(''),'','','');\nFILE_SCHEMA(('AUTOMOTIVE_DESIGN { 1 0 10303 214 1 1 1 1 }'));\nENDSEC;\nDATA;\n")
	ac := s.add("APPLICATION_CONTEXT('automotive design')")
	s.add("APPLICATION_PROTOCOL_DEFINITION('','automotive_design',2000,#%d)", ac)
	pc := s.add("PRODUCT_CONTEXT('',#%d,'mechanical')", ac)
	pr := s.add("PRODUCT('%s','%s','',(#%d))", name, name, pc)
	pf := s.add("PRODUCT_DEFINITION_FORMATION('','',#%d)", pr)
	pdc := s.add("PRODUCT_DEFINITION_CONTEXT('part definition',#%d,'design')", ac)
	pd := s.add("PRODUCT_DEFINITION('design','',#%d,#%d)", pf, pdc)
	ps = s.add("PRODUCT_DEFINITION_SHAPE('','',#%d)", pd)
	lu := s.add("(LENGTH_UNIT() NAMED_UNIT(*) SI_UNIT(.MILLI.,.METRE.))")
	au := s.add("(NAMED_UNIT(*) PLANE_ANGLE_UNIT() SI_UNIT($,.RADIAN.))")
	su := s.add("(NAMED_UNIT(*) SI_UNIT($,.STERADIAN.) SOLID_ANGLE_UNIT())")
	un := s.add("UNCERTAINTY_MEASURE_WITH_UNIT(LENGTH_MEASURE(1.E-05),#%d,'distance_accuracy_value','')", lu)
	cx = s.add("(GEOMETRIC_REPRESENTATION_CONTEXT(3) GLOBAL_UNCERTAINTY_ASSIGNED_CONTEXT((#%d)) GLOBAL_UNIT_ASSIGNED_CONTEXT((#%d,#%d,#%d)) REPRESENTATION_CONTEXT('',''))", un, lu, au, su)
	return s, ps, cx
}

func (s *stepOut) finish(shells []int, ps, cx int) {
	sm := s.add("SHELL_BASED_SURFACE_MODEL('',(%s))", ids(shells))
	o := s.add("AXIS2_PLACEMENT_3D('',#%d,#%d,#%d)", s.pointRaw(P3{}), s.dirRaw(P3{0, 0, 1}), s.dirRaw(P3{1, 0, 0}))
	rep := s.add("MANIFOLD_SURFACE_SHAPE_REPRESENTATION('',(#%d,#%d),#%d)", o, sm, cx)
	s.add("SHAPE_DEFINITION_REPRESENTATION(#%d,#%d)", ps, rep)
	s.b.WriteString("ENDSEC;\nEND-ISO-10303-21;\n")
}
