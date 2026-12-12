// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: posamezne entitete (specifikacija ODA 5.4.1, poglavje 20.4).

import "math"

func (r *dwgReader) entity(o *dobj) {
	defer func() { recover() }() // pokvarjena entiteta se izpusti
	b, v := o.d, r.f.ver
	e := &dent{h: o.h, owner: o.owner, mode: o.entmode}
	w := &tagw{}
	typ := ""
	switch o.typ {
	case 1, 2: // TEXT, ATTRIB
		typ = "TEXT"
		if o.typ == 2 {
			typ = "ATTRIB"
		}
		r.text(b, w, o.typ == 2)
	case 7, 8: // INSERT, MINSERT
		typ = "INSERT"
		p := b.p3d()
		sx, sy, sz := 1.0, 1.0, 1.0
		if v <= dR14 {
			sx, sy, sz = b.bd(), b.bd(), b.bd()
		} else {
			switch b.bb() {
			case 3:
			case 1:
				sy, sz = b.dd(1), b.dd(1)
			case 2:
				sx = b.rd()
				sy, sz = sx, sx
			default:
				sx = b.rd()
				sy, sz = b.dd(sx), b.dd(sx)
			}
		}
		rot := b.bd()
		ex := b.p3d()
		b.b() // atributi
		if v >= dR18 {
			b.bl()
		}
		w.p(10, p)
		w.f(41, sx)
		w.f(42, sy)
		w.f(43, sz)
		w.f(50, rot*180/math.Pi)
		w.ext(ex)
		if o.typ == 8 {
			w.i(70, b.bs())
			w.i(71, b.bs())
			w.f(44, b.bd())
			w.f(45, b.bd())
		}
		bh := o.hs.h().abs(o.h)
		w.s(2, r.blocks[bh])
	case 10: // VERTEX 2D
		typ = "VERTEX"
		fl := int(b.rc())
		p := b.p3d()
		sw := b.bd()
		ew := sw
		if sw < 0 {
			sw = -sw
			ew = sw
		} else {
			ew = b.bd()
		}
		bul := b.bd()
		w.i(70, fl)
		w.p(10, p)
		w.f(40, sw)
		w.f(41, ew)
		w.f(42, bul)
	case 11, 12, 13: // VERTEX 3D, mreža, PFACE
		typ = "VERTEX"
		fl := int(b.rc())
		if o.typ == 11 {
			fl |= 32
		} else if o.typ == 12 {
			fl |= 64
		} else {
			fl |= 192
		}
		w.i(70, fl)
		w.p(10, b.p3d())
	case 14: // PFACE FACE
		typ = "VERTEX"
		w.i(70, 128)
		w.p(10, P3{})
		for c := 71; c <= 74; c++ {
			w.i(c, b.bs())
		}
	case 15: // POLYLINE 2D
		typ = "POLYLINE"
		fl := b.bs()
		b.bs()
		sw, ew := b.bd(), b.bd()
		b.bt()
		el := b.bd()
		ex := b.be()
		w.i(66, 1)
		w.i(70, fl&^(8|16|64))
		w.f(40, sw)
		w.f(41, ew)
		w.p(10, P3{0, 0, el})
		w.ext(ex)
	case 16: // POLYLINE 3D
		typ = "POLYLINE"
		b.rc()
		fl := int(b.rc())
		w.i(66, 1)
		w.i(70, fl&1|8)
	case 29: // PFACE
		typ = "POLYLINE"
		w.i(66, 1)
		w.i(70, 64)
		w.i(71, b.bs())
		w.i(72, b.bs())
	case 30: // MESH
		typ = "POLYLINE"
		fl := b.bs()
		b.bs()
		w.i(66, 1)
		w.i(70, fl|16)
		w.i(71, b.bs())
		w.i(72, b.bs())
	case 17, 18: // ARC, CIRCLE
		typ = "CIRCLE"
		c := b.p3d()
		rad := b.bd()
		b.bt()
		ex := b.be()
		w.p(10, c)
		w.f(40, rad)
		w.ext(ex)
		if o.typ == 17 {
			typ = "ARC"
			w.f(50, b.bd()*180/math.Pi)
			w.f(51, b.bd()*180/math.Pi)
		}
	case 19: // LINE
		typ = "LINE"
		var p, q P3
		if v <= dR14 {
			p, q = b.p3d(), b.p3d()
		} else {
			zz := b.b() == 1
			p.X = b.rd()
			q.X = b.dd(p.X)
			p.Y = b.rd()
			q.Y = b.dd(p.Y)
			if !zz {
				p.Z = b.rd()
				q.Z = b.dd(p.Z)
			}
		}
		b.bt()
		ex := b.be()
		w.p(10, p)
		w.p(11, q)
		w.ext(ex)
	case 20, 21, 22, 23, 24, 25, 26: // DIMENSION: izriše se blok
		typ = "DIMENSION"
		o.hs.h()
		w.s(2, r.blocks[o.hs.h().abs(o.h)])
	case 27: // POINT
		typ = "POINT"
		w.p(10, b.p3d())
	case 28: // 3DFACE
		typ = "3DFACE"
		var c [4]P3
		if v <= dR14 {
			for i := range c {
				c[i] = b.p3d()
			}
		} else {
			noFl := b.b() == 1
			zz := b.b() == 1
			c[0].X, c[0].Y = b.rd(), b.rd()
			if !zz {
				c[0].Z = b.rd()
			}
			for i := 1; i < 4; i++ {
				c[i] = P3{b.dd(c[i-1].X), b.dd(c[i-1].Y), b.dd(c[i-1].Z)}
			}
			_ = noFl
		}
		for i := range c {
			w.p(10+i, c[i])
		}
	case 31, 32: // SOLID, TRACE
		typ = "SOLID"
		if o.typ == 32 {
			typ = "TRACE"
		}
		b.bt()
		z := b.bd()
		for i := 0; i < 4; i++ {
			p := b.p2r()
			p.Z = z
			w.p(10+i, p)
		}
		w.ext(b.be())
	case 35: // ELLIPSE
		typ = "ELLIPSE"
		w.p(10, b.p3d())
		w.p(11, b.p3d())
		w.p(210, b.p3d())
		w.f(40, b.bd())
		w.f(41, b.bd())
		w.f(42, b.bd())
	case 36:
		typ = "SPLINE"
		r.spline(b, w)
	case 44:
		typ = "MTEXT"
		r.mtext(b, w)
	case 45:
		typ = "LEADER"
		b.b()
		b.bs()
		b.bs()
		n := b.bl()
		if n < 0 || n > 100000 {
			return
		}
		for i := 0; i < n; i++ {
			w.p(10, b.p3d())
		}
		w.i(71, 1)
	case 47: // MLINE
		typ = "MLINE"
		b.bd()
		b.rc()
		b.p3d()
		b.p3d()
		b.bs()
		nl := int(b.rc())
		n := b.bs()
		if n < 0 || n > 1<<16 {
			panic(errDWG)
		}
		for i := 0; i < n; i++ {
			w.p(11, b.p3d())
			b.p3d()
			b.p3d()
			for k := 0; k < nl; k++ {
				for j := b.bs(); j > 0; j-- {
					b.bd()
				}
				for j := b.bs(); j > 0; j-- {
					b.bd()
				}
			}
		}
	case 0x4D:
		typ = "LWPOLYLINE"
		r.lwpoly(b, w)
	case 0x4E:
		typ = "HATCH"
		r.hatch(b, w)
	default:
		switch o.name {
		case "LWPOLYLINE":
			typ = o.name
			r.lwpoly(b, w)
		case "HATCH":
			typ = o.name
			r.hatch(b, w)
		case "ACAD_TABLE":
			// Tabela izhaja iz vstavka; njena slika je v anonimnem bloku *T.
			typ = o.name
			w.s(2, r.blocks[o.hs.h().abs(o.h)])
		case "ARC_DIMENSION", "LARGE_RADIAL_DIMENSION":
			typ = "DIMENSION"
			o.hs.h()
			w.s(2, r.blocks[o.hs.h().abs(o.h)])
		default:
			return
		}
	}
	if typ == "" {
		return
	}
	// Skupne lastnosti.
	ct := &tagw{}
	ct.s(8, r.layers[o.layer])
	if o.hasLt {
		ct.s(6, r.ltypes[o.ltype])
	}
	switch {
	case o.col.rgb >= 0:
		ct.i(420, o.col.rgb)
	case o.col.idx == 0:
		ct.i(62, 0)
	case o.col.idx > 0 && o.col.idx < 256:
		ct.i(62, o.col.idx)
	}
	if o.invis {
		ct.i(60, 1)
	}
	e.typ = typ
	e.t = append(ct.t, w.t...)
	r.ents = append(r.ents, e)
	r.byH[e.h] = e
}

