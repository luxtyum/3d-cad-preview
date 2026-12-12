// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Besedila se rišejo z vgrajeno pisavo DejaVu Sans Condensed (prosta licenca), zato je
// slika enaka v predogledu, na sličicah in pri preizkusih. Bralnik TTF zna le, kar rabimo.

import (
	_ "embed"
	"encoding/binary"
	"sort"
	"sync"
)

//go:embed assets/DejaVuSansCondensed.ttf
var ttf []byte

func sortFloats(a []float64) { sort.Float64s(a) }

type glyph struct {
	adv   float64 // v višinah velikih črk
	loops [][]P2
}

type fontT struct {
	glyf, loca, hmtx, cmap []byte
	nh, longLoca           int
	cap                    float64
	cache                  map[rune]*glyph
	mu                     sync.Mutex
}

var fnt = loadFont()

func loadFont() *fontT {
	u16 := binary.BigEndian.Uint16
	u32 := binary.BigEndian.Uint32
	t := map[string][]byte{}
	for i := 0; i < int(u16(ttf[4:])); i++ {
		r := ttf[12+16*i:]
		o, l := u32(r[8:]), u32(r[12:])
		t[string(r[:4])] = ttf[o : o+l]
	}
	f := &fontT{glyf: t["glyf"], loca: t["loca"], hmtx: t["hmtx"], cache: map[rune]*glyph{}}
	f.nh = int(u16(t["hhea"][34:]))
	f.longLoca = int(u16(t["head"][50:]))
	f.cap = float64(u16(t["head"][18:])) * 0.729
	c := t["cmap"]
	for i := 0; i < int(u16(c[2:])); i++ {
		s := c[u32(c[4+8*i+4:]):]
		if u16(s) == 4 {
			f.cmap = s
		}
	}
	return f
}

func (f *fontT) index(r rune) int {
	if r > 0xFFFF {
		return 0
	}
	u16 := func(p int) int { return int(binary.BigEndian.Uint16(f.cmap[p:])) }
	n := u16(6) / 2
	for i := 0; i < n; i++ {
		if end := u16(14 + 2*i); int(r) <= end {
			start := u16(16 + 2*n + 2*i)
			if int(r) < start {
				return 0
			}
			delta, ro := u16(16+4*n+2*i), u16(16+6*n+2*i)
			if ro == 0 {
				return (int(r) + delta) & 0xFFFF
			}
			g := u16(16 + 6*n + 2*i + ro + 2*(int(r)-start))
			if g == 0 {
				return 0
			}
			return (g + delta) & 0xFFFF
		}
	}
	return 0
}

