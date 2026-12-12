// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSolidWorks(t *testing.T) {
	l, _ := filepath.Glob("../dep/cadmpeg/corpus/sldprt/*.*")
	l2, _ := filepath.Glob("../dep/cadmpeg/corpus/sldprt/Pair*/*.SLDPRT")
	l3, _ := filepath.Glob("../dep/cadmpeg/corpus/nist-pmi/sldprt/*.SLDPRT")
	for _, f := range append(append(l, l2...), l3...) {
		d, _ := os.ReadFile(f)
		if detect(d) != "SolidWorks" {
			continue
		}
		t0 := time.Now()
		m, err := load(d)
		if err != nil {
			t.Error(filepath.Base(f), err)
			continue
		}
		if m.M == nil {
			fmt.Println(filepath.Base(f), "SLIKA", m.I.W, m.I.H)
			continue
		}
		n := len(m.M.Tri) / 3
		m.Prepare()
		fmt.Printf("%s %d trik. %.3f × %.3f × %.3f %s (%v)\n", filepath.Base(f), n, m.size[0], m.size[1], m.size[2], m.Warn, time.Since(t0).Round(time.Millisecond))
	}
}

func TestSWSlika(t *testing.T) {
	f, _ := filepath.Glob("../dep/cadmpeg/corpus/nist-pmi/sldprt/*06*.SLDPRT")
	if len(f) == 0 {
		t.Skip("ni vzorcev")
	}
	d, _ := os.ReadFile(f[0])
	for _, s := range swBlocks(d) {
		if i := largestImage(s.data); i != nil {
			fmt.Println(s.name, i.W, i.H)
		}
	}
}

// Krpa čez zaokrožitev četrt valja R5: mejni robovi točni, vmes največ 5 % odstopanja.
func TestKrpa(t *testing.T) {
	arc := func(z float64, rev bool) (o []P3) {
		for i := 0; i <= 24; i++ {
			a := float64(i) / 24 * 1.5707963267948966
			if rev {
				a = 1.5707963267948966 - a
			}
			o = append(o, arcPts(0, 0, z, 5, a, a+1)[0])
		}
		return
	}
	m := &Mesh{}
	m.addPatch([][]P3{arc(0, false), {{0, 5, 0}, {0, 5, 40}}, arc(40, true), {{5, 0, 40}, {5, 0, 0}}})
	for _, p := range m.Pos {
		if r := dist3(P3{float64(p.X), float64(p.Y), 0}, P3{}); r < 4.75 || r > 5.25 || p.Z < -1e-4 || p.Z > 40.001 {
			t.Fatal("odstopanje", p, r)
		}
	}
	for _, n := range []int{2, 3, 5, 6} { // drugačno število stranic ne sme odpovedati
		var s [][]P3
		for i := 0; i < n; i++ {
			q := arcPts(0, 0, 0, 10, float64(i)*6.283185307/float64(n), float64(i+1)*6.283185307/float64(n))
			s = append(s, q)
		}
		(&Mesh{}).addPatch(s)
	}
}

// Parasolid v SolidWorks, razdeljen na stisnjene kose po 1 MiB z dolžinama pred vsakim
// naslednjim kosom (Canopy.SLDPRT: prej je bil prebran le prvi kos).
func TestParasolidKosi(t *testing.T) {
	plain := []byte("PS\x00\x00\x00?: TRANSMIT FILE (partition) created by modeller version 3101290")
	for len(plain) < 1<<20+70000 {
		plain = append(plain, byte(len(plain)*7), byte(len(plain)>>8))
	}
	z := func(b []byte) []byte {
		var o bytes.Buffer
		w := zlib.NewWriter(&o)
		w.Write(b)
		w.Close()
		return o.Bytes()
	}
	k1, k2 := z(plain[:1<<20]), z(plain[1<<20:])
	n := make([]byte, 8)
	binary.LittleEndian.PutUint32(n, uint32(len(plain)-1<<20))
	binary.LittleEndian.PutUint32(n[4:], uint32(len(k2)))
	d := append(append(append(append([]byte("glava..."), k1...), n...), k2...), "rep"...)
	got := parasolidIn(d, 0)
	if len(got) != 1 || !bytes.Equal(got[0], plain) {
		t.Fatalf("kosov %d, dolžina %d, pričakovano %d", len(got), len(got[0]), len(plain))
	}
	// Napačna dolžina naslednjega kosa: ostane prvi kos, brez sesutja.
	binary.LittleEndian.PutUint32(d[8+len(k1)+4:], 1<<30)
	if got := parasolidIn(d, 0); len(got) != 1 || len(got[0]) != 1<<20 {
		t.Fatalf("pokvarjena dolžina: %d", len(got))
	}
	// Prirezano: konec sredi drugega kosa.
	if got := parasolidIn(d[:8+len(k1)+8+len(k2)/2], 0); len(got) != 1 {
		t.Fatal("prirezano")
	}
}
