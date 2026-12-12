// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Starejše datoteke Pro/ENGINEER (do približno 2001) zapisujejo geometrijo kot besedilo:
// glava "@ime številka vrsta" določi polje, vrstica "raven polje vrednost" ga napolni.
// V delu #VisibGeom so ploskve (ravnina, valj, stožec, torus, zlepek) z obrisi in robovi,
// ki so podani kot lomljenke v parametrih obeh sosednjih ploskev. Iz tega nastane mreža:
// ploskev se razdeli na mrežo v parametrih, obdržijo se trikotniki znotraj obrisov.
// Pro/ENGINEER do Release 20 (~1998) je ves model stisnil s programom compress (LZW,
// glava 1f 9d 90); po razpakiranju je enak zapis, ploskve so pod @Solid → @geometry.
// Pro/ENGINEER 2000i–2001 stisne posamezne dele z drugačnim, nejavnim zapisom (glava
// 1f 9d 10), novejše datoteke Creo pa so zaprte – zanje ostane samo shranjena slika.
// Vir: vzorci NIST Engineering Design Model Repository (javna last), mapa models/PTC.

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
)

type proNode struct {
	name string
	val  string
	rows [][]string
	kids []*proNode
	cont bool // zadnja vrstica števil se nadaljuje
}

func (n *proNode) get(name string) *proNode {
	if n == nil {
		return nil
	}
	for _, k := range n.kids {
		if k.name == name {
			return k
		}
	}
	return nil
}

func (n *proNode) prefixed(p string) *proNode {
	if n == nil {
		return nil
	}
	for _, k := range n.kids {
		if strings.HasPrefix(k.name, p) {
			return k
		}
	}
	return nil
}

func (n *proNode) int() int {
	if n == nil {
		return -1
	}
	v, err := strconv.Atoi(n.val)
	if err != nil {
		return -1
	}
	return v
}

// Števila so zapisana kot šestnajstiški IEEE 754, desne ničle izpuščene.
func proHex(s string) float64 {
	s = strings.TrimSpace(s)
	neg := false
	if strings.HasPrefix(s, "-") {
		neg, s = true, s[1:]
	}
	pad := "0"
	if len(s) > 1 && s[len(s)-1] == 'R' { // "3FF3R" = 3FF3333…: zadnja števka se ponavlja
		s = s[:len(s)-1]
		pad = s[len(s)-1:]
	}
	if s == "" || len(s) > 16 {
		return 0
	}
	s += strings.Repeat(pad, 16-len(s))
	u, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return 0
	}
	f := math.Float64frombits(u)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if neg {
		f = -f
	}
	return f
}

func (n *proNode) floats() []float64 {
	if n == nil {
		return nil
	}
	var out []float64
	if len(n.rows) == 0 && n.val != "" && !strings.HasPrefix(n.val, "[") {
		return []float64{proHex(n.val)}
	}
	for _, r := range n.rows {
		for _, w := range r {
			out = append(out, proHex(w))
		}
	}
	return out
}

func (n *proNode) ints() []int {
	if n == nil {
		return nil
	}
	var out []int
	for _, r := range n.rows {
		for _, w := range r {
			v, _ := strconv.Atoi(strings.TrimSpace(w))
			out = append(out, v)
		}
	}
	return out
}

// Besedilni del #VisibGeom (Pro/ENGINEER ~1998–2001) ali ves model, stisnjen s compress
// (do Release 20).
func isProE(d []byte) bool {
	if !bytes.HasPrefix(d, []byte("#UGC:")) {
		return false
	}
	if i := bytes.Index(d, []byte("\n#VisibGeom\n")); i >= 0 {
		return !bytes.HasPrefix(d[i+12:], []byte{0x1f, 0x9d})
	}
	return proZ(d) >= 0
}

