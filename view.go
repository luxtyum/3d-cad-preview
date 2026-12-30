// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Stanje predogleda: pogled, miška, tipke, gumbi. Brez klicev sistema Windows, zato se da
// v celoti preizkusiti tudi drugje.

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type button struct {
	label, action  string
	x0, y0, x1, y1 int
	on             bool
}

type View struct {
	W, H  int
	DPI   float64 // 1 = 96 dpi
	Dark  bool
	Edges bool
	Stock bool // prikaži surovec
	Shape int  // 0 samodejno, 1 kvader, 2 valj
	Fit   bool // najmanjši surovec namesto poravnanega z osmi
	Multi bool // gumb Izberi več
	Ctrl  bool // med klikom je držana tipka Ctrl ali Shift
	Axis  int  // os valja: 0 samodejno, 1 do 3
	Allow int  // dodatek na stran v desetinkah mm
	Gaps  bool // pri risbi pokaži nesklenjene konture (rdeči krogi in opozorilo)
	Polni bool // pri risbi zapolni sklenjene konture z barvo
	Model *Model
	Err   string
	Start time.Time
	Save  func(v *View) // shrani nastavitvi Dark in Edges
	Dotik bool          // zaslon na dotik: večji gumbi v več vrsticah, brez pomoči za miško

	Zapis *Zapis // izris prek ukazov (brskalnik, Android); nil: slikovne točke

	size   [3]float64
	rot    Quat
	zoom   float64
	cx, cy float64
	s3     Scene3D
	s2     Scene2D
	drag   int // 0 nič, 1 vrtenje, 2 premik
	mx, my int
	btns   []button
	hover  int
	slow   time.Duration

	sel, prev *Sel // izbrana elementa risbe
	dnX, dnY  int
	grp       map[*Path]bool // izbrane konture
	gPlate    [2]Plate
	gCut      Cut
	tap       bool   // levi gumb je pritisnjen in miška še ni premaknjena
	face      *Box   // surovec na kliknjeni ploskvi (face.go)
	faceOld   Mesh   // mreža pred obarvanjem izbrane ploskve
	predDot   [2]int // Shape in Axis pred zadnjim dotikom ploskve (Dotik)
	predFace  bool   // pred zadnjim dotikom je bila ploskev že izbrana
	os        P3     // središče vrtenja s tremi prsti (kretnje.go)
	kret      *kretnja
	rez       *Rez // prerez (rez.go); nil: cel model
}

// Dodatek ob zagonu v desetinkah mm; aplikacija za Android ga nastavi na 0.
var zacetniDodatek = 20

func newView(dark, edges bool) *View {
	return &View{DPI: 1, Dark: dark, Edges: edges, Start: time.Now(), hover: -1, zoom: 1, rot: viewIso, Stock: true, Fit: true, Allow: zacetniDodatek, Gaps: true}
}

func (v *View) SetModel(m *Model, err error) {
	if err != nil {
		v.Err = err.Error()
		return
	}
	m.Prepare()
	v.size = m.size
	if m.D != nil {
		v.s2.prepare(m.D)
		v.size = [3]float64{m.D.Max.X - m.D.Min.X, m.D.Max.Y - m.D.Min.Y, 0}
	}
	v.face, v.faceOld = nil, Mesh{}
	v.kret, v.rez = nil, nil
	v.Model = m
	v.reset()
}

func (v *View) is3D() bool { return v.Model != nil && v.Model.M != nil }

func (v *View) reset() {
	v.zoom, v.cx, v.cy = 1, 0, 0
	v.rot = viewIso
	if v.isImg() {
		v.cx, v.cy = 0, 0
	} else if v.Model != nil && v.Model.D != nil {
		d := v.Model.D
		v.cx, v.cy = (d.Min.X+d.Max.X)/2, (d.Min.Y+d.Max.Y)/2
	}
}

// Prostor za sliko brez orodne vrstice in spodnje vrstice.
func (v *View) margins() (top, bottom float64) {
	top = 38 * v.DPI
	if v.Dotik && len(v.btns) > 0 {
		top = float64(v.btns[len(v.btns)-1].y1) + 8*v.DPI
	}
	if v.stockOn() {
		if v.Model != nil && v.Model.D != nil {
			return top, 66 * v.DPI
		}
		return top, 47 * v.DPI
	}
	return top, 26 * v.DPI
}

// Doseg klika na črto; prst je manj natančen od miške.
func (v *View) doseg() float64 {
	if v.Dotik {
		return 16 * v.DPI
	}
	return 8 * v.DPI
}

