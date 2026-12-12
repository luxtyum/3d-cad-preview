// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build windows

package main

// Okno predogleda v sistemu Windows. Tu so samo klici sistema; vsa logika je v view.go.

import (
	"io"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	pRegisterClass  = user32.NewProc("RegisterClassExW")
	pCreateWindow   = user32.NewProc("CreateWindowExW")
	pDefWindowProc  = user32.NewProc("DefWindowProcW")
	pGetMessage     = user32.NewProc("GetMessageW")
	pTranslate      = user32.NewProc("TranslateMessage")
	pDispatch       = user32.NewProc("DispatchMessageW")
	pPostQuit       = user32.NewProc("PostQuitMessage")
	pPostMessage    = user32.NewProc("PostMessageW")
	pGetClientRect  = user32.NewProc("GetClientRect")
	pInvalidate     = user32.NewProc("InvalidateRect")
	pBeginPaint     = user32.NewProc("BeginPaint")
	pEndPaint       = user32.NewProc("EndPaint")
	pSetCapture     = user32.NewProc("SetCapture")
	pReleaseCapture = user32.NewProc("ReleaseCapture")
	pSetFocus       = user32.NewProc("SetFocus")
	pSetTimer       = user32.NewProc("SetTimer")
	pKillTimer      = user32.NewProc("KillTimer")
	pIsWindow       = user32.NewProc("IsWindow")
	pWindowPid      = user32.NewProc("GetWindowThreadProcessId")
	pDestroyWindow  = user32.NewProc("DestroyWindow")
	pLoadCursor     = user32.NewProc("LoadCursorW")
	pShowWindow     = user32.NewProc("ShowWindow")
	pUpdateWindow   = user32.NewProc("UpdateWindow")
	pScreenToClient = user32.NewProc("ScreenToClient")
	pGetWinDpiCtx   = user32.NewProc("GetWindowDpiAwarenessContext")
	pSetThrDpiCtx   = user32.NewProc("SetThreadDpiAwarenessContext")
	pGetDpi         = user32.NewProc("GetDpiForWindow")
	pSetDIBits      = gdi32.NewProc("SetDIBitsToDevice")
	pGetModule      = kernel32.NewProc("GetModuleHandleW")
	pRegCreateKey   = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValue    = advapi32.NewProc("RegSetValueExW")
)

type rectT struct{ l, t, r, b int32 }
type pointT struct{ x, y int32 }
type msgT struct {
	hwnd    uintptr
	message uint32
	wp, lp  uintptr
	time    uint32
	pt      pointT
	private uint32
}
type wndClass struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	iconSm                             uintptr
}
type paintStruct struct {
	hdc            uintptr
	erase          int32
	rc             rectT
	restore, incUp int32
	reserved       [32]byte
}
type bmiHeader struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	comp, sizeImg uint32
	xppm, yppm    int32
	used, imp     uint32
}

const settingsKey = `Software\AppDataLow\3D CAD Preview`

// Nastavitve namestitve (jezik, največja velikost) v HKCU\Software\3D CAD Preview.
const installKey = `Software\3D CAD Preview`

func regString(key, name string) string {
	k, _ := syscall.UTF16PtrFromString(key)
	n, _ := syscall.UTF16PtrFromString(name)
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_READ, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	buf := make([]uint16, 64)
	var t uint32
	l := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(h, n, nil, &t, (*byte)(unsafe.Pointer(&buf[0])), &l) != nil || t != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func init() {
	if j := regString(installKey, "Jezik"); j != "" && os.Getenv("CADP_JEZIK") == "" {
		setJezik(j)
	}
	if e := regString(installKey, "Enota"); e != "" && os.Getenv("CADP_ENOTA") == "" {
		palci = e == "in"
	}
}

func regDword(key, name string) (uint32, bool) {
	k, _ := syscall.UTF16PtrFromString(key)
	n, _ := syscall.UTF16PtrFromString(name)
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_READ, &h) != nil {
		return 0, false
	}
	defer syscall.RegCloseKey(h)
	var v, t uint32
	l := uint32(4)
	if syscall.RegQueryValueEx(h, n, nil, &t, (*byte)(unsafe.Pointer(&v)), &l) != nil || l != 4 {
		return 0, false
	}
	return v, true
}

