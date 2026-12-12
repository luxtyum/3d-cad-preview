// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Lasten bralnik DWG: iz glave risbe (specifikacija ODA 5.4.1, poglavje 9) preberemo
// samo enoto risbe INSUNITS. Glava je dolg zaporedni tok spremenljivk, zato je treba
// preskočiti vse pred njo. INSUNITS obstaja od R2000 naprej.

// Vrne INSUNITS ali -1, če je ni mogoče prebrati.
func (f *dwgFile) insUnits() (u int) {
	defer func() {
		if recover() != nil {
			u = -1
		}
	}()
	d := f.hdr
	if f.ver < dR15 || len(d) < 24 {
		return -1
	}
	o := 20
	if f.ver >= dR24 && f.maint > 3 || f.ver >= dR32 {
		o += 4
	}
	b := &bits{d: d, p: o * 8, ver: f.ver}
	v := f.ver
	if v >= dR21 {
		// Nizi so v ločenem toku; ne potrebujemo jih, zato jih beremo kot prazne.
		b.str = &bits{d: make([]byte, 256), ver: v}
		if v >= dR21 { // velikost v bitih
			b.rl()
		}
	}
	h := func() { // ročice so pri R2007+ v ločenem toku
		if v < dR21 {
			b.h()
		}
	}
	if v >= dR27 {
		b.bll()
	}
	for i := 0; i < 4; i++ {
		b.bd()
	}
	for i := 0; i < 4; i++ {
		b.tv()
	}
	b.bl()
	b.bl()
	if v < dR18 {
		h() // trenutni pogled
	}
	b.b() // DIMASO
	b.b() // DIMSHO
	for i := 0; i < 7; i++ {
		b.b() // PLINEGEN … LIMCHECK
	}
	if v >= dR18 {
		b.b()
	}
	for i := 0; i < 4; i++ {
		b.b() // USRTIMER, SKPOLY, ANGDIR, SPLFRAME
	}
	b.b()  // MIRRTEXT
	b.b()  // WORLDVIEW
	b.b()  // TILEMODE
	b.b()  // PLIMCHECK
	b.b()  // VISRETAIN
	b.b()  // DISPSILH
	b.b()  // PELLIPSE
	b.bs() // PROXYGRAPHICS
	for i := 0; i < 5; i++ {
		b.bs() // TREEDEPTH, LUNITS, LUPREC, AUNITS, AUPREC
	}
	b.bs() // ATTMODE
	b.bs() // PDMODE
	if v >= dR18 {
		b.bl()
		b.bl()
		b.bl()
	}
	for i := 0; i < 19; i++ {
		b.bs() // USERI1 … TEXTQLTY
	}
	for i := 0; i < 21; i++ {
		b.bd() // LTSCALE … CELTSCALE
	}
	if v <= dR18 {
		b.tv() // MENUNAME
	}
	for i := 0; i < 4; i++ {
		b.bl()
	}
	if v >= dR18 {
		b.bl()
		b.bl()
		b.bl()
	}
	for i := 0; i < 4; i++ {
		b.bl()
	}
	b.cmc() // CECOLOR
	b.h()   // HANDSEED (vedno v podatkovnem toku)
	h()     // CLAYER
	h()     // TEXTSTYLE
	h()     // CELTYPE
	if v >= dR21 {
		h() // CMATERIAL
	}
	h()    // DIMSTYLE
	h()    // CMLSTYLE
	b.bd() // PSVPSCALE
	// Papir in model: enaka skupina dvakrat.
	for k := 0; k < 2; k++ {
		b.p3d()
		b.p3d()
		b.p3d()
		b.p2r()
		b.p2r()
		b.bd()
		b.p3d()
		b.p3d()
		b.p3d()
		h()
		h()
		b.bs()
		h()
		for i := 0; i < 6; i++ {
			b.p3d()
		}
	}
	b.tv() // DIMPOST
	b.tv() // DIMAPOST
	for i := 0; i < 9; i++ {
		b.bd() // DIMSCALE … DIMTM
	}
	if v >= dR21 {
		b.bd()
		b.bd()
		b.bs()
		b.cmc()
	}
	for i := 0; i < 6; i++ {
		b.b() // DIMTOL … DIMSE2
	}
	b.bs() // DIMTAD
	b.bs() // DIMZIN
	b.bs() // DIMAZIN
	if v >= dR21 {
		b.bs() // DIMARCSYM
	}
	for i := 0; i < 8; i++ {
		b.bd() // DIMTXT … DIMGAP
	}
	b.bd() // DIMALTRND
	b.b()  // DIMALT
	b.bs() // DIMALTD
	for i := 0; i < 4; i++ {
		b.b() // DIMTOFL, DIMSAH, DIMTIX, DIMSOXD
	}
	b.cmc()
	b.cmc()
	b.cmc()
	for i := 0; i < 11; i++ {
		b.bs() // DIMADEC … DIMJUST
	}
	b.b() // DIMSD1
	b.b() // DIMSD2
	for i := 0; i < 4; i++ {
		b.bs() // DIMTOLJ … DIMALTTZ
	}
	b.b()  // DIMUPT
	b.bs() // DIMATFIT
	if v >= dR21 {
		b.b() // DIMFXLON
	}
	if v >= dR24 {
		b.b()
		b.bd()
		b.tv()
		b.bd()
		b.tv()
	}
	for i := 0; i < 5; i++ {
		h() // DIMTXSTY … DIMBLK2
	}
	if v >= dR21 {
		h()
		h()
		h()
	}
	b.bs() // DIMLWD
	b.bs() // DIMLWE
	for i := 0; i < 9; i++ {
		h() // kontrolni objekti
	}
	if v <= dR15 {
		h()
	}
	h()
	h()
	h()
	b.bs() // TSTACKALIGN
	b.bs() // TSTACKSIZE
	b.tv() // HYPERLINKBASE
	b.tv() // STYLESHEET
	h()
	h()
	h()
	if v >= dR18 {
		h()
		h()
	}
	if v >= dR21 {
		h()
	}
	if v >= dR27 {
		h()
	}
	b.bl() // zastavice
	u = b.bs()
	if u < 0 || u > 24 {
		return -1
	}
	return u
}