// Začetek modela, stisnjenega s compress v načinu blokov (glava 1f 9d 90).
func proZ(d []byte) int {
	i := bytes.Index(d, []byte("\n\x1f\x9d"))
	if i < 0 || i+4 > len(d) || d[i+3]&0x80 == 0 || d[i+3]&0x1f < 9 || d[i+3]&0x1f > 16 {
		return -1
	}
	return i + 1
}

// Release 14–18 stisne ves model v en tok, Release 20 vsak del (#BasicData …) posebej;
// tokovi si sledijo, vsak s svojo glavo.
func proUnZ(d []byte, limit int) ([]byte, error) {
	hdr := []byte{0x1f, 0x9d, 0x90}
	var out []byte
	for len(d) > 0 {
		j := bytes.Index(d[3:], hdr)
		end := len(d)
		if j >= 0 {
			end = j + 3
		}
		t, err := unZ(d[:end], limit-len(out))
		if err != nil && len(out) == 0 && len(t) == 0 {
			return nil, err
		} // sicer obdržimo razpakirani del (zadnji tok ima za seboj nestisnjen rep datoteke)
		out = append(out, t...)
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		d = d[end:]
	}
	return out, nil
}

// Razpakira zapis programa Unix compress (.Z, LZW). Posebnost izvirnika: ob menjavi
// širine kode in ob kodi 256 (počisti) se branje premakne na konec skupine osmih kod.
func unZ(b []byte, limit int) ([]byte, error) {
	bad := errors.New("pokvarjen stisnjen zapis")
	if len(b) < 3 || b[0] != 0x1f || b[1] != 0x9d {
		return nil, bad
	}
	maxBits, block := int(b[2]&0x1f), b[2]&0x80 != 0
	if maxBits < 9 || maxBits > 16 {
		return nil, bad
	}
	data := b[3:]
	total := len(data) * 8
	read := func(pos, n int) int {
		i, v := pos>>3, 0
		for k := 0; k < 4 && i+k < len(data); k++ {
			v |= int(data[i+k]) << (8 * k)
		}
		return v >> (pos & 7) & (1<<n - 1)
	}
	nBits, free := 9, 256
	if block {
		free = 257
	}
	maxCode := 1<<nBits - 1
	prefix := make([]uint16, 1<<maxBits)
	suffix := make([]byte, 1<<maxBits)
	var out, stack []byte
	pos, start, old := 0, 0, -1
	var fin byte
	align := func() {
		g := nBits * 8
		pos = start + (pos-start+g-1)/g*g
		start = pos
	}
	for pos+nBits <= total {
		if free > maxCode && nBits < maxBits {
			align()
			nBits++
			maxCode = 1<<nBits - 1
			continue
		}
		code := read(pos, nBits)
		pos += nBits
		if old < 0 {
			if code > 255 {
				return out, bad
			}
			old, fin = code, byte(code)
			out = append(out, fin)
			continue
		}
		if block && code == 256 {
			align()
			nBits, free, maxCode = 9, 256, 1<<9-1
			continue
		}
		in := code
		stack = stack[:0]
		if code >= free {
			if code > free {
				return out, bad
			}
			stack = append(stack, fin)
			code = old
		}
		for code > 255 {
			stack = append(stack, suffix[code])
			code = int(prefix[code])
		}
		fin = byte(code)
		stack = append(stack, fin)
		if len(out)+len(stack) > limit {
			return nil, errors.New("stisnjen zapis je prevelik")
		}
		for k := len(stack) - 1; k >= 0; k-- {
			out = append(out, stack[k])
		}
		if free < 1<<maxBits {
			prefix[free], suffix[free] = uint16(old), fin
			free++
		}
		old = in
	}
	return out, nil
}

// "3*0" pomeni tri ničle.
func proRow(w []string) []string {
	var o []string
	for _, s := range w {
		if k, v, ok := strings.Cut(s, "*"); ok {
			if n, err := strconv.Atoi(k); err == nil && n > 0 && n <= 1<<16 {
				for ; n > 0; n-- {
					o = append(o, v)
				}
				continue
			}
		}
		o = append(o, s)
	}
	return o
}