// Slikovnih točk na enoto modela pri trenutni velikosti okna.
func (v *View) ppu() float64 {
	t, b := v.margins()
	w, h := math.Max(20, float64(v.W)-24*v.DPI), math.Max(20, float64(v.H)-t-b-16*v.DPI)
	if v.is3D() {
		f := 1.0
		if v.stockOn() { // da je v oknu tudi surovec
			s := v.stock3()
			q := math.Sqrt(s[0]*s[0] + s[1]*s[1] + s[2]*s[2])
			if v.cyl() {
				d, l := v.cyl3()
				b := v.box()
				e := sub(b.CylC, scale(b.Ax[b.CylAx], dot(b.CylC, b.Ax[b.CylAx])))
				q = math.Hypot(d+2*math.Sqrt(dot(e, e))*v.Model.unit, l)
			}
			f = math.Max(1, q/2/v.Model.unit)
		}
		return math.Min(w, h) / 2 / f * v.zoom
	}
	if v.isImg() {
		return math.Min(math.Min(w/float64(v.Model.I.W), h/float64(v.Model.I.H)), 3*v.DPI) * v.zoom
	}
	sx, sy := v.size[0], v.size[1]
	if v.stockOn() {
		// Plošča in njene mere morajo biti v oknu; pri koti ob robu je treba nekaj prostora.
		p := &v.Model.plate[v.pick()] // cela risba: izbor ne sme spremeniti povečave
		a, b, c := v.stockOf(p)
		x, y := (math.Abs(p.U.X)*a+math.Abs(p.U.Y)*b)/c, (math.Abs(p.U.Y)*a+math.Abs(p.U.X)*b)/c
		if d := stockSize(p.Dia*c, float64(v.Allow)/10) / c; p.Round {
			x, y = max(x, d), max(y, d)
		}
		sx, sy = max(sx, x), max(sy, y)
		w, h = max(20, w-100*v.DPI), max(20, h-50*v.DPI)
	}
	if sx <= 0 && sy <= 0 {
		return v.zoom
	}
	k := math.Inf(1)
	if sx > 0 {
		k = w / sx
	}
	if sy > 0 {
		k = math.Min(k, h/sy)
	}
	return k * v.zoom
}

func (v *View) offset() float64 { t, b := v.margins(); return (t - b) / 2 }

func num(x float64) string {
	p := 2
	if x >= 1000 {
		p = 1
	}
	s := fmt.Sprintf("%.*f", p, x)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if decimalnaPika() {
		return s
	}
	return strings.Replace(s, ".", ",", 1)
}

func (v *View) info() string {
	m := v.Model
	if m == nil {
		return ""
	}
	if m.I != nil {
		why := T("3D-telesa ni v datoteki")
		if m.Kind != "SolidWorks" && m.Kind != "3MF" {
			why = T("3D-zapis tega programa ni javen")
		}
		return T("{1}  ·  slika, shranjena v datoteki ({2})", m.Kind, why)
	}
	if m.M != nil {
		u := " " + T("mm")
		if m.Kind == "STL" || m.Kind == "OBJ" {
			u = ""
		}
		return fmt.Sprintf("%s  ·  %s × %s × %s%s", m.Kind, ln(v.size[0]), ln(v.size[1]), ln(v.size[2]), u)
	}
	if palci && m.D.Units == 4 {
		return fmt.Sprintf("%s  ·  %s × %s in", m.Kind, ln(v.size[0]), ln(v.size[1]))
	}
	u := map[int]string{1: " " + T("palcev"), 2: " " + T("čevljev"), 4: " mm", 5: " cm", 6: " m"}[m.D.Units]
	return fmt.Sprintf("%s  ·  %s × %s%s", m.Kind, num(v.size[0]), num(v.size[1]), u)
}

// Barve po grafični podobi LUXTYUM: temno modra, zlata, cian (brez znakov podjetja).
const (
	luxNavy = 0x0D1726
	luxGold = 0xC9A24D
	luxCyan = 0x29C6E6
)

func (v *View) colors() (bg, fg, dim, panel uint32) {
	if v.Dark {
		return luxNavy, 0xE9EDF3, 0x8FA0B6, 0x1C2B42
	}
	return 0xF6F4EF, luxNavy, 0x5A6678, 0xE4E0D6
}