func (r *dwgReader) text(b *bits, w *tagw, attrib bool) {
	v := r.f.ver
	var el float64
	var p, a P3
	var ex P3 = P3{0, 0, 1}
	var obl, rot, h, wf float64 = 0, 0, 0, 1
	var s string
	var gen, ha, va int
	if v <= dR14 {
		el = b.bd()
		p, a = b.p2r(), b.p2r()
		ex = b.p3d()
		b.bd()
		obl, rot, h, wf = b.bd(), b.bd(), b.bd(), b.bd()
		s = b.tv()
		gen, ha, va = b.bs(), b.bs(), b.bs()
	} else {
		df := int(b.rc())
		if df&1 == 0 {
			el = b.rd()
		}
		p = b.p2r()
		a = p
		if df&2 == 0 {
			a.X, a.Y = b.dd(p.X), b.dd(p.Y)
		}
		ex = b.be()
		b.bt()
		if df&4 == 0 {
			obl = b.rd()
		}
		if df&8 == 0 {
			rot = b.rd()
		}
		h = b.rd()
		if df&16 == 0 {
			wf = b.rd()
		}
		s = b.tv()
		if df&32 == 0 {
			gen = b.bs()
		}
		if df&64 == 0 {
			ha = b.bs()
		}
		if df&128 == 0 {
			va = b.bs()
		}
	}
	_ = obl
	p.Z, a.Z = el, el
	w.p(10, p)
	w.p(11, a)
	w.f(40, h)
	w.f(41, wf)
	w.f(50, rot*180/math.Pi)
	w.s(1, s)
	w.i(71, gen)
	w.i(72, ha)
	if attrib {
		if v >= dR24 {
			b.rc()
		}
		if v >= dR32 {
			if t := b.rc(); t != 1 {
				w.i(74, va)
				return // večvrstični atribut: izpusti
			}
		}
		b.tv() // oznaka
		b.bs()
		fl := int(b.rc())
		w.i(70, fl)
		w.i(74, va)
	} else {
		w.i(73, va)
	}
	w.ext(ex)
}

