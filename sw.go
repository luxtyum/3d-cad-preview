// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// SolidWorks (.sldprt): vsebnik je od leta 2015 podoben zapisu ZIP z zakritimi imeni, prej
// OLE. V njem je telo v obliki Parasolid in slika za predogled. CATIA in Creo svojega
// zapisa ne objavljata; od njiju se pokaže slika, ki jo je program shranil v datoteko.

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

type stream struct {
	name string
	data []byte
}

const maxStream = 1 << 29

func inflateAll(r io.Reader) []byte {
	b, _ := io.ReadAll(io.LimitReader(r, maxStream))
	return b
}

var swMark = []byte{0x14, 0, 6, 0, 8, 0}

func isSWBlocks(d []byte) bool {
	return len(d) > 64 && d[4] == 0 && d[5] == 0 && d[6] == 0 && d[7] == 4 && bytes.Contains(d[8:64], swMark)
}

func swBlocks(d []byte) (out []stream) {
	le := binary.LittleEndian
	for p := 0; ; {
		i := bytes.Index(d[p:], swMark)
		if i < 0 {
			return
		}
		p += i
		if p+26 > len(d) {
			return
		}
		crc, cs, us := le.Uint32(d[p+10:]), int(le.Uint32(d[p+14:])), int(le.Uint32(d[p+18:]))
		nl, xl := int(le.Uint16(d[p+22:])), int(le.Uint16(d[p+24:]))
		a := p + 26 + nl + xl
		p += len(swMark)
		if nl == 0 || nl > 512 || cs < 0 || us <= 0 || us > maxStream || a > len(d) || cs > len(d)-a {
			continue
		}
		b := inflateAll(flate.NewReader(bytes.NewReader(d[a : a+cs])))
		if len(b) != us || crc32.ChecksumIEEE(b) != crc {
			continue
		}
		n := make([]byte, nl)
		for k, c := range d[a-nl-xl : a-xl] {
			n[k] = c<<4 | c>>4
		}
		out = append(out, stream{string(n), b})
		p = a + cs
	}
}

// Vsebnik OLE (Compound File Binary).
func oleStreams(d []byte) (out []stream) {
	defer func() { _ = recover() }() // poškodovan vsebnik: vrni, kar je prebrano
	le := binary.LittleEndian
	if len(d) < 512 || !bytes.HasPrefix(d, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")) {
		return nil
	}
	ss := 1 << le.Uint16(d[30:])
	ms := 1 << le.Uint16(d[32:])
	if ss != 512 && ss != 4096 || ms != 64 {
		return nil
	}
	sec := func(n uint32) []byte {
		a := (int(n) + 1) * ss
		if a >= len(d) {
			return nil
		}
		return d[a:min(a+ss, len(d))]
	}
	var fat []uint32
	addFat := func(n uint32) {
		for b := sec(n); len(b) >= 4; b = b[4:] {
			fat = append(fat, le.Uint32(b))
		}
	}
	for i := 0; i < 109; i++ {
		if n := le.Uint32(d[76+4*i:]); n < 0xFFFFFFF0 {
			addFat(n)
		}
	}
	for n, g := le.Uint32(d[68:]), 0; n < 0xFFFFFFF0 && g < 1<<16; g++ {
		b := sec(n)
		if len(b) < ss {
			break
		}
		for i := 0; i+8 <= ss; i += 4 {
			if k := le.Uint32(b[i:]); k < 0xFFFFFFF0 {
				addFat(k)
			}
		}
		n = le.Uint32(b[ss-4:])
	}
	chain := func(n uint32, size int) []byte {
		var b []byte
		for g := 0; n < 0xFFFFFFF0 && int(n) < len(fat) && g <= len(fat) && (size < 0 || len(b) < size); g++ {
			b = append(b, sec(n)...)
			n = fat[n]
		}
		if size >= 0 && len(b) > size {
			b = b[:size]
		}
		return b
	}
	dir := chain(le.Uint32(d[48:]), -1)
	mfat := chain(le.Uint32(d[60:]), -1)
	var mini []byte
	if len(dir) >= 128 {
		mini = chain(le.Uint32(dir[116:]), int(le.Uint32(dir[120:])))
	}
	for p := 0; p+128 <= len(dir); p += 128 {
		e := dir[p:]
		nl := int(le.Uint16(e[64:]))
		if e[66] != 2 || nl < 2 || nl > 64 {
			continue
		}
		u := make([]uint16, nl/2-1)
		for i := range u {
			u[i] = le.Uint16(e[2*i:])
		}
		n, size := le.Uint32(e[116:]), int(le.Uint32(e[120:]))
		var b []byte
		if size < 4096 {
			for g := 0; len(b) < size && int(n)*64+64 <= len(mini) && int(n)*4+4 <= len(mfat) && g < 64; g++ {
				b = append(b, mini[n*64:n*64+64]...)
				n = le.Uint32(mfat[n*4:])
			}
			b = b[:min(len(b), size)]
		} else {
			b = chain(n, size)
		}
		out = append(out, stream{string(utf16.Decode(u)), b})
	}
	return
}