// Prebere en del (#Ime ... do naslednjega #) v drevo.
func proSection(d []byte, name string) *proNode {
	i := bytes.Index(d, []byte("\n#"+name+"\n"))
	if i < 0 {
		return nil
	}
	d = d[i+len(name)+3:]
	if j := bytes.Index(d, []byte("\n#")); j >= 0 {
		d = d[:j+1]
	}
	return proTree(d)
}

// Prvo vozlišče z danim otrokom (iskanje v širino).
func (n *proNode) withKid(name string) *proNode {
	if n == nil {
		return nil
	}
	q := []*proNode{n}
	for len(q) > 0 {
		x := q[0]
		q = q[1:]
		if x.get(name) != nil {
			return x
		}
		q = append(q, x.kids...)
	}
	return nil
}

func proTree(d []byte) *proNode {
	schema := map[string]string{}
	root := &proNode{}
	stack := []*proNode{root}
	var last *proNode
	for _, raw := range bytes.Split(d, []byte("\n")) {
		l := strings.TrimRight(string(raw), "\r ")
		if l == "" {
			continue
		}
		switch l[0] {
		case '@':
			if f := strings.Fields(l[1:]); len(f) >= 2 {
				schema[f[1]] = f[0]
			}
			continue
		case '$':
			if last != nil {
				w := proRow(strings.Split(strings.TrimSuffix(l[1:], ","), ","))
				if last.cont && len(last.rows) > 0 {
					last.rows[len(last.rows)-1] = append(last.rows[len(last.rows)-1], w...)
				} else {
					last.rows = append(last.rows, w)
				}
				last.cont = strings.HasSuffix(l, ",")
			}
			continue
		}
		f := strings.SplitN(l, " ", 3)
		if len(f) < 2 {
			continue
		}
		lev, err := strconv.Atoi(f[0])
		if err != nil || lev < 0 || lev >= len(stack) {
			continue
		}
		n := &proNode{name: schema[f[1]]}
		if len(f) == 3 {
			n.val = f[2]
		}
		p := stack[lev]
		p.kids = append(p.kids, n)
		stack = append(stack[:lev+1], n)
		last = n
	}
	return root
}

type proSurf struct {
	kind  string
	id    int
	sys   [4]P3
	par   []float64
	env   [4]float64
	loops [][2]int // prva krivulja, smer
	spl   *proSpl
	flip  bool
}

type proCurve struct {
	geom [2]int
	next [2]int
	dir  [2]int
	uv   [][4]float64
}

// Prve tri vrstice so matrika, katere stolpci so osi; četrta je izhodišče.
func proSys(ls []float64) (o [4]P3) {
	if len(ls) != 12 {
		return [4]P3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {}}
	}
	for i := 0; i < 3; i++ {
		o[i] = P3{ls[i], ls[3+i], ls[6+i]}
	}
	o[3] = proP3(ls, 3)
	return
}

func proP3(v []float64, i int) P3 { return P3{v[3*i], v[3*i+1], v[3*i+2]} }

func (s *proSurf) eval(u, v float64) P3 {
	o, x, y, z := s.sys[3], s.sys[0], s.sys[1], s.sys[2]
	at := func(a, b, c float64) P3 {
		return P3{o.X + a*x.X + b*y.X + c*z.X, o.Y + a*x.Y + b*y.Y + c*z.Y, o.Z + a*x.Z + b*y.Z + c*z.Z}
	}
	switch s.kind {
	case "plane":
		return at(u, v, 0)
	case "cylinder":
		r := s.par[0]
		return at(r*math.Cos(u), r*math.Sin(u), v)
	case "cone":
		r := v * math.Tan(s.par[0])
		return at(r*math.Cos(u), r*math.Sin(u), v)
	case "torus":
		r := s.par[0] + s.par[1]*math.Cos(v)
		return at(r*math.Cos(u), r*math.Sin(u), s.par[1]*math.Sin(v))
	case "b_splsrf":
		if s.spl != nil {
			return s.spl.eval2(u, v)
		}
	}
	return o
}

