// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Izris 3D-modela in ploske risbe.

import (
	"math"
)

const stockColor = luxGold

type Quat struct{ W, X, Y, Z float64 }

func axisQ(deg, x, y, z float64) Quat {
	s, c := math.Sincos(deg * math.Pi / 360)
	return Quat{c, x * s, y * s, z * s}
}
func (a Quat) mul(b Quat) Quat {
	q := Quat{a.W*b.W - a.X*b.X - a.Y*b.Y - a.Z*b.Z, a.W*b.X + a.X*b.W + a.Y*b.Z - a.Z*b.Y,
		a.W*b.Y - a.X*b.Z + a.Y*b.W + a.Z*b.X, a.W*b.Z + a.X*b.Y - a.Y*b.X + a.Z*b.W}
	n := math.Sqrt(q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z)
	return Quat{q.W / n, q.X / n, q.Y / n, q.Z / n}
}
func (q Quat) mat() [9]float32 {
	w, x, y, z := q.W, q.X, q.Y, q.Z
	return [9]float32{
		float32(1 - 2*(y*y+z*z)), float32(2 * (x*y - w*z)), float32(2 * (x*z + w*y)),
		float32(2 * (x*y + w*z)), float32(1 - 2*(x*x+z*z)), float32(2 * (y*z - w*x)),
		float32(2 * (x*z - w*y)), float32(2 * (y*z + w*x)), float32(1 - 2*(x*x+y*y))}
}

var (
	viewIso   = axisQ(-60, 1, 0, 0).mul(axisQ(45, 0, 0, 1))
	viewFront = axisQ(-90, 1, 0, 0)
	viewTop   = Quat{1, 0, 0, 0}
	viewRight = axisQ(-90, 1, 0, 0).mul(axisQ(-90, 0, 0, 1))
)

// Priprava: os Z navzgor, središče v izhodišču, polmer 1, manjkajoče normale.
func (m *Mesh) prepare() (size [3]float64, unit float64) {
	lo, hi := m.Pos[0], m.Pos[0]
	turn := func(v *Vec3) { v.Y, v.Z = -v.Z, v.Y }
	if m.YUp {
		for _, l := range [][]Vec3{m.Pos, m.Nor, m.Edges, m.Soft} {
			for i := range l {
				turn(&l[i])
			}
		}
		lo, hi = m.Pos[0], m.Pos[0]
	}
	for _, i := range m.Tri {
		p := m.Pos[i]
		lo.X, lo.Y, lo.Z = min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)
		hi.X, hi.Y, hi.Z = max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)
	}
	size = [3]float64{float64(hi.X - lo.X), float64(hi.Y - lo.Y), float64(hi.Z - lo.Z)}
	r := math.Sqrt(size[0]*size[0]+size[1]*size[1]+size[2]*size[2]) / 2
	if !(r > 0) || math.IsInf(r, 0) {
		r = 1
	}
	c := Vec3{(lo.X + hi.X) / 2, (lo.Y + hi.Y) / 2, (lo.Z + hi.Z) / 2}
	k := float32(1 / r)
	for _, l := range [][]Vec3{m.Pos, m.Edges, m.Soft} {
		for i, v := range l {
			l[i] = Vec3{(v.X - c.X) * k, (v.Y - c.Y) * k, (v.Z - c.Z) * k}
		}
	}
	if len(m.Nor) != len(m.Pos) {
		m.Nor = make([]Vec3, len(m.Pos))
	}
	for t := 0; t+2 < len(m.Tri); t += 3 {
		a, b, d := m.Tri[t], m.Tri[t+1], m.Tri[t+2]
		if m.Nor[a] != (Vec3{}) && m.Nor[b] != (Vec3{}) && m.Nor[d] != (Vec3{}) {
			continue
		}
		p, q, s := m.Pos[a], m.Pos[b], m.Pos[d]
		n := cross(P3{float64(q.X - p.X), float64(q.Y - p.Y), float64(q.Z - p.Z)}, P3{float64(s.X - p.X), float64(s.Y - p.Y), float64(s.Z - p.Z)})
		n = norm(n)
		for _, i := range [3]uint32{a, b, d} {
			if m.Nor[i] == (Vec3{}) {
				m.Nor[i] = Vec3{float32(n.X), float32(n.Y), float32(n.Z)}
			}
		}
	}
	return size, r
}

type sv struct{ x, y, z, s float32 }

type Scene3D struct {
	buf  []sv
	z    []float32
	ebuf []sv
}