// Render nariše celotno okno. fast se uporabi med vlečenjem.
func (v *View) Render(fast bool) *Img {
	w, h := max(v.W, 1), max(v.H, 1)
	bg, fg, dim, panel := v.colors()
	bg |= 0xFF000000
	var im *Img
	t0 := time.Now()
	if v.Model != nil {
		if v.Dotik {
			v.layout(8.6 * v.DPI) // število vrstic gumbov določi prostor za sliko
		}
		ppu := v.ppu()
		off := v.offset() / ppu
		if v.is3D() && v.Zapis != nil {
			im = v.slika(w, h, bg)
			v.Zapis.Scena = &Prizor{v.rot, v.cx, v.cy + off, ppu, v.Edges, float32(max(1, v.DPI)), v.boxLines(), v.rez}
		} else if v.is3D() {
			box := v.boxLines()
			k := 2
			if fast {
				k = 1
				if v.slow > 70*time.Millisecond && w > 500 {
					k = 0 // polovična ločljivost
				}
			} else if w*h > 6000000 {
				k = 1
			}
			switch k {
			case 2:
				b := newImg(w*2, h*2)
				b.clear(bg)
				v.s3.draw(v.Model.M, b, v.rot, v.cx, v.cy+off, ppu*2, v.Edges, float32(math.Round(2*math.Max(1, v.DPI))), v.Dark, box)
				im = b.half()
			case 1:
				im = newImg(w, h)
				im.clear(bg)
				v.s3.draw(v.Model.M, im, v.rot, v.cx, v.cy+off, ppu, v.Edges, float32(math.Round(math.Max(1, v.DPI))), v.Dark, box)
			case 0:
				b := newImg((w+1)/2, (h+1)/2)
				b.clear(bg)
				v.s3.draw(v.Model.M, b, v.rot, v.cx, v.cy+off, ppu/2, v.Edges, 1, v.Dark, box)
				im = newImg(w, h)
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						im.Pix[y*w+x] = b.Pix[y/2*b.W+x/2]
					}
				}
			}
			if fast {
				d := time.Since(t0)
				if k == 0 {
					d *= 3
				}
				v.slow = d
			}
		} else if v.isImg() {
			im = v.slika(w, h, bg)
			i := v.Model.I
			im.place(i, float64(w)/2-(v.cx+float64(i.W)/2)*ppu, float64(h)/2+(v.cy+off)*ppu-float64(i.H)/2*ppu, ppu)
		} else {
			im = v.slika(w, h, bg)
			var fills [][]P2
			if v.Polni {
				fills = v.closedLoops()
			}
			v.s2.draw(v.Model.D, im, v.cx, v.cy+off, ppu, float32(1.15*v.DPI), v.Dark, fills)
		}
		v.drawStock(im, ppu, off)
		v.drawGroup(im, ppu, off)
		v.drawSel(im, ppu, off)
		v.drawOs(im, ppu, off)
	} else {
		im = v.slika(w, h, bg)
		msg := T("Nalagam …")
		if v.Err != "" {
			msg = T("Predogled ni mogoč: {1}", Terr(v.Err))
		} else if s := time.Since(v.Start); s > 3*time.Second {
			msg = T("Nalagam … {1} s", fmt.Sprint(int(s.Seconds())))
		}
		th := 9.5 * v.DPI
		if tw := textWidth(msg) * th; tw > float64(w)-20 {
			th *= (float64(w) - 20) / tw
		}
		im.text(msg, (float64(w)-textWidth(msg)*th)/2, float64(h)/2, th, fg)
		v.btns = nil
		return im
	}
	// Gumbi zgoraj, podatki in pomoč spodaj.
	th := 8.6 * v.DPI
	v.layout(th)
	for i, b := range v.btns {
		a := float32(0.85)
		if i == v.hover {
			a = 1
		}
		c := panel
		tc := fg
		if b.on {
			c, tc = luxGold, luxNavy
		}
		im.rect(b.x0, b.y0, b.x1, b.y1, c, a)
		im.text(b.label, float64(b.x0+b.x1)/2-textWidth(b.label)*th/2, float64(b.y0+b.y1)/2+th/2, th, tc)
	}
	by := float64(h) - 9*v.DPI
	info, ith := v.info(), th
	if tw := textWidth(info) * th; v.Dotik && tw > float64(w)-20*v.DPI {
		ith *= (float64(w) - 20*v.DPI) / tw
	}
	x := im.text(info, 10*v.DPI, by, ith, fg)
	help := T("Vleci: vrti  ·  Desni gumb: premik  ·  Kolešček: povečava  ·  Dvoklik: ponastavi")
	if v.stockOn() {
		help = T("Vleci: vrti  ·  Klik na ploskev: surovec na njej  ·  Desni gumb: premik  ·  Kolešček: povečava")
	}
	if !v.is3D() {
		help = T("Klikni črto: mere  ·  Ctrl+klik ali Ctrl+okno: izbor kontur  ·  Vleci: premik  ·  Kolešček: povečava  ·  Dvoklik: prilagodi")
	}
	if v.isImg() {
		help = T("Vleci: premik  ·  Kolešček: povečava  ·  Dvoklik: prilagodi")
	}
	if tw := textWidth(help) * th; !v.Dotik && x+24*v.DPI+tw < float64(w)-10*v.DPI {
		im.text(help, float64(w)-10*v.DPI-tw, by, th, dim)
	}
	ty := by - 19*v.DPI
	if v.stockOn() {
		row := func(t string, size float64, c uint32) {
			if tw := textWidth(t) * size; tw > float64(w)-20*v.DPI {
				size *= (float64(w) - 20*v.DPI) / tw
			}
			im.text(t, 10*v.DPI, ty, size, c)
			ty -= 19 * v.DPI
		}
		if c := v.cut(); c.Is {
			k := v.Model.D.mm()
			if k == 0 {
				k = 1
			}
			row(c.text(k), th, fg)
			row(v.stockText(), 1.2*th, stockInk(v.Dark))
			if t := c.warn(v.Gaps); t != "" {
				row(t, 1.1*th, 0xE8503A)
			}
		} else {
			row(v.stockText(), 1.2*th, stockInk(v.Dark))
		}
	}
	if v.Model.Warn != "" {
		im.text(v.Model.Warn, 10*v.DPI, ty, th, 0xE05A4A)
	}
	return im
}