func (f *fontT) outline(gi, depth int) [][]P2 {
	off := func(i int) int {
		if f.longLoca != 0 {
			return int(binary.BigEndian.Uint32(f.loca[4*i:]))
		}
		return 2 * int(binary.BigEndian.Uint16(f.loca[2*i:]))
	}
	g := f.glyf[off(gi):off(gi+1)]
	if len(g) < 10 || depth > 4 {
		return nil
	}
	i16 := func(p int) int { return int(int16(binary.BigEndian.Uint16(g[p:]))) }
	nc := i16(0)
	var out [][]P2
	if nc < 0 {
		for p := 10; ; {
			fl, sub := uint16(i16(p)), int(uint16(i16(p+2)))
			p += 4
			var dx, dy float64
			if fl&1 != 0 {
				dx, dy = float64(i16(p)), float64(i16(p+2))
				p += 4
			} else {
				dx, dy = float64(int8(g[p])), float64(int8(g[p+1]))
				p += 2
			}
			a, b, c, d := 1.0, 0.0, 0.0, 1.0
			q := func(i int) float64 { return float64(i16(i)) / 16384 }
			if fl&8 != 0 {
				a = q(p)
				d = a
				p += 2
			} else if fl&0x40 != 0 {
				a, d = q(p), q(p+2)
				p += 4
			} else if fl&0x80 != 0 {
				a, b, c, d = q(p), q(p+2), q(p+4), q(p+6)
				p += 8
			}
			for _, l := range f.outline(sub, depth+1) {
				n := make([]P2, len(l))
				for i, v := range l {
					n[i] = P2{v.X*a + v.Y*c + dx, v.X*b + v.Y*d + dy}
				}
				out = append(out, n)
			}
			if fl&0x20 == 0 {
				return out
			}
		}
	}
	ends := make([]int, nc)
	p := 10
	for i := range ends {
		ends[i] = i16(p)
		p += 2
	}
	np := 0
	if nc > 0 {
		np = ends[nc-1] + 1
	}
	p += 2 + i16(p)
	fl := make([]byte, 0, np)
	for len(fl) < np {
		b := g[p]
		p++
		fl = append(fl, b)
		if b&8 != 0 {
			for r := g[p]; r > 0; r-- {
				fl = append(fl, b)
			}
			p++
		}
	}
	coord := func(short, same byte) []float64 {
		o := make([]float64, np)
		v := 0
		for i := range o {
			if fl[i]&short != 0 {
				if fl[i]&same != 0 {
					v += int(g[p])
				} else {
					v -= int(g[p])
				}
				p++
			} else if fl[i]&same == 0 {
				v += i16(p)
				p += 2
			}
			o[i] = float64(v)
		}
		return o
	}
	xs := coord(2, 16)
	ys := coord(4, 32)
	s := 0
	for _, e := range ends {
		n := e - s + 1
		if n < 2 {
			s = e + 1
			continue
		}
		at := func(i int) (P2, bool) { k := s + i%n; return P2{xs[k], ys[k]}, fl[k]&1 != 0 }
		mid := func(a, b P2) P2 { return P2{(a.X + b.X) / 2, (a.Y + b.Y) / 2} }
		var l []P2
		cur, on := at(0)
		if !on {
			lp, lon := at(n - 1)
			if lon {
				cur = lp
			} else {
				cur = mid(cur, lp)
			}
			l = append(l, cur)
		} else {
			l = append(l, cur)
		}
		first := cur
		i0 := 1
		if !on {
			i0 = 0
		}
		for i := i0; i < n+i0; i++ {
			q, qon := at(i)
			if i == n+i0-1 && i0 == 1 {
				q, qon = first, true
			}
			if qon {
				l = append(l, q)
				cur = q
				continue
			}
			nx, non := at(i + 1)
			if i+1 >= n+i0 {
				nx, non = first, true
			}
			if !non {
				nx = mid(q, nx)
			}
			for k := 1; k <= 4; k++ {
				t := float64(k) / 4
				u := 1 - t
				l = append(l, P2{u*u*cur.X + 2*u*t*q.X + t*t*nx.X, u*u*cur.Y + 2*u*t*q.Y + t*t*nx.Y})
			}
			cur = nx
		}
		out = append(out, l)
		s = e + 1
	}
	return out
}

func (f *fontT) get(r rune) *glyph {
	f.mu.Lock()
	defer f.mu.Unlock()
	if g := f.cache[r]; g != nil {
		return g
	}
	gi := f.index(r)
	h := min(gi, f.nh-1)
	g := &glyph{adv: float64(binary.BigEndian.Uint16(f.hmtx[4*h:])) / f.cap}
	for _, l := range f.outline(gi, 0) {
		for i := range l {
			l[i].X /= f.cap
			l[i].Y /= f.cap
		}
		g.loops = append(g.loops, l)
	}
	f.cache[r] = g
	return g
}

// Širina besedila v višinah velikih črk.
func textWidth(s string) float64 {
	if sysWidth != nil && !fnt.covers(s) {
		if w, ok := sysWidth(s); ok {
			return w
		}
	}
	w := 0.0
	for _, r := range s {
		w += fnt.get(r).adv
	}
	return w
}

// Pisave sistema za pisave, ki jih vgrajena DejaVu nima (kitajščina, hindijščina …);
// nastavi jih win_text.go. Širina je v višinah velikih črk kot pri textWidth.
var (
	sysText  func(m *Img, s string, x, y, h float64, c uint32) (float64, bool)
	sysWidth func(s string) (float64, bool)
)

// Ali vgrajena pisava pozna vse znake (presledki in nadzorni znaki ne štejejo).
func (f *fontT) covers(s string) bool {
	for _, r := range s {
		if r > 0x24F && r != '·' && r != '…' && r != '×' && r != '−' && r != 'Ø' && r != 'Δ' && r != '²' && f.index(r) == 0 {
			return false
		}
	}
	return true
}