func readProE(d []byte) (*Mesh, error) {
	var ag *proNode
	if i := proZ(d); i >= 0 && !bytes.Contains(d, []byte("\n#VisibGeom\n")) {
		t, err := proUnZ(d[i:], 512<<20)
		if err != nil {
			return nil, err
		}
		d = append([]byte{'\n'}, t...)
	}
	if root := proSection(d, "VisibGeom"); root != nil {
		vg := root.get("Sld_VisGeom")
		if ag = vg.get("active_geom"); ag == nil {
			ag = vg
		}
	} else {
		// Release 14–18: vsaka značilka ima svoj @geometry (tudi pomožne ravnine),
		// telo ima tudi robove.
		tr := proTree(d)
		if ag = tr.withKid("crv_array"); ag == nil {
			ag = tr.withKid("srf_array")
		}
	}
	if ag == nil || ag.get("srf_array") == nil {
		return nil, errors.New("v datoteki Pro/ENGINEER ni ploskev")
	}
	surfs := map[int]*proSurf{}
	var order []*proSurf
	for _, e := range ag.get("srf_array").kids {
		s := &proSurf{id: e.get("geom_id").int()}
		pr := e.prefixed("srf_prim_ptr(")
		if pr == nil {
			continue
		}
		s.kind = strings.TrimSuffix(strings.TrimPrefix(pr.name, "srf_prim_ptr("), ")")
		s.sys = proSys(pr.get("local_sys").floats())
		s.flip = e.get("orient").int() < 0
		for _, k := range []string{"radius", "radius1", "radius2", "half_angle"} {
			s.par = append(s.par, pr.get(k).floats()...)
		}
		if s.kind == "b_splsrf" {
			s.spl = proSpline(pr)
		}
		if ev := e.get("envlp").floats(); len(ev) == 4 {
			copy(s.env[:], ev)
		}
		for c := e.get("frst_cntr_ptr"); c != nil && len(c.kids) > 0; c = c.get("next_cntr_ptr") {
			s.loops = append(s.loops, [2]int{c.get("frst_cntr_crv_hdr_ptr").int(), c.get("trv").int()})
		}
		if (s.kind == "cylinder" || s.kind == "torus") && len(s.par) == 0 || s.kind == "cone" && len(s.par) == 0 {
			continue
		}
		surfs[s.id] = s
		order = append(order, s)
	}
	curves := map[int]*proCurve{}
	var crv []*proNode
	if a := ag.get("crv_array"); a != nil {
		crv = a.kids
	}
	for _, e := range crv {
		c := &proCurve{}
		for i := 0; i < 2; i++ {
			c.geom[i] = e.get("crv_hdr_geom_ptr[" + strconv.Itoa(i) + "]").int()
			c.next[i] = e.get("next_crv_hdr_ptr[" + strconv.Itoa(i) + "]").int()
		}
		if dr := e.get("crv_pnt_dir").ints(); len(dr) == 2 {
			c.dir = [2]int{dr[0], dr[1]}
		}
		f := e.get("crv_pnt_arr").floats()
		for i := 0; i+4 <= len(f); i += 4 {
			c.uv = append(c.uv, [4]float64{f[i], f[i+1], f[i+2], f[i+3]})
		}
		curves[e.get("crv_id").int()] = c
	}
	if len(order) == 0 {
		return nil, errors.New("v datoteki Pro/ENGINEER ni ploskev")
	}
	// Kazalec kaže na ploskev ali na njen obris (številka takoj za njo).
	for _, c := range curves {
		for i, g := range c.geom {
			for k := g; k > g-4; k-- {
				if surfs[k] != nil {
					c.geom[i] = k
					break
				}
			}
		}
	}
	m := &Mesh{}
	for _, c := range curves { // robovi
		s := surfs[c.geom[0]]
		if s == nil || len(c.uv) < 2 {
			continue
		}
		for i := 1; i < len(c.uv); i++ {
			a, b := s.eval(c.uv[i-1][0], c.uv[i-1][1]), s.eval(c.uv[i][0], c.uv[i][1])
			m.Edges = append(m.Edges, a.v3(), b.v3())
		}
	}
	for _, s := range order {
		s.mesh(m, curves)
	}
	if k := float32(proScale(d)); k != 1 {
		for i := range m.Pos {
			m.Pos[i] = Vec3{m.Pos[i].X * k, m.Pos[i].Y * k, m.Pos[i].Z * k}
		}
		for i := range m.Edges {
			m.Edges[i] = Vec3{m.Edges[i].X * k, m.Edges[i].Y * k, m.Edges[i].Z * k}
		}
	}
	return m, nil
}