// cx, cy: središče pogleda v enotah modela; ppu: točk na enoto.
func (sc *Scene3D) draw(m *Mesh, im *Img, rot Quat, cx, cy, ppu float64, edges bool, lw float32, dark bool, box []Vec3) {
	R := rot.mat()
	W, H := float32(im.W), float32(im.H)
	ox, oy, k := W/2-float32(cx*ppu), H/2+float32(cy*ppu), float32(ppu)
	if len(sc.buf) < len(m.Pos) {
		sc.buf = make([]sv, len(m.Pos))
	}
	v := sc.buf
	// Glavna luč zgoraj levo, šibkejša od spodaj desno, blag odsev.
	bands(len(m.Pos), func(a, b int) {
		for i := a; i < b; i++ {
			p, n := m.Pos[i], m.Nor[i]
			nx, ny, nz := R[0]*n.X+R[1]*n.Y+R[2]*n.Z, R[3]*n.X+R[4]*n.Y+R[5]*n.Z, R[6]*n.X+R[7]*n.Y+R[8]*n.Z
			if nz < 0 {
				nx, ny, nz = -nx, -ny, -nz
			}
			d := max(0, -0.40*nx+0.56*ny+0.725*nz)
			e := max(0, 0.75*nx-0.45*ny+0.48*nz)
			h := max(0, -0.215*nx+0.30*ny+0.929*nz)
			h *= h
			h *= h
			h *= h
			h *= h
			s := 0.30 + 0.66*d + 0.16*e + 0.14*h*h
			v[i] = sv{ox + k*(R[0]*p.X+R[1]*p.Y+R[2]*p.Z), oy - k*(R[3]*p.X+R[4]*p.Y+R[5]*p.Z), R[6]*p.X + R[7]*p.Y + R[8]*p.Z, s}
		}
	})
	if len(sc.z) < im.W*im.H {
		sc.z = make([]float32, im.W*im.H)
	}
	tr := func(l []Vec3, out []sv) {
		bands(len(l), func(a, b int) {
			for i := a; i < b; i++ {
				p := l[i]
				out[i] = sv{ox + k*(R[0]*p.X+R[1]*p.Y+R[2]*p.Z), oy - k*(R[3]*p.X+R[4]*p.Y+R[5]*p.Z), R[6]*p.X + R[7]*p.Y + R[8]*p.Z, 0}
			}
		})
	}
	ne := 0
	if edges {
		ne = len(m.Edges)
		if n := ne + len(m.Soft); len(sc.ebuf) < n {
			sc.ebuf = make([]sv, n)
		}
		tr(m.Edges, sc.ebuf)
		tr(m.Soft, sc.ebuf[ne:])
	}
	bbuf := make([]sv, len(box))
	tr(box, bbuf)
	bias := float32(1.2/ppu) + 0.0008
	bands(im.H, func(y0, y1 int) {
		zb := sc.z
		for i := y0 * im.W; i < y1*im.W; i++ {
			zb[i] = -1e9
		}
		fy0, fy1 := float32(y0), float32(y1)
		for t := 0; t+2 < len(m.Tri); t += 3 {
			a, b, c := &v[m.Tri[t]], &v[m.Tri[t+1]], &v[m.Tri[t+2]]
			mn, mx := min(a.y, b.y, c.y), max(a.y, b.y, c.y)
			if mx < fy0 || mn >= fy1 {
				continue
			}
			lx, hx := min(a.x, b.x, c.x), max(a.x, b.x, c.x)
			if hx < 0 || lx >= W {
				continue
			}
			area := (b.x-a.x)*(c.y-a.y) - (c.x-a.x)*(b.y-a.y)
			if area == 0 || area != area {
				continue
			}
			inv := 1 / area
			col := uint32(defaultColor)
			if m.Col != nil {
				col = m.Col[m.Tri[t]]
			}
			cr, cg, cb := float32(col>>16&255), float32(col>>8&255), float32(col&255)
			// Spremembe globine in osvetlitve na točko.
			zx := ((b.z-a.z)*(c.y-a.y) - (c.z-a.z)*(b.y-a.y)) * inv
			zy := ((c.z-a.z)*(b.x-a.x) - (b.z-a.z)*(c.x-a.x)) * inv
			sx := ((b.s-a.s)*(c.y-a.y) - (c.s-a.s)*(b.y-a.y)) * inv
			sy := ((c.s-a.s)*(b.x-a.x) - (b.s-a.s)*(c.x-a.x)) * inv
			p := [3]*sv{a, b, c}
			smin, smax := min(a.s, b.s, c.s), max(a.s, b.s, c.s)
			for y := max(y0, int(ceil32(mn-0.5))); y <= min(y1-1, int(ceil32(mx-0.5))-1); y++ {
				fy := float32(y) + 0.5
				l, r := float32(1e9), float32(-1e9)
				for e := 0; e < 3; e++ {
					q, w := p[e], p[(e+1)%3]
					if (q.y <= fy) != (w.y <= fy) {
						x := q.x + (fy-q.y)/(w.y-q.y)*(w.x-q.x)
						l, r = min(l, x), max(r, x)
					}
				}
				xa, xb := int(ceil32(max(l, 0)-0.5)), int(ceil32(min(r, W)-0.5))-1
				if xa > xb {
					continue
				}
				dx, dy := float32(xa)+0.5-a.x, fy-a.y
				z := a.z + dx*zx + dy*zy
				s := a.s + dx*sx + dy*sy
				row := y * im.W
				for x := xa; x <= xb && x < im.W; x++ {
					if z > zb[row+x] {
						zb[row+x] = z
						g := min(max(s, smin), smax)
						im.Pix[row+x] = 0xFF000000 | u8(cr*g)<<16 | u8(cg*g)<<8 | u8(cb*g)
					}
					z += zx
					s += sx
				}
			}
		}
		for i := 0; i+1 < len(bbuf); i += 2 {
			im.zline(zb, bbuf[i], bbuf[i+1], bias, stockColor, 1, lw, y0, y1)
		}
		if !edges {
			return
		}
		ec := uint32(0x0B0F14)
		for i := 0; i+1 < ne; i += 2 {
			im.zline(zb, sc.ebuf[i], sc.ebuf[i+1], bias, ec, 0.85, lw, y0, y1)
		}
		for i := ne; i+1 < ne+len(m.Soft); i += 2 {
			im.zline(zb, sc.ebuf[i], sc.ebuf[i+1], bias, ec, 0.22, lw, y0, y1)
		}
	})
}

