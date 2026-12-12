// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: vsebnik datoteke (odseki R13–R15, strani in stiskanje R2004+,
// tabela objektov). Po specifikaciji Open Design Alliance 5.4.1, poglavja 3, 4, 6–8, 10, 23.

import (
	"encoding/binary"
	"strconv"
	"strings"
)

type dwgFile struct {
	ver     int
	maint   int
	objs    []byte            // podatki objektov (R13–R15: cela datoteka)
	omap    map[uint64]int    // ročica → odmik v objs
	classes map[int]string    // vrsta (≥ 500) → ime DXF
	secs    map[string][]byte // odseki R2004+
	hdr     []byte            // glava risbe (spremenljivke)
	used    int               // porabljen pomnilnik za razpakirane podatke
	lim     int               // največ dovoljeno (pokvarjena datoteka ne sme zahtevati GB)
}

func dwgVersion(d []byte) int {
	if len(d) < 6 || string(d[:4]) != "AC10" {
		return 0
	}
	v, err := strconv.Atoi(string(d[2:6]))
	if err != nil {
		return 0
	}
	return v
}

func le32(d []byte, o int) int {
	if o < 0 || o+4 > len(d) {
		panic(errDWG)
	}
	return int(int32(binary.LittleEndian.Uint32(d[o:])))
}

func le64(d []byte, o int) int {
	if o < 0 || o+8 > len(d) {
		panic(errDWG)
	}
	v := binary.LittleEndian.Uint64(d[o:])
	if v > dwgMx*4 {
		panic(errDWG)
	}
	return int(v)
}

func dsub(d []byte, a, n int) []byte {
	if a < 0 || n < 0 || a+n > len(d) {
		panic(errDWG)
	}
	return d[a : a+n]
}

// ---------------------------------------------------------------- R13–R15

func (f *dwgFile) openR15(d []byte) {
	n := le32(d, 0x15)
	if n < 3 || n > 10 {
		panic(errDWG)
	}
	type rec struct{ at, size int }
	recs := map[int]rec{}
	for i := 0; i < n; i++ {
		o := 0x19 + i*9
		r := int(dsub(d, o, 1)[0])
		recs[r] = rec{le32(d, o+1), le32(d, o+5)}
	}
	f.objs = d
	if r, ok := recs[0]; ok {
		f.hdr = dsub(d, r.at, r.size)
	}
	if r, ok := recs[1]; ok {
		f.readClasses(dsub(d, r.at, r.size))
	}
	r, ok := recs[2]
	if !ok {
		panic(errDWG)
	}
	f.readMap(dsub(d, r.at, r.size), 0)
}

// ---------------------------------------------------------------- R2004+

var dwgMagic = func() []byte {
	b := make([]byte, 0x100)
	s := uint32(1)
	for i := range b {
		s = s*0x343fd + 0x269ec3
		b[i] = byte(s >> 16)
	}
	return b
}()

// Razpakiranje (različica LZ77 iz R2004, poglavje 4.7).
func dwgInflate(src []byte, size int) []byte {
	if size < 0 || size > dwgMx {
		panic(errDWG)
	}
	dst := make([]byte, 0, size)
	p := 0
	get := func() int {
		if p >= len(src) {
			panic(errDWG)
		}
		p++
		return int(src[p-1])
	}
	litLen := func(c int) int {
		if c == 0 {
			n := 0x0F
			for {
				c = get()
				if c != 0 {
					return n + c + 3
				}
				n += 0xFF
			}
		}
		return c + 3
	}
	long := func() int {
		n := 0
		for {
			c := get()
			if c != 0 {
				return n + c
			}
			n += 0xFF
		}
	}
	lit := func(n int) {
		if p+n > len(src) || len(dst)+n > size {
			panic(errDWG)
		}
		dst = append(dst, src[p:p+n]...)
		p += n
	}
	// Začetni niz neposrednih bajtov.
	op := get()
	if op&0xF0 == 0 {
		lit(litLen(op))
		op = get()
	}
	for {
		var cnt, off, lc int
		twoByte := func() {
			a := get()
			off = a>>2 | get()<<6
			lc = a & 3
		}
		switch {
		case op == 0x11:
			return dst
		case op == 0x10:
			cnt = long() + 9
			twoByte()
			off += 0x3FFF
		case op >= 0x12 && op <= 0x1F:
			cnt = op&0x0F + 2
			twoByte()
			off += 0x3FFF
		case op == 0x20:
			cnt = long() + 0x21
			twoByte()
		case op >= 0x21 && op <= 0x3F:
			cnt = op - 0x1E
			twoByte()
		case op >= 0x40:
			cnt = op>>4 - 1
			o2 := get()
			off = o2<<2 | (op&0x0C)>>2
			lc = op & 3
		default:
			panic(errDWG)
		}
		// Kopija iz že razpakiranega dela.
		s := len(dst) - off - 1
		if s < 0 || len(dst)+cnt > size {
			panic(errDWG)
		}
		for i := 0; i < cnt; i++ {
			dst = append(dst, dst[s+i])
		}
		if lc == 0 {
			op = get()
			if op&0xF0 == 0 {
				lit(litLen(op))
				op = get()
			}
			continue
		}
		lit(lc)
		op = get()
	}
}