func (v *View) layout(th float64) {
	var b []button
	if v.is3D() {
		b = []button{{label: T("Izometrija"), action: "iso"}, {label: T("Spredaj"), action: "front"}, {label: T("Zgoraj"), action: "top"},
			{label: T("Desno"), action: "right"}, {label: T("Robovi"), action: "edges", on: v.Edges}}
	} else {
		b = []button{{label: T("Prilagodi"), action: "fit"}}
	}
	if v.isImg() {
		help := T("Temno")
		if v.Dark {
			help = T("Svetlo")
		}
		b = append(b, button{label: help, action: "theme"})
	} else {
		if !v.is3D() {
			b = append(b, button{label: T("Izberi več"), action: "multi", on: v.Multi})
			if v.grp != nil {
				b = append(b, button{label: T("Počisti izbor"), action: "clear"})
			}
			if len(v.closedLoops()) > 0 {
				b = append(b, button{label: T("Zapolni konture"), action: "fill", on: v.Polni})
			}
		}
		b = append(b, button{label: T("Surovec"), action: "stock", on: v.Stock})
		if v.stockOn() && !v.is3D() && len(v.cut().Gaps) > 0 {
			b = append(b, button{label: T("Nesklenjene"), action: "gaps", on: v.Gaps})
		}
		if v.stockOn() {
			n := T("Kvader")
			if !v.is3D() {
				n = T("Plošča")
			}
			if v.cyl() {
				n = T("Valj")
				if !v.is3D() {
					n = T("Krog")
				}
			}
			b = append(b, button{label: n, action: "shape"})
			if v.is3D() && v.cyl() {
				b = append(b, button{label: v.axisName(), action: "axis"})
			}
			if v.face != nil && v.is3D() {
				b = append(b, button{label: T("Po ploskvi"), action: "face", on: true})
			} else if v.skewed() { // sicer sta oba enaka
				n = T("Po oseh")
				if v.Fit {
					n = T("Najmanjši")
				}
				b = append(b, button{label: n, action: "box"})
			}
			b = append(b, button{label: "−", action: "less"},
				button{label: T("Dodatek {1} mm", ln(float64(v.Allow)/10)), action: "more"},
				button{label: "+", action: "more"})
		}
		un := "mm"
		if palci {
			un = "in"
		}
		b = append(b, button{label: un, action: "unit"})
		th2 := T("Temno")
		if v.Dark {
			th2 = T("Svetlo")
		}
		b = append(b, button{label: th2, action: "theme"})
		if v.rez != nil { // na koncu, da se drugi gumbi ne premaknejo
			b = append(b, button{label: v.rezNapis(), action: "rez", on: true})
		}
	}
	x, y, vis, raz := 8*v.DPI, 8*v.DPI, 22*v.DPI, 4*v.DPI
	if v.Dotik {
		vis, raz = 34*v.DPI, 6*v.DPI
	}
	v.btns = v.btns[:0]
	for _, q := range b {
		w := textWidth(q.label)*th + 16*v.DPI
		if v.Dotik {
			w = max(w, 38*v.DPI)
		}
		if x+w > float64(v.W)-6*v.DPI {
			if !v.Dotik {
				break
			}
			if x > 8*v.DPI {
				x, y = 8*v.DPI, y+vis+raz
			}
		}
		q.x0, q.y0, q.x1, q.y1 = int(x), int(y), int(x+w), int(y+vis)
		v.btns = append(v.btns, q)
		x = float64(q.x1) + raz
	}
}

func (v *View) hit(x, y int) int {
	for i, b := range v.btns {
		if x >= b.x0 && x < b.x1 && y >= b.y0 && y < b.y1 {
			return i
		}
	}
	return -1
}

func (v *View) do(action string) {
	set := func(q Quat) { v.reset(); v.rot = q }
	switch action {
	case "iso", "fit":
		v.reset()
	case "front":
		set(viewFront)
	case "top":
		set(viewTop)
	case "right":
		set(viewRight)
	case "edges":
		v.Edges = !v.Edges
	case "theme":
		v.Dark = !v.Dark
	case "unit":
		palci = !palci
	case "stock":
		v.Stock = !v.Stock
	case "multi":
		v.Multi = !v.Multi
	case "gaps":
		v.Gaps = !v.Gaps
	case "fill":
		v.Polni = !v.Polni
	case "clear":
		v.grp = nil
	case "rez":
		v.rez = nil
	case "face":
		v.clearFace()
	case "box":
		v.clearFace()
		if v.cyl() { // preklop škatle ne sme sam zamenjati oblike
			v.Shape = 2
		} else {
			v.Shape = 1
		}
		v.Fit = !v.Fit
		v.Axis = 0
	case "axis":
		v.Axis = v.box().CylAx + 1
		v.Axis = v.Axis%3 + 1
		v.Shape = 2
	case "shape":
		if v.cyl() {
			v.Shape = 1
		} else {
			v.Shape = 2
		}
	case "more", "less":
		i := 0
		for i < len(allowances)-1 && allowances[i] < v.Allow {
			i++
		}
		if action == "more" {
			i = min(i+1, len(allowances)-1)
		} else {
			i = max(i-1, 0)
		}
		v.Allow = allowances[i]
	}
	if strings.Contains("edges theme unit stock more less box gaps", action) && v.Save != nil {
		v.Save(v)
	}
}

// Vsi dogodki vrnejo true, kadar je treba znova narisati.

func (v *View) Down(btn, x, y int) bool {
	if v.Model == nil {
		return false
	}
	if btn == 1 {
		if i := v.hit(x, y); i >= 0 {
			v.do(v.btns[i].action)
			return true
		}
	}
	v.mx, v.my = x, y
	v.dnX, v.dnY, v.tap = x, y, btn == 1 && !v.isImg() && (!v.is3D() || v.stockOn())
	v.drag = 2
	if btn == 1 && v.is3D() {
		v.drag = 1
	} else if btn == 1 && !v.isImg() && v.multi() {
		v.drag = 3 // okno za izbor
	}
	return false
}

