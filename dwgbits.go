// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: branje po bitih in zgradba datoteke. Napisano po javni specifikaciji
// Open Design Alliance »Open Design Specification for .dwg files« (različica 5.4.1).

import (
	"encoding/binary"
	"errors"
	"math"
	"unicode/utf16"
)

// Različice zapisa DWG.
const (
	dR13  = 1012
	dR14  = 1014
	dR15  = 1015 // 2000
	dR18  = 1018 // 2004
	dR21  = 1021 // 2007
	dR24  = 1024 // 2010
	dR27  = 1027 // 2013
	dR32  = 1032 // 2018
	dwgMx = 1 << 30
)

var errDWG = errors.New("pokvarjena datoteka DWG")

// bits bere podatke po bitih (najpomembnejši bit bajta prvi). Ob branju čez konec sproži
// panic(errDWG), ki ga ujame dwgRead.
type bits struct {
	d   []byte
	p   int // položaj v bitih
	ver int
	str *bits // tok besedil (R2007+), sicer nil
}

func (b *bits) need(n int) {
	if n < 0 || b.p+n > len(b.d)*8 {
		panic(errDWG)
	}
}

func (b *bits) b() int {
	b.need(1)
	v := int(b.d[b.p>>3]>>(7-uint(b.p&7))) & 1
	b.p++
	return v
}

func (b *bits) bb() int { return b.b()<<1 | b.b() }

func (b *bits) b3() int {
	v := 0
	for i := 0; i < 3; i++ {
		v = v<<1 | b.b()
		if v&1 == 0 {
			break
		}
	}
	return v
}

func (b *bits) rc() byte {
	b.need(8)
	i, s := b.p>>3, uint(b.p&7)
	v := b.d[i] << s
	if s != 0 {
		v |= b.d[i+1] >> (8 - s)
	}
	b.p += 8
	return v
}

func (b *bits) bytes(n int) []byte {
	if n < 0 || n > len(b.d) {
		panic(errDWG)
	}
	b.need(n * 8)
	o := make([]byte, n)
	if b.p&7 == 0 {
		copy(o, b.d[b.p>>3:])
		b.p += n * 8
		return o
	}
	for i := range o {
		o[i] = b.rc()
	}
	return o
}

func (b *bits) rs() uint16 { v := b.bytes(2); return binary.LittleEndian.Uint16(v) }
func (b *bits) rl() uint32 { v := b.bytes(4); return binary.LittleEndian.Uint32(v) }
func (b *bits) rd() float64 {
	v := b.bytes(8)
	return math.Float64frombits(binary.LittleEndian.Uint64(v))
}

func (b *bits) bs() int {
	switch b.bb() {
	case 0:
		return int(int16(b.rs()))
	case 1:
		return int(b.rc())
	case 2:
		return 0
	}
	return 256
}

func (b *bits) bl() int {
	switch b.bb() {
	case 0:
		return int(int32(b.rl()))
	case 1:
		return int(b.rc())
	}
	return 0
}

// BLL: dolžina v bajtih je v vzorcih vedno zapisana s točno tremi biti.
func (b *bits) bll() int64 {
	n := b.b()<<2 | b.b()<<1 | b.b()
	var v uint64
	for i := 0; i < n; i++ {
		v |= uint64(b.rc()) << (8 * i)
	}
	return int64(v)
}

func (b *bits) bd() float64 {
	switch b.bb() {
	case 0:
		return b.rd()
	case 1:
		return 1
	case 2:
		return 0
	}
	panic(errDWG)
}

// BitDouble With Default.
func (b *bits) dd(def float64) float64 {
	switch b.bb() {
	case 0:
		return def
	case 1:
		u := math.Float64bits(def)
		v := b.bytes(4)
		u = u&^0xFFFFFFFF | uint64(binary.LittleEndian.Uint32(v))
		return math.Float64frombits(u)
	case 2:
		u := math.Float64bits(def)
		v := b.bytes(6)
		u = u&^0xFFFF00000000 | uint64(binary.LittleEndian.Uint16(v))<<32
		u = u&^0xFFFFFFFF | uint64(binary.LittleEndian.Uint32(v[2:]))
		return math.Float64frombits(u)
	}
	return b.rd()
}

func (b *bits) p2r() P3 { return P3{b.rd(), b.rd(), 0} }
func (b *bits) p3d() P3 { return P3{b.bd(), b.bd(), b.bd()} }
func (b *bits) p2d() P3 { return P3{b.bd(), b.bd(), 0} }

