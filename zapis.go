// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Izris prek grafičnega čipa v brskalniku in v aplikaciji za Android (web/izris.js). Pogled
// namesto slikovnih točk zapiše ukaze za risanje; model in robovi so v pomnilniku grafičnega
// čipa, zato se ob vrtenju prenese samo zasuk. V Windows ostane programski izris.

// Ukazi v Zapis.N: številka ukaza in podatki.
const (
	zCrta   = 1 // ax ay bx by širina barva prosojnost
	zPika   = 2 // x y premer barva prosojnost
	zPravok = 3 // x0 y0 x1 y1 barva prosojnost
	zNapis  = 4 // indeks v S, x y višina barva
	zPolnil = 5 // barva prosojnost število zank, nato za vsako število točk in x y
	zSlika  = 6 // x0 y0 povečava (slika Zapis.Slika)
)

type Zapis struct {
	N      []float32
	S      []string
	Ozadje uint32
	Slika  *Img
	Scena  *Prizor // nil: brez modela 3D
}

// Prizor je pogled na model 3D; enako kot argumenti Scene3D.draw.
type Prizor struct {
	Rot         Quat
	CX, CY, PPU float64
	Robovi      bool
	Sirina      float32
	Okvir       []Vec3 // surovec, pari točk
	Rez         *Rez
}

func (z *Zapis) nov(ozadje uint32) {
	z.N, z.S, z.Slika, z.Scena, z.Ozadje = z.N[:0], z.S[:0], nil, nil, ozadje
}

func (z *Zapis) polnilo(loops [][]P2, c uint32, alpha float32) {
	z.N = append(z.N, zPolnil, float32(c&0xFFFFFF), alpha, float32(len(loops)))
	for _, l := range loops {
		z.N = append(z.N, float32(len(l)))
		for _, p := range l {
			z.N = append(z.N, float32(p.X), float32(p.Y))
		}
	}
}

// pasovi nariše sliko po pasovih vzporedno, zapis ukazov pa v enem kosu in po vrsti.
func (m *Img) pasovi(f func(y0, y1 int)) {
	if m.zapis != nil {
		f(0, m.H)
		return
	}
	bands(m.H, f)
}

// slika vrne prazno platno; pri zapisovanju ukazov brez slikovnih točk.
func (v *View) slika(w, h int, bg uint32) *Img {
	if v.Zapis != nil {
		v.Zapis.nov(bg & 0xFFFFFF)
		return &Img{W: w, H: h, zapis: v.Zapis}
	}
	im := newImg(w, h)
	im.clear(bg)
	return im
}
