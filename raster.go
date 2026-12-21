// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Programski izris: brez OpenGL, zato napaka grafičnega gonilnika ne more vplivati na
// Raziskovalca. Izris je razdeljen na vodoravne pasove po jedrih procesorja.

import (
	"math"
	"runtime"
	"sync"
)

type Img struct {
	W, H int
	Pix  []uint32 // 0xAARRGGBB, vrstice od zgoraj navzdol

	zapis *Zapis // če ni nil, se namesto risanja zapišejo ukazi (zapis.go)
}

func newImg(w, h int) *Img { return &Img{W: w, H: h, Pix: make([]uint32, w*h)} }

func (m *Img) clear(c uint32) {
	for i := range m.Pix {
		m.Pix[i] = c
	}
}

func bands(h int, f func(y0, y1 int)) {
	n := min(runtime.GOMAXPROCS(0), 16)
	if h < 64 {
		n = 1
	}
	// Več pasov kot jeder, da se neenakomerno delo porazdeli.
	k := n * 3
	if n == 1 {
		k = 1
	}
	var wg sync.WaitGroup
	ch := make(chan int, k)
	for i := 0; i < k; i++ {
		ch <- i
	}
	close(ch)
	for w := 0; w < n; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				f(h*i/k, h*(i+1)/k)
			}
		}()
	}
	wg.Wait()
}

func blend(dst *uint32, c uint32, a float32) {
	if a <= 0 {
		return
	}
	k := uint32(min(a, 1)*256 + 0.5)
	d := *dst
	rb := ((d&0xFF00FF)*(256-k) + (c&0xFF00FF)*k) >> 8 & 0xFF00FF
	g := ((d&0x00FF00)*(256-k) + (c&0x00FF00)*k) >> 8 & 0x00FF00
	al := (d >> 24) + (255-(d>>24))*k>>8
	if k == 256 {
		al = 255
	}
	*dst = al<<24 | rb | g
}

// Zglajena črta širine w v pasu y0..y1.
func (m *Img) line(ax, ay, bx, by, w float32, c uint32, alpha float32, y0, y1 int) {
	if !clip(&ax, &ay, &bx, &by, -2, float32(y0)-2, float32(m.W)+2, float32(y1)+2) {
		return
	}
	if m.zapis != nil {
		m.zapis.N = append(m.zapis.N, zCrta, ax, ay, bx, by, w, float32(c&0xFFFFFF), alpha)
		return
	}
	dx, dy := bx-ax, by-ay
	l := float32(math.Hypot(float64(dx), float64(dy)))
	r := w/2 + 0.5
	if l < 0.01 {
		m.dot(ax, ay, max(w, 1.5), c, alpha, y0, y1)
		return
	}
	if abs32(dx) >= abs32(dy) {
		if dx < 0 {
			ax, ay, bx, by, dx, dy = bx, by, ax, ay, -dx, -dy
		}
		s := dy / dx
		k := dx / l // razdalja navpično -> pravokotno
		h := r / k
		x0, x1 := int(floor32(ax)), int(floor32(bx))
		for x := max(x0, 0); x <= min(x1, m.W-1); x++ {
			e := alpha
			if x == x0 || x == x1 {
				e *= max(0, min(float32(x+1), bx)-max(float32(x), ax))
			}
			yc := ay + (float32(x)+0.5-ax)*s
			for y := max(int(floor32(yc-h)), y0); y <= min(int(floor32(yc+h)), y1-1); y++ {
				d := abs32(float32(y)+0.5-yc) * k
				blend(&m.Pix[y*m.W+x], c, e*min(1, r-d))
			}
		}
		return
	}
	if dy < 0 {
		ax, ay, bx, by, dx, dy = bx, by, ax, ay, -dx, -dy
	}
	s := dx / dy
	k := dy / l
	h := r / k
	ya, yb := int(floor32(ay)), int(floor32(by))
	for y := max(ya, y0); y <= min(yb, y1-1); y++ {
		e := alpha
		if y == ya || y == yb {
			e *= max(0, min(float32(y+1), by)-max(float32(y), ay))
		}
		xc := ax + (float32(y)+0.5-ay)*s
		for x := max(int(floor32(xc-h)), 0); x <= min(int(floor32(xc+h)), m.W-1); x++ {
			d := abs32(float32(x)+0.5-xc) * k
			blend(&m.Pix[y*m.W+x], c, e*min(1, r-d))
		}
	}
}

func (m *Img) dot(x, y, w float32, c uint32, alpha float32, y0, y1 int) {
	if m.zapis != nil {
		m.zapis.N = append(m.zapis.N, zPika, x, y, w, float32(c&0xFFFFFF), alpha)
		return
	}
	r := w/2 + 0.5
	for j := max(int(y-r), y0); j <= min(int(y+r), y1-1); j++ {
		for i := max(int(x-r), 0); i <= min(int(x+r), m.W-1); i++ {
			d := float32(math.Hypot(float64(float32(i)+0.5-x), float64(float32(j)+0.5-y)))
			blend(&m.Pix[j*m.W+i], c, alpha*min(1, r-d))
		}
	}
}

