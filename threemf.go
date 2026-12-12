// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// 3MF: ZIP z enim ali več modeli XML (3D/3dmodel.model). Podprti so mreže, sestavni deli
// s transformacijami, deli v drugih datotekah (razširitev Production, ki jo uporabljata
// Bambu Studio in PrusaSlicer), enote in barve. Brez mreže se pokaže shranjena sličica.

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
)

func is3MF(d []byte) bool {
	if !bytes.HasPrefix(d, []byte("PK\x03\x04")) {
		return false
	}
	z, err := zip.NewReader(bytes.NewReader(d), int64(len(d)))
	if err != nil {
		return false
	}
	for _, f := range z.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".model") {
			return true
		}
	}
	return false
}

type mfTri struct {
	v          [3]uint32
	pid        string
	p          [3]int
	hasP, hasA bool
}

type mfComp struct {
	obj, path string
	m         [12]float64
}

type mfObj struct {
	v     []Vec3
	t     []mfTri
	comps []mfComp
	pid   string
	pidx  int
}

type mfModel struct {
	scale float64
	cols  map[string][]uint32
	objs  map[string]*mfObj
	build []mfComp
}

var mfIdent = [12]float64{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}

func mfMatrix(s string) [12]float64 {
	f := strings.Fields(s)
	if len(f) != 12 {
		return mfIdent
	}
	var m [12]float64
	for i, w := range f {
		v, err := strconv.ParseFloat(w, 64)
		if err != nil {
			return mfIdent
		}
		m[i] = v
	}
	return m
}

// a nato b (najprej a, potem b).
func mfMul(a, b [12]float64) (r [12]float64) {
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			s := 0.0
			for k := 0; k < 3; k++ {
				s += a[i*3+k] * b[k*3+j]
			}
			if i == 3 {
				s += b[9+j]
			}
			r[i*3+j] = s
		}
	}
	return
}

func mfColor(s string) (uint32, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 && len(s) != 8 {
		return 0, false
	}
	v, err := strconv.ParseUint(s[:6], 16, 32)
	return uint32(v), err == nil
}

func parse3MFModel(r io.Reader) (*mfModel, error) {
	md := &mfModel{scale: 1, cols: map[string][]uint32{}, objs: map[string]*mfObj{}}
	dec := xml.NewDecoder(r)
	dec.Strict = false
	var obj *mfObj
	var colID string
	attr := func(e xml.StartElement, name string) string {
		for _, a := range e.Attr {
			if a.Name.Local == name {
				return a.Value
			}
		}
		return ""
	}
	num := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	idx := func(s string) (int, bool) {
		v, err := strconv.Atoi(s)
		return v, err == nil && v >= 0
	}
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			if obj != nil || len(md.objs) > 0 {
				break // odrezana datoteka: pokaži, kar je prebrano
			}
			return nil, err
		}
		switch e := tok.(type) {
		case xml.StartElement:
			switch e.Name.Local {
			case "model":
				switch attr(e, "unit") {
				case "micron":
					md.scale = 0.001
				case "centimeter":
					md.scale = 10
				case "inch":
					md.scale = 25.4
				case "foot":
					md.scale = 304.8
				case "meter":
					md.scale = 1000
				}
			case "basematerials", "colorgroup":
				colID = attr(e, "id")
			case "base":
				c, _ := mfColor(attr(e, "displaycolor"))
				md.cols[colID] = append(md.cols[colID], c)
			case "color":
				c, _ := mfColor(attr(e, "color"))
				md.cols[colID] = append(md.cols[colID], c)
			case "object":
				obj = &mfObj{pid: attr(e, "pid"), pidx: -1}
				if i, ok := idx(attr(e, "pindex")); ok {
					obj.pidx = i
				}
				md.objs[attr(e, "id")] = obj
			case "vertex":
				if obj != nil {
					obj.v = append(obj.v, Vec3{float32(num(attr(e, "x"))), float32(num(attr(e, "y"))), float32(num(attr(e, "z")))})
				}
			case "triangle":
				if obj == nil {
					continue
				}
				var t mfTri
				ok := true
				for i, n := range []string{"v1", "v2", "v3"} {
					v, good := idx(attr(e, n))
					ok = ok && good
					t.v[i] = uint32(v)
				}
				if !ok {
					continue
				}
				t.pid = attr(e, "pid")
				if p, good := idx(attr(e, "p1")); good {
					t.p = [3]int{p, p, p}
					t.hasP = true
					if q, good := idx(attr(e, "p2")); good {
						t.p[1] = q
						if q, good := idx(attr(e, "p3")); good {
							t.p[2] = q
						}
					}
				}
				obj.t = append(obj.t, t)
			case "component":
				if obj != nil {
					obj.comps = append(obj.comps, mfComp{attr(e, "objectid"), attr(e, "path"), mfMatrix(attr(e, "transform"))})
				}
			case "item":
				md.build = append(md.build, mfComp{attr(e, "objectid"), attr(e, "path"), mfMatrix(attr(e, "transform"))})
			}
		case xml.EndElement:
			if e.Name.Local == "object" {
				obj = nil
			}
		}
	}
	return md, nil
}

