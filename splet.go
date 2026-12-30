// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build js && wasm

// Predogled v brskalniku (web/): isti bralniki in izris kot v Raziskovalcu. Datoteka
// ostane v brskalniku; program je ne pošlje nikamor.
package main

import (
	"syscall/js"
	"time"
	"unsafe"
)

func init() { spletno = zazeniSplet }

func zazeniSplet() {
	v := newView(true, true)
	v.W, v.H = 800, 500
	var buf []byte
	slika := func(fast bool) js.Value {
		im := v.Render(fast)
		if len(buf) != 4*len(im.Pix) {
			buf = make([]byte, 4*len(im.Pix))
		}
		for i, p := range im.Pix {
			buf[4*i], buf[4*i+1], buf[4*i+2], buf[4*i+3] = byte(p>>16), byte(p>>8), byte(p), 255
		}
		a := js.Global().Get("Uint8ClampedArray").New(len(buf))
		js.CopyBytesToJS(a, buf)
		return a
	}
	pz := &prenos{}
	cel := func(a []js.Value, i int) int { return a[i].Int() }
	f := map[string]func(a []js.Value) any{
		// odpri(Uint8Array) → besedilo napake ali ""
		"odpri": func(a []js.Value) any {
			d := make([]byte, a[0].Length())
			js.CopyBytesToGo(d, a[0])
			t := time.Now()
			m, err := load(d)
			nv := newView(v.Dark, v.Edges)
			nv.W, nv.H, nv.DPI, nv.Polni, nv.Dotik, nv.Zapis = v.W, v.H, v.DPI, v.Polni, v.Dotik, v.Zapis
			nv.Start = t
			nv.SetModel(m, err)
			v = nv
			if err != nil {
				return err.Error()
			}
			return ""
		},
		"velikost": func(a []js.Value) any {
			v.W, v.H, v.DPI = max(cel(a, 0), 50), max(cel(a, 1), 50), a[2].Float()
			return nil
		},
		"slika":  func(a []js.Value) any { return slika(len(a) > 0 && a[0].Bool()) },
		"dol":    func(a []js.Value) any { v.Ctrl = a[3].Bool(); return v.Down(cel(a, 0), cel(a, 1), cel(a, 2)) },
		"gor":    func(a []js.Value) any { r := v.Up(); v.Ctrl = false; return r },
		"premik": func(a []js.Value) any { return v.Move(cel(a, 0), cel(a, 1)) },
		"kolo":   func(a []js.Value) any { return v.Wheel(a[0].Float(), cel(a, 1), cel(a, 2)) },
		"scip": func(a []js.Value) any {
			return v.Pinch(a[0].Float(), cel(a, 1), cel(a, 2), a[3].Float(), a[4].Float())
		},
		"kretnja":       func(a []js.Value) any { return v.Kretnja(cel(a, 0)) },
		"kretnjaPremik": func(a []js.Value) any { return v.KretnjaPremik(a[0].Float(), a[1].Float()) },
		"kretnjaDo":     func(a []js.Value) any { return v.KretnjaDo() },
		"dvotap":        func(a []js.Value) any { return v.Dvotap(cel(a, 0), cel(a, 1)) },
		"tritap":        func(a []js.Value) any { return v.Tritap(cel(a, 0), cel(a, 1)) },
		"dodatek":       func(a []js.Value) any { zacetniDodatek = cel(a, 0); v.Allow = zacetniDodatek; return nil },
		"preklici":      func(a []js.Value) any { return v.Cancel() },
		// gpe(true): namesto slike vrača ukaze (prizor), riše jih web/izris.js.
		"gpe": func(a []js.Value) any {
			v.Zapis = nil
			if a[0].Bool() {
				v.Zapis = &Zapis{}
			}
			return nil
		},
		"prizor":  func(a []js.Value) any { return pz.prizor(v) },
		"dotik":   func(a []js.Value) any { v.Dotik = a[0].Bool(); return nil },
		"dvoklik": func(a []js.Value) any { return v.Double(cel(a, 0), cel(a, 1)) },
		"tipka":   func(a []js.Value) any { return v.Key(cel(a, 0)) },
		"vlece":   func(a []js.Value) any { return v.drag != 0 },
		"jezik": func(a []js.Value) any {
			setJezik(a[0].String())
			palci = a[1].Bool()
			return nil
		},
		"razlicica": func(a []js.Value) any { return version },
		// Jeziki, ki jih zna pisava DejaVu (kitajščina, japonščina, korejščina, hindijščina
		// in tajščina v Windows tečejo prek GDI, tu bi bili kvadratki).
		"jeziki": func(a []js.Value) any {
			l := []any{"sl", "Slovenščina"}
			for _, j := range jeziki {
				switch j[0] {
				case "zh", "ja", "ko", "hi", "th", "sl":
				default:
					l = append(l, j[0], j[1])
				}
			}
			return l
		},
		"jezikZdaj": func(a []js.Value) any { return jezik },
	}
	o := js.Global().Get("Object").New()
	for k, fn := range f {
		fn := fn
		o.Set(k, js.FuncOf(func(_ js.Value, a []js.Value) any { return fn(a) }))
	}
	js.Global().Set("cadPredogled", o)
	if cb := js.Global().Get("cadPripravljen"); cb.Type() == js.TypeFunction {
		cb.Invoke()
	}
	select {}
}