func saveSettings(v *View) {
	k, _ := syscall.UTF16PtrFromString(settingsKey)
	var h syscall.Handle
	r, _, _ := pRegCreateKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(k)), 0, 0, 0, 0x2 /* KEY_SET_VALUE */, 0, uintptr(unsafe.Pointer(&h)), 0)
	if r != 0 {
		return
	}
	defer syscall.RegCloseKey(h)
	put := func(name string, d uint32) {
		n, _ := syscall.UTF16PtrFromString(name)
		pRegSetValue.Call(uintptr(h), uintptr(unsafe.Pointer(n)), 0, 4 /* REG_DWORD */, uintptr(unsafe.Pointer(&d)), 4)
	}
	bit := map[bool]uint32{true: 1}
	put("Temno", bit[v.Dark])
	put("Robovi", bit[v.Edges])
	put("Surovec", bit[v.Stock])
	put("Najmanjsi", bit[v.Fit])
	put("Dodatek", uint32(v.Allow))
	put("Palci", bit[palci])
	put("Odprte", bit[v.Gaps])
	put("Zapolni", bit[v.Polni])
}

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// Varuh konča proces predogleda, ko okna gostitelja ni več ali se konča njegov proces
// (prevhost.exe). Teče zunaj niti okna, zato deluje tudi, ko okno drugega procesa izgine,
// ne da bi naše okno dobilo WM_DESTROY: v preizkusu v Windows so procesi predogleda ostali
// živi še ure po tem, ko je bil Raziskovalec ponovno zagnan.
func varuh(parent uintptr) {
	var pid uint32
	pWindowPid.Call(parent, uintptr(unsafe.Pointer(&pid)))
	if pid != 0 && pid != uint32(os.Getpid()) {
		if h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, pid); err == nil {
			go func() {
				syscall.WaitForSingleObject(h, syscall.INFINITE)
				os.Exit(0)
			}()
		}
	}
	go func() {
		for range time.Tick(time.Second) {
			if r, _, _ := pIsWindow.Call(parent); r == 0 {
				os.Exit(0)
			}
		}
	}()
}

