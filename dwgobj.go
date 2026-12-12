// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: objekti in entitete (specifikacija ODA 5.4.1, poglavje 20).
// Rezultat so oznake DXF, ki jih nato izriše isti bralnik kot datoteke DXF.

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Skupni del objekta.
type dobj struct {
	typ     int
	name    string // ime DXF za razrede (≥ 500)
	h       uint64
	d       *bits // podatki za skupnim delom
	hs      *bits // tok ročic
	ent     bool
	entmode int
	owner   uint64
	layer   uint64
	ltype   uint64
	col     dcol
	invis   bool
	hasLt   bool
}

func (f *dwgFile) object(at int) (o *dobj) {
	defer func() {
		if recover() != nil {
			o = nil
		}
	}()
	b := &bits{d: f.objs, p: at * 8, ver: f.ver}
	size := b.ms()
	start := b.p
	hsize := 0
	if f.ver >= dR24 {
		hsize = b.umc()
	}
	// Pri R2010+ velikost šteje od konca polja z velikostjo toka ročic.
	if f.ver >= dR24 {
		start = b.p
	}
	if size <= 0 || start/8+size > len(f.objs) {
		return nil
	}
	// Bralnik omejimo na ta objekt.
	b = &bits{d: f.objs[:start/8+size], p: b.p, ver: f.ver}
	o = &dobj{typ: b.ot()}
	if o.typ >= 500 {
		o.name = f.classes[o.typ]
	}
	endbit := -1
	if f.ver >= dR15 && f.ver <= dR21 {
		endbit = start + int(b.rl())
	}
	if f.ver >= dR24 {
		endbit = start + size*8 - hsize
	}
	o.h = b.h().v
	// Razširjeni podatki (EED).
	for {
		n := b.bs()
		if n <= 0 {
			break
		}
		b.h()
		b.bytes(n)
	}
	o.ent = isEntity(o)
	if o.ent {
		if b.b() == 1 { // slika (proxy graphics)
			var n int
			if f.ver >= dR24 {
				n = int(b.bll())
			} else {
				n = int(b.rl())
			}
			b.bytes(n)
		}
	}
	if f.ver <= dR14 {
		endbit = start + int(b.rl())
	}
	if endbit < b.p || endbit > len(b.d)*8 {
		return nil
	}
	hs := &bits{d: b.d, p: endbit, ver: f.ver}
	if f.ver >= dR21 {
		b.str = strStream(b, endbit)
	}
	o.d, o.hs = b, hs
	nreact, xdicMissing, nolinks, isByLt := 0, false, true, true
	var ltFl, plFl, matFl int
	var vis [3]int
	if o.ent {
		o.entmode = b.bb()
		nreact = b.bl()
		if f.ver >= dR18 {
			xdicMissing = b.b() == 1
		}
		if f.ver >= dR27 {
			b.b()
		}
		if f.ver <= dR14 {
			isByLt = b.b() == 1
		}
		if f.ver <= dR15 {
			nolinks = b.b() == 1
		} else if f.ver < dR18 {
			b.b()
		}
		o.col = b.enc()
		b.bd()
		if f.ver >= dR15 {
			ltFl = b.bb()
			plFl = b.bb()
		}
		if f.ver >= dR21 {
			matFl = b.bb()
			b.rc()
		}
		if f.ver >= dR24 {
			vis = [3]int{b.b(), b.b(), b.b()}
		}
		o.invis = b.bs()&1 != 0
		if f.ver >= dR15 {
			b.rc()
		}
		// Skupne ročice.
		if o.entmode == 0 {
			o.owner = hs.h().abs(o.h)
		}
		for i := 0; i < nreact && i < 10000; i++ {
			hs.h()
		}
		if !xdicMissing {
			hs.h()
		}
		if f.ver <= dR14 {
			o.layer = hs.h().abs(o.h)
			if !isByLt {
				o.ltype = hs.h().abs(o.h)
				o.hasLt = true
			}
		}
		if f.ver <= dR15 && !nolinks {
			hs.h()
			hs.h()
		}
		if f.ver >= dR18 && o.col.book {
			hs.h()
		}
		if f.ver >= dR15 {
			o.layer = hs.h().abs(o.h)
			if ltFl == 3 {
				o.ltype = hs.h().abs(o.h)
				o.hasLt = true
			}
		}
		if f.ver >= dR21 && matFl == 3 {
			hs.h()
		}
		if f.ver >= dR15 && plFl == 3 {
			hs.h()
		}
		for _, v := range vis {
			if v == 1 {
				hs.h()
			}
		}
		return o
	}
	// Objekt, ki ni entiteta.
	nreact = b.bl()
	if f.ver >= dR18 {
		xdicMissing = b.b() == 1
	}
	if f.ver >= dR27 {
		b.b()
	}
	o.owner = hs.h().abs(o.h)
	for i := 0; i < nreact && i < 10000; i++ {
		hs.h()
	}
	if !xdicMissing {
		hs.h()
	}
	return o
}