func (r *dwgReader) mtext(b *bits, w *tagw) {
	v := r.f.ver
	p := b.p3d()
	ex := b.p3d()
	x := b.p3d()
	rw := b.bd()
	if v >= dR21 {
		b.bd()
	}
	h := b.bd()
	att := b.bs()
	b.bs()
	b.bd()
	b.bd()
	s := b.tv()
	w.p(10, p)
	w.ext(ex)
	w.p(11, x)
	w.f(41, rw)
	w.f(40, h)
	w.i(71, att)
	for len(s) > 250 {
		w.s(3, s[:250])
		s = s[250:]
	}
	w.s(1, s)
}

func (r *dwgReader) lwpoly(b *bits, w *tagw) {
	v := r.f.ver
	fl := b.bs()
	cw, el := 0.0, 0.0
	ex := P3{0, 0, 1}
	if fl&4 != 0 {
		cw = b.bd()
	}
	if fl&8 != 0 {
		el = b.bd()
	}
	if fl&2 != 0 {
		b.bd()
	}
	if fl&1 != 0 {
		ex = b.p3d()
	}
	n := b.bl()
	nb, nid, nw := 0, 0, 0
	if fl&16 != 0 {
		nb = b.bl()
	}
	if v >= dR24 && fl&1024 != 0 {
		nid = b.bl()
	}
	if fl&32 != 0 {
		nw = b.bl()
	}
	if n < 0 || n > 1<<22 || nb < 0 || nb > 1<<22 || nw < 0 || nw > 1<<22 || nid < 0 || nid > 1<<22 {
		panic(errDWG)
	}
	pts := make([]P3, n)
	for i := range pts {
		if v <= dR14 || i == 0 {
			pts[i] = b.p2r()
		} else {
			pts[i] = P3{b.dd(pts[i-1].X), b.dd(pts[i-1].Y), 0}
		}
	}
	bul := make([]float64, nb)
	for i := range bul {
		bul[i] = b.bd()
	}
	for i := 0; i < nid; i++ {
		b.bl()
	}
	wid := make([][2]float64, nw)
	for i := range wid {
		wid[i] = [2]float64{b.bd(), b.bd()}
	}
	closed := 0
	if fl&512 != 0 {
		closed = 1
	}
	w.i(70, closed)
	w.i(90, n)
	w.f(38, el)
	if cw != 0 {
		w.f(43, cw)
	}
	w.ext(ex)
	for i, p := range pts {
		w.f(10, p.X)
		w.f(20, p.Y)
		if i < nw {
			w.f(40, wid[i][0])
			w.f(41, wid[i][1])
		}
		if i < nb {
			w.f(42, bul[i])
		}
	}
}

func (r *dwgReader) spline(b *bits, w *tagw) {
	v := r.f.ver
	sc := b.bl()
	if v >= dR27 {
		fl1 := b.bl()
		kp := b.bl()
		// Scenarij 1, če je parameter vozlov »Custom« ali ni prilegajočih točk.
		if kp == 15 || fl1&1 == 0 {
			sc = 1
		} else {
			sc = 2
		}
	}
	deg := b.bl()
	w.i(71, deg)
	if sc == 2 {
		b.bd()
		b.p3d()
		b.p3d()
		n := b.bl()
		if n < 0 || n > 1<<20 {
			panic(errDWG)
		}
		for i := 0; i < n; i++ {
			w.p(11, b.p3d())
		}
		return
	}
	rat := b.b() == 1
	b.b()
	b.b()
	b.bd()
	b.bd()
	nk, nc := b.bl(), b.bl()
	wt := b.b() == 1
	if nk < 0 || nk > 1<<20 || nc < 0 || nc > 1<<20 {
		panic(errDWG)
	}
	for i := 0; i < nk; i++ {
		w.f(40, b.bd())
	}
	for i := 0; i < nc; i++ {
		w.p(10, b.p3d())
		if wt || rat {
			w.f(41, b.bd())
		}
	}
}