func (v *View) Up() bool {
	d, win := v.drag != 0, v.drag == 3
	v.drag = 0
	if d && v.tap {
		if v.is3D() {
			v.predDot, v.predFace = [2]int{v.Shape, v.Axis}, v.face != nil
			v.pickFace(v.dnX, v.dnY)
		} else if win {
			v.toggleAt(v.dnX, v.dnY)
		} else {
			v.click(v.dnX, v.dnY)
		}
	} else if win {
		v.window(v.dnX, v.dnY, v.mx, v.my)
	}
	v.tap = false
	return d
}

func (v *View) Move(x, y int) bool {
	if v.drag == 0 {
		h := v.hit(x, y)
		c := h != v.hover
		v.hover = h
		return c
	}
	if v.tap { // drobni premiki ob kliku ne vlečejo risbe
		if math.Hypot(float64(x-v.dnX), float64(y-v.dnY)) < v.doseg()/2 {
			return false
		}
		v.tap = false
	}
	dx, dy := float64(x-v.mx), float64(y-v.my)
	if dx == 0 && dy == 0 {
		return false
	}
	v.mx, v.my = x, y
	if v.drag == 3 {
		return true
	}
	if v.drag == 1 {
		v.rot = axisQ(dx*0.5/v.DPI, 0, 1, 0).mul(axisQ(dy*0.5/v.DPI, 1, 0, 0)).mul(v.rot)
	} else {
		k := v.ppu()
		v.cx -= dx / k
		v.cy += dy / k
	}
	return true
}

func (v *View) Wheel(steps float64, x, y int) bool {
	if v.Model == nil {
		return false
	}
	px, py := float64(x)-float64(v.W)/2, float64(v.H)/2+v.offset()-float64(y)
	k0 := v.ppu()
	hi := 400.0
	if !v.is3D() {
		hi = 1e5
	}
	v.zoom = math.Min(math.Max(v.zoom*math.Pow(1.18, steps), 0.1), hi)
	k1 := v.ppu()
	v.cx += px/k0 - px/k1
	v.cy += py/k0 - py/k1
	return true
}

// Ščip z dvema prstoma: povečava za faktor f okoli (x, y) in premik za (dx, dy) točk.
func (v *View) Pinch(f float64, x, y int, dx, dy float64) bool {
	if v.Model == nil || !(f > 0) || math.IsInf(f, 0) {
		return false
	}
	k := v.ppu()
	v.cx -= dx / k
	v.cy += dy / k
	return v.Wheel(math.Log(f)/math.Log(1.18), x, y)
}

// Cancel prekine vlečenje brez klika (npr. ko se zaslona dotakne še drugi prst).
func (v *View) Cancel() bool {
	d := v.drag != 0
	v.drag, v.tap = 0, false
	return d
}

func (v *View) Double(x, y int) bool {
	if v.Model == nil || v.hit(x, y) >= 0 {
		return v.Down(1, x, y)
	}
	v.reset()
	return true
}

// Tipke: navidezne kode Windows.
func (v *View) Key(k int) bool {
	if v.Model == nil {
		return false
	}
	step := func(a, x, y float64) {
		if v.is3D() {
			v.rot = axisQ(a, x, y, 0).mul(v.rot)
		} else {
			p := v.ppu()
			v.cx += y * a / 15 * 60 / p
			v.cy -= x * a / 15 * 60 / p
		}
	}
	switch k {
	case 0x1B:
		v.sel, v.prev, v.grp = nil, nil, nil
	case 0x24, 'R':
		v.reset()
	case 0x25:
		step(-15, 0, 1)
	case 0x27:
		step(15, 0, 1)
	case 0x26:
		step(-15, 1, 0)
	case 0x28:
		step(15, 1, 0)
	case 'E':
		v.do("edges")
	case 'T':
		v.do("theme")
	case 'B':
		v.do("stock")
	case 'O':
		if v.is3D() && v.cyl() {
			v.do("axis")
		}
	case 'M':
		if v.skewed() {
			v.do("box")
		}
	case 'V':
		v.do("shape")
	case '1':
		v.do("front")
	case '2':
		v.do("top")
	case '3':
		v.do("right")
	case 0xBB, 0x6B:
		return v.Wheel(2, v.W/2, v.H/2)
	case 0xBD, 0x6D:
		return v.Wheel(-2, v.W/2, v.H/2)
	default:
		return false
	}
	return true
}

// Sličica: prozorno ozadje za 3D, svetel list za risbe.
func thumbnail(m *Model, size int) *Img {
	const k = 2
	im := newImg(size*k, size*k)
	if m.I != nil {
		i := m.I
		k := float64(size) / float64(max(i.W, i.H))
		o := newImg(size, size)
		o.place(i, (float64(size)-float64(i.W)*k)/2, (float64(size)-float64(i.H)*k)/2, k)
		return o
	}
	if m.M != nil {
		m.M.prepare() // brez izračuna surovca, sličica ga ne kaže
		R := viewIso.mat()
		lo, hi := P2{1e9, 1e9}, P2{-1e9, -1e9}
		for _, i := range m.M.Tri {
			p := m.M.Pos[i]
			x, y := float64(R[0]*p.X+R[1]*p.Y+R[2]*p.Z), float64(R[3]*p.X+R[4]*p.Y+R[5]*p.Z)
			lo, hi = P2{min(lo.X, x), min(lo.Y, y)}, P2{max(hi.X, x), max(hi.Y, y)}
		}
		e := max(hi.X-lo.X, hi.Y-lo.Y, 1e-6)
		var s Scene3D
		s.draw(m.M, im, viewIso, (lo.X+hi.X)/2, (lo.Y+hi.Y)/2, float64(size*k)*0.92/e, true, 1.6, false, nil)
		return im.half()
	}
	im.clear(0xFFFFFFFF)
	d := m.D
	var s Scene2D
	s.prepare(d)
	e := max(d.Max.X-d.Min.X, d.Max.Y-d.Min.Y)
	if e <= 0 {
		e = 1
	}
	s.draw(d, im, (d.Min.X+d.Max.X)/2, (d.Min.Y+d.Max.Y)/2, float64(size*k)*0.92/e, float32(max(2, float64(size)/90)), false, nil)
	return im.half()
}

