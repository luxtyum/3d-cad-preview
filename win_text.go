// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build windows

package main

// Besedila v pisavah, ki jih vgrajena DejaVu nima (kitajščina, japonščina, korejščina,
// hindijščina, tajščina), nariše Windows sam (GDI): tako dobijo pravilno sestavljanje
// znakov in sistemsko pisavo. Pokritost znaka se prenese v našo sliko kot prosojnost.

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pCreateFont         = gdi32.NewProc("CreateFontW")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pTextOut            = gdi32.NewProc("TextOutW")
	pGetTextExtent      = gdi32.NewProc("GetTextExtentPoint32W")
	pGetTextMetrics     = gdi32.NewProc("GetTextMetricsW")
	pGdiFlush           = gdi32.NewProc("GdiFlush")
)

type gdiText struct {
	mu    sync.Mutex
	dc    uintptr
	fonts map[int]uintptr
}

var gt gdiText

// Pisava po jeziku: vsaka pozna svojo pisavo; ostale dobijo Segoe UI.
func sysFontName() string {
	switch jezik {
	case "zh":
		return "Microsoft YaHei UI"
	case "ja":
		return "Yu Gothic UI"
	case "ko":
		return "Malgun Gothic"
	case "hi":
		return "Nirmala UI"
	case "th":
		return "Leelawadee UI"
	}
	return "Segoe UI"
}

// Pisava za višino velikih črk h (v slikovnih točkah).
func (g *gdiText) font(h float64) uintptr {
	if g.dc == 0 {
		g.dc, _, _ = pCreateCompatibleDC.Call(0)
		g.fonts = map[int]uintptr{}
	}
	px := int(h/0.7 + 0.5) // velike črke so približno 70 % višine pisave
	if px < 6 {
		px = 6
	}
	if f, ok := g.fonts[px]; ok {
		return f
	}
	name, _ := syscall.UTF16PtrFromString(sysFontName())
	const antialiased = 4
	f, _, _ := pCreateFont.Call(uintptr(-px), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, antialiased, 0, uintptr(unsafe.Pointer(name)))
	if f != 0 {
		g.fonts[px] = f
	}
	return f
}

type sizeT struct{ cx, cy int32 }

func init() {
	sysWidth = func(s string) (float64, bool) {
		gt.mu.Lock()
		defer gt.mu.Unlock()
		const h = 40.0
		f := gt.font(h)
		if f == 0 || gt.dc == 0 {
			return 0, false
		}
		pSelectObject.Call(gt.dc, f)
		u := syscall.StringToUTF16(s)
		var sz sizeT
		if r, _, _ := pGetTextExtent.Call(gt.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz))); r == 0 {
			return 0, false
		}
		return float64(sz.cx) / h, true
	}
	sysText = func(m *Img, s string, x, y, h float64, c uint32) (float64, bool) {
		gt.mu.Lock()
		defer gt.mu.Unlock()
		f := gt.font(h)
		if f == 0 || gt.dc == 0 {
			return 0, false
		}
		pSelectObject.Call(gt.dc, f)
		u := syscall.StringToUTF16(s)
		var sz sizeT
		if r, _, _ := pGetTextExtent.Call(gt.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz))); r == 0 || sz.cx <= 0 {
			return 0, false
		}
		var tm [64]byte // TEXTMETRICW; tmAscent je na odmiku 4
		pGetTextMetrics.Call(gt.dc, uintptr(unsafe.Pointer(&tm[0])))
		asc := int(*(*int32)(unsafe.Pointer(&tm[4])))
		w, hh := int(sz.cx)+4, int(sz.cy)+2
		bi := bmiHeader{size: 40, width: int32(w), height: -int32(hh), planes: 1, bits: 32}
		var bits *uint32
		bm, _, _ := pCreateDIBSection.Call(gt.dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		if bm == 0 || bits == nil {
			return 0, false
		}
		defer pDeleteObject.Call(bm)
		old, _, _ := pSelectObject.Call(gt.dc, bm)
		pix := unsafe.Slice(bits, w*hh)
		for i := range pix {
			pix[i] = 0
		}
		pSetBkMode.Call(gt.dc, 1) // prozorno na črni podlagi
		pSetTextColor.Call(gt.dc, 0xFFFFFF)
		pTextOut.Call(gt.dc, 2, 1, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
		pGdiFlush.Call()
		x0, y0 := int(x+0.5)-2, int(y+0.5)-asc-1
		for j := 0; j < hh; j++ {
			ty := y0 + j
			if ty < 0 || ty >= m.H {
				continue
			}
			for i := 0; i < w; i++ {
				tx := x0 + i
				if tx < 0 || tx >= m.W {
					continue
				}
				p := pix[j*w+i]
				a := float32((p>>16&255)+(p>>8&255)+(p&255)) / (3 * 255)
				if a > 0 {
					blend(&m.Pix[ty*m.W+tx], c, a)
				}
			}
		}
		pSelectObject.Call(gt.dc, old)
		return x + float64(sz.cx), true
	}
}
