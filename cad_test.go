// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func torusMesh(n int) *Mesh {
	m := &Mesh{}
	for i := 0; i <= n; i++ {
		for j := 0; j <= n; j++ {
			a, b := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(j)/float64(n)
			r := 30 + 10*math.Cos(b)
			m.Pos = append(m.Pos, Vec3{float32(r * math.Cos(a)), float32(r * math.Sin(a)), float32(10 * math.Sin(b))})
			m.Nor = append(m.Nor, Vec3{float32(math.Cos(b) * math.Cos(a)), float32(math.Cos(b) * math.Sin(a)), float32(math.Sin(b))})
			if i < n && j < n {
				k := uint32(i*(n+1) + j)
				w := uint32(n + 1)
				m.Tri = append(m.Tri, k, k+1, k+w, k+1, k+w+1, k+w)
			}
		}
	}
	return m
}

func TestHitrost(t *testing.T) {
	for _, n := range []int{100, 300, 700} {
		v := newView(true, true)
		v.W, v.H = 1150, 820
		v.SetModel(&Model{Kind: "STEP", M: torusMesh(n)}, nil)
		t0 := time.Now()
		v.Render(false)
		a := time.Since(t0)
		v.Render(true)
		t0 = time.Now()
		im := v.Render(true)
		fmt.Printf("%d trikotnikov: mirujoča %v, med vrtenjem %v\n", 2*n*n, a, time.Since(t0))
		if im.Pix[410*1150+575]&0xFFFFFF == 0 {
			t.Error("prazna slika")
		}
	}
}

func TestDejanja(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	dr, err := readDXF([]byte("0\nSECTION\n2\nENTITIES\n0\nLINE\n10\n0\n20\n0\n11\n100\n21\n50\n0\nTEXT\n10\n5\n20\n5\n40\n3\n1\n\xe8\x9a\x9e %%c20\n0\nENDSEC\n0\nEOF\n"))
	if err != nil {
		t.Fatal(err)
	}
	if dr.Texts[0].S != "čšž Ø20" {
		t.Error(dr.Texts[0].S)
	}
	for _, m := range []*Model{{Kind: "STEP", M: torusMesh(20)}, {Kind: "DXF", D: dr}} {
		v := newView(true, true)
		v.W, v.H = 300, 200
		v.SetModel(m, nil)
		for i := 0; i < 1500; i++ {
			x, y := rng.Intn(340)-20, rng.Intn(240)-20
			switch rng.Intn(8) {
			case 0:
				v.Down(1+rng.Intn(3), x, y)
			case 1:
				v.Up()
			case 2, 3:
				v.Move(x, y)
			case 4:
				v.Wheel(float64(rng.Intn(21)-10), x, y)
			case 5:
				v.Key([]int{0x24, 0x25, 0x26, 0x27, 0x28, 'E', 'T', 'B', 'V', 'O', 'M', '1', '2', '3', 0xBB, 0xBD}[rng.Intn(16)])
			case 6:
				v.W, v.H = rng.Intn(400), rng.Intn(300)
			}
			if i%3 == 0 {
				v.Render(rng.Intn(2) == 0)
			}
		}
	}
	// Povečava pod kazalcem: točka pod miško ostane na mestu.
	v := newView(true, true)
	v.W, v.H = 800, 600
	v.SetModel(&Model{Kind: "DXF", D: dr}, nil)
	wx := func() float64 { return v.cx + (600-400)/v.ppu() }
	a := wx()
	v.Wheel(5, 600, 200)
	if math.Abs(a-wx()) > 1e-9 {
		t.Error("povečava premakne točko pod kazalcem", a, wx())
	}
}