// Bit Extrusion.
func (b *bits) be() P3 {
	if b.ver >= dR15 && b.b() == 1 {
		return P3{0, 0, 1}
	}
	return b.p3d()
}

// Bit Thickness.
func (b *bits) bt() float64 {
	if b.ver >= dR15 && b.b() == 1 {
		return 0
	}
	return b.bd()
}

// Modularni znak (bajtno poravnan ali ne, bere po 8 bitov).
func (b *bits) mc() int {
	v, s := 0, 0
	for i := 0; i < 5; i++ {
		c := int(b.rc())
		if c&0x80 == 0 {
			neg := c&0x40 != 0
			v |= (c & 0x3F) << s
			if neg {
				v = -v
			}
			return v
		}
		v |= (c & 0x7F) << s
		s += 7
	}
	panic(errDWG)
}

// Modularni znak brez predznaka (velikost toka ročic pri R2010+).
func (b *bits) umc() int {
	v, s := 0, 0
	for i := 0; i < 9; i++ {
		c := int(b.rc())
		v |= (c & 0x7F) << s
		if c&0x80 == 0 {
			return v
		}
		s += 7
	}
	panic(errDWG)
}

func (b *bits) ms() int {
	v, s := 0, 0
	for i := 0; i < 4; i++ {
		w := int(b.rs())
		v |= (w & 0x7FFF) << s
		if w&0x8000 == 0 {
			return v
		}
		s += 15
	}
	panic(errDWG)
}

// Ročica (handle): koda, dolžina, bajti (najpomembnejši prvi).
type href struct {
	code int
	v    uint64
}

func (b *bits) h() href {
	c := b.rc()
	n := int(c & 15)
	var v uint64
	for i := 0; i < n; i++ {
		v = v<<8 | uint64(b.rc())
	}
	return href{int(c >> 4), v}
}

// Absolutna vrednost ročice glede na ročico objekta, ki jo vsebuje.
func (r href) abs(own uint64) uint64 {
	switch r.code {
	case 6:
		return own + 1
	case 8:
		return own - 1
	case 0xA:
		return own + r.v
	case 0xC:
		return own - r.v
	}
	return r.v
}

// Besedilo: do R2004 v kodni strani risbe, od R2007 UTF-16 v toku besedil.
func (b *bits) tv() string {
	if b.ver >= dR21 {
		s := b.str
		if s == nil {
			return ""
		}
		n := s.bs()
		if n <= 0 {
			return ""
		}
		raw := s.bytes(2 * n)
		u := make([]uint16, n)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(raw[2*i:])
		}
		for len(u) > 0 && u[len(u)-1] == 0 {
			u = u[:len(u)-1]
		}
		return string(utf16.Decode(u))
	}
	n := b.bs()
	if n <= 0 {
		return ""
	}
	raw := b.bytes(n)
	for len(raw) > 0 && raw[len(raw)-1] == 0 {
		raw = raw[:len(raw)-1]
	}
	return string(raw)
}

// Barva: do R2000 indeks; od R2004 v entitetah ENC (indeks, RGB, prosojnost).
type dcol struct {
	idx  int
	rgb  int // -1, če ni
	book bool
}

func (b *bits) cmc() dcol {
	c := dcol{idx: b.bs(), rgb: -1}
	if b.ver >= dR18 {
		v := b.bl()
		if uint32(v)>>24 == 0xC2 {
			c.rgb = v & 0xFFFFFF
		} else if uint32(v)>>24 == 0xC3 {
			c.idx = v & 0xFF
		}
		f := b.rc()
		if f&1 != 0 {
			b.tv()
		}
		if f&2 != 0 {
			b.tv()
		}
	}
	return c
}

func (b *bits) enc() dcol {
	if b.ver < dR18 {
		return dcol{idx: b.bs(), rgb: -1}
	}
	v := b.bs()
	c := dcol{idx: v & 0x1FF, rgb: -1}
	switch {
	case v&0x4000 != 0:
		// Barva iz knjige: v vzorcih RGB ni zapisan (je v objektu barve);
		// uporabimo približni indeks.
		c.book = true
		c.idx = v & 0xFF
	case v&0x8000 != 0:
		c.rgb = b.bl() & 0xFFFFFF
		c.idx = 0
	}
	if v&0x2000 != 0 {
		b.bl()
	}
	return c
}

// Vrsta objekta.
func (b *bits) ot() int {
	if b.ver < dR24 {
		return b.bs()
	}
	switch b.bb() {
	case 0:
		return int(b.rc())
	case 1:
		return int(b.rc()) + 0x1F0
	}
	return int(b.rs())
}
