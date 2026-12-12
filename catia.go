// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// CATIA V5 (.CATPart): prikazna mreža, ki jo CATIA shrani v datoteko.
//
// Zapis je opisan v javni specifikaciji projekta cadmpeg (docs/formats/catia.md,
// CC-BY-4.0, §3.2–3.4, §5.3, §5.4.2). Uporabljamo samo del: v vgnezdenem vsebniku
// V5_CFV2 je tok MainDataStream; v njem so tabele točk za prikaz (oznaka ff ff 02 00 01 ff,
// koordinate v mm) in za vsako ploskev zapis trim, ki je mreža trikotnikov (posamezni,
// trakovi, pahljače) z indeksi v tabelo točk. Natančne geometrije (B-rep) ne beremo.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"sort"
)

// Logični tokovi vgnezdenega vsebnika po imenih (§3.2, §3.4).
func catiaStreams(d []byte) map[string][][]byte {
	out := map[string][][]byte{}
	in := bytes.Index(d[min(len(d), 8):], []byte("V5_CFV2\x00"))
	if in < 0 {
		return out
	}
	in += 8
	if in+16 > len(d) {
		return out
	}
	be := binary.BigEndian
	A, B := int(be.Uint32(d[in+8:])), int(be.Uint32(d[in+12:]))
	dir := in + A
	if A <= 0 || B <= 0 || dir+B > len(d) || dir < 0 || !bytes.HasPrefix(d[dir:], []byte("CATIA_V5 CB0001\x00")) {
		return out
	}
	reg := d[dir : dir+B]
	type ext struct{ po, pl, lo int }
	for ds := 3; ds+0x54 <= len(reg); ds++ {
		L := int(be.Uint32(reg[ds+0xc:]))
		k := int(be.Uint32(reg[ds+0x50:]))
		if k == 0 || k > 10000 || ds+0x54+20*k > len(reg) || L <= 0 || L > len(d) {
			continue
		}
		ex := make([]ext, k)
		for j := range ex {
			r := reg[ds+0x54+20*j:]
			ex[j] = ext{int(be.Uint32(r)), int(be.Uint32(r[4:])), int(be.Uint32(r[12:]))}
			if int(be.Uint32(r[8:])) != ex[j].pl {
				ex = nil
				break
			}
		}
		if ex == nil {
			continue
		}
		sort.Slice(ex, func(a, b int) bool { return ex[a].lo < ex[b].lo })
		cum, ok := 0, true
		for _, e := range ex {
			if e.pl <= 0 || e.lo != cum || e.po < 0 || in+e.po+e.pl > len(d) {
				ok = false
				break
			}
			cum += e.pl
		}
		if !ok || cum != L {
			continue
		}
		name := ""
		if reg[ds-3] == 0 && reg[ds-2] == 0 && reg[ds-1] == 0 {
			j := ds - 3
			var s []byte
			for j-2 >= 0 && reg[j-2] >= 32 && reg[j-2] < 127 && reg[j-1] == 0 {
				s = append(s, reg[j-2])
				j -= 2
			}
			for a, b := 0, len(s)-1; a < b; a, b = a+1, b-1 {
				s[a], s[b] = s[b], s[a]
			}
			name = string(s)
		} else {
			var s []byte
			for j := ds + 0x10; j+1 < len(reg) && reg[j] >= 32 && reg[j] < 127 && reg[j+1] == 0; j += 2 {
				s = append(s, reg[j])
			}
			name = string(s)
		}
		data := make([]byte, 0, L)
		for _, e := range ex {
			data = append(data, d[in+e.po:in+e.po+e.pl]...)
		}
		out[name] = append(out[name], data)
	}
	return out
}

type catTable struct {
	at  int
	pts []Vec3
}

