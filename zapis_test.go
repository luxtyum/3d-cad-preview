// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"os"
	"testing"
)

// Zapis ukazov za web/izris.js: vsi ukazi so veljavni, napisi obstajajo, model je v prizoru.
func TestZapis(t *testing.T) {
	for _, ime := range []string{"zobnik.3mf", "ploscica.dxf"} {
		d, err := os.ReadFile("docs/slike/modeli/" + ime)
		if err != nil {
			t.Fatal(err)
		}
		m, err := load(d)
		if err != nil {
			t.Fatal(err)
		}
		v := newView(true, true)
		v.W, v.H, v.Zapis = 400, 700, &Zapis{}
		v.SetModel(m, nil)
		v.Polni = true
		if im := v.Render(false); im.Pix != nil {
			t.Errorf("%s: narisane slikovne točke", ime)
		}
		z, st := v.Zapis, map[float32]int{}
		for i := 0; i < len(z.N); {
			u := z.N[i]
			st[u]++
			switch u {
			case zCrta:
				i += 8
			case zPika, zNapis:
				if u == zNapis && int(z.N[i+1]) >= len(z.S) {
					t.Fatalf("%s: napis %v od %d", ime, z.N[i+1], len(z.S))
				}
				i += 6
			case zPravok:
				i += 7
			case zPolnil:
				n := int(z.N[i+3])
				for i += 4; n > 0; n-- {
					i += 1 + 2*int(z.N[i])
				}
			default:
				t.Fatalf("%s: neznan ukaz %v na mestu %d", ime, u, i)
			}
		}
		if st[zNapis] != len(z.S) || st[zPravok] < len(v.btns) {
			t.Errorf("%s: napisov %d/%d, pravokotnikov %d", ime, st[zNapis], len(z.S), st[zPravok])
		}
		if (z.Scena != nil) != v.is3D() {
			t.Errorf("%s: prizor %v", ime, z.Scena != nil)
		}
		if !v.is3D() && (st[zCrta] == 0 || st[zPolnil] == 0) {
			t.Errorf("%s: črt %d, polnil %d", ime, st[zCrta], st[zPolnil])
		}
		v.Zapis = nil
		if im := v.Render(false); len(im.Pix) != 400*700 {
			t.Errorf("%s: programski izris ne deluje", ime)
		}
	}
}
