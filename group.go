// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Izbor več kontur v ploski risbi: surovec in podatki za razrez veljajo samo za izbrane.

import "math"

const groupColor = 0x45C96B

func (v *View) multi() bool { return v.Multi || v.Ctrl }

func (v *View) world(x, y int) P2 {
	k := v.ppu()
	return P2{v.cx + (float64(x)-float64(v.W)/2)/k, v.cy + (float64(v.H)/2+v.offset()-float64(y))/k}
}

// Poti, ki sodijo k konturi: njen obris in vse v njej (luknje, gravure).
func (v *View) contour(loop int) (out []*Path) {
	c := &v.Model.cut
	l := &c.loops[loop]
	b := boundsOf(l.pts)
	d := v.Model.D
	for i := range d.Paths {
		p := &d.Paths[i]
		if n, ok := c.of[p]; ok && n == loop {
			out = append(out, p)
			continue
		}
		if p.Note || len(p.Pts) == 0 {
			continue
		}
		q := v.s2.pb[i]
		if q.x0 < b.x0 || q.x1 > b.x1 || q.y0 < b.y0 || q.y1 > b.y1 {
			continue
		}
		// Del druge konture je notri, kadar je notri njegova sredina.
		if inside(p.Pts[len(p.Pts)/2], l.pts) && inside(p.Pts[0], l.pts) {
			out = append(out, p)
		}
	}
	return
}

func boundsOf(p []P2) box {
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, q := range p {
		b = box{min(b.x0, q.X), min(b.y0, q.Y), max(b.x1, q.X), max(b.y1, q.Y)}
	}
	return b
}

// Klik v načinu izbora: na črto ali kamorkoli v konturo. Drugi klik jo odstrani.
func (v *View) toggleAt(x, y int) {
	q := v.world(x, y)
	c := &v.Model.cut
	loop := -1
	var set []*Path
	if s := v.pickAt(q, v.doseg()/v.ppu()); s != nil {
		if n, ok := c.of[s.P]; ok {
			loop = n
		} else {
			set = []*Path{s.P}
		}
	} else {
		for i := range c.loops {
			if l := &c.loops[i]; (loop < 0 || l.area < c.loops[loop].area) && inside(q, l.pts) {
				loop = i
			}
		}
	}
	if loop >= 0 {
		set = v.contour(loop)
	}
	if len(set) == 0 {
		return
	}
	on := true
	for _, p := range set {
		if n, ok := c.of[p]; (loop < 0 || ok && n == loop) && v.grp[p] {
			on = false
		}
	}
	v.setGroup(set, on)
}

// Okno: vse poti, ki so cele v njem.
func (v *View) window(x0, y0, x1, y1 int) {
	a, b := v.world(min(x0, x1), max(y0, y1)), v.world(max(x0, x1), min(y0, y1))
	var set []*Path
	for i, q := range v.s2.pb {
		if q.x0 >= a.X && q.x1 <= b.X && q.y0 >= a.Y && q.y1 <= b.Y {
			set = append(set, &v.Model.D.Paths[i])
		}
	}
	v.setGroup(set, true)
}

func (v *View) setGroup(set []*Path, on bool) {
	if v.grp == nil {
		v.grp = map[*Path]bool{}
	}
	for _, p := range set {
		if on && !p.Note && !p.Fill && len(p.Pts) > 1 {
			v.grp[p] = true
		} else if !on {
			delete(v.grp, p)
		}
	}
	v.sel, v.prev = nil, nil
	if len(v.grp) == 0 {
		v.grp = nil
		return
	}
	var geo []*Path
	for i := range v.Model.D.Paths { // vrstni red risbe, da je rezultat vedno enak
		if p := &v.Model.D.Paths[i]; v.grp[p] {
			geo = append(geo, p)
		}
	}
	k := v.Model.D.mm()
	if k == 0 {
		k = 1
	}
	v.gPlate[0], v.gPlate[1], v.gCut = analyzePaths(geo, k)
}

