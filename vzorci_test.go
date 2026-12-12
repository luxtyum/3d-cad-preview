// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"os"
	"testing"
)

// Zapiše vzorce za preizkus ob namestitvi (VZORCI=mapa go test -run Vzorci).
func TestVzorci(t *testing.T) {
	d := os.Getenv("VZORCI")
	if d == "" {
		t.Skip()
	}
	sat := satSpline()
	st, _, err := satToSTEP([]byte(sat))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(d+"/vzorec.sat", []byte(sat), 0o644)
	os.WriteFile(d+"/vzorec.step", st, 0o644)
	dxf := "0\r\nSECTION\r\n2\r\nENTITIES\r\n0\r\nCIRCLE\r\n10\r\n50\r\n20\r\n30\r\n40\r\n20\r\n0\r\nLWPOLYLINE\r\n90\r\n4\r\n70\r\n1\r\n10\r\n0\r\n20\r\n0\r\n10\r\n100\r\n20\r\n0\r\n10\r\n100\r\n20\r\n60\r\n42\r\n0.2\r\n10\r\n0\r\n20\r\n60\r\n0\r\nTEXT\r\n10\r\n4\r\n20\r\n4\r\n40\r\n5\r\n1\r\nVzorec čšž %%c40\r\n0\r\nENDSEC\r\n0\r\nEOF\r\n"
	os.WriteFile(d+"/vzorec.dxf", []byte(dxf), 0o644)
}