// Enota dolžine iz @unit_arr (vnos vrste 1, npr. INCH – privzeta enota Pro/ENGINEER);
// v novejših datotekah je v delu #BasicText.
func proScale(d []byte) float64 {
	var u *proNode
	for _, t := range []*proNode{proSection(d, "BasicText"), proSection(d, "BasicData")} {
		if u = t.withKid("unit_arr").get("unit_arr"); u != nil {
			break
		}
	}
	if u == nil && !bytes.Contains(d, []byte("\n#BasicText\n")) {
		u = proTree(d).withKid("unit_arr").get("unit_arr")
	}
	if u == nil {
		return 1
	}
	for _, e := range u.kids {
		if e.get("type").int() != 1 {
			continue
		}
		n := e.get("name")
		if n == nil {
			return 1
		}
		switch strings.ToUpper(strings.TrimSpace(n.val)) {
		case "INCH":
			return 25.4
		case "FOOT":
			return 304.8
		case "CM":
			return 10
		case "M":
			return 1000
		case "MICRON":
			return 0.001
		}
		return 1
	}
	return 1
}

func (p P3) v3() Vec3 { return Vec3{float32(p.X), float32(p.Y), float32(p.Z)} }

type proSpl struct {
	du, dv, nu, nv int
	ku, kv         []float64
	pts            []P3
	w              []float64
}

func proSpline(pr *proNode) *proSpl {
	deg := pr.get("degree").ints()
	ku, kv := pr.get("u_params").floats(), pr.get("v_params").floats()
	w := pr.get("weights").floats()
	cp := pr.get("c_pnts").floats()
	if len(deg) != 2 || deg[0] < 1 || deg[1] < 1 || deg[0] > 25 || deg[1] > 25 {
		return nil
	}
	nu, nv := len(ku)-deg[0]-1, len(kv)-deg[1]-1
	if nu < 1 || nv < 1 || len(cp) != 3*nu*nv {
		return nil
	}
	b := &proSpl{du: deg[0], dv: deg[1], ku: ku, kv: kv, nu: nu, nv: nv}
	for i := 0; i < nu*nv; i++ {
		b.pts = append(b.pts, proP3(cp, i))
	}
	if len(w) == nu*nv {
		b.w = w
	}
	return b
}

// Bazne funkcije (Cox–de Boor) v točki t.
func basis(k []float64, deg, n int, t float64) (int, []float64) {
	t = math.Max(k[deg], math.Min(k[n], t))
	sp := deg
	for sp < n-1 && t >= k[sp+1] {
		sp++
	}
	N := make([]float64, deg+1)
	left, right := make([]float64, deg+1), make([]float64, deg+1)
	N[0] = 1
	for j := 1; j <= deg; j++ {
		left[j], right[j] = t-k[sp+1-j], k[sp+j]-t
		saved := 0.0
		for r := 0; r < j; r++ {
			den := right[r+1] + left[j-r]
			tmp := 0.0
			if den != 0 {
				tmp = N[r] / den
			}
			N[r] = saved + right[r+1]*tmp
			saved = left[j-r] * tmp
		}
		N[j] = saved
	}
	return sp, N
}