func (v *View) drawGroup(im *Img, ppu, off float64) {
	if v.isImg() || v.is3D() {
		return
	}
	ox, oy := float64(im.W)/2-v.cx*ppu, float64(im.H)/2+(v.cy+off)*ppu
	f := func(x float64) float32 { return float32(min(max(x, -1e7), 1e7)) }
	if v.grp != nil {
		d := v.Model.D
		for i := range d.Paths {
			p := &d.Paths[i]
			b := v.s2.pb[i]
			if !v.grp[p] || ox+b.x1*ppu < 0 || ox+b.x0*ppu > float64(im.W) || oy-b.y0*ppu < 0 || oy-b.y1*ppu > float64(im.H) {
				continue
			}
			for k := 1; k < len(p.Pts); k++ {
				im.line(f(ox+p.Pts[k-1].X*ppu), f(oy-p.Pts[k-1].Y*ppu), f(ox+p.Pts[k].X*ppu), f(oy-p.Pts[k].Y*ppu), float32(2.6*v.DPI), groupColor, 1, 0, im.H)
			}
		}
	}
	if v.drag == 3 && !v.tap {
		x0, y0, x1, y1 := min(v.dnX, v.mx), min(v.dnY, v.my), max(v.dnX, v.mx), max(v.dnY, v.my)
		im.rect(x0, y0, x1, y1, groupColor, 0.12)
		for _, s := range [4][4]int{{x0, y0, x1, y0}, {x1, y0, x1, y1}, {x1, y1, x0, y1}, {x0, y1, x0, y0}} {
			im.line(float32(s[0]), float32(s[1]), float32(s[2]), float32(s[3]), 1, groupColor, 1, 0, im.H)
		}
	}
}

// ---- Shranjena slika (CATIA, Creo, sestavi SolidWorks)

func (v *View) isImg() bool   { return v.Model != nil && v.Model.I != nil }
func (v *View) stockOn() bool { return v.Stock && !v.isImg() }

func (m *Img) place(s *Img, x0, y0, k float64) {
	if m.zapis != nil {
		m.zapis.Slika = s
		m.zapis.N = append(m.zapis.N, zSlika, float32(x0), float32(y0), float32(k))
		return
	}
	bands(m.H, func(a, b int) {
		for y := max(a, int(y0)); y < min(b, int(math.Ceil(y0+float64(s.H)*k))); y++ {
			sy := (float64(y)+0.5-y0)/k - 0.5
			for x := max(0, int(x0)); x < min(m.W, int(math.Ceil(x0+float64(s.W)*k))); x++ {
				sx := (float64(x)+0.5-x0)/k - 0.5
				// Pri pomanjšavi povprečje, sicer dvojna linearna interpolacija.
				if k < 1 {
					var r, g, l, n uint32
					h := 0.5 / k
					for v := max(0, int(math.Round(sy-h+0.5))); v <= min(s.H-1, int(sy+h)); v++ {
						for u := max(0, int(math.Round(sx-h+0.5))); u <= min(s.W-1, int(sx+h)); u++ {
							p := s.Pix[v*s.W+u]
							r, g, l, n = r+p>>16&255, g+p>>8&255, l+p&255, n+1
						}
					}
					if n > 0 {
						m.Pix[y*m.W+x] = 0xFF000000 | r/n<<16 | g/n<<8 | l/n
					}
					continue
				}
				cx, cy := min(max(sx, 0), float64(s.W-1)), min(max(sy, 0), float64(s.H-1))
				u, v := int(cx), int(cy)
				fx, fy := cx-float64(u), cy-float64(v)
				at := func(i, j int) uint32 { return s.Pix[min(j, s.H-1)*s.W+min(i, s.W-1)] }
				var o uint32 = 0xFF
				for _, sh := range [3]uint{16, 8, 0} {
					c := func(p uint32) float64 { return float64(p >> sh & 255) }
					t := (c(at(u, v))*(1-fx)+c(at(u+1, v))*fx)*(1-fy) + (c(at(u, v+1))*(1-fx)+c(at(u+1, v+1))*fx)*fy
					o = o<<8 | uint32(t+0.5)
				}
				m.Pix[y*m.W+x] = o
			}
		}
	})
}