func isEntity(o *dobj) bool {
	switch {
	case o.typ >= 1 && o.typ <= 41, o.typ >= 44 && o.typ <= 47, o.typ == 0x4D, o.typ == 0x4E:
		return true
	case o.typ >= 500:
		switch o.name {
		case "LWPOLYLINE", "HATCH", "ARC_DIMENSION", "LARGE_RADIAL_DIMENSION", "IMAGE", "WIPEOUT",
			"MULTILEADER", "ACAD_TABLE", "MESH", "OLE2FRAME", "ACAD_PROXY_ENTITY", "SECTIONOBJECT",
			"LIGHT", "HELIX", "PLANESURFACE", "EXTRUDEDSURFACE", "LOFTEDSURFACE", "REVOLVEDSURFACE",
			"SWEPTSURFACE", "NURBSURFACE", "UNDERLAY", "PDFUNDERLAY", "DWFUNDERLAY", "DGNUNDERLAY",
			"GEOPOSITIONMARKER", "CAMERA":
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- oznake DXF

type tagw struct{ t []tag }

func (w *tagw) s(c int, v string) { w.t = append(w.t, tag{c, v}) }
func (w *tagw) i(c int, v int)    { w.s(c, strconv.Itoa(v)) }
func (w *tagw) f(c int, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	w.s(c, strconv.FormatFloat(v, 'g', -1, 64))
}
func (w *tagw) p(c int, p P3) { w.f(c, p.X); w.f(c+10, p.Y); w.f(c+20, p.Z) }
func (w *tagw) ext(p P3) {
	if p.X != 0 || p.Y != 0 || p.Z != 1 {
		w.p(210, p)
	}
}

// Entiteta v obliki oznak in njen položaj v risbi.
type dent struct {
	h     uint64
	owner uint64 // blok, vstavek ali polilinija
	mode  int
	typ   string
	t     []tag
	sub   []uint64 // podrejene ročice (VERTEX, ATTRIB) za R2004+
}

type dwgReader struct {
	f      *dwgFile
	layers map[uint64]string
	ltypes map[uint64]string
	blocks map[uint64]string // ročica glave bloka → ime
	bbase  map[uint64]P3
	ents   []*dent
	byH    map[uint64]*dent
	lw     tagw // TABLES
}

func readDWG(d []byte) (*Drawing, error) {
	r, err := dwgRead(d)
	if err != nil {
		return nil, err
	}
	return readDXFTags(r.tags())
}

func dwgTags(d []byte) ([]tag, error) {
	r, err := dwgRead(d)
	if err != nil {
		return nil, err
	}
	return r.tags(), nil
}

func dwgRead(d []byte) (*dwgReader, error) {
	f, err := openDWG(d)
	if err != nil {
		return nil, err
	}
	r := &dwgReader{f: f, layers: map[uint64]string{}, ltypes: map[uint64]string{},
		blocks: map[uint64]string{}, bbase: map[uint64]P3{}, byH: map[uint64]*dent{}}
	hs := make([]uint64, 0, len(f.omap))
	for h := range f.omap {
		hs = append(hs, h)
	}
	sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
	// Najprej tabele (sloji, vrste črt, glave blokov), nato entitete.
	var objs []*dobj
	for _, h := range hs {
		o := f.object(f.omap[h])
		if o == nil {
			continue
		}
		objs = append(objs, o)
		switch o.typ {
		case 0x33:
			r.layer(o)
		case 0x39:
			r.ltype(o)
		case 0x31:
			r.blockHeader(o)
		}
	}
	for _, o := range objs {
		if o.ent {
			r.entity(o)
		}
	}
	return r, nil
}

func (r *dwgReader) tv(b *bits) string { return b.tv() }

func (r *dwgReader) layer(o *dobj) {
	defer func() { recover() }()
	b := o.d
	name := b.tv()
	b.b()
	if r.f.ver < dR21 { // indeks zunanje reference (od R2007 ga v vzorcih ni)
		b.bs()
	}
	b.b()
	var frozen, off bool
	if r.f.ver <= dR14 {
		frozen = b.b() == 1
		off = b.b() == 1
		b.b()
		b.b()
	} else {
		v := b.bs()
		frozen = v&1 != 0
		off = v&2 != 0 // v vzorcih je bit 2 postavljen pri izklopljenem sloju
	}
	c := b.cmc()
	// Ročice: (lastnik in xdict sta že prebrana) xref blok, plotstyle, material, vrsta črte.
	hs := o.hs
	hs.h()
	if r.f.ver >= dR15 {
		hs.h()
	}
	if r.f.ver >= dR21 {
		hs.h()
	}
	lt := hs.h().abs(o.h)
	r.layers[o.h] = name
	w := &r.lw
	w.s(0, "LAYER")
	w.s(2, name)
	fl := 0
	if frozen {
		fl |= 1
	}
	w.i(70, fl)
	idx := c.idx
	if idx <= 0 || idx > 256 {
		idx = 7
	}
	if off {
		idx = -idx
	}
	w.i(62, idx)
	if c.rgb >= 0 {
		w.i(420, c.rgb)
	}
	w.s(6, "@"+strconv.FormatUint(lt, 16))
}

func (r *dwgReader) ltype(o *dobj) {
	defer func() { recover() }()
	r.ltypes[o.h] = o.d.tv()
}

func (r *dwgReader) blockHeader(o *dobj) {
	defer func() { recover() }()
	b := o.d
	name := b.tv()
	b.b()
	if r.f.ver < dR21 { // indeks zunanje reference (od R2007 ga v vzorcih ni)
		b.bs()
	}
	b.b()
	b.b() // anonimni
	b.b() // atributi
	xref := b.b() == 1
	ovl := b.b() == 1
	if r.f.ver >= dR15 {
		b.b()
	}
	if r.f.ver >= dR18 {
		b.bl()
	}
	base := b.p3d()
	// Anonimni bloki (*D, *U, *T …) so v DWG neoštevilčeni; ime naredimo enolično.
	if u := strings.ToUpper(name); strings.HasPrefix(u, "*") && u != "*MODEL_SPACE" && !strings.HasPrefix(u, "*PAPER_SPACE") {
		name += strconv.FormatUint(o.h, 16)
	}
	r.blocks[o.h] = name
	r.bbase[o.h] = base
	_, _ = xref, ovl
}

// Vrsta črte sloja kot ime (oznake so bile zapisane z ročico).
func (r *dwgReader) tags() []tag {
	var w tagw
	w.s(9, "$ACADVER")
	w.s(1, "AC"+strconv.Itoa(r.f.ver))
	if u := r.f.insUnits(); u >= 0 {
		w.s(9, "$INSUNITS")
		w.i(70, u)
	}
	w.s(0, "SECTION")
	w.s(2, "TABLES")
	for _, t := range r.lw.t {
		if t.c == 6 && strings.HasPrefix(t.v, "@") {
			h, _ := strconv.ParseUint(t.v[1:], 16, 64)
			t.v = r.ltypes[h]
		}
		w.t = append(w.t, t)
	}
	w.s(0, "ENDSEC")
	// Razvrstitev entitet: bloki, prostor modela, papir.
	kids := map[uint64][]*dent{}
	var model []*dent
	for _, e := range r.ents {
		switch {
		case e.mode == 2 || e.mode == 1:
			model = append(model, e)
		default:
			kids[e.owner] = append(kids[e.owner], e)
		}
	}
	var emit func(e *dent, paper bool)
	emit = func(e *dent, paper bool) {
		w.s(0, e.typ)
		if paper {
			w.i(67, 1)
		}
		w.t = append(w.t, e.t...)
		k := kids[e.h]
		if len(k) == 0 {
			return
		}
		for _, c := range k {
			emit(c, false)
		}
		if e.typ == "POLYLINE" || e.typ == "INSERT" {
			w.s(0, "SEQEND")
		}
	}
	w.s(0, "SECTION")
	w.s(2, "BLOCKS")
	var bh []uint64
	for h := range r.blocks {
		bh = append(bh, h)
	}
	sort.Slice(bh, func(i, j int) bool { return bh[i] < bh[j] })
	for _, h := range bh {
		name := r.blocks[h]
		u := strings.ToUpper(name)
		if u == "*MODEL_SPACE" || strings.HasPrefix(u, "*PAPER_SPACE") {
			continue
		}
		w.s(0, "BLOCK")
		w.s(2, name)
		w.p(10, r.bbase[h])
		for _, e := range kids[h] {
			emit(e, false)
		}
		w.s(0, "ENDBLK")
	}
	w.s(0, "ENDSEC")
	w.s(0, "SECTION")
	w.s(2, "ENTITIES")
	for _, e := range model {
		emit(e, e.mode == 1)
	}
	// Entitete v *Model_Space, zapisane z lastnikom (starejše risbe).
	for _, h := range bh {
		u := strings.ToUpper(r.blocks[h])
		if u == "*MODEL_SPACE" || strings.HasPrefix(u, "*PAPER_SPACE") {
			for _, e := range kids[h] {
				emit(e, u != "*MODEL_SPACE")
			}
		}
	}
	w.s(0, "ENDSEC")
	return w.t
}
