// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"strings"
	"testing"
)

// Kocka 10 × 20 × 30 s štirikotniki, oblikami "a/b/c", "a//c" in negativnimi indeksi.
const objKocka = `# kocka
mtllib kocka.mtl
o kocka
v 0 0 0
v 10 0 0
v 10 20 0
v 0 20 0
v 0 0 30
v 10 0 30
v 10 20 30
v 0 20 30
vn 0 0 1
vt 0 0
g stranice
usemtl siva
s off
f 1 4 3 2
f 5/1 6/1 7/1 8/1
f 1//1 2//1 6//1 5//1
f -6 -5 -1 -2
f 3 4 8 7
f 4 1 5 8
`

func TestOBJ(t *testing.T) {
	if k := detect([]byte(objKocka)); k != "OBJ" {
		t.Fatalf("detect = %q", k)
	}
	m, err := load([]byte(objKocka))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(m.M.Tri) / 3; n != 12 {
		t.Fatalf("trikotnikov %d, pričakovano 12", n)
	}
	if !m.M.YUp || m.M.Col != nil {
		t.Fatalf("YUp=%v Col=%d", m.M.YUp, len(m.M.Col))
	}
	m.Prepare()
	if m.size != [3]float64{10, 30, 20} { // Y navzgor: višina je zadnja
		t.Fatalf("mere %v", m.size)
	}

	// Barve oglišč (0–1 in 0–255).
	c, err := readOBJ([]byte("v 0 0 0 1 0 0\nv 1 0 0 1 0 0\nv 0 1 0 255 0 0\nf 1 2 3\n"))
	if err != nil || len(c.Col) != 3 || c.Col[0] != 0xFF0000 || c.Col[2] != 0xFF0000 {
		t.Fatalf("barve %v %v", c, err)
	}

	// Drugi besedilni zapisi niso OBJ.
	for _, s := range []string{"solid x\nfacet normal 0 0 1\n", "0\nSECTION\n", "ISO-10303-21;\n", "hello world\n", "# samo opomba\n"} {
		if detect([]byte(s)) == "OBJ" {
			t.Errorf("%q prepoznan kot OBJ", s)
		}
	}

	// Pokvarjene datoteke: napaka, nikoli sesutje.
	bad := []string{"v 1 2 3\n", "v 1 2 3\nf 1 2 9\n", "v a b c\nv 1\nf 1 1 1\n", "v 0 0 0\nf 0 -9 1/2/3\n",
		"v 1e400 0 0\nv 0 1 0\nv 0 0 1\nf 1 2 3\n", objKocka[:len(objKocka)/2]}
	for _, s := range bad {
		if _, err := load([]byte(s)); err == nil && !strings.Contains(s, "1e400") && s != objKocka[:len(objKocka)/2] {
			t.Errorf("%q: pričakovana napaka", s)
		}
	}
}
