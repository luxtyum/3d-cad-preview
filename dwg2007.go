// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: zgradba datoteke R2007 (AC1021), specifikacija ODA 5.4.1, poglavje 5.
// Glava, sistemske in podatkovne strani so zaščitene s kodo Reed-Solomon; popravljanja
// napak ne potrebujemo, zato bajte samo razpletemo in vzamemo podatkovni del.

import "encoding/binary"

// Razpletanje kode Reed-Solomon: n blokov po 255 bajtov, od katerih je k podatkovnih.
func rsData(d []byte, n, k int, interleaved bool) []byte {
	out := make([]byte, 0, n*k)
	if !interleaved {
		return append(out, dsub(d, 0, n*k)...)
	}
	need := n * 255
	if need > len(d) {
		panic(errDWG)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < k; j++ {
			out = append(out, d[j*n+i])
		}
	}
	return out
}

// Razpakiranje R2007 (poglavje 5.10).
func dwgInflate21(src []byte, size int) []byte {
	if size < 0 || size > 1<<28 {
		panic(errDWG)
	}
	dst := make([]byte, 0, size)
	si := 0
	rd := func() byte {
		if si >= len(src) {
			panic(errDWG)
		}
		si++
		return src[si-1]
	}
	length := 0
	op := src[0]
	if op>>4 == 2 {
		// Na vzorcu: po prvem bajtu se preskočita še dva, dolžina je v četrtem.
		si = 3
		length = int(rd() & 7)
	}
	instr := func() (off, n int) {
		switch op >> 4 {
		case 0:
			n = int(op&0xf) + 0x13
			off = int(rd())
			op = rd()
			n += int(op>>3) & 0x10
			off += (int(op&0x78) << 5) + 1
		case 1:
			n = int(op&0xf) + 3
			off = int(rd())
			op = rd()
			off += (int(op&0xf8) << 5) + 1
		case 2:
			off = int(rd())
			off |= int(rd()) << 8
			n = int(op & 7)
			if op&8 == 0 {
				op = rd()
				n += int(op & 0xf8)
			} else {
				off++
				n += int(rd()) << 3
				op = rd()
				n += (int(op&0xf8) << 8) + 0x100
			}
		default:
			n = int(op >> 4)
			off = int(op & 15)
			op = rd()
			off += (int(op&0xf8) << 1) + 1
		}
		return
	}
	for si < len(src) {
		if length == 0 {
			if si == 0 {
				op = rd()
			}
			length = int(op) + 8
			if length == 0x17 {
				n := int(rd())
				length += n
				if n == 0xff {
					for {
						n = int(rd()) | int(rd())<<8
						length += n
						if n != 0xffff {
							break
						}
					}
				}
			}
		}
		if si+length > len(src) || len(dst)+length > size {
			panic(errDWG)
		}
		dst = lit21(dst, src[si:si+length])
		si += length
		length = 0
		if si >= len(src) {
			break
		}
		// Ena ali več kopij iz že razpakiranih podatkov.
		op = rd()
		off, n := instr()
		for {
			if off > len(dst) || off <= 0 || len(dst)+n > size {
				panic(errDWG)
			}
			for i := 0; i < n; i++ {
				dst = append(dst, dst[len(dst)-off])
			}
			length = int(op & 7)
			if length != 0 || si >= len(src) {
				break
			}
			op = rd()
			if op>>4 == 0 {
				break
			}
			if op>>4 == 15 {
				op &= 15
			}
			off, n = instr()
		}
	}
	for len(dst) < size {
		dst = append(dst, 0)
	}
	return dst
}

// Dobesedno kopiranje: bajti so v bloku po 32 in v ostanku premešani (tabela v 5.10.1).
var lit21Order = func() [33][]int {
	var t [33][]int
	// Podblok dolžine n se kopira s funkcijo za n bajtov (tabela velja rekurzivno).
	seq := func(parts ...[2]int) []int {
		var r []int
		for _, p := range parts {
			for i := 0; i < p[0]; i++ {
				k := i
				if p[0] > 1 {
					k = t[p[0]][i]
				}
				r = append(r, p[1]+k)
			}
		}
		return r
	}
	t[1] = seq([2]int{1, 0})
	t[2] = seq([2]int{1, 1}, [2]int{1, 0})
	t[3] = seq([2]int{1, 2}, [2]int{1, 1}, [2]int{1, 0})
	t[4] = []int{0, 1, 2, 3}
	t[5] = seq([2]int{1, 4}, [2]int{4, 0})
	t[6] = seq([2]int{1, 5}, [2]int{4, 1}, [2]int{1, 0})
	t[7] = seq([2]int{2, 5}, [2]int{4, 1}, [2]int{1, 0})
	t[8] = seq([2]int{4, 0}, [2]int{4, 4})
	t[9] = seq([2]int{1, 8}, [2]int{8, 0})
	t[10] = seq([2]int{1, 9}, [2]int{8, 1}, [2]int{1, 0})
	t[11] = seq([2]int{2, 9}, [2]int{8, 1}, [2]int{1, 0})
	t[12] = seq([2]int{4, 8}, [2]int{8, 0})
	t[13] = seq([2]int{1, 12}, [2]int{4, 8}, [2]int{8, 0})
	t[14] = seq([2]int{1, 13}, [2]int{4, 9}, [2]int{8, 1}, [2]int{1, 0})
	t[15] = seq([2]int{2, 13}, [2]int{4, 9}, [2]int{8, 1}, [2]int{1, 0})
	t[16] = seq([2]int{8, 8}, [2]int{8, 0})
	t[17] = seq([2]int{8, 9}, [2]int{1, 8}, [2]int{8, 0})
	t[18] = seq([2]int{1, 17}, [2]int{16, 1}, [2]int{1, 0})
	t[19] = seq([2]int{3, 16}, [2]int{16, 0})
	t[20] = seq([2]int{4, 16}, [2]int{16, 0})
	t[21] = seq([2]int{1, 20}, [2]int{4, 16}, [2]int{16, 0})
	t[22] = seq([2]int{2, 20}, [2]int{4, 16}, [2]int{16, 0})
	t[23] = seq([2]int{3, 20}, [2]int{4, 16}, [2]int{16, 0})
	t[24] = seq([2]int{8, 16}, [2]int{16, 0})
	t[25] = seq([2]int{8, 17}, [2]int{1, 16}, [2]int{16, 0})
	t[26] = seq([2]int{1, 25}, [2]int{8, 17}, [2]int{1, 16}, [2]int{16, 0})
	t[27] = seq([2]int{2, 25}, [2]int{8, 17}, [2]int{1, 16}, [2]int{16, 0})
	t[28] = seq([2]int{4, 24}, [2]int{8, 16}, [2]int{16, 0})
	t[29] = seq([2]int{1, 28}, [2]int{4, 24}, [2]int{8, 16}, [2]int{16, 0})
	t[30] = seq([2]int{2, 28}, [2]int{4, 24}, [2]int{8, 16}, [2]int{16, 0})
	t[31] = seq([2]int{1, 30}, [2]int{4, 26}, [2]int{8, 18}, [2]int{16, 2}, [2]int{2, 0})
	t[32] = seq([2]int{16, 16}, [2]int{16, 0})
	return t
}()