// Tabela točk za prikaz (§5.4.2), način 1 (surove) ali 0 (stisnjene).
func catiaTable(x []byte, h int) ([]Vec3, bool) {
	le := binary.LittleEndian
	// ff ff 02 00 01, count(entries), count(secondary), 00 00 00, mode; count() je bajt
	// ali ff + u32 (manjši deli zapišejo število v enem bajtu).
	n, p, ok := catCount(x, h+5)
	if !ok {
		return nil, false
	}
	if _, p, ok = catCount(x, p); !ok || p+4 > len(x) || x[p] != 0 || x[p+1] != 0 || x[p+2] != 0 {
		return nil, false
	}
	mode := x[p+3]
	p += 4
	if n <= 0 || n > 50_000_000 {
		return nil, false
	}
	f := func(q int) float32 { return math.Float32frombits(le.Uint32(x[q:])) }
	pts := make([]Vec3, n)
	switch mode {
	case 1:
		if p+12*n > len(x) {
			return nil, false
		}
		for k := range pts {
			pts[k] = Vec3{f(p + 12*k), f(p + 12*k + 4), f(p + 12*k + 8)}
		}
	case 0:
		nc := (n + 3) / 4
		if p+nc+1 > len(x) {
			return nil, false
		}
		ctrl := x[p : p+nc]
		sc, q, ok := catCount(x, p+nc)
		if !ok {
			return nil, false
		}
		if sc < 0 || q+4*sc > len(x) {
			return nil, false
		}
		used := 0
		read := func() (float32, bool) {
			if used >= sc {
				return 0, false
			}
			used++
			return f(q + 4*(used-1)), true
		}
		var prev Vec3
		for k := range pts {
			c := ctrl[k/4] >> (2 * (k % 4)) & 3
			r, ok := prev, true
			var a, b, cc bool
			switch c {
			case 0:
				r.X, a = read()
				r.Y, b = read()
				r.Z, cc = read()
				ok = a && b && cc
			case 2:
				r.Z, ok = read()
			case 3:
				r.Y, a = read()
				r.Z, b = read()
				ok = a && b
			}
			if !ok {
				return nil, false
			}
			pts[k], prev = r, r
		}
		if used != sc {
			return nil, false
		}
	default:
		return nil, false
	}
	for _, v := range pts {
		if !finite32(v.X) || !finite32(v.Y) || !finite32(v.Z) || math.Abs(float64(v.X))+math.Abs(float64(v.Y))+math.Abs(float64(v.Z)) > 1e8 {
			return nil, false
		}
	}
	return pts, true
}

func finite32(f float32) bool { return f == f && f-f == 0 }

type catPacket struct {
	tris [][3]uint32
	maxH uint32
}

func catCount(x []byte, p int) (int, int, bool) {
	if p >= len(x) {
		return 0, p, false
	}
	if x[p] == 0xff {
		if p+5 > len(x) {
			return 0, p, false
		}
		return int(binary.LittleEndian.Uint32(x[p+1:])), p + 5, true
	}
	return int(x[p]), p + 1, true
}

