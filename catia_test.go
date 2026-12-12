// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 20 javnih modelov CATIA (vzorci/catia.txt); prenese jih vzorci/prenesi.sh.
func TestCATIAVzorci(t *testing.T) {
	base := os.Getenv("CADP_VZORCI")
	if base == "" {
		base = "../vzorci-catia"
	}
	if _, err := os.Stat(base); err != nil {
		t.Skip("ni vzorcev; zaženi vzorci/prenesi.sh")
	}
	b, err := os.ReadFile("vzorci/catia.txt")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimRight(l, "\r") // CRLF ob prevzemu v Windows
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Split(l, "|")
		if len(f) != 7 {
			t.Fatal("vrstica", l)
		}
		n++
		t.Run(filepath.Base(f[2]), func(t *testing.T) {
			d, err := os.ReadFile(filepath.Join(base, strings.ReplaceAll(f[0], "/", "_"), filepath.FromSlash(f[2])))
			if err != nil {
				t.Skip(err)
			}
			t0 := time.Now()
			m, err := load(d)
			if err != nil || m.Kind != "CATIA" || m.M == nil {
				t.Fatal("ni 3D", err)
			}
			if el := time.Since(t0); el > 3*time.Second {
				t.Error("počasi", el)
			}
			if tri, _ := strconv.Atoi(f[3]); len(m.M.Tri)/3 != tri {
				t.Errorf("trikotnikov %d, pričakovano %d", len(m.M.Tri)/3, tri)
			}
			m.Prepare()
			for i := 0; i < 3; i++ {
				w, _ := strconv.ParseFloat(f[4+i], 64)
				if math.Abs(m.size[i]-w) > 0.06 {
					t.Errorf("mere %.2f × %.2f × %.2f, pričakovano %s × %s × %s", m.size[0], m.size[1], m.size[2], f[4], f[5], f[6])
					break
				}
			}
		})
	}
	if n != 20 {
		t.Errorf("%d vzorcev namesto 20", n)
	}
}