func lit21(dst, s []byte) []byte {
	for len(s) >= 32 {
		for _, i := range lit21Order[32] {
			dst = append(dst, s[i])
		}
		s = s[32:]
	}
	if n := len(s); n > 0 {
		for _, i := range lit21Order[n] {
			dst = append(dst, s[i])
		}
	}
	return dst
}

// Sistemska stran: podatki ponovljeni »factor«-krat, kodirani RS(255,239) in prepleteni.
func (f *dwgFile) sysPage21(d []byte, at, comp, size, factor int) []byte {
	if comp <= 0 || size <= 0 || factor <= 0 || factor > 1000 || size > 1<<26 {
		panic(errDWG)
	}
	aligned := (comp + 7) &^ 7
	n := (aligned*factor + 238) / 239
	raw := rsData(dsub(d, at, n*255), n, 239, true)
	data := dsub(raw, 0, comp)
	if comp < size {
		f.take(size)
		return dwgInflate21(data, size)
	}
	return data
}

func (f *dwgFile) open2007(d []byte) {
	h := rsData(dsub(d, 0x80, 3*255), 3, 239, true)
	cl := int(int32(binary.LittleEndian.Uint32(h[0x18:])))
	var fh []byte
	if cl < 0 {
		fh = dsub(h, 0x20, -cl)
	} else {
		fh = dwgInflate21(dsub(h, 0x20, cl), 0x110)
	}
	q := func(o int) int { return le64(fh, o) }
	// Strani (poglavje 5.2): pari velikost, ID.
	pm := f.sysPage21(d, 0x480+q(0x38), q(0x50), q(0x58), q(0x18))
	type pg struct{ off, size int }
	pages := map[int]pg{}
	off := 0
	for p := 0; p+16 <= len(pm); p += 16 {
		size := le64(pm, p)
		id := int(int64(binary.LittleEndian.Uint64(pm[p+8:])))
		if id < 0 {
			id = -id
		}
		if size < 0 || size > len(d) {
			break
		}
		pages[id] = pg{off, size}
		off += size
	}
	sp, ok := pages[q(0xC0)]
	if !ok {
		panic(errDWG)
	}
	sm := f.sysPage21(d, 0x480+sp.off, q(0xB0), q(0xC8), q(0xD8))
	f.secs = map[string][]byte{}
	for p := 0; p+64 <= len(sm); {
		dataSize, nameLen, enc, np := le64(sm, p), le64(sm, p+0x20), le64(sm, p+0x30), le64(sm, p+0x38)
		p += 0x40
		// Dolžina imena je v vzorcih v bajtih, skupaj z zaključnima ničlama.
		if dataSize < 0 || dataSize > 1<<28 || nameLen < 0 || nameLen > 256 || np < 0 || np > 1<<16 {
			panic(errDWG)
		}
		var name []rune
		for i := 0; i+1 < nameLen; i += 2 {
			if c := binary.LittleEndian.Uint16(dsub(sm, p+i, 2)); c != 0 {
				name = append(name, rune(c))
			}
		}
		p += nameLen
		f.take(dataSize)
		buf := make([]byte, dataSize)
		for i := 0; i < np; i++ {
			po, id, usize, csize := le64(sm, p), le64(sm, p+16), le64(sm, p+24), le64(sm, p+32)
			p += 56
			pg, ok := pages[id]
			if !ok || csize <= 0 || usize <= 0 || usize > 1<<24 {
				continue
			}
			aligned := (csize + 7) &^ 7
			n := (aligned + 250) / 251
			raw := rsData(dsub(d, 0x480+pg.off, n*255), n, 251, enc == 4)
			data := dsub(raw, 0, csize)
			if csize < usize {
				f.take(usize)
				data = dwgInflate21(data, usize)
			}
			if po >= 0 && po < len(buf) {
				copy(buf[po:], data)
			}
		}
		f.secs[string(name)] = buf
	}
	f.objs = f.secs["AcDb:AcDbObjects"]
	f.hdr = f.secs["AcDb:Header"]
	if c := f.secs["AcDb:Classes"]; c != nil {
		f.readClasses(c)
	}
	hs := f.secs["AcDb:Handles"]
	if f.objs == nil || hs == nil {
		panic(errDWG)
	}
	f.readMap(hs, 0)
}
