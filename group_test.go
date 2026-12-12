// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIzborVec(t *testing.T) {
	rect := func(x, y, w, h float64) string {
		return dl(x, y, x+w, y, "0") + dl(x+w, y, x+w, y+h, "0") + dl(x+w, y+h, x, y+h, "0") + dl(x, y+h, x, y, "0")
	}
	m, err := load([]byte(dxfOf(rect(0, 0, 100, 50), dc(50, 25, 10), rect(150, 0, 60, 40), dc(180, 20, 5), rect(0, 100, 40, 40), dc(300, 100, 30))))
	if err != nil {
		t.Fatal(err)
	}
	v := newView(true, true)
	v.W, v.H, v.Allow = 1100, 640, 0
	v.SetModel(m, nil)
	v.Render(false)
	scr := func(x, y float64) (int, int) {
		k := v.ppu()
		return int(math.Round((x-v.cx)*k + float64(v.W)/2)), int(math.Round(float64(v.H)/2 + v.offset() - (y-v.cy)*k))
	}
	tap := func(x, y float64) {
		a, b := scr(x, y)
		v.Down(1, a, b)
		v.Up()
	}
	check := func(w, h float64, loops, holes int) {
		t.Helper()
		a, b, _ := v.stock2()
		n := 0
		for _, q := range v.cut().Holes {
			n += q.n
		}
		if max(a, b) != w || min(a, b) != h || v.cut().Loops != loops || n != holes {
			t.Errorf("dobil %v × %v, %d kontur, %d lukenj; hočem %v × %v, %d, %d", a, b, v.cut().Loops, n, w, h, loops, holes)
		}
	}
	z := v.ppu()
	v.Ctrl = true
	tap(0, 25) // na črto; luknja gre zraven
	check(100, 50, 2, 1)
	tap(160, 20) // kamorkoli v konturo
	check(210, 50, 4, 2)
	if v.ppu() != z {
		t.Error("izbor spremeni povečavo")
	}
	savePNG("/tmp/o/g1.png", v.Render(false))
	fmt.Println(v.stockText(), "|", v.cut().text(1))
	tap(0, 25) // odstrani prvo
	check(60, 40, 2, 1)
	tap(160, 20)
	if v.grp != nil {
		t.Error("izbor mora biti prazen")
	}
	// Okno okoli spodnjih dveh kosov.
	a, b := scr(-10, 60)
	c, d := scr(220, -10)
	v.Down(1, a, b)
	v.Move((a+c)/2, (b+d)/2)
	v.Render(true)
	v.Move(c, d)
	v.Up()
	check(210, 50, 4, 2)
	// Brez tipke: gumb Izberi več.
	v.Ctrl = false
	v.do("multi")
	tap(300, 100)
	check(330, 130, 5, 2)
	savePNG("/tmp/o/g2.png", v.Render(false))
	v.do("multi")
	tap(250, 60)
	if v.grp != nil {
		t.Error("klik v prazno mora počistiti izbor")
	}
}

func TestSTL(t *testing.T) {
	src := boxMesh(40, 30, 20, Quat{1, 0, 0, 0})
	var b bytes.Buffer
	b.Write(make([]byte, 80))
	binary.Write(&b, binary.LittleEndian, uint32(len(src.Tri)/3))
	for i := 0; i < len(src.Tri); i += 3 {
		b.Write(make([]byte, 12))
		for k := 0; k < 3; k++ {
			binary.Write(&b, binary.LittleEndian, src.Pos[src.Tri[i+k]])
		}
		b.Write([]byte{0, 0})
	}
	m, err := load(b.Bytes())
	if err != nil || m.Kind != "STL" || len(m.M.Edges) != 24 {
		t.Fatal(err, m)
	}
	v := newView(true, true)
	v.W, v.H = 900, 560
	v.SetModel(m, nil)
	fmt.Println(v.stockText())
	savePNG("/tmp/o/stl.png", v.Render(false))
	big := torusMesh(700)
	big.Nor = nil
	var c bytes.Buffer
	c.Write(make([]byte, 80))
	binary.Write(&c, binary.LittleEndian, uint32(len(big.Tri)/3))
	for i := 0; i < len(big.Tri); i += 3 {
		c.Write(make([]byte, 12))
		for k := 0; k < 3; k++ {
			binary.Write(&c, binary.LittleEndian, big.Pos[big.Tri[i+k]])
		}
		c.Write([]byte{0, 0})
	}
	t0 := time.Now()
	m, err = load(c.Bytes())
	fmt.Println("STL 980.000 trikotnikov:", time.Since(t0), err)
}

func TestTujiPokvarjeni(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var l []string
	for _, g := range []string{"../dep/cadmpeg/corpus/sldprt/Pair5/*.SLDPRT", "../dep/cadmpeg/corpus/nist-pmi/c*/*.*", "../dep/InventorLoader/Demo-Status/*0.1.ipt"} {
		q, _ := filepath.Glob(g)
		l = append(l, q...)
	}
	if len(l) == 0 {
		t.Skip("ni vzorcev")
	}
	for _, f := range l {
		d, _ := os.ReadFile(f)
		if len(d) < 200 {
			continue
		}
		for k := 0; k < 25; k++ {
			b := append([]byte(nil), d...)
			for i := 0; i < 1+rng.Intn(40); i++ {
				b[8+rng.Intn(len(b)-8)] = byte(rng.Intn(256))
			}
			func() {
				defer func() {
					if r := recover(); r != nil { // load() to ujame
						fmt.Println("ujeto:", r)
					}
				}()
				for _, s := range append(swBlocks(b), oleStreams(b)...) {
					for _, x := range parasolidIn(s.data, 0) {
						xtToSTEP(x)
						y := append([]byte(nil), x...)
						for i := 0; i < 5; i++ {
							y[100+rng.Intn(len(y)-100)] = byte(rng.Intn(256))
						}
						xtToSTEP(y)
					}
				}
				largestImage(b[len(b)*3/4:])
			}()
		}
	}
	d, _ := os.ReadFile(l[len(l)-1])
	fmt.Println("OLE tokov:", len(oleStreams(d)), "v", filepath.Base(l[len(l)-1]))
}
