// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build js && wasm

// Predogled v brskalniku (web/): isti bralniki in izris kot v Raziskovalcu. Datoteka
// ostane v brskalniku; program je ne pošlje nikamor.
package main

import (
	"syscall/js"
	"time"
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
	cel := func(a []js.Value, i int) int { return a[i].Int() }
	f := map[string]func(a []js.Value) any{
		// odpri(Uint8Array) → besedilo napake ali ""
		"odpri": func(a []js.Value) any {
			d := make([]byte, a[0].Length())
			js.CopyBytesToGo(d, a[0])
			t := time.Now()
			m, err := load(d)
			nv := newView(v.Dark, v.Edges)
			nv.W, nv.H, nv.DPI, nv.Polni, nv.Dotik = v.W, v.H, v.DPI, v.Polni, v.Dotik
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
		"preklici": func(a []js.Value) any { return v.Cancel() },
		"dotik":    func(a []js.Value) any { v.Dotik = a[0].Bool(); return nil },
		"dvoklik":  func(a []js.Value) any { return v.Double(cel(a, 0), cel(a, 1)) },
		"tipka":    func(a []js.Value) any { return v.Key(cel(a, 0)) },
		"vlece":    func(a []js.Value) any { return v.drag != 0 },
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