// Pomnilnik za razpakirane podatke je omejen glede na velikost datoteke.
func (f *dwgFile) take(n int) {
	f.used += n
	if n < 0 || f.used > f.lim {
		panic(errDWG)
	}
}

// Sistemska stran (zemljevid strani ali odsekov).
func (f *dwgFile) sysPage(d []byte, at int) []byte {
	h := dsub(d, at, 0x14)
	ds, cs := le32(h, 4), le32(h, 8)
	if ds < 0 || cs < 0 || ds > dwgMx {
		panic(errDWG)
	}
	if le32(h, 12) != 2 {
		return dsub(d, at+0x14, ds)
	}
	f.take(ds)
	return dwgInflate(dsub(d, at+0x14, cs), ds)
}

func (f *dwgFile) open2004(d []byte) {
	enc := dsub(d, 0x80, 0x6C)
	hd := make([]byte, 0x6C)
	for i := range hd {
		hd[i] = enc[i] ^ dwgMagic[i]
	}
	if !strings.HasPrefix(string(hd), "AcFssFcAJMB") {
		panic(errDWG)
	}
	pageMapID := le32(hd, 0x50)
	pageMapAt := le64(hd, 0x54) + 0x100
	secMapID := le32(hd, 0x5C)
	_ = pageMapID
	// Zemljevid strani: številka strani → naslov.
	pm := f.sysPage(d, pageMapAt)
	addr := map[int]int{}
	at := 0x100
	for o := 0; o+8 <= len(pm); {
		num, size := le32(pm, o), le32(pm, o+4)
		o += 8
		if num < 0 {
			o += 16
		} else {
			addr[num] = at
		}
		if size < 0 {
			panic(errDWG)
		}
		at += size
	}
	sm, ok := addr[secMapID]
	if !ok {
		panic(errDWG)
	}
	s := f.sysPage(d, sm)
	n := le32(s, 0)
	if n < 0 || n > 1000 {
		panic(errDWG)
	}
	f.secs = map[string][]byte{}
	o := 0x14
	for i := 0; i < n; i++ {
		size := le64(s, o)
		pages := le32(s, o+8)
		maxSize := le32(s, o+12)
		comp := le32(s, o+20)
		name := string(dsub(s, o+32, 64))
		if k := strings.IndexByte(name, 0); k >= 0 {
			name = name[:k]
		}
		o += 0x60
		if pages < 0 || pages > 1<<20 || maxSize <= 0 || maxSize > dwgMx || size > dwgMx {
			panic(errDWG)
		}
		f.take(size)
		buf := make([]byte, size)
		for k := 0; k < pages; k++ {
			pn, start := le32(s, o), le64(s, o+8)
			o += 16
			pa, ok := addr[pn]
			if !ok || name == "" {
				continue
			}
			// Zakrita glava strani (32 bajtov).
			hh := make([]byte, 32)
			copy(hh, dsub(d, pa, 32))
			mask := uint32(0x4164536b) ^ uint32(pa)
			for j := 0; j < 8; j++ {
				binary.LittleEndian.PutUint32(hh[4*j:], binary.LittleEndian.Uint32(hh[4*j:])^mask)
			}
			dsz := le32(hh, 8)
			if dsz < 0 {
				panic(errDWG)
			}
			raw := dsub(d, pa+32, dsz)
			var page []byte
			if comp == 2 {
				f.take(maxSize)
				page = dwgInflate(raw, maxSize)
			} else {
				page = raw
			}
			if start < len(buf) {
				copy(buf[start:], page)
			}
		}
		if name != "" {
			f.secs[name] = buf
		}
	}
	f.objs = f.secs["AcDb:AcDbObjects"]
	f.hdr = f.secs["AcDb:Header"]
	if c := f.secs["AcDb:Classes"]; c != nil {
		f.readClasses(c)
	}
	h := f.secs["AcDb:Handles"]
	if f.objs == nil || h == nil {
		panic(errDWG)
	}
	f.readMap(h, 0)
}

// ---------------------------------------------------------------- tabela objektov

