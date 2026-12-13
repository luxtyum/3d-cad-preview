// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Dnevnik tihe namestitve: %TEMP%\3D-CAD-Preview-setup.log (okna ni, zato napake zapišemo sem).
func dnevnik(format string, a ...any) {
	p := filepath.Join(os.TempDir(), "3D-CAD-Preview-setup.log")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if i, err := f.Stat(); err == nil && i.Size() == 0 {
		f.WriteString("\ufeff") // UTF-8 z oznako, da Get-Content v Windows PowerShell prav prebere šumnike
	}
	fmt.Fprintf(f, "%s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
}

// Tiha namestitev brez okna. Česar argumenti ne določijo, ostane kot v prejšnji namestitvi,
// sicer: jezik sistema, vse vrste datotek, mm, meja velikosti po meritvi hitrosti (kot čarovnik).
// Izhodna koda: 0 uspeh, 1 napaka pri namestitvi, 2 napačni argumenti.
func tihaNamestitev(n tiheNastavitve) int {
	dnevnik("%s %s: %s", ime, verzija, strings.Join(os.Args[1:], " "))
	k := n.jezik
	if k == "" {
		k = regString(prejNast(), "Jezik")
	}
	if k == "" || !jeJezik(k) {
		r, _, _ := pUILang.Call()
		k = langIDs[uint16(r)&0x3ff]
	}
	if !jeJezik(k) {
		k = "en"
	}
	nastaviJezik(k)
	izb := n.koncnice
	if len(izb) == 0 {
		prej := map[string]bool{}
		for _, e := range strings.Fields(regString(prejNast(), "Koncnice")) {
			prej[e] = true
		}
		for _, e := range koncnice {
			if len(prej) == 0 || prej[e] || noveKoncnice[e] {
				izb = append(izb, e)
			}
		}
	}
	enota = n.enota
	if enota == "" {
		enota = "mm"
		if regString(prejNast(), "Enota") == "in" {
			enota = "in"
		}
	}
	mb := n.mb
	if mb == 0 {
		if v, ok := regDword(prejNast(), "MaxMB"); ok && v >= 1 && v <= najvecMB {
			mb = int(v)
		}
	}
	izmeriMB := mb == 0
	if izmeriMB {
		mb = privzetiMB
	}
	dir := mapaPrograma()
	if err := namesti(dir, izb, mb); err != nil {
		dnevnik("napaka: %v", err)
		return 1
	}
	if izmeriMB {
		mb = izmeri(dir) // pripravi tudi predpomnilnik jeder
		regWrite(kljucNast, "MaxMB", syscall.REG_DWORD, dw(uint32(mb)))
	} else {
		skrij(exec.Command(filepath.Join(dir, "3dcadpreview.exe"), "--pripravi")).Run()
	}
	dnevnik("nameščeno v %s: jezik=%s, enota=%s, MaxMB=%d, vrste=%s", dir, k, enota, mb, strings.Join(izb, " "))
	return 0
}
