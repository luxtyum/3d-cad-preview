// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Wavefront OBJ (besedilo): oglišča "v x y z [r g b]" in ploskve "f a b c …" z indeksi
// od 1 naprej, negativni štejejo od konca; oblika "a/b/c" ali "a//c". Mnogokotnike
// razdelimo v pahljačo. Datoteka .mtl ni dosegljiva (predogled dobi le eno datoteko),
// zato se upoštevajo samo barve oglišč. Os navzgor je po dogovoru Y.
// Vir: opis zapisa Wavefront OBJ (Paul Bourke, »Object Files (.obj)«).

import (
	"bytes"
	"errors"
	"math"
	"strconv"
)

var objKeys = map[string]bool{"v": true, "vt": true, "vn": true, "vp": true, "f": true, "l": true, "p": true,
	"o": true, "g": true, "s": true, "usemtl": true, "mtllib": true}

// Besedilo, katerega vrstice (razen opomb) se začnejo s ključno besedo OBJ, in vsaj eno oglišče.
func isOBJ(head []byte) bool {
	v := false
	ls := bytes.Split(head, []byte("\n"))
	if len(ls) > 1 {
		ls = ls[:len(ls)-1] // zadnja vrstica je lahko odrezana
	}
	for _, l := range ls {
		f := bytes.Fields(l)
		if len(f) == 0 || f[0][0] == '#' {
			continue
		}
		if !objKeys[string(f[0])] {
			return false
		}
		v = v || string(f[0]) == "v" && len(f) >= 4
	}
	return v
}

func readOBJ(d []byte) (*Mesh, error) {
	m := &Mesh{YUp: true}
	var pos []Vec3
	var col []uint32
	anyCol := false
	num := func(b []byte) float32 {
		x, err := strconv.ParseFloat(string(b), 64)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return 0
		}
		return float32(x)
	}
	idx := func(b []byte) (int, bool) {
		if i := bytes.IndexByte(b, '/'); i >= 0 {
			b = b[:i]
		}
		n, err := strconv.Atoi(string(b))
		if err != nil || n == 0 {
			return 0, false
		}
		if n < 0 {
			n += len(pos)
		} else {
			n--
		}
		return n, n >= 0 && n < len(pos)
	}
	var face []int
	for len(d) > 0 {
		var l []byte
		if i := bytes.IndexByte(d, '\n'); i >= 0 {
			l, d = d[:i], d[i+1:]
		} else {
			l, d = d, nil
		}
		f := bytes.Fields(l)
		if len(f) == 0 {
			continue
		}
		switch string(f[0]) {
		case "v":
			if len(f) < 4 {
				continue
			}
			pos = append(pos, Vec3{num(f[1]), num(f[2]), num(f[3])})
			c := uint32(defaultColor)
			if len(f) >= 7 {
				ch := func(b []byte) uint32 {
					x := num(b)
					if x > 1 { // nekateri programi pišejo 0–255
						x /= 255
					}
					return uint32(min(max(x, 0), 1)*255 + 0.5)
				}
				c = ch(f[4])<<16 | ch(f[5])<<8 | ch(f[6])
				anyCol = true
			}
			col = append(col, c)
		case "f":
			face = face[:0]
			for _, w := range f[1:] {
				if i, ok := idx(w); ok {
					face = append(face, i)
				}
			}
			for k := 2; k < len(face); k++ {
				a, b, c := pos[face[0]], pos[face[k-1]], pos[face[k]]
				ux, uy, uz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
				vx, vy, vz := c.X-a.X, c.Y-a.Y, c.Z-a.Z
				n := Vec3{uy*vz - uz*vy, uz*vx - ux*vz, ux*vy - uy*vx}
				ln := float32(math.Sqrt(float64(n.X*n.X + n.Y*n.Y + n.Z*n.Z)))
				if ln == 0 {
					continue
				}
				n = Vec3{n.X / ln, n.Y / ln, n.Z / ln}
				i := uint32(len(m.Pos))
				m.Pos = append(m.Pos, a, b, c)
				m.Nor = append(m.Nor, n, n, n)
				m.Col = append(m.Col, col[face[0]], col[face[k-1]], col[face[k]])
				m.Tri = append(m.Tri, i, i+1, i+2)
			}
		}
	}
	if !anyCol {
		m.Col = nil
	}
	if len(m.Tri) == 0 {
		return nil, errors.New("v datoteki ni ploskev")
	}
	return m, nil
}
