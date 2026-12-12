// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Vsak prevod ima toliko vrstic kot kljuci.txt in iste {n} v vsaki vrstici.
func TestPrevodi(t *testing.T) {
	k, _ := prevodiFS.ReadFile("prevodi/kljuci.txt")
	kl := vrstice(k)
	re := regexp.MustCompile(`\{\d\}`)
	ph := func(s string) string { m := re.FindAllString(s, -1); sort.Strings(m); return strings.Join(m, "") }
	for _, j := range jeziki {
		if j[0] == "sl" {
			continue
		}
		b, err := prevodiFS.ReadFile("prevodi/" + j[0] + ".txt")
		if err != nil {
			t.Errorf("%s: ni prevoda", j[0])
			continue
		}
		pr := vrstice(b)
		if len(pr) != len(kl) {
			t.Errorf("%s: %d vrstic, pričakovano %d", j[0], len(pr), len(kl))
			continue
		}
		for i := range kl {
			if ph(kl[i]) != ph(pr[i]) {
				t.Errorf("%s:%d: %q ↔ %q", j[0], i+1, kl[i], pr[i])
			}
			if strings.TrimSpace(pr[i]) == "" {
				t.Errorf("%s:%d prazno", j[0], i+1)
			}
		}
	}
	setJezik("de")
	if T("Robovi") != "Kanten" || T("Rez {1} mm", "5") == "Rez 5 mm" {
		t.Error("de", T("Robovi"))
	}
	setJezik("sl")
}