// Kontrolne točke so po vrsti z v najhitreje (indeks i*nv+j).
func (b *proSpl) eval2(u, v float64) P3 {
	su, Nu := basis(b.ku, b.du, b.nu, u)
	sv, Nv := basis(b.kv, b.dv, b.nv, v)
	var p P3
	ws := 0.0
	for a := 0; a <= b.du; a++ {
		for c := 0; c <= b.dv; c++ {
			i, j := su-b.du+a, sv-b.dv+c
			if i < 0 || j < 0 || i >= b.nu || j >= b.nv {
				continue
			}
			k := proSplIdx(b, i, j)
			w := Nu[a] * Nv[c]
			q := b.pts[k]
			n := w // točke so zapisane pomnožene z utežjo
			if b.w != nil {
				w *= b.w[k]
			}
			p = P3{p.X + n*q.X, p.Y + n*q.Y, p.Z + n*q.Z}
			ws += w
		}
	}
	if ws != 0 {
		p = P3{p.X / ws, p.Y / ws, p.Z / ws}
	}
	return p
}

var proSplIdx = func(b *proSpl, i, j int) int { return i*b.nv + j }

// Obris ploskve v parametrih: zanke iz lomljenk robov.
func (s *proSurf) loopsUV(curves map[int]*proCurve) (out [][][2]float64) {
	for _, l := range s.loops {
		var poly [][2]float64
		id := l[0]
		seen := map[int]bool{}
		ok := false
		for n := 0; n < 100000; n++ {
			c := curves[id]
			// Zanka, ki zaide na rob druge ploskve ali se vrti v krogu, ni obris te
			// ploskve (npr. pomožna ravnina v NIST zlevel/bolt): taka bi dala klin.
			if c == nil || seen[id] || c.geom[0] != s.id && c.geom[1] != s.id {
				break
			}
			seen[id] = true
			side := 0
			if c.geom[0] != s.id {
				side = 1
			}
			pts := make([][2]float64, len(c.uv))
			for i, q := range c.uv {
				pts[i] = [2]float64{q[2*side], q[2*side+1]}
			}
			if len(poly) > 0 && len(pts) > 1 {
				if n == 1 { // prva krivulja je morda obrnjena
					st := poly[0]
					e := poly[len(poly)-1]
					de := math.Min(math.Hypot(pts[0][0]-e[0], pts[0][1]-e[1]), math.Hypot(pts[len(pts)-1][0]-e[0], pts[len(pts)-1][1]-e[1]))
					ds := math.Min(math.Hypot(pts[0][0]-st[0], pts[0][1]-st[1]), math.Hypot(pts[len(pts)-1][0]-st[0], pts[len(pts)-1][1]-st[1]))
					if ds < de {
						slices.Reverse(poly)
					}
				}
				e := poly[len(poly)-1]
				d0 := math.Hypot(pts[0][0]-e[0], pts[0][1]-e[1])
				d1 := math.Hypot(pts[len(pts)-1][0]-e[0], pts[len(pts)-1][1]-e[1])
				if d1 < d0 {
					slices.Reverse(pts)
				}
				pts = pts[1:]
			} else if len(poly) == 0 && c.dir[side] < 0 {
				slices.Reverse(pts)
			}
			poly = append(poly, pts...)
			id = c.next[side]
			if id == l[0] || id < 0 {
				ok = true
				break
			}
		}
		if ok && len(poly) >= 3 {
			out = append(out, poly)
		}
	}
	return
}

