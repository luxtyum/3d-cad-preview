// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Stisne kot Unix compress v načinu blokov (16 bitov), s poravnavo na skupine po 8 kod ob
// menjavi širine. Širino določa stanje razpakirnika, ki slovar polni eno kodo kasneje.
func zStisni(in []byte) []byte {
	out := []byte{0x1f, 0x9d, 0x90}
	var bits []bool
	n, start, k := 9, 0, 0
	emit := func(c int) {
		dec := 257 + max(0, k-1) // naslednji prosti vnos v razpakirniku
		for dec > 1<<n-1 && n < 16 {
			g := n * 8
			for (len(bits)-start)%g != 0 {
				bits = append(bits, false)
			}
			start = len(bits)
			n++
		}
		for i := 0; i < n; i++ {
			bits = append(bits, c>>i&1 == 1)
		}
		k++
	}
	dict := map[string]int{}
	free := 257
	w := ""
	for _, b := range in {
		wc := w + string([]byte{b})
		if _, ok := dict[wc]; ok || len(wc) == 1 {
			w = wc
			continue
		}
		emit(zKoda(dict, w))
		if free < 1<<16 {
			dict[wc] = free
			free++
		}
		w = string([]byte{b})
	}
	if w != "" {
		emit(zKoda(dict, w))
	}
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8 && i+j < len(bits); j++ {
			if bits[i+j] {
				b |= 1 << j
			}
		}
		out = append(out, b)
	}
	return out
}

func zKoda(dict map[string]int, w string) int {
	if len(w) == 1 {
		return int(w[0])
	}
	return dict[w]
}

func TestUnZ(t *testing.T) {
	var sb strings.Builder
	for i := 0; sb.Len() < 200000; i++ { // dovolj vnosov za širine 9…16 bitov
		fmt.Fprintf(&sb, "@srf_array %d 0\n%d %d %X,%d*0\n", i%97, i%7, i*31%1009, i*7919, i%5)
	}
	in := []byte(sb.String())
	z := zStisni(in)
	out, err := unZ(z, 1<<30)
	if err != nil || !bytes.Equal(out, in) {
		t.Fatal(err, len(out), len(in))
	}
	if _, err := unZ(z, 1000); err == nil {
		t.Fatal("omejitev velikosti")
	}
	for i := 3; i < len(z); i += 997 { // pokvarjene in odrezane različice ne smejo zrušiti programa
		x := append([]byte(nil), z...)
		x[i] ^= 0x5a
		unZ(x, 1<<30)
		unZ(z[:i], 1<<30)
	}
	// Več tokov zapored (Release 20) in nestisnjen rep za zadnjim.
	a, b := []byte("#BasicData\n@a 1 0\n"), []byte("#VisibGeom\n@b 1 0\n")
	two := append(append(zStisni(a), zStisni(b)...), "#END_OF_UGC\x00\x01"...)
	if o, err := proUnZ(two, 1<<20); err != nil || !strings.HasPrefix(string(o), string(a)+string(b)) {
		t.Fatalf("%q %v", o, err)
	}
}

func TestProZapisStevil(t *testing.T) {
	for s, want := range map[string]float64{"3FF": 1, "3FF3R": 1.2, "40019R": 2.2, "BFC3R": -0.15, "-3FF": -1, "0": 0} {
		if got := proHex(s); math.Abs(got-want) > 1e-12 {
			t.Errorf("%s = %v, pričakovano %v", s, got, want)
		}
	}
	if r := proRow([]string{"BFF", "2*0", "3FF3R"}); strings.Join(r, ",") != "BFF,0,0,3FF3R" {
		t.Fatal(r)
	}
	if r := proRow([]string{"99999999*0"}); len(r) != 1 { // nesmiselno ponavljanje se ne razširi
		t.Fatal(len(r))
	}
}

// Javni modeli NIST (vzorci/proe.txt): Release 14–18 (en stisnjen tok), Release 20 (tok na
// del, besedilo z okrajšavami števil, palci), 2000i–2001 stisnjeni deli (brez 3D).
func TestProEVzorci(t *testing.T) {
	base := os.Getenv("CADP_VZORCI")
	if base == "" {
		base = "../vzorci-catia"
	}
	base = filepath.Join(base, "nist-proe")
	if _, err := os.Stat(base); err != nil {
		t.Skip("ni vzorcev; zaženi vzorci/prenesi.sh")
	}
	b, err := os.ReadFile("vzorci/proe.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Split(l, "|")
		if len(f) != 7 {
			t.Fatal("vrstica", l)
		}
		t.Run(filepath.Base(f[2]), func(t *testing.T) {
			d, err := os.ReadFile(filepath.Join(base, strings.ReplaceAll(f[2], "/", "_")))
			if err != nil {
				t.Skip(err)
			}
			tri, _ := strconv.Atoi(f[3])
			t0 := time.Now()
			m, err := load(d)
			if el := time.Since(t0); el > 5*time.Second {
				t.Error("počasi", el)
			}
			if tri == 0 {
				if err == nil && m.M != nil {
					t.Fatal("pričakovano brez 3D")
				}
				return
			}
			if err != nil || m.Kind != "Pro/ENGINEER" || m.M == nil {
				t.Fatal("ni 3D", err)
			}
			if len(m.M.Tri)/3 != tri {
				t.Errorf("trikotnikov %d, pričakovano %d", len(m.M.Tri)/3, tri)
			}
			m.Prepare()
			for i := 0; i < 3; i++ {
				w, _ := strconv.ParseFloat(f[4+i], 64)
				if math.Abs(m.size[i]-w) > 0.1 {
					t.Errorf("mere %v, pričakovano %v", m.size, f[4:])
				}
			}
			for i := 0; i < len(d); i += len(d)/17 + 1 { // pokvarjene različice
				x := append([]byte(nil), d...)
				x[i] ^= 0x13
				load(x)
				load(d[:i])
			}
		})
	}
}