// Zlepek v SAT: upognjena ploskev, omejena s štirimi robovi.
func satSpline() string {
	z := func(u, v float64) float64 { return 10 * math.Sin(u*3) * math.Cos(v*2) }
	var cp strings.Builder
	for v := 0; v < 4; v++ {
		for u := 0; u < 4; u++ {
			fmt.Fprintf(&cp, "%g %g %g ", float64(u)*10, float64(v)*10, z(float64(u)/3, float64(v)/3))
		}
	}
	edge := func(f func(i int) (int, int)) string {
		s := "forward { exactcur full nubs 3 open 2 0 3 1 3 "
		for i := 0; i < 4; i++ {
			u, v := f(i)
			s += fmt.Sprintf("%g %g %g ", float64(u)*10, float64(v)*10, z(float64(u)/3, float64(v)/3))
		}
		return s + "0 null_surface null_surface nullbs nullbs I I 0 0 0 } I I #\n"
	}
	p := func(u, v int) string {
		return fmt.Sprintf("%g %g %g #\n", float64(u)*10, float64(v)*10, z(float64(u)/3, float64(v)/3))
	}
	s := "700 0 1 0\n4 test 8 ACIS 7.0 24 Thu Jul 18 22:12:55 2002\n1 1e-06 1e-10\n"
	s += "body $-1 -1 $-1 $1 $-1 $-1 #\nlump $-1 -1 $-1 $-1 $2 $0 #\nshell $-1 -1 $-1 $-1 $-1 $3 $-1 $1 #\n"
	s += "face $-1 -1 $-1 $-1 $4 $2 $-1 $5 forward double out #\nloop $-1 -1 $-1 $-1 $6 $3 #\n"
	s += "spline-surface $-1 -1 $-1 forward { exactsur full nubs 3 3 open open none none 2 2 0 3 1 3 0 3 1 3 " + cp.String() + "0 0 0 0 0 0 0 } I I I I #\n"
	for i := 0; i < 4; i++ {
		s += fmt.Sprintf("coedge $-1 -1 $-1 $%d $%d $-1 $%d forward $4 $-1 #\n", 6+(i+1)%4, 6+(i+3)%4, 10+i)
	}
	for i := 0; i < 4; i++ {
		s += fmt.Sprintf("edge $-1 -1 $-1 $%d 0 $%d 1 $%d $%d forward @7 unknown #\n", 14+i, 14+(i+1)%4, 6+i, 22+i)
	}
	for i := 0; i < 4; i++ {
		s += fmt.Sprintf("vertex $-1 -1 $-1 $%d $%d #\n", 10+i, 18+i)
	}
	s += "point $-1 -1 $-1 " + p(0, 0) + "point $-1 -1 $-1 " + p(3, 0) + "point $-1 -1 $-1 " + p(3, 3) + "point $-1 -1 $-1 " + p(0, 3)
	s += "intcurve-curve $-1 -1 $-1 " + edge(func(i int) (int, int) { return i, 0 })
	s += "intcurve-curve $-1 -1 $-1 " + edge(func(i int) (int, int) { return 3, i })
	s += "intcurve-curve $-1 -1 $-1 " + edge(func(i int) (int, int) { return 3 - i, 3 })
	s += "intcurve-curve $-1 -1 $-1 " + edge(func(i int) (int, int) { return 0, 3 - i })
	return s + "End-of-ACIS-data\n"
}

func TestSATZlepek(t *testing.T) {
	m, err := load([]byte(satSpline()))
	if err != nil {
		t.Fatal(err)
	}
	if m.Warn != "" {
		t.Error(m.Warn)
	}
	v := newView(true, true)
	v.W, v.H = 700, 500
	v.SetModel(m, nil)
	savePNG("/tmp/o/zlepek.png", v.Render(false))
	fmt.Println("zlepek:", len(m.M.Tri)/3, v.size)
	if math.Abs(v.size[0]-30) > 0.01 || math.Abs(v.size[1]-30) > 0.01 {
		t.Error("napačne mere", v.size)
	}
}

// Pokvarjene datoteke ne smejo sesuti programa.
func TestPokvarjene(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	var files []string
	for _, g := range []string{"../dep/libredwg/test/test-data/2000/*.dxf", "../dep/libredwg/test/test-data/2018/*.dxf", "/tmp/sat/*"} {
		l, _ := filepath.Glob(g)
		files = append(files, l...)
	}
	n := 0
	for _, f := range files {
		d, _ := os.ReadFile(f)
		for k := 0; k < 12; k++ {
			b := append([]byte(nil), d...)
			for i := 0; i < 1+rng.Intn(30); i++ {
				b[rng.Intn(len(b))] = byte(rng.Intn(256))
			}
			if k%3 == 0 {
				b = b[:rng.Intn(len(b))]
			}
			if strings.HasSuffix(f, ".dxf") {
				m, err := load(b)
				if err == nil {
					v := newView(false, true)
					v.W, v.H = 200, 150
					v.SetModel(m, nil)
					v.Render(false)
				}
			} else {
				func() {
					defer func() {
						if r := recover(); r != nil {
							fmt.Println("SAT panika (ujeta v load):", r)
						}
					}()
					satToSTEP(b)
				}()
			}
			n++
		}
	}
	fmt.Println("pokvarjenih datotek:", n)
}