func ceil32(x float32) float32 { return float32(math.Ceil(float64(x))) }
func u8(x float32) uint32 {
	if x >= 255 {
		return 255
	}
	if x <= 0 {
		return 0
	}
	return uint32(x)
}

// Rob modela: črta, ki jo skrijejo bližje ploskve.
func (m *Img) zline(zb []float32, a, b sv, bias float32, c uint32, alpha, w float32, y0, y1 int) {
	ax, ay, bx, by := a.x, a.y, b.x, b.y
	if max(ay, by) < float32(y0)-2 || min(ay, by) > float32(y1)+2 || !clip(&ax, &ay, &bx, &by, -2, float32(y0)-2, float32(m.W)+2, float32(y1)+2) {
		return
	}
	dx, dy := b.x-a.x, b.y-a.y
	n := int(max(abs32(bx-ax), abs32(by-ay))) + 1
	steep := abs32(dy) > abs32(dx)
	iw := int(w + 0.5)
	for i := 0; i < n; i++ {
		t := (float32(i) + 0.5) / float32(n)
		x, y := ax+(bx-ax)*t, ay+(by-ay)*t
		var u float32
		if steep {
			u = (y - a.y) / dy
		} else if dx != 0 {
			u = (x - a.x) / dx
		}
		z := a.z + (b.z-a.z)*u + bias
		o := float32(iw-1) / 2
		for k := 0; k < iw; k++ {
			px, py := x, y
			if steep {
				px += float32(k) - o
			} else {
				py += float32(k) - o
			}
			ix, iy := int(floor32(px)), int(floor32(py))
			if ix < 0 || ix >= m.W || iy < y0 || iy >= y1 {
				continue
			}
			if p := iy*m.W + ix; z >= zb[p] {
				blend(&m.Pix[p], c, alpha)
			}
		}
	}
}

// ---- 2D

type box struct{ x0, y0, x1, y1 float64 }

type Scene2D struct {
	pb, tb []box
}

func (s *Scene2D) prepare(d *Drawing) {
	s.pb = make([]box, len(d.Paths))
	for i, p := range d.Paths {
		b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, q := range p.Pts {
			b = box{min(b.x0, q.X), min(b.y0, q.Y), max(b.x1, q.X), max(b.y1, q.Y)}
		}
		s.pb[i] = b
	}
	s.tb = make([]box, len(d.Texts))
	for i, t := range d.Texts {
		w := textWidth(t.S)
		x0, y0 := textOrigin(t, w)
		b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, c := range [4][2]float64{{0, -0.3}, {w, -0.3}, {0, 1.3}, {w, 1.3}} {
			x, y := x0+c[0], y0+c[1]
			px, py := t.Pos.X+t.Ux.X*x+t.Uy.X*y, t.Pos.Y+t.Ux.Y*x+t.Uy.Y*y
			b = box{min(b.x0, px), min(b.y0, py), max(b.x1, px), max(b.y1, py)}
		}
		s.tb[i] = b
	}
}