func runView(parent uintptr) int {
	runtime.LockOSThread()
	debug.SetGCPercent(50)
	if r, _, _ := pIsWindow.Call(parent); r == 0 {
		return 0
	}
	varuh(parent)
	// Enaka obravnava ločljivosti zaslona kot okno, v katerem smo.
	if pGetWinDpiCtx.Find() == nil && pSetThrDpiCtx.Find() == nil {
		c, _, _ := pGetWinDpiCtx.Call(parent)
		if c != 0 {
			pSetThrDpiCtx.Call(c)
		}
	}
	dark := true
	if l, ok := regDword(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme"); ok {
		dark = l == 0
	}
	if d, ok := regDword(settingsKey, "Temno"); ok {
		dark = d != 0
	}
	edges := true
	if e, ok := regDword(settingsKey, "Robovi"); ok {
		edges = e != 0
	}
	v := newView(dark, edges)
	v.Save = saveSettings
	if s, ok := regDword(settingsKey, "Surovec"); ok {
		v.Stock = s != 0
	}
	if f, ok := regDword(settingsKey, "Najmanjsi"); ok {
		v.Fit = f != 0
	}
	if g, ok := regDword(settingsKey, "Odprte"); ok {
		v.Gaps = g != 0
	}
	if z, ok := regDword(settingsKey, "Zapolni"); ok {
		v.Polni = z != 0
	}
	if a, ok := regDword(settingsKey, "Dodatek"); ok && a <= 100 {
		v.Allow = int(a)
	}
	if p, ok := regDword(settingsKey, "Palci"); ok && os.Getenv("CADP_ENOTA") == "" {
		palci = p != 0 // izbira v predogledu ima prednost pred namestitvijo
	}

	const (
		wmLoaded    = 0x8001
		timerTick   = 1
		timerRefine = 2
	)
	var mu sync.Mutex
	var loaded *Model
	var loadErr error
	fast, done := false, false

	redraw := func(h uintptr, quick bool) {
		if quick && v.is3D() {
			fast = true
			pSetTimer.Call(h, timerRefine, 130, 0)
		}
		pInvalidate.Call(h, 0, 0)
	}
	xy := func(lp uintptr) (int, int) { return int(int16(lp)), int(int16(lp >> 16)) }

	proc := syscall.NewCallback(func(h uintptr, msg uint32, wp, lp uintptr) uintptr {
		switch msg {
		case 0x0014: // WM_ERASEBKGND
			return 1
		case 0x0005: // WM_SIZE
			redraw(h, false)
			return 0
		case 0x000F: // WM_PAINT
			var ps paintStruct
			hdc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
			var rc rectT
			pGetClientRect.Call(h, uintptr(unsafe.Pointer(&rc)))
			v.W, v.H = int(rc.r), int(rc.b)
			if hdc != 0 && v.W > 0 && v.H > 0 {
				if pGetDpi.Find() == nil {
					if d, _, _ := pGetDpi.Call(h); d >= 72 && d <= 960 {
						v.DPI = float64(d) / 96
					}
				}
				im := v.Render(fast)
				bi := bmiHeader{size: 40, width: int32(im.W), height: -int32(im.H), planes: 1, bits: 32}
				pSetDIBits.Call(hdc, 0, 0, uintptr(im.W), uintptr(im.H), 0, 0, 0, uintptr(im.H),
					uintptr(unsafe.Pointer(&im.Pix[0])), uintptr(unsafe.Pointer(&bi)), 0)
			}
			pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
			return 0
		case wmLoaded:
			mu.Lock()
			v.SetModel(loaded, loadErr)
			loaded = nil
			done = true
			mu.Unlock()
			redraw(h, false)
			return 0
		case 0x0113: // WM_TIMER
			if wp == timerRefine {
				pKillTimer.Call(h, timerRefine)
				if v.drag != 1 {
					fast = false
					pInvalidate.Call(h, 0, 0)
				}
				return 0
			}
			if r, _, _ := pIsWindow.Call(parent); r == 0 {
				pDestroyWindow.Call(h)
			} else if !done {
				pInvalidate.Call(h, 0, 0)
			}
			return 0
		case 0x0021: // WM_MOUSEACTIVATE
			return 1
		case 0x0201, 0x0204, 0x0207: // pritisk levega, desnega, srednjega gumba
			pSetFocus.Call(h)
			pSetCapture.Call(h)
			x, y := xy(lp)
			v.Ctrl = wp&0x000C != 0 // MK_CONTROL ali MK_SHIFT
			if v.Down(map[uint32]int{0x0201: 1, 0x0204: 2, 0x0207: 3}[msg], x, y) {
				redraw(h, false)
			}
			return 0
		case 0x0202, 0x0205, 0x0208:
			was := v.Up()
			pReleaseCapture.Call()
			if was {
				redraw(h, fast)
			}
			return 0
		case 0x0203: // dvoklik
			x, y := xy(lp)
			if v.Double(x, y) {
				redraw(h, false)
			}
			return 0
		case 0x0200: // WM_MOUSEMOVE
			x, y := xy(lp)
			if v.Move(x, y) {
				redraw(h, v.drag != 0)
			}
			return 0
		case 0x020A: // WM_MOUSEWHEEL
			p := pointT{int32(int16(lp)), int32(int16(lp >> 16))}
			pScreenToClient.Call(h, uintptr(unsafe.Pointer(&p)))
			if v.Wheel(float64(int16(wp>>16))/120, int(p.x), int(p.y)) {
				redraw(h, true)
			}
			return 0
		case 0x0215: // WM_CAPTURECHANGED
			v.Up()
			return 0
		case 0x007B: // WM_CONTEXTMENU
			return 0
		case 0x0100: // WM_KEYDOWN
			if v.Key(int(wp)) {
				redraw(h, true)
				return 0
			}
		case 0x0002: // WM_DESTROY
			pPostQuit.Call(0)
			return 0
		}
		r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
		return r
	})

	inst, _, _ := pGetModule.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	// Ime razreda pozna vtičnik in po njem najde okno, ko spreminja velikost.
	name, _ := syscall.UTF16PtrFromString("A3DModelView")
	title, _ := syscall.UTF16PtrFromString("3D CAD Preview")
	wc := wndClass{style: 0x0008 /* CS_DBLCLKS */, proc: proc, instance: inst, cursor: cur, name: name}
	wc.size = uint32(unsafe.Sizeof(wc))
	pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
	var rc rectT
	pGetClientRect.Call(parent, uintptr(unsafe.Pointer(&rc)))
	h, _, _ := pCreateWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)),
		0x40000000|0x04000000|0x00010000, // WS_CHILD | WS_CLIPSIBLINGS | WS_TABSTOP
		0, 0, uintptr(max(rc.r, 1)), uintptr(max(rc.b, 1)), parent, 0, inst, 0)
	if h == 0 {
		return 9
	}
	go func() {
		d, err := io.ReadAll(os.Stdin)
		var m *Model
		if err == nil {
			m, err = load(d)
			if m != nil {
				m.Prepare()
			}
		}
		mu.Lock()
		loaded, loadErr = m, err
		mu.Unlock()
		pPostMessage.Call(h, wmLoaded, 0, 0)
	}()
	pShowWindow.Call(h, 8) // SW_SHOWNA
	pUpdateWindow.Call(h)
	pSetTimer.Call(h, timerTick, 500, 0)
	// Vtičnik čaka na to sporočilo, preden skrije svoj napis o nalaganju.
	os.Stdout.WriteString("ready\n")
	os.Stdout.Close()
	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return 0
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
