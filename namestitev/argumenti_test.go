// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestBeriArgumente(t *testing.T) {
	n, err := beriArgumente([]string{"/tiho", "/jezik", "sl", "/formati", "step,DXF", "/mb=35", "/enota:in"})
	if err != nil {
		t.Fatal(err)
	}
	want := tiheNastavitve{tiho: true, jezik: "sl", koncnice: []string{".step", ".stp", ".dxf"}, mb: 35, enota: "in"}
	if !reflect.DeepEqual(n, want) {
		t.Fatalf("%+v, pričakovano %+v", n, want)
	}
	n, err = beriArgumente([]string{"--silent", "/formats", "all", "/language=EN"})
	if err != nil || !n.tiho || n.jezik != "en" || len(n.koncnice) != len(koncnice) {
		t.Fatalf("%+v %v", n, err)
	}
	n, err = beriArgumente([]string{"/S", "/formati", ".stl;.obj catia parasolid"})
	if err != nil || !reflect.DeepEqual(n.koncnice, []string{".x_t", ".x_b", ".stl", ".obj", ".catpart"}) {
		t.Fatalf("%+v %v", n, err)
	}
	if n, err = beriArgumente([]string{"/jezik", "xx", "/silent"}); err == nil || !n.tiho {
		t.Fatalf("napaka pred /silent: %+v %v", n, err)
	}
	if n, err = beriArgumente(nil); err != nil || n.tiho {
		t.Fatalf("brez argumentov: %+v %v", n, err)
	}
	for _, a := range [][]string{
		{"/tiho", "/jezik", "xx"}, {"/tiho", "/jezik"}, {"/tiho", "/formati", "pdf"}, {"/tiho", "/formati", ","},
		{"/tiho", "/mb", "0"}, {"/tiho", "/mb", "501"}, {"/tiho", "/mb", "x"}, {"/tiho", "/enota", "cm"},
		{"/tiho", "/neznano"}, {"tiho"},
	} {
		if _, err := beriArgumente(a); !errors.Is(err, errArgumenti) {
			t.Errorf("%v: pričakovana napaka, dobljeno %v", a, err)
		}
	}
}

// Vsaka vrsta iz skupin mora biti v seznamu koncnice, sicer je čarovnik ne bi pokazal.
func TestSkupineKoncnic(t *testing.T) {
	vse := map[string]bool{}
	for _, e := range koncnice {
		vse[e] = true
	}
	for k, g := range skupineKoncnic {
		for _, e := range g {
			if !vse[e] {
				t.Errorf("%s: %s ni v koncnice", k, e)
			}
		}
	}
}