func (v *View) pick() int {
	if v.Fit {
		return 1
	}
	return 0
}

// Izbrana škatla z izbrano osjo valja.
func (v *View) box() *Box {
	b := v.Model.box[v.pick()]
	if v.face != nil {
		b = *v.face
	}
	if v.Axis > 0 && b.D[v.Axis-1] > 1e-6 {
		b.CylAx = v.Axis - 1
	}
	b.CylC, b.Dia = b.Cyl[b.CylAx].C, b.Cyl[b.CylAx].Dia
	return &b
}

func (v *View) plate() *Plate {
	if v.grp != nil {
		return &v.gPlate[v.pick()]
	}
	return &v.Model.plate[v.pick()]
}

// Sklenjene konture risbe za polnjenje. Polni se po sodo-lihem pravilu, zato luknje
// ostanejo prazne (kot pri šrafuri SOLID z izbiro vseh kontur).
func (v *View) closedLoops() [][]P2 {
	if v.Model == nil || v.Model.D == nil {
		return nil
	}
	var l [][]P2
	for _, lp := range v.Model.cut.loops {
		if !lp.open && len(lp.pts) > 2 {
			l = append(l, lp.pts)
		}
	}
	return l
}

func (v *View) cut() *Cut {
	if v.grp != nil {
		return &v.gCut
	}
	return &v.Model.cut
}

func (v *View) skewed() bool {
	if v.is3D() {
		return v.Model.box[1].Skew
	}
	if v.grp != nil {
		return v.gPlate[1].Skewed
	}
	return v.Model.plate[1].Skewed
}

// Ime osi valja. Osi modela so prave osi iz datoteke, tudi če je bil model za prikaz
// obrnjen; pri poševnem surovcu os pove dolžina.
func (v *View) axisName() string {
	b := v.box()
	if b.Skew {
		return T("Os {1} mm", ln(math.Round(b.D[b.CylAx]*v.Model.unit*10)/10))
	}
	n := [3]string{"X", "Y", "Z"}
	if v.Model.M.YUp {
		n = [3]string{"X", "Z", "Y"}
	}
	return T("Os {1}", n[b.CylAx])
}

func stockInk(dark bool) uint32 {
	if dark {
		return 0xE3BF66
	}
	return 0x8C6A1E
}

// Mere surovca (škatle) v mm po oseh škatle.
func (v *View) stock3() (s [3]float64) {
	a := float64(v.Allow) / 10
	for k, d := range v.box().D {
		s[k] = stockSize(d*v.Model.unit, a)
	}
	return
}

func (v *View) corner(i int) Vec3 {
	b, s := v.box(), v.stock3()
	p := b.C
	for k := 0; k < 3; k++ {
		h := s[k] / 2 / v.Model.unit
		if i>>k&1 == 0 {
			h = -h
		}
		p = add(p, scale(b.Ax[k], h))
	}
	return Vec3{float32(p.X), float32(p.Y), float32(p.Z)}
}

// Ali je izbran valj (pri risbi krog).
func (v *View) cyl() bool {
	if v.Shape != 0 {
		return v.Shape == 2
	}
	if v.is3D() {
		return v.box().Round
	}
	return v.plate().Round
}

// Premer in dolžina valja v mm.
func (v *View) cyl3() (d, l float64) {
	a, b := float64(v.Allow)/10, v.box()
	return stockSize(b.Dia*v.Model.unit, a), stockSize(b.D[b.CylAx]*v.Model.unit, a)
}

// Točka na obodu valja: kot in stran (-1 ali 1).
func (v *View) rim(ang, side float64) Vec3 {
	d, l := v.cyl3()
	b := v.box()
	s, c := math.Sincos(ang)
	k := 1 / v.Model.unit
	p := add(b.CylC, scale(b.Ax[b.CylAx], side*l/2*k))
	p = add(p, add(scale(b.Ax[(b.CylAx+1)%3], c*d/2*k), scale(b.Ax[(b.CylAx+2)%3], s*d/2*k)))
	return Vec3{float32(p.X), float32(p.Y), float32(p.Z)}
}

// Kota, pri katerih se valj vidi kot obris.
func (v *View) silhouette() float64 {
	R := v.rot.mat()
	b := v.box()
	z := P3{float64(R[6]), float64(R[7]), float64(R[8])}
	return math.Atan2(dot(b.Ax[(b.CylAx+2)%3], z), dot(b.Ax[(b.CylAx+1)%3], z)) + math.Pi/2
}

