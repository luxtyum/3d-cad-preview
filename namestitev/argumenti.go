// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

// Argumenti namestitve iz ukazne vrstice (tiha namestitev, npr. za WinGet):
//
//	setup.exe /tiho [/jezik sl] [/formati step,dxf | vse] [/mb 20] [/enota mm|in]
//
// Angleške sopomenke: /silent /quiet, /language, /formats, /maxmb, /unit. Vrednost je
// lahko ločena s presledkom, »=« ali »:« (/jezik=sl). Ta datoteka nima omejitve na Windows,
// da jo preizkusi pokrijejo tudi v Linuxu.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var jeziki = [][3]string{
	{"bg", "Български", "Bulgarian"}, {"cs", "Čeština", "Czech"}, {"da", "Dansk", "Danish"}, {"de", "Deutsch", "German"},
	{"el", "Ελληνικά", "Greek"}, {"en", "English", ""}, {"es", "Español", "Spanish"}, {"et", "Eesti", "Estonian"},
	{"fi", "Suomi", "Finnish"}, {"fr", "Français", "French"}, {"ga", "Gaeilge", "Irish"}, {"hr", "Hrvatski", "Croatian"},
	{"hu", "Magyar", "Hungarian"}, {"it", "Italiano", "Italian"}, {"lt", "Lietuvių", "Lithuanian"}, {"lv", "Latviešu", "Latvian"},
	{"mt", "Malti", "Maltese"}, {"nl", "Nederlands", "Dutch"}, {"pl", "Polski", "Polish"}, {"pt", "Português", "Portuguese"},
	{"ro", "Română", "Romanian"}, {"sk", "Slovenčina", "Slovak"}, {"sl", "Slovenščina", "Slovenian"}, {"sv", "Svenska", "Swedish"},
	{"tr", "Türkçe", "Turkish"}, {"ru", "Русский", "Russian"}, {"uk", "Українська", "Ukrainian"},
	{"zh", "中文（简体）", "Chinese"}, {"ja", "日本語", "Japanese"}, {"ko", "한국어", "Korean"}, {"vi", "Tiếng Việt", "Vietnamese"},
	{"id", "Bahasa Indonesia", "Indonesian"}, {"hi", "हिन्दी", "Hindi"}, {"th", "ไทย", "Thai"},
}

// Največja meja velikosti datoteke (MB) v čarovniku in pri /mb.
const najvecMB = 500

// Vrste datotek v vrstnem redu na zaslonu.
var koncnice = []string{".step", ".stp", ".igs", ".iges", ".sat", ".sab", ".x_t", ".x_b", ".stl", ".3mf", ".amf", ".obj",
	".dxf", ".dwg", ".sldprt", ".catpart", ".prt"}

// Imena vrst za /formati: končnica (z piko ali brez) ali ime zapisa, ki zajame vse njegove končnice.
var skupineKoncnic = map[string][]string{
	"step": {".step", ".stp"}, "stp": {".step", ".stp"},
	"iges": {".igs", ".iges"}, "igs": {".igs", ".iges"},
	"acis": {".sat", ".sab"}, "sat": {".sat", ".sab"}, "sab": {".sat", ".sab"},
	"parasolid": {".x_t", ".x_b"}, "x_t": {".x_t", ".x_b"}, "x_b": {".x_t", ".x_b"}, "xt": {".x_t", ".x_b"},
	"solidworks": {".sldprt"}, "sldprt": {".sldprt"},
	"catia": {".catpart"}, "catpart": {".catpart"},
	"proe": {".prt"}, "creo": {".prt"}, "prt": {".prt"},
	"stl": {".stl"}, "3mf": {".3mf"}, "amf": {".amf"}, "obj": {".obj"}, "dxf": {".dxf"}, "dwg": {".dwg"},
}

// Nastavitve tihe namestitve; prazno ali 0 pomeni »kot prej ali privzeto«.
type tiheNastavitve struct {
	tiho     bool
	jezik    string
	koncnice []string
	mb       int
	enota    string
}

var errArgumenti = errors.New("napačni argumenti")

func jeJezik(k string) bool {
	for _, j := range jeziki {
		if j[0] == k {
			return true
		}
	}
	return false
}

// Razčleni seznam vrst (»step,dxf«, ».stl;.obj«, »vse«) v končnice v vrstnem redu koncnice.
func razcleniFormate(s string) ([]string, error) {
	izb := map[string]bool{}
	for _, d := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		d = strings.TrimPrefix(d, ".")
		if d == "vse" || d == "all" || d == "*" {
			for _, e := range koncnice {
				izb[e] = true
			}
			continue
		}
		g, ok := skupineKoncnic[d]
		if !ok {
			return nil, fmt.Errorf("%w: neznana vrsta datotek %q", errArgumenti, d)
		}
		for _, e := range g {
			izb[e] = true
		}
	}
	var o []string
	for _, e := range koncnice {
		if izb[e] {
			o = append(o, e)
		}
	}
	if len(o) == 0 {
		return nil, fmt.Errorf("%w: /formati brez vrst datotek", errArgumenti)
	}
	return o, nil
}

// Prebere argumente namestitve. /odstrani obravnava main posebej in ga tu preskoči.
func beriArgumente(args []string) (tiheNastavitve, error) {
	var n tiheNastavitve
	// /tiho najprej, da tudi pri napaki v drugih argumentih vemo, da okna ne smemo odpreti.
	for _, a := range args {
		switch strings.ToLower(strings.TrimLeft(a, "/-")) {
		case "tiho", "silent", "quiet", "s":
			n.tiho = true
		}
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "/") && !strings.HasPrefix(a, "-") {
			return n, fmt.Errorf("%w: %q", errArgumenti, a)
		}
		ime, vr, imaVr := strings.Cut(strings.TrimLeft(a, "/-"), "=")
		if !imaVr {
			ime, vr, imaVr = strings.Cut(ime, ":")
		}
		ime = strings.ToLower(ime)
		vrednost := func() (string, error) {
			if imaVr {
				return vr, nil
			}
			if i+1 < len(args) {
				i++
				return args[i], nil
			}
			return "", fmt.Errorf("%w: /%s brez vrednosti", errArgumenti, ime)
		}
		switch ime {
		case "tiho", "silent", "quiet", "s":
			n.tiho = true
		case "odstrani":
		case "jezik", "language", "lang":
			v, err := vrednost()
			if err != nil {
				return n, err
			}
			v = strings.ToLower(v)
			if !jeJezik(v) {
				return n, fmt.Errorf("%w: neznan jezik %q", errArgumenti, v)
			}
			n.jezik = v
		case "formati", "formats", "koncnice":
			v, err := vrednost()
			if err != nil {
				return n, err
			}
			if n.koncnice, err = razcleniFormate(v); err != nil {
				return n, err
			}
		case "mb", "maxmb":
			v, err := vrednost()
			if err != nil {
				return n, err
			}
			mb, e := strconv.Atoi(v)
			if e != nil || mb < 1 || mb > najvecMB {
				return n, fmt.Errorf("%w: /mb mora biti med 1 in %d", errArgumenti, najvecMB)
			}
			n.mb = mb
		case "enota", "unit":
			v, err := vrednost()
			if err != nil {
				return n, err
			}
			switch v = strings.ToLower(v); v {
			case "mm", "in":
				n.enota = v
			default:
				return n, fmt.Errorf("%w: /enota je mm ali in", errArgumenti)
			}
		default:
			return n, fmt.Errorf("%w: neznano stikalo /%s", errArgumenti, ime)
		}
	}
	return n, nil
}
