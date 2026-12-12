// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Prevodi. Ključ je slovensko besedilo; {1}, {2} … so vstavljene vrednosti. Vsa slovenska
// besedila so v prevodi/kljuci.txt, prevodi pa v prevodi/<koda>.txt v isti vrstici.
// Česar ni, ostane v angleščini, če tudi tega ni, v slovenščini.

import (
	"bufio"
	"bytes"
	"embed"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

//go:embed prevodi/*.txt
var prevodiFS embed.FS

// Jeziki v vrstnem redu za namestitev: koda, ime v svojem jeziku.
var jeziki = [][2]string{
	{"bg", "Български"}, {"cs", "Čeština"}, {"da", "Dansk"}, {"de", "Deutsch"}, {"el", "Ελληνικά"},
	{"en", "English"}, {"es", "Español"}, {"et", "Eesti"}, {"fi", "Suomi"}, {"fr", "Français"},
	{"ga", "Gaeilge"}, {"hr", "Hrvatski"}, {"hu", "Magyar"}, {"it", "Italiano"}, {"lt", "Lietuvių"},
	{"lv", "Latviešu"}, {"mt", "Malti"}, {"nl", "Nederlands"}, {"pl", "Polski"}, {"pt", "Português"},
	{"ro", "Română"}, {"sk", "Slovenčina"}, {"sl", "Slovenščina"}, {"sv", "Svenska"},
	{"tr", "Türkçe"}, {"ru", "Русский"}, {"uk", "Українська"},
	{"zh", "中文（简体）"}, {"ja", "日本語"}, {"ko", "한국어"}, {"vi", "Tiếng Việt"},
	{"id", "Bahasa Indonesia"}, {"hi", "हिन्दी"}, {"th", "ไทย"},
}

var (
	jezik     = "sl"
	prevodi   map[string]string
	angleski  map[string]string
	prevodiMu sync.Mutex
)

func vrstice(b []byte) []string {
	var o []string
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		o = append(o, strings.TrimSuffix(sc.Text(), "\r"))
	}
	return o
}

func naloziPrevod(koda string) map[string]string {
	k, err1 := prevodiFS.ReadFile("prevodi/kljuci.txt")
	b, err2 := prevodiFS.ReadFile("prevodi/" + koda + ".txt")
	if err1 != nil || err2 != nil {
		return nil
	}
	kl, pr := vrstice(k), vrstice(b)
	m := map[string]string{}
	for i, s := range kl {
		if i < len(pr) && pr[i] != "" {
			v := pr[i]
			if strings.HasSuffix(s, " ") && !strings.HasSuffix(v, " ") {
				v += " "
			}
			m[s] = v
		}
	}
	return m
}

// Nastavi jezik (koda iz seznama); neznana koda pomeni angleščino.
func setJezik(koda string) {
	prevodiMu.Lock()
	defer prevodiMu.Unlock()
	koda = strings.ToLower(strings.TrimSpace(koda))
	ok := koda == "sl"
	for _, j := range jeziki {
		ok = ok || j[0] == koda
	}
	if !ok {
		koda = "en"
	}
	jezik = koda
	prevodi, angleski = nil, nil
	if koda != "sl" {
		prevodi = naloziPrevod(koda)
		angleski = naloziPrevod("en")
	}
}

func init() {
	if j := os.Getenv("CADP_JEZIK"); j != "" {
		setJezik(j)
	}
}

// Enota za prikaz dolžin: false = mm (privzeto), true = palci. Nastavi jo namestitev.
var palci = os.Getenv("CADP_ENOTA") == "in"

var reMM = regexp.MustCompile(`\bmm\b`)

// Besedila, kjer "mm" pomeni enoto v datoteki, ne prikaza.
var enotaDatoteke = map[string]bool{"enota ni zapisana, računam v mm": true, "STL nima enote, računam v mm": true}

// Dolžina v mm, izpisana v izbrani enoti (brez oznake enote).
func ln(mm float64) string {
	if palci {
		return num(math.Round(mm/25.4*1000) / 1000)
	}
	return num(mm)
}

// T prevede besedilo in vstavi vrednosti namesto {1}, {2} …
func T(s string, a ...string) string {
	if jezik != "sl" {
		if t, ok := prevodi[s]; ok {
			s = t
		} else if t, ok := angleski[s]; ok {
			s = t
		}
	}
	if palci && !enotaDatoteke[s] {
		s = reMM.ReplaceAllString(s, "in")
	}
	for i, v := range a {
		s = strings.ReplaceAll(s, "{"+strconv.Itoa(i+1)+"}", v)
	}
	return s
}

// Napake bralnikov: znane se prevedejo, druge dobijo splošno sporočilo (v slovenščini
// ostanejo podrobne).
func Terr(s string) string {
	if jezik == "sl" {
		return s
	}
	if _, ok := prevodi[s]; ok {
		return T(s)
	}
	if _, ok := angleski[s]; ok {
		return T(s)
	}
	return T("datoteke ni mogoče prebrati")
}

// Decimalna vejica ali pika po jeziku.
func decimalnaPika() bool {
	switch jezik {
	case "en", "ga", "mt", "zh", "ja", "ko", "th", "hi":
		return true
	}
	return false
}