func read3MF(d []byte) (*Mesh, *Img, error) {
	z, err := zip.NewReader(bytes.NewReader(d), int64(len(d)))
	if err != nil {
		return nil, nil, err
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		files["/"+strings.ToLower(strings.TrimPrefix(f.Name, "/"))] = f
	}
	open := func(name string) ([]byte, error) {
		f := files["/"+strings.ToLower(strings.TrimPrefix(path.Clean("/"+name), "/"))]
		if f == nil {
			return nil, errors.New("manjka del " + name)
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return io.ReadAll(io.LimitReader(r, 1<<30))
	}
	// Glavni model: iz _rels/.rels, sicer običajno ime ali prvi .model.
	root := "/3D/3dmodel.model"
	if b, err := open("_rels/.rels"); err == nil {
		dec := xml.NewDecoder(bytes.NewReader(b))
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if e, ok := tok.(xml.StartElement); ok && e.Name.Local == "Relationship" {
				var typ, tgt string
				for _, a := range e.Attr {
					switch a.Name.Local {
					case "Type":
						typ = a.Value
					case "Target":
						tgt = a.Value
					}
				}
				if strings.HasSuffix(typ, "/3dmodel") {
					root = "/" + strings.TrimPrefix(tgt, "/")
				}
			}
		}
	}
	if files[strings.ToLower(root)] == nil {
		for _, f := range z.File {
			if strings.HasSuffix(strings.ToLower(f.Name), ".model") {
				root = "/" + f.Name
				break
			}
		}
	}
	models := map[string]*mfModel{}
	get := func(p string) *mfModel {
		k := strings.ToLower(p)
		if md, ok := models[k]; ok {
			return md
		}
		var md *mfModel
		if b, err := open(p); err == nil {
			md, _ = parse3MFModel(bytes.NewReader(b))
		}
		models[k] = md
		return md
	}
	m := &Mesh{}
	colored := false
	var add func(p, id string, tr [12]float64, depth int)
	add = func(p, id string, tr [12]float64, depth int) {
		md := get(p)
		if md == nil || depth > 16 || len(m.Tri) > 30_000_000 {
			return
		}
		o := md.objs[id]
		if o == nil {
			return
		}
		s := md.scale
		pt := func(v Vec3) Vec3 {
			x, y, z := float64(v.X)*s, float64(v.Y)*s, float64(v.Z)*s
			return Vec3{float32(x*tr[0] + y*tr[3] + z*tr[6] + tr[9]), float32(x*tr[1] + y*tr[4] + z*tr[7] + tr[10]), float32(x*tr[2] + y*tr[5] + z*tr[8] + tr[11])}
		}
		pts := make([]Vec3, len(o.v))
		for i, v := range o.v {
			pts[i] = pt(v)
		}
		col := func(pid string, i int) uint32 {
			if c := md.cols[pid]; i >= 0 && i < len(c) {
				colored = true
				return c[i]
			}
			return defaultColor
		}
		oc := col(o.pid, o.pidx)
		for _, t := range o.t {
			if int(t.v[0]) >= len(pts) || int(t.v[1]) >= len(pts) || int(t.v[2]) >= len(pts) {
				continue
			}
			c := [3]uint32{oc, oc, oc}
			if t.hasP {
				pid := t.pid
				if pid == "" {
					pid = o.pid
				}
				for k := range c {
					c[k] = col(pid, t.p[k])
				}
			}
			m.addTri(pts[t.v[0]], pts[t.v[1]], pts[t.v[2]], c)
		}
		for _, c := range o.comps {
			q := p
			if c.path != "" {
				q = "/" + strings.TrimPrefix(c.path, "/")
			}
			add(q, c.obj, mfMul(c.m, tr), depth+1)
		}
	}
	if md := get(root); md != nil {
		for _, it := range md.build {
			q := root
			if it.path != "" {
				q = "/" + strings.TrimPrefix(it.path, "/")
			}
			add(q, it.obj, it.m, 0)
		}
		if len(md.build) == 0 { // brez seznama za tisk: vsi predmeti
			for id := range md.objs {
				add(root, id, mfIdent, 0)
			}
		}
	}
	if !colored {
		m.Col = nil
	}
	if len(m.Tri) > 0 {
		return m, nil, nil
	}
	for _, f := range z.File {
		if n := strings.ToLower(f.Name); strings.HasSuffix(n, ".png") || strings.HasSuffix(n, ".jpg") || strings.HasSuffix(n, ".jpeg") {
			if b, err := open(f.Name); err == nil {
				if i := largestImage(b); i != nil {
					return nil, i, nil
				}
			}
		}
	}
	return nil, nil, errors.New("v datoteki ni ploskev")
}

// Trikotnik z lastnimi oglišči (kot pri STL), da robove poišče creases().
func (m *Mesh) addTri(a, b, c Vec3, col [3]uint32) {
	ux, uy, uz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
	vx, vy, vz := c.X-a.X, c.Y-a.Y, c.Z-a.Z
	n := Vec3{uy*vz - uz*vy, uz*vx - ux*vz, ux*vy - uy*vx}
	l := float32(math.Sqrt(float64(n.X*n.X + n.Y*n.Y + n.Z*n.Z)))
	if l == 0 || l != l {
		return
	}
	n = Vec3{n.X / l, n.Y / l, n.Z / l}
	i := uint32(len(m.Pos))
	m.Pos = append(m.Pos, a, b, c)
	m.Nor = append(m.Nor, n, n, n)
	m.Col = append(m.Col, col[0], col[1], col[2])
	m.Tri = append(m.Tri, i, i+1, i+2)
}