func floor32(x float32) float32 { return float32(math.Floor(float64(x))) }
func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func clip(ax, ay, bx, by *float32, x0, y0, x1, y1 float32) bool {
	t0, t1 := float32(0), float32(1)
	dx, dy := *bx-*ax, *by-*ay
	for i := 0; i < 4; i++ {
		var p, q float32
		switch i {
		case 0:
			p, q = -dx, *ax-x0
		case 1:
			p, q = dx, x1-*ax
		case 2:
			p, q = -dy, *ay-y0
		case 3:
			p, q = dy, y1-*ay
		}
		if p == 0 {
			if q < 0 {
				return false
			}
			continue
		}
		r := q / p
		if p < 0 {
			t0 = max(t0, r)
		} else {
			t1 = min(t1, r)
		}
		if t0 > t1 {
			return false
		}
	}
	x, y := *ax, *ay
	if t1 < 1 {
		*bx, *by = x+t1*dx, y+t1*dy
	}
	if t0 > 0 {
		*ax, *ay = x+t0*dx, y+t0*dy
	}
	return true
}

// Polnjenje zank po sodo-lihem pravilu z glajenjem robov.
type filler struct {
	cov []float32
	xs  []float64
}

func (f *filler) fill(m *Img, loops [][]P2, c uint32, alpha float32, y0, y1 int) {
	if m.zapis != nil {
		m.zapis.polnilo(loops, c, alpha)
		return
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, l := range loops {
		for _, p := range l {
			lo, hi = min(lo, p.Y), max(hi, p.Y)
		}
	}
	a, b := max(int(math.Floor(max(lo, -1))), y0), min(int(math.Floor(min(hi, 1e6))), y1-1)
	if len(f.cov) < m.W+2 {
		f.cov = make([]float32, m.W+2)
	}
	const sub = 5
	for y := a; y <= b; y++ {
		x0, x1 := m.W, -1
		for s := 0; s < sub; s++ {
			sy := float64(y) + (float64(s)+0.5)/sub
			f.xs = f.xs[:0]
			for _, l := range loops {
				if len(l) < 2 {
					continue
				}
				p := l[len(l)-1]
				for _, q := range l {
					if (p.Y <= sy) != (q.Y <= sy) {
						f.xs = append(f.xs, p.X+(sy-p.Y)/(q.Y-p.Y)*(q.X-p.X))
					}
					p = q
				}
			}
			if len(f.xs) > 12 {
				sortFloats(f.xs)
			} else {
				for i := 1; i < len(f.xs); i++ {
					for j := i; j > 0 && f.xs[j] < f.xs[j-1]; j-- {
						f.xs[j], f.xs[j-1] = f.xs[j-1], f.xs[j]
					}
				}
			}
			for i := 0; i+1 < len(f.xs); i += 2 {
				u, v := max(f.xs[i], 0), min(f.xs[i+1], float64(m.W))
				if v <= u {
					continue
				}
				iu, iv := int(u), min(int(v), m.W-1)
				x0, x1 = min(x0, iu), max(x1, iv)
				if iu == iv {
					f.cov[iu] += float32(v-u) / sub
					continue
				}
				f.cov[iu] += float32(float64(iu+1)-u) / sub
				for x := iu + 1; x < iv; x++ {
					f.cov[x] += 1.0 / sub
				}
				f.cov[iv] += float32(v-float64(iv)) / sub
			}
		}
		for x := x0; x <= x1; x++ {
			if f.cov[x] > 0 {
				blend(&m.Pix[y*m.W+x], c, f.cov[x]*alpha)
				f.cov[x] = 0
			}
		}
	}
}

// Besedilo vmesnika; y je osnovna črta, h višina velikih črk.
func (m *Img) text(s string, x, y, h float64, c uint32) float64 {
	if z := m.zapis; z != nil {
		z.N = append(z.N, zNapis, float32(len(z.S)), float32(x), float32(y), float32(h), float32(c&0xFFFFFF))
		z.S = append(z.S, s)
		return x + textWidth(s)*h
	}
	if sysText != nil && !fnt.covers(s) {
		if x2, ok := sysText(m, s, x, y, h, c); ok {
			return x2
		}
	}
	var f filler
	for _, r := range s {
		g := fnt.get(r)
		loops := make([][]P2, len(g.loops))
		for i, l := range g.loops {
			loops[i] = make([]P2, len(l))
			for k, p := range l {
				loops[i][k] = P2{x + p.X*h, y - p.Y*h}
			}
		}
		f.fill(m, loops, c, 1, 0, m.H)
		x += g.adv * h
	}
	return x
}

func (m *Img) rect(x0, y0, x1, y1 int, c uint32, a float32) {
	if m.zapis != nil {
		m.zapis.N = append(m.zapis.N, zPravok, float32(x0), float32(y0), float32(x1), float32(y1), float32(c&0xFFFFFF), a)
		return
	}
	for y := max(y0, 0); y < min(y1, m.H); y++ {
		for x := max(x0, 0); x < min(x1, m.W); x++ {
			blend(&m.Pix[y*m.W+x], c, a)
		}
	}
}

// Zmanjšanje 2x s povprečenjem.
func (m *Img) half() *Img {
	o := newImg(m.W/2, m.H/2)
	bands(o.H, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			a, b := m.Pix[2*y*m.W:], m.Pix[(2*y+1)*m.W:]
			for x := 0; x < o.W; x++ {
				p, q, r, s := a[2*x], a[2*x+1], b[2*x], b[2*x+1]
				o.Pix[y*o.W+x] = avg4(p, q, r, s)
			}
		}
	})
	return o
}

func avg4(p, q, r, s uint32) uint32 {
	const m = 0x00FF00FF
	lo := ((p&m + q&m + r&m + s&m + 0x00020002) >> 2) & m
	hi := ((p>>8&m + q>>8&m + r>>8&m + s>>8&m + 0x00020002) >> 2) & m
	return hi<<8 | lo
}