// En zapis trim (§5.3): mreža trikotnikov ene ploskve.
func catiaPacket(x []byte, p, w int, k16 bool) (catPacket, int, bool) {
	var pk catPacket
	if p+2 > len(x) || x[p] != 0x01 || x[p+1]&0xf0 != 0x40 {
		return pk, p, false
	}
	kind := x[p+1]
	p += 2
	var A, B, C int
	ok := true
	if kind&1 != 0 {
		if A, p, ok = catCount(x, p); !ok {
			return pk, p, false
		}
	}
	if kind&2 != 0 {
		if B, p, ok = catCount(x, p); !ok {
			return pk, p, false
		}
	}
	if kind&4 != 0 {
		if C, p, ok = catCount(x, p); !ok {
			return pk, p, false
		}
	}
	if p+5 > len(x) || x[p] != 0xff {
		return pk, p, false
	}
	N := int(binary.LittleEndian.Uint32(x[p+1:]))
	p += 5
	if N <= 0 || N > 20_000_000 || A > N || B+C > N {
		return pk, p, false
	}
	if kind&8 != 0 {
		p += 12
	}
	K := make([]int, 0, B+C)
	if kind == 0x42 && B == 2 && C == 0 && N <= 510 && p+2 <= len(x) && int(x[p])+int(x[p+1]) == N {
		K = append(K, int(x[p]), int(x[p+1]))
		p += 2
	} else {
		for i := 0; i < B+C; i++ {
			var k int
			if k16 && w == 2 {
				if p+2 > len(x) {
					return pk, p, false
				}
				k = int(binary.BigEndian.Uint16(x[p:]))
				p += 2
			} else if k, p, ok = catCount(x, p); !ok {
				return pk, p, false
			}
			K = append(K, k)
		}
	}
	s := 3 * A
	for _, k := range K {
		s += k
	}
	if s != N || p+w*N > len(x) {
		return pk, p, false
	}
	H := make([]uint32, N)
	for i := range H {
		var v uint32
		for j := 0; j < w; j++ {
			v = v<<8 | uint32(x[p+w*i+j])
		}
		H[i] = v
		pk.maxH = max(pk.maxH, v)
	}
	p += w * N
	q := 0
	for i := 0; i < A; i++ {
		pk.tris = append(pk.tris, [3]uint32{H[q], H[q+1], H[q+2]})
		q += 3
	}
	for _, k := range K[:B] {
		st := H[q : q+k]
		q += k
		for i := 0; i+2 < k; i++ {
			if i%2 == 0 {
				pk.tris = append(pk.tris, [3]uint32{st[i], st[i+1], st[i+2]})
			} else {
				pk.tris = append(pk.tris, [3]uint32{st[i+1], st[i], st[i+2]})
			}
		}
	}
	for _, k := range K[B:] {
		st := H[q : q+k]
		q += k
		for i := 1; i+1 < k; i++ {
			pk.tris = append(pk.tris, [3]uint32{st[0], st[i], st[i+1]})
		}
	}
	return pk, p, true
}

func readCATIA(d []byte) (*Mesh, error) {
	st := catiaStreams(d)
	var x []byte
	for _, s := range st["MainDataStream"] {
		if len(s) > len(x) {
			x = s
		}
	}
	if x == nil {
		return nil, errors.New("v datoteki ni ploskev")
	}
	var tabs []catTable
	mk := []byte{0xff, 0xff, 0x02, 0x00, 0x01}
	for p := 0; ; {
		h := bytes.Index(x[p:], mk)
		if h < 0 {
			break
		}
		h += p
		if pts, ok := catiaTable(x, h); ok {
			tabs = append(tabs, catTable{h, pts})
		}
		p = h + 1
	}
	if len(tabs) == 0 {
		return nil, errors.New("v datoteki ni ploskev")
	}
	m := &Mesh{}
	// Najdaljše zaporedne verige zapisov trim; vsaka uporablja zadnjo tabelo pred seboj,
	// ki ima dovolj točk.
	for st := 0; st+2 < len(x); {
		if x[st] != 0x01 || x[st+1]&0xf0 != 0x40 {
			st++
			continue
		}
		var best []catPacket
		end := st
		for _, w := range []int{2, 1, 3} {
			for _, k16 := range []bool{false, true} {
				p := st
				var ch []catPacket
				for len(ch) < 1_000_000 {
					pk, q, ok := catiaPacket(x, p, w, k16)
					if !ok {
						break
					}
					ch = append(ch, pk)
					p = q
				}
				if len(ch) > 0 && p > end {
					best, end = ch, p
				}
			}
		}
		if len(best) < 2 {
			st++
			continue
		}
		var mh uint32
		for _, pk := range best {
			mh = max(mh, pk.maxH)
		}
		var tb []Vec3
		for _, t := range tabs {
			if t.at < st && uint32(len(t.pts)) > mh {
				tb = t.pts
			}
		}
		if tb != nil {
			for _, pk := range best {
				for _, t := range pk.tris {
					m.addTri(tb[t[0]], tb[t[1]], tb[t[2]], [3]uint32{defaultColor, defaultColor, defaultColor})
				}
			}
		}
		st = end
	}
	m.Col = nil
	if len(m.Tri) == 0 {
		return nil, errors.New("v datoteki ni ploskev")
	}
	return m, nil
}
