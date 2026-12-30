// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Surovec na izbrani ploskvi: klik na model izbere trikotnik pod miško; njegova ravnina
// je spodnja ploskev surovca, ki je v tej ravnini najmanjši (najmanjši pravokotnik okoli
// projekcije kosa). Ploskev se obarva, da je vidno, katera je izbrana.

import "math"

// Trikotnik pod točko (x, y) okna; -1, če pod miško ni modela. Enaka projekcija kot pri
// izrisu (Scene3D.draw): večji z je bližje gledalcu.
func (v *View) triAt(x, y int) int {
	t, _ := v.zadetek(x, y)
	return t
}

// zadetek vrne še točko v smereh zaslona (x desno, y gor, z proti gledalcu).
func (v *View) zadetek(x, y int) (int, P3) {
	m := v.Model.M
	ppu := v.ppu()
	R := v.rot.mat()
	ox, oy := float64(v.W)/2-v.cx*ppu, float64(v.H)/2+(v.cy+v.offset()/ppu)*ppu
	fx, fy := float64(x)+0.5, float64(y)+0.5
	pr := func(p Vec3) (float64, float64, float64) {
		X, Y, Z := float64(p.X), float64(p.Y), float64(p.Z)
		return ox + ppu*(float64(R[0])*X+float64(R[1])*Y+float64(R[2])*Z),
			oy - ppu*(float64(R[3])*X+float64(R[4])*Y+float64(R[5])*Z),
			float64(R[6])*X + float64(R[7])*Y + float64(R[8])*Z
	}
	best, bz := -1, math.Inf(-1)
	for t := 0; t+2 < len(m.Tri); t += 3 {
		ax, ay, az := pr(m.Pos[m.Tri[t]])
		bx, by, bz2 := pr(m.Pos[m.Tri[t+1]])
		cx, cy, cz := pr(m.Pos[m.Tri[t+2]])
		d := (by-cy)*(ax-cx) + (cx-bx)*(ay-cy)
		if math.Abs(d) < 1e-12 {
			continue
		}
		l1 := ((by-cy)*(fx-cx) + (cx-bx)*(fy-cy)) / d
		l2 := ((cy-ay)*(fx-cx) + (ax-cx)*(fy-cy)) / d
		l3 := 1 - l1 - l2
		if l1 < 0 || l2 < 0 || l3 < 0 {
			continue
		}
		if z := l1*az + l2*bz2 + l3*cz; z > bz {
			if v.rez != nil && v.odrezan(l1, l2, m.Tri[t:t+3]) {
				continue
			}
			best, bz = t/3, z
		}
	}
	return best, P3{(fx - ox) / ppu, (oy - fy) / ppu, bz}
}

// Normala in odmik ravnine trikotnika.
func (m *Mesh) triPlane(t int) (n P3, d float64, ok bool) {
	a, b, c := p3(m.Pos[m.Tri[3*t]]), p3(m.Pos[m.Tri[3*t+1]]), p3(m.Pos[m.Tri[3*t+2]])
	n = cross(sub(b, a), sub(c, a))
	if l := math.Sqrt(dot(n, n)); l > 0 {
		n = scale(n, 1/l)
		return n, dot(n, a), true
	}
	return n, 0, false
}

// Ploskev pod trikotnikom t: sosednji trikotniki (skupno oglišče), katerih smer se od
// kliknjenega razlikuje za največ 2°; ozki trikotniki ob luknjah imajo zaradi zaokrožitve
// smer napačno tudi za pol stopinje, zato ravnina enega trikotnika ni dovolj natančna.
// Smer ploskve je povprečje po površini vseh njenih trikotnikov.
func (m *Mesh) facePlane(t int) (n P3, tris []int, ok bool) {
	nt := len(m.Tri) / 3
	nor := func(i int) (P3, float64) {
		a, b, c := p3(m.Pos[m.Tri[3*i]]), p3(m.Pos[m.Tri[3*i+1]]), p3(m.Pos[m.Tri[3*i+2]])
		x := cross(sub(b, a), sub(c, a))
		return x, math.Sqrt(dot(x, x))
	}
	x0, a0 := nor(t)
	if a0 == 0 {
		return P3{}, nil, false
	}
	n0 := scale(x0, 1/a0)
	at := make(map[Vec3][]int32, nt)
	for i := 0; i < nt; i++ {
		for k := 0; k < 3; k++ {
			p := m.Pos[m.Tri[3*i+k]]
			at[p] = append(at[p], int32(i))
		}
	}
	seen := map[int]bool{t: true}
	queue := []int{t}
	sn := x0
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		tris = append(tris, i)
		for k := 0; k < 3; k++ {
			for _, j := range at[m.Pos[m.Tri[3*i+k]]] {
				if seen[int(j)] {
					continue
				}
				seen[int(j)] = true
				x, a := nor(int(j))
				if a > 0 && dot(x, n0) > 0.99939*a { // cos 2°
					sn = add(sn, x)
					queue = append(queue, int(j))
				}
			}
		}
	}
	return norm(sn), tris, true
}

// Klik na model: surovec na ravnini kliknjenega trikotnika; klik mimo modela ga izklopi.
func (v *View) pickFace(x, y int) {
	m := v.Model.M
	t := v.triAt(x, y)
	v.clearFace()
	if t < 0 || v.naRezu(t) {
		return
	}
	n, tris, ok := m.facePlane(t)
	if !ok {
		return
	}
	b := m.boxAlong(n)
	b.Skew = true
	m.cylinders(&b)
	v.face = &b
	v.Shape, v.Axis = 1, 0 // na ploskvi leži kvader; valj ostane na gumbu
	// Barva se bere iz prvega oglišča trikotnika; da se ne razlije na sosednje ploskvi,
	// dobijo obarvani trikotniki svoja oglišča. Ob izklopu se vrne prvotna mreža.
	v.faceOld = *m
	col := m.Col
	if col == nil {
		col = make([]uint32, len(m.Pos))
		for i := range col {
			col[i] = defaultColor
		}
	}
	pos, nor := append([]Vec3(nil), m.Pos...), append([]Vec3(nil), m.Nor...)
	col, tri := append([]uint32(nil), col...), append([]uint32(nil), m.Tri...)
	for _, i := range tris {
		for k := 0; k < 3; k++ {
			j := tri[3*i+k]
			tri[3*i+k] = uint32(len(pos))
			pos, nor, col = append(pos, pos[j]), append(nor, nor[j]), append(col, luxCyan)
		}
	}
	m.Pos, m.Nor, m.Col, m.Tri = pos, nor, col, tri
}

func (v *View) clearFace() {
	if v.face != nil {
		m := v.Model.M
		m.Pos, m.Nor, m.Col, m.Tri = v.faceOld.Pos, v.faceOld.Nor, v.faceOld.Col, v.faceOld.Tri
	}
	v.face, v.faceOld = nil, Mesh{}
}
