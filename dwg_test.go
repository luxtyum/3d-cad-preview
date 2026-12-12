// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Mapa z javnimi vzorci DWG (ACadSharp, MIT; NIST). Datoteke niso v repozitoriju.
func dwgVzorci(t *testing.T) []string {
	dir := os.Getenv("CADP_DWG")
	if dir == "" {
		dir = "../Testni 3D/javni"
	}
	l, _ := filepath.Glob(filepath.Join(dir, "*.dwg"))
	if len(l) == 0 {
		t.Skip("ni vzorcev DWG (CADP_DWG)")
	}
	return l
}

// readDWG se nikoli ne sme zrušiti; vrne risbo ali napako.
func dwgVarno(t *testing.T, ime string, d []byte) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: zrušitev: %v", ime, r)
		}
	}()
	t0 := time.Now()
	readDWG(d)
	if s := time.Since(t0); s > 5*time.Second {
		t.Fatalf("%s: prepočasi (%v)", ime, s)
	}
}

func TestDWGVzorci(t *testing.T) {
	for _, p := range dwgVzorci(t) {
		d, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		ime := filepath.Base(p)
		dr, err := readDWG(d)
		if !strings.Contains(ime, "acadsharp") {
			continue // drugi vzorci imajo le papir ali telesa; pomembno je, da se ne zrušijo
		}
		if err != nil {
			t.Fatalf("%s: %v", ime, err)
		}
		// Vse različice iste risbe morajo dati enak rezultat (enako kot prejšnji bralnik LibreDWG).
		if len(dr.Paths) != 1315 || len(dr.Texts) < 196 || dr.Layers < 19 {
			t.Errorf("%s: poti %d, besedil %d, slojev %d", ime, len(dr.Paths), len(dr.Texts), dr.Layers)
		}
		if dr.Max.X < 1852 || dr.Max.X > 1853 || dr.Min.Y > -566 || dr.Min.Y < -567 {
			t.Errorf("%s: okvir %v %v", ime, dr.Min, dr.Max)
		}
	}
}

func TestDWGPokvarjene(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	// Naključni podatki z glavo vsake podprte različice.
	for _, v := range []string{"AC1012", "AC1014", "AC1015", "AC1018", "AC1021", "AC1024", "AC1027", "AC1032"} {
		for n := 0; n < 50; n++ {
			d := make([]byte, rng.Intn(5000))
			rng.Read(d)
			d = append([]byte(v), d...)
			dwgVarno(t, v, d)
		}
		dwgVarno(t, v, []byte(v))
	}
	if testing.Short() {
		return
	}
	l := dwgVzorci(t)
	for _, p := range l {
		d, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		ime := filepath.Base(p)
		// Odrezane datoteke.
		for k := 1; k <= 20; k++ {
			dwgVarno(t, ime, d[:len(d)*k/21])
		}
		// Pokvarjeni bajti (posamezni in v skupinah).
		for n := 0; n < 40; n++ {
			c := append([]byte(nil), d...)
			for k := rng.Intn(8) + 1; k > 0; k-- {
				c[rng.Intn(len(c)-6)+6] = byte(rng.Intn(256))
			}
			dwgVarno(t, ime, c)
		}
	}
}