func (v *View) boxLines() []Vec3 {
	if !v.stockOn() {
		return nil
	}
	if v.cyl() {
		var l []Vec3
		const n = 96
		for _, s := range [2]float64{-1, 1} {
			for i := 0; i < n; i++ {
				l = append(l, v.rim(2*math.Pi*float64(i)/n, s), v.rim(2*math.Pi*float64(i+1)/n, s))
			}
		}
		a := v.silhouette()
		return append(l, v.rim(a, -1), v.rim(a, 1), v.rim(a+math.Pi, -1), v.rim(a+math.Pi, 1))
	}
	var l []Vec3
	for i := 0; i < 8; i++ {
		for k := 0; k < 3; k++ {
			if i>>k&1 == 0 {
				l = append(l, v.corner(i), v.corner(i|1<<k))
			}
		}
	}
	return l
}

// Milimetrov na enoto risbe; 0, kadar enota ni zapisana.
func (d *Drawing) mm() float64 {
	return map[int]float64{1: 25.4, 2: 304.8, 4: 1, 5: 10, 6: 1000}[d.Units]
}

// Mere plošče za risbo v mm (ali v enotah risbe, če enota ni znana).
func (v *View) stock2() (w, h, k float64) { return v.stockOf(v.plate()) }

func (v *View) stockOf(p *Plate) (w, h, k float64) {
	if k = v.Model.D.mm(); k == 0 {
		k = 1
	}
	a := float64(v.Allow) / 10
	return stockSize(p.W*k, a), stockSize(p.H*k, a), k
}

func (v *View) dia2() float64 {
	_, _, k := v.stock2()
	return stockSize(v.plate().Dia*k, float64(v.Allow)/10)
}

func (v *View) stockText() string {
	tail := "  ·  " + T("brez dodatka")
	if v.Allow > 0 {
		tail = "  ·  " + T("dodatek {1} mm na stran", ln(float64(v.Allow)/10))
	}
	var a, b string
	if d := v.Model.D; d != nil {
		w, h, _ := v.stock2()
		a = T("plošča {1} × {2} mm", ln(max(w, h)), ln(min(w, h)))
		b = T("krog Ø{1} mm", ln(v.dia2()))
		if d.mm() == 0 {
			tail += "  ·  " + T("enota ni zapisana, računam v mm")
		}
	} else {
		s := v.stock3()
		l := s[:]
		sortFloats(l)
		a = T("kvader {1} × {2} × {3} mm", ln(l[2]), ln(l[1]), ln(l[0]))
		d, n := v.cyl3()
		b = T("valj Ø{1} × {2} mm", ln(d), ln(n))
	}
	if v.cyl() {
		a, b = b, a
	}
	if v.face != nil && v.is3D() {
		tail += "  ·  " + T("na izbrani ploskvi")
	} else if v.skewed() {
		if v.Fit {
			tail += "  ·  " + T("najmanjši, poševno na osi")
		} else {
			tail += "  ·  " + T("poravnan z osmi")
		}
	}
	head := T("Surovec: {1}", "")
	if v.grp != nil {
		n := v.gCut.Parts
		head = T("Surovec za izbor ({1}): ", count(n, "kos", "kosa", "kosi", "kosov"))
		if n == 0 {
			head = T("Surovec za izbor: ")
		}
	} else if v.Model.Kind == "STL" {
		tail += "  ·  " + T("STL nima enote, računam v mm")
	} else if v.Model.Kind == "OBJ" {
		tail += "  ·  " + T("OBJ nima enote, računam v mm")
	}
	return head + a + "  (" + T("ali {1}", b) + ")" + tail
}

