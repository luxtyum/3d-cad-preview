// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"archive/zip"
	"bytes"
	"math"
	"os"
	"testing"
)

// Kocka 10 mm v drugi datoteki, v glavni dvakrat kot sestavni del (zamik in vrtenje), enota palec.
func vzorec3MF() []byte {
	cube := `<?xml version="1.0" encoding="UTF-8"?><model unit="millimeter" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02"><resources>
<basematerials id="5"><base name="rdeča" displaycolor="#C03020FF"/></basematerials>
<object id="1" type="model" pid="5" pindex="0"><mesh><vertices>
<vertex x="0" y="0" z="0"/><vertex x="10" y="0" z="0"/><vertex x="10" y="10" z="0"/><vertex x="0" y="10" z="0"/>
<vertex x="0" y="0" z="10"/><vertex x="10" y="0" z="10"/><vertex x="10" y="10" z="10"/><vertex x="0" y="10" z="10"/></vertices><triangles>
<triangle v1="0" v2="2" v3="1"/><triangle v1="0" v2="3" v3="2"/><triangle v1="4" v2="5" v3="6"/><triangle v1="4" v2="6" v3="7"/>
<triangle v1="0" v2="1" v3="5"/><triangle v1="0" v2="5" v3="4"/><triangle v1="1" v2="2" v3="6"/><triangle v1="1" v2="6" v3="5"/>
<triangle v1="2" v2="3" v3="7"/><triangle v1="2" v2="7" v3="6"/><triangle v1="3" v2="0" v3="4"/><triangle v1="3" v2="4" v3="7"/>
</triangles></mesh></object></resources><build/></model>`
	root := `<?xml version="1.0" encoding="UTF-8"?><model unit="millimeter" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02" xmlns:p="http://schemas.microsoft.com/3dmanufacturing/production/2015/06"><resources>
<object id="2" type="model"><components>
<component p:path="/3D/Objects/kocka.model" objectid="1"/>
<component p:path="/3D/Objects/kocka.model" objectid="1" transform="0 1 0 -1 0 0 0 0 1 40 0 0"/>
</components></object></resources><build><item objectid="2" transform="1 0 0 0 1 0 0 0 1 100 50 0"/></build></model>`
	rels := `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Target="/3D/3dmodel.model" Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/></Relationships>`
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range [][2]string{{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/></Types>`}, {"_rels/.rels", rels}, {"3D/3dmodel.model", root}, {"3D/Objects/kocka.model", cube}} {
		w, _ := z.Create(f[0])
		w.Write([]byte(f[1]))
	}
	z.Close()
	return b.Bytes()
}

func Test3MF(t *testing.T) {
	d := vzorec3MF()
	os.WriteFile("/tmp/vzorec.3mf", d, 0o644)
	m, err := load(d)
	if err != nil || m.Kind != "3MF" {
		t.Fatal(m, err)
	}
	if len(m.M.Tri) != 72 || len(m.M.Col) != 72 || m.M.Col[0] != 0xC03020 {
		t.Fatal("trikotniki/barve", len(m.M.Tri), len(m.M.Col))
	}
	lo, hi := Vec3{1e9, 1e9, 1e9}, Vec3{-1e9, -1e9, -1e9}
	for _, p := range m.M.Pos {
		lo = Vec3{min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)}
		hi = Vec3{max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)}
	}
	// prva kocka 100..110, druga zavrtena za 90° okoli Z in premaknjena na 140: x 130..140
	want := [6]float32{100, 50, 0, 140, 60, 10}
	got := [6]float32{lo.X, lo.Y, lo.Z, hi.X, hi.Y, hi.Z}
	for i := range want {
		if math.Abs(float64(want[i]-got[i])) > 1e-4 {
			t.Fatal("meje", got)
		}
	}
	if len(m.M.Edges) != 2*24 {
		t.Fatal("robovi", len(m.M.Edges)/2)
	}
	// pokvarjene različice ne smejo zrušiti programa
	for i := 0; i < len(d); i += 37 {
		x := append([]byte(nil), d...)
		x[i] ^= 0x5a
		load(x)
		load(d[:i])
	}
}

// ACIS 33 iz SolidWorks 2024 ima za glavo še vrstico "T @77 ...".
func TestSATVrsticaT(t *testing.T) {
	d, err := os.ReadFile("../paket/datoteke/vzorci/vzorec.sat")
	if err != nil {
		t.Skip()
	}
	l := bytes.SplitAfterN(d, []byte("\n"), 4)
	x := append(append(append([]byte{}, bytes.Join(l[:3], nil)...), []byte("T @10 ABCDEFGHIJ \n")...), l[3]...)
	a, err1 := load(d)
	b, err2 := load(x)
	if err1 != nil || err2 != nil || len(a.M.Tri) != len(b.M.Tri) {
		t.Fatal(err1, err2)
	}
}

// Pro/ENGINEER 2000i: ploskve in robovi iz besedilnega zapisa (vzorec ni v paketu).
func TestProE(t *testing.T) {
	d, err := os.ReadFile("/tmp/sw/part2.prt.1")
	if err != nil {
		t.Skip()
	}
	m, err := load(d)
	if err != nil || m.Kind != "Pro/ENGINEER" || len(m.M.Tri) < 1000 || len(m.M.Edges) < 100 {
		t.Fatal(m, err)
	}
	m.Prepare()
	if math.Abs(m.size[0]-27) > 0.1 || math.Abs(m.size[1]-37.6) > 0.1 || math.Abs(m.size[2]-9.8) > 0.1 {
		t.Fatal(m.size)
	}
	for i := 0; i < len(d); i += 23011 { // pokvarjene različice
		x := append([]byte(nil), d...)
		x[i] ^= 0x13
		load(x)
		load(d[:i])
	}
}

func TestAMF(t *testing.T) {
	x := `<?xml version="1.0"?><amf unit="inch"><material id="2"><color><r>1</r><g>0.5</g><b>0</b></color></material>
<object id="0"><mesh><vertices>
<vertex><coordinates><x>0</x><y>0</y><z>0</z></coordinates></vertex>
<vertex><coordinates><x>1</x><y>0</y><z>0</z></coordinates></vertex>
<vertex><coordinates><x>0</x><y>1</y><z>0</z></coordinates></vertex>
<vertex><coordinates><x>0</x><y>0</y><z>1</z></coordinates></vertex>
</vertices><volume materialid="2">
<triangle><v1>0</v1><v2>2</v2><v3>1</v3></triangle><triangle><v1>0</v1><v2>1</v2><v3>3</v3></triangle>
<triangle><v1>0</v1><v2>3</v2><v3>2</v3></triangle><triangle><v1>1</v1><v2>2</v2><v3>3</v3></triangle>
</volume></mesh></object>
<constellation id="5"><instance objectid="0"><deltax>2</deltax><deltay>0</deltay><deltaz>0</deltaz><rz>90</rz></instance></constellation></amf>`
	for _, d := range [][]byte{[]byte(x), zipped("kos.amf", x)} {
		m, err := load(d)
		if err != nil || m.Kind != "AMF" || len(m.M.Tri) != 12 || m.M.Col[0] != 0xFF8000 {
			t.Fatal(err, m)
		}
		lo := float32(1e9)
		for _, p := range m.M.Pos {
			lo = min(lo, p.X)
		}
		m.Prepare()
		if math.Abs(m.size[0]-25.4) > 0.01 || math.Abs(m.size[2]-25.4) > 0.01 {
			t.Fatal(m.size)
		}
		if math.Abs(float64(lo)-25.4) > 0.01 { // zasuk 90° okoli Z premakne x v [-1,0] palca + zamik 2
			t.Fatal("zamik", lo)
		}
	}
}

func zipped(name, s string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create(name)
	w.Write([]byte(s))
	z.Close()
	return b.Bytes()
}

// CATIA: prikazna mreža (vzorec NIST, javna last; lastnikove datoteke, če so na voljo).
func TestCATIA(t *testing.T) {
	cases := map[string][3]float64{
		"../dep/cadmpeg/corpus/nist-pmi/catia/nist_ftc_07_asme1_rd_ct5290_ra.CATPart": {311.61, 135.89, 222.71},
		"/tmp/sw/apc.catpart": {304.58, 33.69, 8.36},
		"/tmp/sw/enj.catpart": {259.9, 87.14, 259.98},
	}
	n := 0
	for f, want := range cases {
		d, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		n++
		m, err := load(d)
		if err != nil || m.M == nil || m.Kind != "CATIA" {
			t.Fatal(f, err)
		}
		m.Prepare()
		for i := range want {
			if math.Abs(m.size[i]-want[i]) > 0.02 {
				t.Fatal(f, m.size)
			}
		}
		for i := 0; i < len(d); i += len(d)/40 + 1 { // pokvarjene različice
			x := append([]byte(nil), d...)
			for j := i; j < min(len(x), i+64); j++ {
				x[j] ^= 0xA5
			}
			load(x)
			load(d[:i])
		}
	}
	if n == 0 {
		t.Skip("ni vzorcev")
	}
}