// Vsi zapisi Parasolid v toku, tudi stisnjeni.
func parasolidIn(d []byte, depth int) (out [][]byte) {
	head := func(b []byte) bool { return bytes.HasPrefix(b, []byte("PS\x00\x00")) && isXT(b) }
	for p := 0; p+16 < len(d); p++ {
		if d[p] == 'P' && head(d[p:]) {
			out = append(out, d[p:])
			p += 64
			continue
		}
		if depth < 2 && d[p] == 0x78 && (d[p+1] == 1 || d[p+1] == 0x5e || d[p+1] == 0x9c || d[p+1] == 0xda) {
			r := bytes.NewReader(d[p:])
			z, err := zlib.NewReader(r)
			if err != nil {
				continue
			}
			var h [16]byte
			if _, err := io.ReadFull(z, h[:]); err != nil || !bytes.HasPrefix(h[:], []byte("PS\x00\x00")) {
				continue
			}
			b := append(h[:], inflateAll(z)...)
			// Večji zapisi so razdeljeni na kose po 1 MiB: za vsakim stisnjenim kosom
			// sledita dolžina razširjenega in stisnjenega naslednjega kosa (4 + 4 bajte).
			le := binary.LittleEndian
			for q, last := len(d)-r.Len(), len(b); last == 1<<20 && q+8 < len(d); {
				us, cs := int(le.Uint32(d[q:])), int(le.Uint32(d[q+4:]))
				if us <= 0 || us > 1<<20 || cs <= 0 || cs > len(d)-q-8 || d[q+8] != 0x78 || len(b)+us > maxStream {
					break
				}
				z2, err := zlib.NewReader(bytes.NewReader(d[q+8 : q+8+cs]))
				if err != nil {
					break
				}
				k := inflateAll(z2)
				if len(k) != us {
					break
				}
				b, last, q = append(b, k...), us, q+8+cs
			}
			if head(b) {
				out = append(out, b)
			}
		}
	}
	return
}

func readSLDPRT(d []byte) (m *Mesh, im *Img, warn string, err error) {
	st := swBlocks(d)
	if len(st) == 0 {
		st = oleStreams(d)
	}
	if len(st) == 0 {
		return nil, nil, "", errors.New("to ni datoteka SolidWorks")
	}
	var parts [][]byte
	for _, s := range st {
		if strings.Contains(s.name, "Partition") && !strings.Contains(s.name, "Ghost") {
			for _, x := range parasolidIn(s.data, 0) {
				if bytes.Contains(x[:min(len(x), 64)], []byte("partition")) {
					parts = append(parts, x)
				}
			}
		}
	}
	// Več konfiguracij: telo ima shranjeno praviloma aktivna, zato najprej največja.
	sort.SliceStable(parts, func(i, j int) bool { return len(parts[i]) > len(parts[j]) })
	for _, x := range parts {
		if m, warn, err = readParasolid(x); err == nil {
			return m, nil, warn, nil
		}
	}
	// Telo dela je lahko prazno, telesa pa shranjena posebej po značilkah (večtelesni
	// kosi): pokažejo se vsa različna telesa skupaj.
	seen := map[uint32]bool{}
	var all *Mesh
	for _, s := range st {
		if !strings.Contains(s.name, "FeatureBodies") {
			continue
		}
		for _, x := range parasolidIn(s.data, 0) {
			if k := crc32.ChecksumIEEE(x); !seen[k] {
				seen[k] = true
				if b, _, e := readParasolid(x); e == nil && len(b.Tri) > 0 {
					all = all.merge(b)
				}
			}
		}
	}
	if all != nil {
		return all, nil, T("Telesa iz značilk (končno telo v datoteki ni shranjeno)"), nil
	}
	for _, s := range st {
		if strings.Contains(s.name, "Preview") {
			if i := largestImage(s.data); i != nil && (im == nil || i.W*i.H > im.W*im.H) {
				im = i
			}
		}
	}
	if im != nil {
		return nil, im, "", nil
	}
	if err == nil {
		err = errors.New("v datoteki ni shranjenega telesa")
	}
	return nil, nil, "", err
}