// Prenos ukazov in modela v JavaScript. Model se pošlje samo, ko se spremeni (nova datoteka
// ali obarvana ploskev), ukazi pa ob vsaki sliki.
type prenos struct {
	mreza *Vec3 // prvo oglišče zadnjega poslanega modela
	slika *Img
}

func bajti[E any](l []E) js.Value {
	var e E
	b := []byte(nil)
	if len(l) > 0 {
		b = unsafe.Slice((*byte)(unsafe.Pointer(&l[0])), len(l)*int(unsafe.Sizeof(e)))
	}
	a := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(a, b)
	return a
}

func (p *prenos) prizor(v *View) js.Value {
	v.Render(false)
	z := v.Zapis
	o := js.Global().Get("Object").New()
	s := make([]any, len(z.S))
	for i, t := range z.S {
		s[i] = t
	}
	o.Set("ukazi", bajti(z.N))
	o.Set("napisi", s)
	o.Set("ozadje", z.Ozadje)
	if z.Slika != nil && z.Slika != p.slika {
		o.Set("slika", bajti(z.Slika.Pix))
		o.Set("slikaW", z.Slika.W)
		o.Set("slikaH", z.Slika.H)
	}
	p.slika = z.Slika
	c := z.Scena
	if c == nil {
		p.mreza = nil
		return o
	}
	m := v.Model.M
	if p.mreza != &m.Pos[0] {
		p.mreza = &m.Pos[0]
		r := js.Global().Get("Object").New()
		r.Set("tocke", bajti(m.Pos))
		r.Set("normale", bajti(m.Nor))
		r.Set("barve", bajti(m.Col)) // prazno: privzeta barva
		r.Set("barva", defaultColor)
		r.Set("trikotniki", bajti(m.Tri))
		r.Set("robovi", bajti(m.Edges))
		r.Set("mehki", bajti(m.Soft))
		r.Set("navznoter", m.navznoter())
		o.Set("mreza", r)
	}
	R := c.Rot.mat()
	o.Set("zasuk", bajti(R[:]))
	o.Set("x0", float64(v.W)/2-c.CX*c.PPU)
	o.Set("y0", float64(v.H)/2+c.CY*c.PPU)
	o.Set("ppu", c.PPU)
	o.Set("robovi", c.Robovi)
	o.Set("sirina", c.Sirina)
	o.Set("okvir", bajti(c.Okvir))
	if r := c.Rez; r != nil {
		n := r.normala()
		o.Set("rez", []any{n.X, n.Y, n.Z, r.znak * r.d})
		o.Set("rezOs", r.os)
		o.Set("rezD", r.d)
	}
	return o
}
