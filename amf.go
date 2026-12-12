// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// AMF (Additive Manufacturing File, ISO/ASTM 52915): XML z mrežami, lahko stisnjen v ZIP.
// Podprti so enote, prostornine (volume), barve materiala, prostornine in predmeta ter
// postavitve (constellation) z zamikom in zasukom.

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
)

func isAMF(d []byte) bool {
	h := d[:min(len(d), 1024)]
	if bytes.HasPrefix(d, []byte("PK\x03\x04")) {
		z, err := zip.NewReader(bytes.NewReader(d), int64(len(d)))
		if err != nil {
			return false
		}
		for _, f := range z.File {
			if strings.HasSuffix(strings.ToLower(f.Name), ".amf") {
				return true
			}
		}
		return false
	}
	return bytes.Contains(h, []byte("<amf"))
}

type amfObj struct {
	v   []Vec3
	vc  []uint32 // barva oglišča (0 = brez)
	t   [][3]int
	tc  []uint32
	has bool
}

func readAMF(d []byte) (*Mesh, error) {
	if bytes.HasPrefix(d, []byte("PK\x03\x04")) {
		z, err := zip.NewReader(bytes.NewReader(d), int64(len(d)))
		if err != nil {
			return nil, err
		}
		for _, f := range z.File {
			if strings.HasSuffix(strings.ToLower(f.Name), ".amf") {
				r, err := f.Open()
				if err != nil {
					return nil, err
				}
				d, err = io.ReadAll(io.LimitReader(r, 1<<30))
				r.Close()
				if err != nil {
					return nil, err
				}
				break
			}
		}
	}
	dec := xml.NewDecoder(bytes.NewReader(d))
	dec.Strict = false
	scale := 1.0
	objs := map[string]*amfObj{}
	var order []string
	mats := map[string]uint32{}
	type inst struct {
		id   string
		m    [12]float64
		dx   [3]float64
		r    [3]float64
		done bool
	}
	var insts []inst
	var stack []string
	var obj *amfObj
	var objColor, volColor, curColor uint32
	var volMat string
	var matID string
	var vx [3]float64
	var tri [3]int
	var rgb [3]float64
	var cur *inst
	text := ""
	colorOf := func() uint32 {
		c := uint32(math.Round(math.Max(0, math.Min(1, rgb[0]))*255))<<16 | uint32(math.Round(math.Max(0, math.Min(1, rgb[1]))*255))<<8 | uint32(math.Round(math.Max(0, math.Min(1, rgb[2]))*255))
		return c | 0x1000000 // označi, da je barva nastavljena
	}
	parent := func(n int) string {
		if len(stack) > n {
			return stack[len(stack)-1-n]
		}
		return ""
	}
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			if len(objs) > 0 {
				break
			}
			return nil, err
		}
		switch e := tok.(type) {
		case xml.StartElement:
			n := strings.ToLower(e.Name.Local)
			text = ""
			attr := func(k string) string {
				for _, a := range e.Attr {
					if strings.EqualFold(a.Name.Local, k) {
						return a.Value
					}
				}
				return ""
			}
			switch n {
			case "amf":
				switch strings.ToLower(attr("unit")) {
				case "inch":
					scale = 25.4
				case "feet":
					scale = 304.8
				case "meter":
					scale = 1000
				case "micron":
					scale = 0.001
				}
			case "object":
				obj = &amfObj{}
				id := attr("id")
				objs[id] = obj
				order = append(order, id)
				objColor = 0
			case "volume":
				volMat, volColor = attr("materialid"), 0
			case "material":
				matID = attr("id")
			case "vertex":
				vx = [3]float64{}
				curColor = 0
			case "triangle":
				tri = [3]int{-1, -1, -1}
				curColor = 0
			case "color":
				rgb = [3]float64{}
			case "instance":
				insts = append(insts, inst{id: attr("objectid")})
				cur = &insts[len(insts)-1]
			}
			stack = append(stack, n)
		case xml.CharData:
			text += string(e)
		case xml.EndElement:
			n := strings.ToLower(e.Name.Local)
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			f, _ := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				f = 0
			}
			switch n {
			case "x", "y", "z":
				k := int(n[0] - 'x')
				if parent(0) == "coordinates" {
					vx[k] = f
				}
			case "r", "g", "b":
				if parent(0) == "color" {
					rgb[strings.Index("rgb", n)] = f
				}
			case "deltax", "deltay", "deltaz":
				if cur != nil {
					cur.dx[n[5]-'x'] = f
				}
			case "rx", "ry", "rz":
				if cur != nil {
					cur.r[n[1]-'x'] = f * math.Pi / 180
				}
			case "v1", "v2", "v3":
				if i, err := strconv.Atoi(strings.TrimSpace(text)); err == nil {
					tri[n[1]-'1'] = i
				}
			case "color":
				c := colorOf()
				switch parent(0) {
				case "material":
					mats[matID] = c
				case "object":
					objColor = c
				case "volume":
					volColor = c
				case "vertex", "triangle":
					curColor = c
				}
			case "vertex":
				if obj != nil {
					obj.v = append(obj.v, Vec3{float32(vx[0] * scale), float32(vx[1] * scale), float32(vx[2] * scale)})
					obj.vc = append(obj.vc, curColor)
				}
			case "triangle":
				if obj != nil && tri[0] >= 0 && tri[1] >= 0 && tri[2] >= 0 {
					c := curColor
					if c == 0 {
						c = volColor
					}
					if c == 0 {
						c = mats[volMat]
					}
					if c == 0 {
						c = objColor
					}
					obj.t = append(obj.t, tri)
					obj.tc = append(obj.tc, c)
					obj.has = obj.has || c != 0
				}
			case "instance":
				cur = nil
			}
			text = ""
		}
	}
	m := &Mesh{}
	colored := false
	add := func(o *amfObj, tr func(Vec3) Vec3) {
		for i, t := range o.t {
			if t[0] >= len(o.v) || t[1] >= len(o.v) || t[2] >= len(o.v) {
				continue
			}
			var c [3]uint32
			for k := 0; k < 3; k++ {
				x := o.tc[i]
				if vc := o.vc[t[k]]; vc != 0 {
					x = vc
				}
				if x == 0 {
					x = defaultColor
				} else {
					colored = true
				}
				c[k] = x & 0xFFFFFF
			}
			m.addTri(tr(o.v[t[0]]), tr(o.v[t[1]]), tr(o.v[t[2]]), c)
		}
	}
	if len(insts) > 0 {
		for _, in := range insts {
			o := objs[in.id]
			if o == nil {
				continue
			}
			// zasuk okoli X, nato Y, nato Z, potem zamik (enote zamika so enote datoteke)
			cx, sx := math.Cos(in.r[0]), math.Sin(in.r[0])
			cy, sy := math.Cos(in.r[1]), math.Sin(in.r[1])
			cz, sz := math.Cos(in.r[2]), math.Sin(in.r[2])
			dx, dy, dz := in.dx[0]*scale, in.dx[1]*scale, in.dx[2]*scale
			add(o, func(p Vec3) Vec3 {
				x, y, z := float64(p.X), float64(p.Y), float64(p.Z)
				y, z = y*cx-z*sx, y*sx+z*cx
				x, z = x*cy+z*sy, -x*sy+z*cy
				x, y = x*cz-y*sz, x*sz+y*cz
				return Vec3{float32(x + dx), float32(y + dy), float32(z + dz)}
			})
		}
	}
	if len(m.Tri) == 0 {
		for _, id := range order {
			add(objs[id], func(p Vec3) Vec3 { return p })
		}
	}
	if !colored {
		m.Col = nil
	}
	if len(m.Tri) == 0 {
		return nil, errors.New("v datoteki ni ploskev")
	}
	return m, nil
}