// Barve, ki bi se zlile z ozadjem, se popravijo.
func paint2D(c uint32, dark bool) uint32 {
	if c == autoColor {
		if dark {
			return 0xE8EAED
		}
		return 0x15181C
	}
	l := 0.299*float64(c>>16&255) + 0.587*float64(c>>8&255) + 0.114*float64(c&255)
	if dark && l < 60 {
		k := func(v uint32) uint32 { return v + (255-v)*2/5 }
		return k(c>>16&255)<<16 | k(c>>8&255)<<8 | k(c&255)
	}
	if !dark && l > 170 {
		k := func(v uint32) uint32 { return v * 6 / 10 }
		return k(c>>16&255)<<16 | k(c>>8&255)<<8 | k(c&255)
	}
	return c
}

// fills: sklenjene konture, ki jih zapolnimo pod črtami (gumb Zapolni konture).
func (s *Scene2D) draw(d *Drawing, im *Img, cx, cy, ppu float64, lw float32, dark bool, fills [][]P2) {
	ox, oy := float64(im.W)/2-cx*ppu, float64(im.H)/2+cy*ppu
	X := func(x float64) float64 { return x*ppu + ox }
	Y := func(y float64) float64 { return oy - y*ppu }
	fl := func(v float64) float32 { return float32(min(max(v, -1e7), 1e7)) }
	bands(im.H, func(y0, y1 int) {
		var f filler
		var loops [][]P2
		vis := func(b box) bool {
			return X(b.x1) >= -2 && X(b.x0) <= float64(im.W)+2 && Y(b.y0) >= float64(y0)-2 && Y(b.y1) <= float64(y1)+2
		}
		conv := func(l []P2) []P2 {
			o := make([]P2, len(l))
			for i, p := range l {
				o[i] = P2{X(p.X), Y(p.Y)}
			}
			return o
		}
		if len(fills) > 0 {
			loops = loops[:0]
			for _, l := range fills {
				loops = append(loops, conv(l))
			}
			f.fill(im, loops, luxCyan, 0.32, y0, y1)
		}
		for pass := 0; pass < 2; pass++ { // polnila pod črtami
			for i := range d.Paths {
				p := &d.Paths[i]
				if p.Fill != (pass == 0) || !vis(s.pb[i]) {
					continue
				}
				c := paint2D(p.Color, dark)
				if p.Fill {
					loops = append(loops[:0], conv(p.Pts))
					for _, h := range p.Holes {
						loops = append(loops, conv(h))
					}
					f.fill(im, loops, c, 1, y0, y1)
					b := s.pb[i]
					if (b.x1-b.x0)*ppu < 1 || (b.y1-b.y0)*ppu < 1 { // zelo ozko polnilo naj ostane vidno
						im.line(fl(X(b.x0)), fl(Y(b.y0)), fl(X(b.x1)), fl(Y(b.y1)), lw, c, 0.7, y0, y1)
					}
					continue
				}
				b := s.pb[i]
				if w := max(b.x1-b.x0, b.y1-b.y0) * ppu; w < 0.7 {
					im.dot(fl(X(b.x0)), fl(Y(b.y0)), lw+0.6, c, 0.8, y0, y1)
					continue
				}
				// Točke, bližje od pol slikovne točke, se preskočijo.
				ax, ay := X(p.Pts[0].X), Y(p.Pts[0].Y)
				for k := 1; k < len(p.Pts); k++ {
					bx, by := X(p.Pts[k].X), Y(p.Pts[k].Y)
					if k < len(p.Pts)-1 && math.Abs(bx-ax)+math.Abs(by-ay) < 0.5 {
						continue
					}
					im.line(fl(ax), fl(ay), fl(bx), fl(by), lw, c, 1, y0, y1)
					ax, ay = bx, by
				}
			}
		}
		for i := range d.Texts {
			if !vis(s.tb[i]) {
				continue
			}
			t := &d.Texts[i]
			c := paint2D(t.Color, dark)
			w := textWidth(t.S)
			x0, yb := textOrigin(*t, w)
			at := func(x, y float64) P2 {
				return P2{X(t.Pos.X + t.Ux.X*x + t.Uy.X*y), Y(t.Pos.Y + t.Ux.Y*x + t.Uy.Y*y)}
			}
			if h := math.Hypot(t.Uy.X, t.Uy.Y) * ppu; h < 2.2 { // neberljivo majhno: samo sled
				a, b := at(x0, yb+0.5), at(x0+w, yb+0.5)
				im.line(fl(a.X), fl(a.Y), fl(b.X), fl(b.Y), float32(h), c, 0.45, y0, y1)
				continue
			}
			x := x0
			for _, r := range t.S {
				g := fnt.get(r)
				loops = loops[:0]
				for _, l := range g.loops {
					o := make([]P2, len(l))
					for k, p := range l {
						o[k] = at(x+p.X, yb+p.Y)
					}
					loops = append(loops, o)
				}
				f.fill(im, loops, c, 1, y0, y1)
				x += g.adv
			}
		}
	})
}