func (f *dwgFile) readMap(d []byte, base int) {
	f.omap = map[uint64]int{}
	for p := 0; p+2 <= len(d); {
		size := int(binary.BigEndian.Uint16(d[p:]))
		if size <= 2 {
			break
		}
		// Vsak kos začne od ročice 0 in odmika 0.
		var h uint64
		loc := base
		b := &bits{d: dsub(d, p+2, size-2)}
		end := (size - 2) * 8
		for b.p < end {
			dh := b.umc()
			dl := b.mc()
			h += uint64(dh)
			loc += dl
			f.omap[h] = loc
		}
		p += size + 2
	}
}

// ---------------------------------------------------------------- razredi

var dwgSentClasses = []byte{0x8D, 0xA1, 0xC4, 0xB8, 0xC4, 0xA9, 0xF8, 0xC5, 0xC0, 0xDC, 0xF4, 0x5F, 0xE7, 0xCF, 0xB6, 0x8A}

func (f *dwgFile) readClasses(d []byte) {
	f.classes = map[int]string{}
	defer func() { recover() }() // razredi so le pomoč; brez njih ostanejo osnovne entitete
	if len(d) < 20 || string(d[:16]) != string(dwgSentClasses) {
		return
	}
	size := le32(d, 16)
	o := 20
	if f.ver >= dR24 && f.maint > 3 || f.ver >= dR32 {
		o += 4
	}
	b := &bits{d: d[o:], ver: f.ver}
	end := size * 8
	if f.ver >= dR21 {
		bitsz := int(b.rl())
		end = bitsz
		// Tok besedil na koncu podatkov (kot pri objektih).
		b.str = strStream(b, end)
		b.bl()
		b.b()
	} else if f.ver >= dR18 {
		b.bs()
		b.rc()
		b.rc()
		b.b()
	}
	if end > len(b.d)*8 {
		end = len(b.d) * 8
	}
	// Razredi so oštevilčeni zaporedoma od 500. Če zapis ni pričakovan (nekateri
	// pisalniki zapišejo rep zapisa drugače), poiščemo naslednji razred v bližini.
	want := 500
	read := func(at int) (num, next int, dxf string, ok bool) {
		sp := 0
		if b.str != nil {
			sp = b.str.p
		}
		defer func() {
			if recover() != nil {
				ok = false
			}
			if (!ok || num != want) && b.str != nil {
				b.str.p = sp // neuspel poskus ne sme premakniti toka nizov
			}
		}()
		c := *b
		c.p = at
		num = c.bs()
		c.bs()
		c.tv()
		c.tv()
		dxf = c.tv()
		c.b()
		c.bs()
		if f.ver >= dR18 {
			c.bl()
			if f.ver >= dR21 {
				c.bl()
				c.bl()
			} else {
				c.bs()
				c.bs()
			}
			c.bl()
			c.bl()
		}
		return num, c.p, dxf, dxfName(dxf)
	}
	for p := b.p; p < end-8; {
		num, next, dxf, ok := read(p)
		if !ok || num != want {
			found := false
			for d := 1; d <= 256 && !found; d++ {
				for _, q := range []int{p - d, p + d} {
					if n2, nx, dx, ok2 := read(q); ok2 && n2 == want && q >= 0 {
						num, next, dxf, found = n2, nx, dx, true
						break
					}
				}
			}
			if !found {
				break
			}
		}
		f.classes[num] = dxf
		want = num + 1
		p = next
	}
}

// Ime razreda DXF: velike črke, številke in podčrtaj.
func dxfName(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$' || c == '-') {
			return false
		}
	}
	return true
}

// Tok besedil (R2007+): na koncu podatkov pred ročicami; endbit je položaj, kjer se
// podatki končajo. Vrne nil, če toka ni.
func strStream(b *bits, endbit int) *bits {
	e := endbit - 1
	if e < 0 || e >= len(b.d)*8 {
		return nil
	}
	t := &bits{d: b.d, p: e, ver: b.ver}
	if t.b() == 0 {
		return nil
	}
	e -= 16
	t.p = e
	n := int(t.rs())
	if n&0x8000 != 0 {
		e -= 16
		t.p = e
		hi := int(t.rs())
		n = n&0x7FFF | hi<<15
	}
	e -= n
	if e < 0 {
		return nil
	}
	return &bits{d: b.d, p: e, ver: b.ver}
}

// ---------------------------------------------------------------- odpiranje

func openDWG(d []byte) (f *dwgFile, err error) {
	defer func() {
		if r := recover(); r != nil {
			f, err = nil, errDWG
		}
	}()
	f = &dwgFile{ver: dwgVersion(d), lim: min(16*len(d)+32<<20, dwgMx)}
	if len(d) > 0x0B {
		f.maint = int(d[0x0B])
	}
	switch {
	case f.ver >= dR13 && f.ver <= dR15:
		f.openR15(d)
	case f.ver == dR18 || f.ver >= dR24 && f.ver <= dR32:
		f.open2004(d)
	case f.ver == dR21:
		f.open2007(d)
	default:
		return nil, errDWG
	}
	return f, nil
}