// Mreža ploskve: obris se zapolni z razdeljeno mrežo v parametrih; trikotniki, ki sekajo
// rob, se razrežejo ob robu (točke roba so oglišča), zato je rob gladek.
func (s *proSurf) mesh(m *Mesh, curves map[int]*proCurve) {
	loops := s.loopsUV(curves)
	if len(loops) == 0 {
		return
	}
	u0, v0, u1, v1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range loops {
		for _, q := range p {
			u0, u1 = math.Min(u0, q[0]), math.Max(u1, q[0])
			v0, v1 = math.Min(v0, q[1]), math.Max(v1, q[1])
		}
	}
	if !(u1 > u0) || !(v1 > v0) {
		return
	}
	nu, nv := 2, 2
	switch s.kind {
	case "plane":
	case "cylinder", "cone":
		nu = int(math.Ceil((u1-u0)/0.1)) + 1
	default:
		nu, nv = int(math.Ceil((u1-u0)/0.1))+1, int(math.Ceil((v1-v0)/0.1))+1
		if s.kind == "b_splsrf" {
			nu, nv = 24, 24
		}
	}
	// Mreža mora biti dovolj gosta, da sledi obrisu: vsaj 64 delov po krajši strani.
	nu, nv = max(nu, 64), max(nv, 64)
	nu, nv = min(nu, 160), min(nv, 160)
	du, dv := (u1-u0)/float64(nu), (v1-v0)/float64(nv)
	n := s.normal
	// Presečišča obrisa z vodoravnico v, urejena; točka je znotraj, če jih je desno od nje
	// liho število (pravilo sodo-liho; presečišča se izračunajo le enkrat na vrstico mreže).
	rows := map[float64][]float64{}
	inside := func(u, v float64) bool {
		xs, ok := rows[v]
		if !ok {
			for _, p := range loops {
				for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
					if (p[i][1] > v) != (p[j][1] > v) {
						xs = append(xs, (p[j][0]-p[i][0])*(v-p[i][1])/(p[j][1]-p[i][1])+p[i][0])
					}
				}
			}
			slices.Sort(xs)
			rows[v] = xs
		}
		k, _ := slices.BinarySearchFunc(xs, u, func(x, u float64) int {
			if x <= u {
				return -1
			}
			return 1
		})
		return (len(xs)-k)%2 == 1
	}
	add := func(a, b, c [2]float64) {
		cu, cv := (a[0]+b[0]+c[0])/3, (a[1]+b[1]+c[1])/3
		if !inside(cu, cv) {
			return
		}
		pa, pb, pc := s.eval(a[0], a[1]), s.eval(b[0], b[1]), s.eval(c[0], c[1])
		i := uint32(len(m.Pos))
		na, nb, nc := n(a[0], a[1]), n(b[0], b[1]), n(c[0], c[1])
		// Smer trikotnika po normali ploskve, ne po vrstnem redu v parametrih.
		fx := cross(sub(pb, pa), sub(pc, pa))
		if dot(fx, P3{float64(na.X), float64(na.Y), float64(na.Z)}) < 0 {
			pb, pc, nb, nc = pc, pb, nc, nb
		}
		m.Pos = append(m.Pos, pa.v3(), pb.v3(), pc.v3())
		m.Nor = append(m.Nor, na, nb, nc)
		m.Tri = append(m.Tri, i, i+1, i+2)
	}
	for i := 0; i < nu; i++ {
		for j := 0; j < nv; j++ {
			a := [2]float64{u0 + float64(i)*du, v0 + float64(j)*dv}
			b := [2]float64{a[0] + du, a[1]}
			c := [2]float64{a[0] + du, a[1] + dv}
			e := [2]float64{a[0], a[1] + dv}
			add(a, b, c)
			add(a, c, e)
		}
	}
}

// Normala iz razlik; ploskve brez usmerjenosti dobijo pri izrisu obojestransko senčenje.
func (s *proSurf) normal(u, v float64) Vec3 {
	const h = 1e-5
	p := s.eval(u, v)
	a := sub(s.eval(u+h, v), p)
	b := sub(s.eval(u, v+h), p)
	n := cross(a, b)
	if s.flip {
		n = P3{-n.X, -n.Y, -n.Z}
	}
	l := math.Sqrt(dot(n, n))
	if l == 0 || math.IsNaN(l) {
		return Vec3{0, 0, 1}
	}
	return Vec3{float32(n.X / l), float32(n.Y / l), float32(n.Z / l)}
}
