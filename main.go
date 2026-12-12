// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// 3D CAD Preview: predogled in sličice za STEP, IGES, SAT, DXF in DWG v Raziskovalcu.
//
// Program zažene vtičnik Raziskovalca (projekt step-preview, licenca MIT):
//   <program> - --view <okno>    predogled v podoknu, datoteka pride na standardni vhod
//   <program> - - <velikost>     sličica TGA na standardni izhod
// Ročno:
//   <program> --slika <datoteka> <izhod.png> [širina višina]
//   <program> --pripravi         vnaprej prevede vgrajeni jedri (naredi namestitev)

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

const version = "1.5.1"

func main() {
	a := os.Args
	switch {
	case len(a) >= 4 && a[2] == "--view":
		n, _ := strconv.ParseUint(a[3], 10, 64)
		os.Exit(runView(uintptr(n)))
	case len(a) >= 3 && a[1] == "-" && a[2] == "-":
		size := 256
		if len(a) > 3 {
			size, _ = strconv.Atoi(a[3])
		}
		os.Exit(runThumb(min(max(size, 16), 1024)))
	case len(a) >= 4 && a[1] == "--slika":
		os.Exit(runPicture(a[2:]))
	case len(a) >= 2 && a[1] == "--pripravi":
		os.Exit(prepareCache())
	}
	fmt.Println("3D CAD Preview", version)
	os.Exit(2)
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

// Predpomnilnik prevedenih jeder: najprej mapa programa (pripravi jo namestitev), nato
// uporabnikova mapa, v katero sme pisati tudi predogled z nizkimi pravicami.
func cacheDirs() []string {
	l := []string{}
	if d := os.Getenv("CADP_CACHE"); d != "" {
		l = append(l, d)
	}
	d := filepath.Join(exeDir(), "predpomnilnik")
	if _, err := os.Stat(d); err == nil {
		l = append(l, d)
	}
	if h, err := os.UserHomeDir(); err == nil {
		l = append(l, filepath.Join(h, "AppData", "LocalLow", "3D CAD Preview"))
	}
	return l
}

func prepareCache() int {
	d := filepath.Join(exeDir(), "predpomnilnik")
	if err := os.MkdirAll(d, 0o755); err != nil {
		fmt.Println("Napaka:", err)
		return 1
	}
	if err := compileAll(); err != nil {
		fmt.Println("Napaka:", err)
		return 1
	}
	return 0
}

func runThumb(size int) int {
	d, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 3
	}
	m, err := load(d)
	if err != nil {
		return 3
	}
	im := thumbnail(m, size)
	out := make([]byte, 18, 18+4*len(im.Pix))
	out[2], out[16], out[17] = 2, 32, 0x28
	out[12], out[13], out[14], out[15] = byte(im.W), byte(im.W>>8), byte(im.H), byte(im.H>>8)
	for _, p := range im.Pix {
		al := p >> 24
		// Raziskovalec pričakuje barve, že pomnožene s prosojnostjo; tako jih da tudi
		// povprečenje v half(), saj je prozorno ozadje črno.
		out = append(out, byte(p), byte(p>>8), byte(p>>16), byte(al))
	}
	if _, err := os.Stdout.Write(out); err != nil {
		return 6
	}
	return 0
}

func savePNG(path string, im *Img) error {
	o := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for i, p := range im.Pix {
		o.Pix[4*i], o.Pix[4*i+1], o.Pix[4*i+2], o.Pix[4*i+3] = byte(p>>16), byte(p>>8), byte(p), byte(p>>24)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, o)
}

func runPicture(a []string) int {
	d, err := os.ReadFile(a[0])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	v := newView(os.Getenv("SVETLO") == "", true)
	v.Polni = os.Getenv("POLNI") != ""
	v.W, v.H = 1150, 820
	if len(a) >= 4 {
		v.W, _ = strconv.Atoi(a[2])
		v.H, _ = strconv.Atoi(a[3])
	}
	m, err := load(d)
	if m != nil && os.Getenv("SLICICA") != "" {
		err = savePNG(a[1], thumbnail(m, 256))
	} else {
		v.SetModel(m, err)
		if err2 := savePNG(a[1], v.Render(false)); err2 != nil {
			err = err2
		}
	}
	if err != nil {
		fmt.Println("Napaka:", err)
		return 3
	}
	return 0
}