func (r *dwgReader) hatch(b *bits, w *tagw) {
	v := r.f.ver
	if v >= dR18 {
		grad := b.bl()
		b.bl()
		b.bd()
		b.bd()
		b.bl()
		b.bd()
		n := b.bl()
		if n < 0 || n > 1000 {
			panic(errDWG)
		}
		for i := 0; i < n; i++ {
			b.bd()
			b.bs()
			b.bl()
			b.rc()
		}
		b.tv()
		w.i(450, grad)
	}
	z := b.bd()
	ex := b.p3d()
	name := b.tv()
	solid := b.b()
	b.b()
	np := b.bl()
	if np < 0 || np > 1<<20 {
		panic(errDWG)
	}
	w.p(10, P3{0, 0, z})
	w.ext(ex)
	w.s(2, name)
	w.i(70, solid)
	w.i(91, np)
	pixel := false
	for i := 0; i < np; i++ {
		pf := b.bl()
		w.i(92, pf)
		if pf&4 != 0 {
			pixel = true
		}
		if pf&2 == 0 {
			ns := b.bl()
			if ns < 0 || ns > 1<<20 {
				panic(errDWG)
			}
			w.i(93, ns)
			for k := 0; k < ns; k++ {
				t := int(b.rc())
				w.i(72, t)
				switch t {
				case 1:
					w.f(10, b.rd())
					w.f(20, b.rd())
					w.f(11, b.rd())
					w.f(21, b.rd())
				case 2:
					w.f(10, b.rd())
					w.f(20, b.rd())
					w.f(40, b.bd())
					w.f(50, b.bd()*180/math.Pi)
					w.f(51, b.bd()*180/math.Pi)
					w.i(73, b.b())
				case 3:
					w.f(10, b.rd())
					w.f(20, b.rd())
					w.f(11, b.rd())
					w.f(21, b.rd())
					w.f(40, b.bd())
					w.f(50, b.bd()*180/math.Pi)
					w.f(51, b.bd()*180/math.Pi)
					w.i(73, b.b())
				case 4:
					deg := b.bl()
					rat := b.b()
					per := b.b()
					nk, nc := b.bl(), b.bl()
					if nk < 0 || nk > 1<<20 || nc < 0 || nc > 1<<20 {
						panic(errDWG)
					}
					w.i(94, deg)
					w.i(73, rat)
					w.i(74, per)
					w.i(95, nk)
					w.i(96, nc)
					for j := 0; j < nk; j++ {
						w.f(40, b.bd())
					}
					for j := 0; j < nc; j++ {
						w.f(10, b.rd())
						w.f(20, b.rd())
						if rat == 1 {
							w.f(42, b.bd())
						}
					}
					if v >= dR24 {
						nf := b.bl()
						if nf < 0 || nf > 1<<20 {
							panic(errDWG)
						}
						w.i(97, nf)
						for j := 0; j < nf; j++ {
							w.f(11, b.rd())
							w.f(21, b.rd())
						}
						b.p2r()
						b.p2r()
					}
				default:
					panic(errDWG)
				}
			}
		} else {
			bp := b.b()
			cl := b.b()
			ns := b.bl()
			if ns < 0 || ns > 1<<22 {
				panic(errDWG)
			}
			w.i(72, bp)
			w.i(73, cl)
			w.i(93, ns)
			for k := 0; k < ns; k++ {
				w.f(10, b.rd())
				w.f(20, b.rd())
				if bp == 1 {
					w.f(42, b.bd())
				}
			}
		}
		w.i(97, b.bl())
	}
	w.i(75, b.bs())
	w.i(76, b.bs())
	if solid == 0 {
		w.f(52, b.bd()*180/math.Pi)
		w.f(41, b.bd())
		w.i(77, b.b())
		nl := b.bs()
		if nl < 0 || nl > 10000 {
			panic(errDWG)
		}
		w.i(78, nl)
		for i := 0; i < nl; i++ {
			w.f(53, b.bd()*180/math.Pi)
			w.f(43, b.bd())
			w.f(44, b.bd())
			w.f(45, b.bd())
			w.f(46, b.bd())
			nd := b.bs()
			if nd < 0 || nd > 1000 {
				panic(errDWG)
			}
			w.i(79, nd)
			for k := 0; k < nd; k++ {
				w.f(49, b.bd())
			}
		}
	}
	if pixel {
		b.bd()
	}
}