// Parasolid: lastni bralnik; če kakšne ploskve ne pozna, poskusi še nameščeno jedro.
func readParasolid(d []byte) (*Mesh, string, error) {
	st, x, err := xtToSTEP(d)
	// Pri samo približnih zaokrožitvah je lastni izris dovolj; jedro bi lahko porabilo
	// ves čas, ki ga Raziskovalec da predogledu (60 s), in potem se ne bi pokazalo nič.
	if err != nil || x.lost > 0 {
		if m, err := nativeMeshLimit(d, 15*time.Second); err == nil && len(m.Tri) > 0 {
			return m, "", nil
		}
	}
	if err != nil {
		return nil, "", err
	}
	m, err := readSTEP(st)
	if err != nil {
		return nil, "", err
	}
	for _, p := range x.patches {
		m.addPatch(p)
	}
	w := ""
	if x.lost > 0 {
		w = T("Nepopolno: manjka {1} od {2} ploskev", num(float64(x.lost)), num(float64(x.total)))
	} else if n := len(x.patches); n > 0 {
		w = T("Približno prikazane zaokrožitve: {1}", num(float64(n)))
	}
	return m, w, nil
}

// Največja slika JPEG, PNG ali DIB v podatkih.
func largestImage(d []byte) (best *Img) {
	try := func(i image.Image, err error) {
		if err != nil {
			return
		}
		b := i.Bounds()
		if w, h := b.Dx(), b.Dy(); w < 24 || h < 24 || w*h > 1<<26 || best != nil && w*h <= best.W*best.H {
			return
		}
		o := newImg(b.Dx(), b.Dy())
		for y := 0; y < o.H; y++ {
			for x := 0; x < o.W; x++ {
				r, g, l, a := i.At(b.Min.X+x, b.Min.Y+y).RGBA()
				// Prosojno ozadje postane belo.
				k := 0xFFFF - a
				o.Pix[y*o.W+x] = 0xFF000000 | (r+k)>>8<<16 | (g+k)>>8<<8 | (l+k)>>8
			}
		}
		best = o
	}
	for p := 0; p+8 < len(d); p++ {
		switch {
		case d[p] == 0xFF && d[p+1] == 0xD8 && d[p+2] == 0xFF:
			if c, err := jpeg.DecodeConfig(bytes.NewReader(d[p:])); err == nil && c.Width*c.Height < 1<<26 {
				try(jpeg.Decode(bytes.NewReader(d[p:])))
			}
		case d[p] == 0x89 && bytes.HasPrefix(d[p:], []byte("\x89PNG\r\n\x1a\n")):
			if c, err := png.DecodeConfig(bytes.NewReader(d[p:])); err == nil && c.Width*c.Height < 1<<26 {
				try(png.Decode(bytes.NewReader(d[p:])))
			}
		}
	}
	return
}

// Združi dve mreži (prva je lahko nil).
func (m *Mesh) merge(b *Mesh) *Mesh {
	if m == nil {
		return b
	}
	o := uint32(len(m.Pos))
	if (m.Col != nil || b.Col != nil) && len(m.Col) != len(m.Pos) {
		m.Col = fillCol(m.Col, len(m.Pos))
	}
	m.Pos = append(m.Pos, b.Pos...)
	m.Nor = append(m.Nor, b.Nor...)
	if m.Col != nil {
		m.Col = append(m.Col, fillCol(b.Col, len(b.Pos))...)
	}
	for _, i := range b.Tri {
		m.Tri = append(m.Tri, i+o)
	}
	m.Edges = append(m.Edges, b.Edges...)
	m.Soft = append(m.Soft, b.Soft...)
	return m
}

func fillCol(c []uint32, n int) []uint32 {
	for len(c) < n {
		c = append(c, defaultColor)
	}
	return c[:n]
}