// Kote na robovih surovca; pri risbah tudi sam pravokotnik.
func (v *View) drawStock(im *Img, ppu, off float64) {
	if !v.stockOn() {
		return
	}
	type lab struct {
		s      string
		x, y   float64
		nx, ny float64
	}
	var ls []lab
	ox, oy := float64(im.W)/2-v.cx*ppu, float64(im.H)/2+(v.cy+off)*ppu
	if v.is3D() && v.cyl() {
		R := v.rot.mat()
		on := func(p Vec3) P2 {
			return P2{ox + ppu*float64(R[0]*p.X+R[1]*p.Y+R[2]*p.Z), oy - ppu*float64(R[3]*p.X+R[4]*p.Y+R[5]*p.Z)}
		}
		d, l := v.cyl3()
		a := v.silhouette()
		c0, c1 := on(v.rim(a, -1)), on(v.rim(a, 1))
		e0, e1 := on(v.rim(a+math.Pi, -1)), on(v.rim(a+math.Pi, 1))
		mid := P2{(c0.X + c1.X + e0.X + e1.X) / 4, (c0.Y + c1.Y + e0.Y + e1.Y) / 4}
		put := func(s string, at P2) {
			n := math.Max(1, math.Hypot(at.X-mid.X, at.Y-mid.Y))
			ls = append(ls, lab{s, at.X, at.Y, (at.X - mid.X) / n, (at.Y - mid.Y) / n})
		}
		p, q := P2{(c0.X + c1.X) / 2, (c0.Y + c1.Y) / 2}, P2{(e0.X + e1.X) / 2, (e0.Y + e1.Y) / 2}
		if q.Y+0.2*q.X > p.Y+0.2*p.X {
			p = q
		}
		if dist(c0, c1) >= 18*v.DPI {
			put(ln(l), p)
		}
		// Premer ob skrajni točki bližnjega kroga.
		side := 1.0
		if z := v.box().Ax[v.box().CylAx]; float64(R[6])*z.X+float64(R[7])*z.Y+float64(R[8])*z.Z < 0 {
			side = -1
		}
		far, at := -1.0, P2{}
		for i := 0; i < 48; i++ {
			x := on(v.rim(2*math.Pi*float64(i)/48, side))
			if w := dist(x, mid) + 0.4*dist(x, p); w > far {
				far, at = w, x
			}
		}
		put("Ø"+ln(d), at)
	} else if v.is3D() {
		R := v.rot.mat()
		var c [8]P2
		var mid P2
		for i := range c {
			p := v.corner(i)
			c[i] = P2{ox + ppu*float64(R[0]*p.X+R[1]*p.Y+R[2]*p.Z), oy - ppu*float64(R[3]*p.X+R[4]*p.Y+R[5]*p.Z)}
			mid.X += c[i].X / 8
			mid.Y += c[i].Y / 8
		}
		s := v.stock3()
		for k := 0; k < 3; k++ {
			best, at := -1.0, P2{}
			for i := 0; i < 8; i++ {
				if i>>k&1 != 0 {
					continue
				}
				a, b := c[i], c[i|1<<k]
				if math.Hypot(a.X-b.X, a.Y-b.Y) < 18*v.DPI {
					continue
				}
				m := P2{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
				// Najbolj zunanji rob; ob izenačenju spodnji oziroma desni.
				if q := math.Hypot(m.X-mid.X, m.Y-mid.Y) + 0.02*(m.Y-mid.Y) + 0.01*(m.X-mid.X); q > best {
					best, at = q, m
				}
			}
			if best >= 0 {
				l := math.Max(1, math.Hypot(at.X-mid.X, at.Y-mid.Y))
				ls = append(ls, lab{ln(s[k]), at.X, at.Y, (at.X - mid.X) / l, (at.Y - mid.Y) / l})
			}
		}
	} else {
		p := v.plate()
		w, h, k := v.stock2()
		X := func(q P2) P2 { return P2{ox + q.X*ppu, oy - q.Y*ppu} }
		f := func(x float64) float32 { return float32(min(max(x, -1e7), 1e7)) }
		seg := func(a, b P2, c uint32, lw float64) {
			im.line(f(a.X), f(a.Y), f(b.X), f(b.Y), float32(lw*v.DPI), c, 1, 0, im.H)
		}
		ring := func(c P2, r float64, col uint32, lw float64) {
			const n = 128
			a := P2{c.X + r, c.Y}
			for i := 1; i <= n; i++ {
				s, co := math.Sincos(2 * math.Pi * float64(i) / n)
				b := P2{c.X + r*co, c.Y + r*s}
				seg(a, b, col, lw)
				a = b
			}
		}
		if v.cyl() {
			c, r := X(p.DC), v.dia2()/k/2*ppu
			ring(c, r, stockColor, 1.2)
			ls = append(ls, lab{"Ø" + ln(v.dia2()), c.X, c.Y + r, 0, 1})
		} else {
			at := func(x, y float64) P2 {
				return X(P2{p.C.X + p.U.X*x - p.U.Y*y, p.C.Y + p.U.Y*x + p.U.X*y})
			}
			hw, hh := w/k/2, h/k/2
			q := [5]P2{at(-hw, -hh), at(hw, -hh), at(hw, hh), at(-hw, hh), at(-hw, -hh)}
			c := X(p.C)
			for i := 0; i < 4; i++ {
				seg(q[i], q[i+1], stockColor, 1.2)
			}
			// Po ena kota na smer: spodnja oziroma desna stranica.
			for i := 0; i < 2; i++ {
				m := P2{(q[i].X + q[i+1].X) / 2, (q[i].Y + q[i+1].Y) / 2}
				o := P2{(q[i+2].X + q[(i+3)%4].X) / 2, (q[i+2].Y + q[(i+3)%4].Y) / 2}
				if o.Y+0.9*o.X > m.Y+0.9*m.X {
					m = o
				}
				n := math.Max(1, dist(m, c))
				ls = append(ls, lab{ln([2]float64{w, h}[i]), m.X, m.Y, (m.X - c.X) / n, (m.Y - c.Y) / n})
			}
		}
		if v.cut().Is && v.Gaps {
			for _, g := range v.cut().Gaps {
				ring(X(g), 8*v.DPI, 0xE8503A, 2)
			}
		}
	}
	bg, _, _, _ := v.colors()
	th := 10 * v.DPI
	for _, l := range ls {
		w := textWidth(l.s)*th + 10*v.DPI
		h := th + 9*v.DPI
		x, y := l.x+l.nx*(w/2+4*v.DPI), l.y+l.ny*(h/2+4*v.DPI)
		t, b := v.margins()
		x = min(max(x, w/2+2), float64(im.W)-w/2-2)
		y = min(max(y, t+h/2), float64(im.H)-b-h/2)
		im.rect(int(x-w/2), int(y-h/2), int(x+w/2), int(y+h/2), bg, 0.85)
		im.text(l.s, x-w/2+5*v.DPI, y+th/2, th, stockInk(v.Dark))
	}
}
