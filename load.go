// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Prepoznavanje vrste datoteke po vsebini in nalaganje.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

type Model struct {
	Kind string
	M    *Mesh
	D    *Drawing
	I    *Img // samo shranjena slika
	Warn string

	ready bool
	size  [3]float64 // mere kosa po oseh modela v mm
	unit  float64    // mm na enoto pripravljene mreže
	box   [2]Box     // po oseh, najmanjša
	plate [2]Plate
	cut   Cut
}

// Prepare opravi daljše izračune; okno ga kliče v ozadju, še pred prvim izrisom.
func (m *Model) Prepare() {
	if m.ready {
		return
	}
	m.ready = true
	if m.I != nil {
		return
	}
	if m.M != nil {
		m.size, m.unit = m.M.prepare()
		m.box[0], m.box[1] = m.M.stockBoxes()
	} else {
		m.plate[0], m.plate[1], m.cut = m.D.analyze()
	}
}

const defaultColor = 0x8E9BAB

func detect(d []byte) string {
	head := d[:min(len(d), 4096)]
	t := bytes.TrimLeft(bytes.TrimPrefix(head, []byte("\xef\xbb\xbf")), " \t\r\n")
	switch {
	case bytes.HasPrefix(t, []byte("ISO-10303-21")):
		return "STEP"
	case len(d) > 6 && (string(d[:4]) == "AC10" || string(d[:3]) == "AC1" || string(d[:3]) == "AC2" || string(d[:4]) == "MC0."):
		return "DWG"
	case bytes.HasPrefix(d, []byte("AutoCAD Binary DXF")):
		return "DXF"
	case bytes.HasPrefix(d, []byte("ACIS BinaryFile")), bytes.HasPrefix(d, []byte("ASM BinaryFile")):
		return "SAB"
	case is3MF(d):
		return "3MF"
	case isAMF(d):
		return "AMF"
	case isXT(d):
		return "Parasolid"
	case isSWBlocks(d), bytes.HasPrefix(d, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")):
		return "SolidWorks"
	case bytes.HasPrefix(d, []byte("V5_CFV2")):
		return "CATIA"
	case bytes.HasPrefix(d, []byte("#UGC:")):
		return "Creo"
	}
	// IGES: 80 znakov na vrstico, v 73. stolpcu oznaka odseka S.
	for _, l := range bytes.SplitN(head, []byte("\n"), 4) {
		l = bytes.TrimRight(l, "\r")
		if len(l) == 80 && (l[72] == 'S' || l[72] == 'C') && strings.TrimSpace(string(l[73:])) == "1" {
			return "IGES"
		}
	}
	// SAT: prva vrstica so sama števila, začne se z različico.
	if i := bytes.IndexByte(t, '\n'); i > 0 {
		f := strings.Fields(string(t[:i]))
		if len(f) >= 3 && len(f) <= 5 {
			ok := true
			for _, w := range f {
				for _, c := range w {
					ok = ok && (c >= '0' && c <= '9' || c == '-')
				}
			}
			if ok && atoi(f[0]) >= 100 {
				return "SAT"
			}
		}
	}
	if bytes.HasPrefix(bytes.ToLower(t), []byte("solid")) && bytes.Contains(d[:min(len(d), 65536)], []byte("facet")) {
		return "STL"
	}
	if f := bytes.Fields(t); len(f) > 1 && (string(f[0]) == "0" && string(f[1]) == "SECTION" || string(f[0]) == "999") {
		return "DXF"
	}
	if len(d) >= 84 && len(d) == 84+50*int(binary.LittleEndian.Uint32(d[80:])) {
		return "STL"
	}
	if isOBJ(t) {
		return "OBJ"
	}
	return ""
}

func load(d []byte) (m *Model, err error) {
	defer func() {
		if r := recover(); r != nil {
			m, err = nil, errors.New("datoteka je poškodovana ali neobičajna")
		}
	}()
	if len(d) == 0 {
		return nil, errors.New("datoteka je prazna")
	}
	m = &Model{Kind: detect(d)}
	switch m.Kind {
	case "DXF":
		m.D, err = readDXF(d)
	case "DWG":
		m.D, err = readDWG(d)
	case "STEP":
		m.M, err = readSTEP(d)
	case "Parasolid":
		m.M, m.Warn, err = readParasolid(d)
	case "SolidWorks":
		m.M, m.I, m.Warn, err = readSLDPRT(d)
	case "CATIA", "Creo":
		if m.Kind == "CATIA" {
			if m.M, err = readCATIA(d); err == nil {
				m.M.creases()
				break
			}
			m.M, err = nil, nil
		}
		if isProE(d) {
			if m.M, err = readProE(d); err == nil && len(m.M.Tri) > 0 {
				m.Kind = "Pro/ENGINEER"
				break
			}
			m.M, err = nil, nil
		}
		if m.I = largestImage(d); m.I == nil {
			err = errors.New("v datoteki ni shranjene slike, 3D-zapis pa ni javen")
		}
	case "IGES":
		m.M, err = occtRead("iges", d)
	case "SAT", "SAB":
		var st []byte
		var f *satFile
		if st, f, err = satToSTEP(d); err == nil {
			m.M, err = readSTEP(st)
			if f.skipped > 0 {
				m.Warn = T("Nepopolno: manjka {1} od {2} ploskev", fmt.Sprint(f.skipped), fmt.Sprint(f.faces))
			}
		}
	case "STL":
		if m.M, err = readSTL(d); err == nil {
			m.M.creases()
		}
	case "OBJ":
		if m.M, err = readOBJ(d); err == nil {
			m.M.creases()
		}
	case "AMF":
		if m.M, err = readAMF(d); err == nil {
			m.M.creases()
		}
	case "3MF":
		if m.M, m.I, err = read3MF(d); m.M != nil {
			m.M.creases()
		}
	default:
		return nil, errors.New("oblika datoteke ni podprta")
	}
	if err == nil && m.M != nil && m.Kind != "STL" && m.Kind != "3MF" && m.Kind != "AMF" && m.Kind != "Parasolid" && (m.Kind == "SolidWorks" || upIsY(d)) {
		m.M.YUp = true
	}
	if err == nil && m.M != nil && len(m.M.Tri) == 0 {
		err = errors.New("v datoteki ni ploskev")
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// STEP najprej prebere hitro izvorno jedro, če je nameščeno; sicer vgrajeno.
func readSTEP(d []byte) (*Mesh, error) {
	if m, err := nativeMesh(d); err == nil {
		return m, nil
	}
	return occtRead("step", d)
}

// Zapis SMP1, ki ga izpiše izvorno jedro (step-mesh.exe --mesh).
func parseSMP(b []byte) (*Mesh, error) {
	bad := errors.New("jedro je vrnilo neveljavne podatke")
	le := binary.LittleEndian
	u := func() uint32 {
		if len(b) < 4 {
			panic(bad)
		}
		v := le.Uint32(b)
		b = b[4:]
		return v
	}
	if len(b) < 16 || le.Uint32(b) != 0x31504D53 {
		return nil, bad
	}
	u()
	nv, ni, fl := int(u()), int(u()), u()
	if len(b) < nv*24+ni*4 || ni%3 != 0 {
		return nil, bad
	}
	vec := func() Vec3 {
		if len(b) < 12 {
			panic(bad)
		}
		v := Vec3{math.Float32frombits(le.Uint32(b)), math.Float32frombits(le.Uint32(b[4:])), math.Float32frombits(le.Uint32(b[8:]))}
		b = b[12:]
		return v
	}
	m := &Mesh{YUp: fl&1 != 0, Pos: make([]Vec3, nv), Nor: make([]Vec3, nv), Tri: make([]uint32, ni)}
	for i := range m.Pos {
		m.Pos[i], m.Nor[i] = vec(), vec()
	}
	for i := range m.Tri {
		if m.Tri[i] = u(); int(m.Tri[i]) >= nv {
			return nil, bad
		}
	}
	if fl&2 != 0 {
		n := int(u())
		if len(b) < n*12 {
			return nil, bad
		}
		m.Edges = make([]Vec3, n)
		for i := range m.Edges {
			m.Edges[i] = vec()
		}
	}
	if fl&4 != 0 {
		l, p := int(u()), int(u())
		if len(b) < l*4+p*12 {
			return nil, bad
		}
		ln := make([]int, l)
		for i := range ln {
			ln[i] = int(u())
		}
		for _, n := range ln {
			if n < 1 || n*12 > len(b) {
				return nil, bad
			}
			prev := vec()
			for k := 1; k < n; k++ {
				c := vec()
				m.Soft = append(m.Soft, prev, c)
				prev = c
			}
		}
	}
	return m, nil
}

func readSTL(d []byte) (*Mesh, error) {
	m := &Mesh{}
	add := func(a, b, c Vec3) {
		ux, uy, uz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
		vx, vy, vz := c.X-a.X, c.Y-a.Y, c.Z-a.Z
		n := Vec3{uy*vz - uz*vy, uz*vx - ux*vz, ux*vy - uy*vx}
		l := float32(math.Sqrt(float64(n.X*n.X + n.Y*n.Y + n.Z*n.Z)))
		if l == 0 {
			return
		}
		n = Vec3{n.X / l, n.Y / l, n.Z / l}
		i := uint32(len(m.Pos))
		m.Pos = append(m.Pos, a, b, c)
		m.Nor = append(m.Nor, n, n, n)
		m.Tri = append(m.Tri, i, i+1, i+2)
	}
	if len(d) >= 84 && len(d) >= 84+50*int(binary.LittleEndian.Uint32(d[80:])) && int(binary.LittleEndian.Uint32(d[80:])) > 0 {
		f := func(p int) Vec3 {
			g := func(q int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(d[q:])) }
			return Vec3{g(p), g(p + 4), g(p + 8)}
		}
		for p := 84; p+50 <= len(d); p += 50 {
			add(f(p+12), f(p+24), f(p+36))
		}
		return m, nil
	}
	var v []Vec3
	for _, l := range bytes.Split(d, []byte("\n")) {
		f := bytes.Fields(l)
		if len(f) == 4 && string(f[0]) == "vertex" {
			v = append(v, Vec3{float32(atof(string(f[1]))), float32(atof(string(f[2]))), float32(atof(string(f[3])))})
			if len(v) == 3 {
				add(v[0], v[1], v[2])
				v = v[:0]
			}
		}
	}
	return m, nil
}

// SolidWorks, Creo in Inventor imajo navzgor os Y, drugi programi Z.
func upIsY(d []byte) bool {
	h := bytes.ToLower(d[:min(len(d), 8192)])
	for _, w := range []string{"solidworks", "swstep", "creo", "pro/engineer", "inventor"} {
		if bytes.Contains(h, []byte(w)) {
			return true
		}
	}
	return false
}

// STL pozna samo trikotnike: robovi nastanejo tam, kjer se ploskvi lomita za več kot 30
// stopinj, drugod se normale zgladijo.
func (m *Mesh) creases() {
	const limit = 0.866
	n := len(m.Tri) / 3
	if n == 0 || n > 1500000 {
		return
	}
	id := make(map[Vec3]uint32, n/2+3)
	vs := make([]uint32, len(m.Tri))
	for i := range vs {
		p := m.Pos[m.Tri[i]]
		k, ok := id[p]
		if !ok {
			k = uint32(len(id))
			id[p] = k
		}
		vs[i] = k
	}
	fn := make([]Vec3, n)
	for i := range fn {
		fn[i] = m.Nor[m.Tri[3*i]]
	}
	dotv := func(a, b Vec3) float32 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
	// Trikotniki ob vsakem oglišču.
	start := make([]uint32, len(id)+1)
	for _, v := range vs {
		start[v+1]++
	}
	for i := 1; i < len(start); i++ {
		start[i] += start[i-1]
	}
	at := append([]uint32(nil), start...)
	list := make([]uint32, len(vs))
	for i, v := range vs {
		list[at[v]] = uint32(i / 3)
		at[v]++
	}
	nor := make([]Vec3, len(vs))
	bands(len(vs), func(a, b int) {
		for i := a; i < b; i++ {
			f := fn[i/3]
			var s Vec3
			for _, t := range list[start[vs[i]]:start[vs[i]+1]] {
				if g := fn[t]; dotv(f, g) > limit {
					s = Vec3{s.X + g.X, s.Y + g.Y, s.Z + g.Z}
				}
			}
			l := float32(math.Sqrt(float64(dotv(s, s))))
			if l == 0 {
				s, l = f, 1
			}
			nor[i] = Vec3{s.X / l, s.Y / l, s.Z / l}
		}
	})
	type e2 struct{ a, b uint32 }
	first := make(map[e2]int32, n*3/2)
	pos := make([]Vec3, len(vs))
	for i := range vs {
		pos[i] = m.Pos[m.Tri[i]]
	}
	for i := range vs {
		j := i/3*3 + (i+1)%3
		k := e2{vs[i], vs[j]}
		if k.a > k.b {
			k.a, k.b = k.b, k.a
		}
		t, ok := first[k]
		if !ok {
			first[k] = int32(i)
			continue
		}
		if t >= 0 {
			if dotv(fn[t/3], fn[i/3]) < limit {
				m.Edges = append(m.Edges, pos[i], pos[j])
			}
			first[k] = -1
		}
	}
	for _, i := range first { // odprt rob mreže
		if i >= 0 {
			m.Edges = append(m.Edges, pos[i], pos[int(i)/3*3+(int(i)+1)%3])
		}
	}
	m.Pos, m.Nor = pos, nor
	for i := range m.Tri {
		m.Tri[i] = uint32(i)
	}
}
