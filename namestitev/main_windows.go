// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build windows

// Namestitev programa 3D CAD Preview za trenutnega uporabnika (brez skrbniških pravic).
//
//	namestitev.exe            čarovnik: jezik, vrste datotek, največja velikost, namestitev
//	odstrani.exe /odstrani    odstranitev (to je kopija namestitve v mapi programa)
//
// Vse nastavitve so v HKCU; vtičnik je prijavljen v HKCU\Software\Classes, zato
// Windows ne vpraša za skrbnika. Prejšnje vrednosti se shranijo in ob odstranitvi vrnejo.
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed vgrajeno/paket.zip
var paket []byte

const (
	ime       = "3D CAD Preview"
	clsPred   = "{99514F9C-9FBA-4845-B268-97B38369371F}"
	clsSlik   = "{07D9E7DA-DDCE-4F4C-BCEE-0E92C54B28F5}"
	iidPred   = "{8895B1C6-B41F-4C1C-A562-0D564250836F}"
	iidSlik   = "{E357FCCD-A995-4576-B01F-234630154E96}"
	appIDHost = "{6D2B5079-2F0B-48DD-AB7F-97CEC514D30B}" // prevhost.exe
	kljucNast = `Software\3D CAD Preview`
	kljucOdst = `Software\Microsoft\Windows\CurrentVersion\Uninstall\3DCADPreview`
	kljucPrev = `Software\Microsoft\Windows\CurrentVersion\PreviewHandlers`
	najvecMB  = 500
	// Prejšnje ime programa (do 1.5.1): stara namestitev se ob nadgradnji odstrani.
	staroIme    = "CAD predogled"
	stariNast   = `Software\CAD predogled`
	stareIzbire = `Software\AppDataLow\CAD predogled`
	stariOdst   = `Software\Microsoft\Windows\CurrentVersion\Uninstall\CADPredogled`
	privzetiMB  = 20
)

// Vrste datotek v vrstnem redu na zaslonu; SolidWorks sličice riše sam, zato zanj le podokno.
var koncnice = []string{".step", ".stp", ".igs", ".iges", ".sat", ".sab", ".x_t", ".x_b", ".stl", ".3mf", ".amf", ".obj",
	".dxf", ".dwg", ".sldprt", ".catpart", ".prt"}
var brezSlicic = map[string]bool{".sldprt": true}

// Vrste, ki jih prejšnja različica ni poznala: pri nadgradnji so izbrane.
var noveKoncnice = map[string]bool{".obj": true}

func mapaPrograma() string {
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, "AppData", "Local")
	}
	return filepath.Join(d, "Programs", ime)
}

// ---------------------------------------------------------------- prevodi

var (
	jezik   = "en"
	prevodi map[string]string
	angl    map[string]string
	prevZip *zip.Reader
)

// Vrstica N v prevodi/<koda>.txt je prevod vrstice N v prevodi/kljuci.txt.
func prevod(koda string) map[string]string {
	m := map[string]string{}
	beri := func(n string) []string {
		if prevZip == nil {
			return nil
		}
		f, err := prevZip.Open(n)
		if err != nil {
			return nil
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		l := strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")
		return l
	}
	kl, pr := beri("prevodi/kljuci.txt"), beri("prevodi/"+koda+".txt")
	for i, s := range kl {
		if i < len(pr) && pr[i] != "" {
			v := pr[i]
			if strings.HasSuffix(s, " ") && !strings.HasSuffix(v, " ") {
				v += " "
			}
			m[s] = v
		}
	}
	return m
}

func nastaviJezik(k string) {
	jezik = k
	prevodi, angl = nil, nil
	if k != "sl" {
		prevodi, angl = prevod(k), prevod("en")
	}
}

func T(s string, a ...string) string {
	if jezik != "sl" {
		if t, ok := prevodi[s]; ok {
			s = t
		} else if t, ok := angl[s]; ok {
			s = t
		}
	}
	for i, v := range a {
		s = strings.ReplaceAll(s, "{"+strconv.Itoa(i+1)+"}", v)
	}
	return s
}

var jeziki = [][3]string{
	{"bg", "Български", "Bulgarian"}, {"cs", "Čeština", "Czech"}, {"da", "Dansk", "Danish"}, {"de", "Deutsch", "German"},
	{"el", "Ελληνικά", "Greek"}, {"en", "English", ""}, {"es", "Español", "Spanish"}, {"et", "Eesti", "Estonian"},
	{"fi", "Suomi", "Finnish"}, {"fr", "Français", "French"}, {"ga", "Gaeilge", "Irish"}, {"hr", "Hrvatski", "Croatian"},
	{"hu", "Magyar", "Hungarian"}, {"it", "Italiano", "Italian"}, {"lt", "Lietuvių", "Lithuanian"}, {"lv", "Latviešu", "Latvian"},
	{"mt", "Malti", "Maltese"}, {"nl", "Nederlands", "Dutch"}, {"pl", "Polski", "Polish"}, {"pt", "Português", "Portuguese"},
	{"ro", "Română", "Romanian"}, {"sk", "Slovenčina", "Slovak"}, {"sl", "Slovenščina", "Slovenian"}, {"sv", "Svenska", "Swedish"},
	{"tr", "Türkçe", "Turkish"}, {"ru", "Русский", "Russian"}, {"uk", "Українська", "Ukrainian"},
	{"zh", "中文（简体）", "Chinese"}, {"ja", "日本語", "Japanese"}, {"ko", "한국어", "Korean"}, {"vi", "Tiếng Việt", "Vietnamese"},
	{"id", "Bahasa Indonesia", "Indonesian"}, {"hi", "हिन्दी", "Hindi"}, {"th", "ไทย", "Thai"},
}

// Jezik sistema iz LANGID (spodnjih 10 bitov je glavni jezik).
var langIDs = map[uint16]string{0x02: "bg", 0x05: "cs", 0x06: "da", 0x07: "de", 0x08: "el", 0x09: "en", 0x0a: "es",
	0x25: "et", 0x0b: "fi", 0x0c: "fr", 0x3c: "ga", 0x1a: "hr", 0x0e: "hu", 0x10: "it", 0x27: "lt", 0x26: "lv",
	0x3a: "mt", 0x13: "nl", 0x15: "pl", 0x16: "pt", 0x18: "ro", 0x1b: "sk", 0x24: "sl", 0x1d: "sv", 0x1f: "tr",
	0x19: "ru", 0x22: "uk", 0x04: "zh", 0x11: "ja", 0x12: "ko", 0x2a: "vi", 0x21: "id", 0x39: "hi", 0x1e: "th"}

// ---------------------------------------------------------------- Win32

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	pRegisterClass   = user32.NewProc("RegisterClassExW")
	pCreateWindow    = user32.NewProc("CreateWindowExW")
	pDefWindowProc   = user32.NewProc("DefWindowProcW")
	pGetMessage      = user32.NewProc("GetMessageW")
	pIsDialogMessage = user32.NewProc("IsDialogMessageW")
	pTranslate       = user32.NewProc("TranslateMessage")
	pDispatch        = user32.NewProc("DispatchMessageW")
	pPostQuit        = user32.NewProc("PostQuitMessage")
	pPostMessage     = user32.NewProc("PostMessageW")
	pSendMessage     = user32.NewProc("SendMessageW")
	pShowWindow      = user32.NewProc("ShowWindow")
	pEnableWindow    = user32.NewProc("EnableWindow")
	pSetWindowText   = user32.NewProc("SetWindowTextW")
	pDestroyWindow   = user32.NewProc("DestroyWindow")
	pMessageBox      = user32.NewProc("MessageBoxW")
	pLoadCursor      = user32.NewProc("LoadCursorW")
	pLoadIcon        = user32.NewProc("LoadIconW")
	pGetSysMetrics   = user32.NewProc("GetSystemMetrics")
	pGetDpiForSystem = user32.NewProc("GetDpiForSystem")
	pSetDpiAware     = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetSysColor     = user32.NewProc("GetSysColorBrush")
	pCreateFont      = gdi32.NewProc("CreateFontW")
	pGetModule       = kernel32.NewProc("GetModuleHandleW")
	pUILang          = kernel32.NewProc("GetUserDefaultUILanguage")
	pInitCommon      = comctl32.NewProc("InitCommonControlsEx")
	pChangeNotify    = shell32.NewProc("SHChangeNotify")
	pRegCreateKey    = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValue     = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValue  = advapi32.NewProc("RegDeleteValueW")
	pRegDeleteTree   = advapi32.NewProc("RegDeleteTreeW")
	pRegDeleteKey    = advapi32.NewProc("RegDeleteKeyW")
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func up(s string) uintptr  { return uintptr(unsafe.Pointer(u16(s))) }

// ---------------------------------------------------------------- register (HKCU)

const hkcu = syscall.HKEY_CURRENT_USER

type regVal struct {
	Key, Name string
	Had       bool
	Type      uint32
	Data      []byte
}

func regRead(key, name string) (uint32, []byte, bool) {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(hkcu, u16(key), 0, syscall.KEY_READ, &h) != nil {
		return 0, nil, false
	}
	defer syscall.RegCloseKey(h)
	var t, n uint32
	var np *uint16
	if name != "" {
		np = u16(name)
	}
	if syscall.RegQueryValueEx(h, np, nil, &t, nil, &n) != nil {
		return 0, nil, false
	}
	b := make([]byte, n+2)
	if syscall.RegQueryValueEx(h, np, nil, &t, &b[0], &n) != nil {
		return 0, nil, false
	}
	return t, b[:n], true
}

func regString(key, name string) string {
	t, b, ok := regRead(key, name)
	if !ok || (t != syscall.REG_SZ && t != syscall.REG_EXPAND_SZ) || len(b) < 2 {
		return ""
	}
	u := unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), len(b)/2)
	return syscall.UTF16ToString(u)
}

func regDword(key, name string) (uint32, bool) {
	t, b, ok := regRead(key, name)
	if !ok || t != syscall.REG_DWORD || len(b) < 4 {
		return 0, false
	}
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24, true
}

func regWrite(key, name string, t uint32, data []byte) error {
	var h syscall.Handle
	var disp uint32
	if r, _, _ := pRegCreateKey.Call(uintptr(hkcu), up(key), 0, 0, 0, 0xF003F|0x0100, 0, uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&disp))); r != 0 {
		return fmt.Errorf("registry %s: %d", key, r)
	}
	defer syscall.RegCloseKey(h)
	var np uintptr
	if name != "" {
		np = up(name)
	}
	var dp uintptr
	if len(data) > 0 {
		dp = uintptr(unsafe.Pointer(&data[0]))
	}
	if r, _, _ := pRegSetValue.Call(uintptr(h), np, 0, uintptr(t), dp, uintptr(len(data))); r != 0 {
		return fmt.Errorf("registry %s\\%s: %d", key, name, r)
	}
	return nil
}

func sz(s string) []byte {
	u := syscall.StringToUTF16(s)
	return unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2)
}
func dw(v uint32) []byte { return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)} }

func regDeleteValue(key, name string) {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(hkcu, u16(key), 0, 0xF003F|0x0100, &h) != nil {
		return
	}
	defer syscall.RegCloseKey(h)
	var np uintptr
	if name != "" {
		np = up(name)
	}
	pRegDeleteValue.Call(uintptr(h), np)
}

func regDeleteTree(key string) { pRegDeleteTree.Call(uintptr(hkcu), up(key)) }

// Pobriše ključ pod Software\Classes in nato njegove nadrejene, dokler so prazni (brez
// vrednosti in podključev). Tako po odstranitvi ne ostanejo prazni ključi, kot je
// .obj\ShellEx\{…}; ključ z vsebino (npr. ProgID končnice) ostane.
func regPocistiPrazne(key string) {
	const koren = `Software\Classes\`
	for strings.HasPrefix(key, koren) && len(key) > len(koren) {
		var h syscall.Handle
		if syscall.RegOpenKeyEx(hkcu, u16(key), 0, syscall.KEY_READ, &h) != nil {
			return
		}
		var podkljuci, vrednosti uint32
		err := syscall.RegQueryInfoKey(h, nil, nil, nil, &podkljuci, nil, nil, &vrednosti, nil, nil, nil, nil)
		syscall.RegCloseKey(h)
		if err != nil || podkljuci != 0 || vrednosti != 0 {
			return
		}
		if r, _, _ := pRegDeleteKey.Call(uintptr(hkcu), up(key)); r != 0 {
			return
		}
		key = key[:strings.LastIndex(key, `\`)]
	}
}

// Ali obstaja ključ v HKEY_CLASSES_ROOT (združeno HKLM + HKCU).
func hkcrDefault(key string) string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CLASSES_ROOT, u16(key), 0, syscall.KEY_READ, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var t, n uint32
	if syscall.RegQueryValueEx(h, nil, nil, &t, nil, &n) != nil || n < 2 {
		return ""
	}
	b := make([]uint16, n/2+1)
	if syscall.RegQueryValueEx(h, nil, nil, &t, (*byte)(unsafe.Pointer(&b[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(b)
}

// ---------------------------------------------------------------- namestitev

type zapisnik struct {
	Prej  []regVal // vrednosti, ki smo jih prepisali (za vrnitev)
	Kljuc []string // ključi, ki smo jih ustvarili v celoti
}

func (z *zapisnik) nastavi(key, name string, t uint32, data []byte) error {
	ot, ob, had := regRead(key, name)
	// Naš CLSID ni prejšnja vrednost (ostanek namestitve brez zapisnika): ob odstranitvi
	// se vrednost pobriše, ne vrne.
	if had && nasCLSID(ob) {
		had, ot, ob = false, 0, nil
	}
	z.Prej = append(z.Prej, regVal{key, name, had, ot, ob})
	return regWrite(key, name, t, data)
}

// Ali vrednost (REG_SZ v UTF-16) kaže na naš predogled ali sličice.
func nasCLSID(b []byte) bool {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
	}
	v := strings.ToUpper(strings.TrimRight(syscall.UTF16ToString(u), "\x00"))
	return v == clsPred || v == clsSlik
}

// Pobriše vrednost, če je naša (tudi ko zapisnika ni, npr. po ročno pobrisani mapi).
func pobrisiNaso(key string) {
	if _, b, ok := regRead(key, ""); ok && nasCLSID(b) {
		regDeleteValue(key, "")
	}
	regPocistiPrazne(key)
}

func shraniZapisnik(dir string, z *zapisnik) error {
	b, err := json.MarshalIndent(z, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "prejsnje-nastavitve.json"), b, 0o644)
}

func beriZapisnik(dir string) *zapisnik {
	z := &zapisnik{}
	b, err := os.ReadFile(filepath.Join(dir, "prejsnje-nastavitve.json"))
	if err == nil {
		json.Unmarshal(b, z)
	}
	return z
}

// Vrne prejšnje vrednosti (od zadnje proti prvi) in pobriše naše ključe.
func vrni(z *zapisnik) {
	for i := len(z.Prej) - 1; i >= 0; i-- {
		v := z.Prej[i]
		if v.Had {
			regWrite(v.Key, v.Name, v.Type, v.Data)
		} else {
			regDeleteValue(v.Key, v.Name)
			regPocistiPrazne(v.Key)
		}
	}
	for _, k := range z.Kljuc {
		regDeleteTree(k)
	}
}

// Datoteke iz paketa v mapo; zasedene (naložen vtičnik) se najprej preimenujejo.
func razpakiraj(dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(paket), int64(len(paket)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	pocistiStare(dir)
	// Mapa licence se zamenja v celoti, da ne ostanejo licence komponent, ki jih ni več.
	os.RemoveAll(filepath.Join(dir, "licence"))
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/") || strings.HasPrefix(f.Name, "prevodi/") || strings.HasPrefix(f.Name, "test/") {
			continue
		}
		cilj := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(cilj, dir) {
			continue
		}
		os.MkdirAll(filepath.Dir(cilj), 0o755)
		if _, err := os.Stat(cilj); err == nil {
			if os.Remove(cilj) != nil {
				os.Rename(cilj, cilj+"."+strconv.FormatInt(time.Now().UnixNano(), 36)+".old")
			}
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(cilj)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, r)
		r.Close()
		if e := w.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Nastavitve prejšnje namestitve: novo ime ali, pri nadgradnji, staro ime programa.
func prejNast() string {
	if regString(kljucNast, "Jezik") != "" {
		return kljucNast
	}
	return stariNast
}

// Nadgradnja s programa pod starim imenom (CAD predogled): izbire v podoknu se prenesejo,
// staro namestitev odstrani njen lastni odstranjevalnik, ki vrne prejšnje vrednosti
// registra (npr. sličice drugih programov). Ostanke starih ključev pobrišemo tudi brez njega.
func odstraniStaro() {
	if _, _, ok := regRead(kljucIzbire, "Temno"); !ok {
		for _, n := range []string{"Temno", "Robovi", "Surovec", "Najmanjsi", "Odprte", "Zapolni", "Dodatek", "Palci"} {
			if t, b, ok := regRead(stareIzbire, n); ok {
				regWrite(kljucIzbire, n, t, b)
			}
		}
	}
	o := filepath.Join(filepath.Dir(mapaPrograma()), staroIme, "odstrani.exe")
	if _, err := os.Stat(o); err == nil {
		skrij(exec.Command(o, "/odstrani", "/tiho")).Run()
	}
	regDeleteTree(stariNast)
	regDeleteTree(stareIzbire)
	regDeleteTree(stariOdst)
	regDeleteValue(kljucRunOnce, "CADPredogledOdstrani")
}

func pocistiStare(dir string) {
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && strings.HasSuffix(p, ".old") {
			os.Remove(p)
		}
		return nil
	})
}

// Hitro izvorno jedro za STEP iz že nameščenega A3D STEP Preview ali programa 3D CAD Preview 1.x.
func kopirajJedro(dir string) {
	var poti []string
	if p := regStringLM(`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\A3DStepPreview`, "InstallLocation"); p != "" {
		poti = append(poti, filepath.Join(p, "step-mesh.exe"))
	}
	pf := os.Getenv("ProgramFiles")
	poti = append(poti, filepath.Join(pf, "A3D", "STEP Preview", "step-mesh.exe"), filepath.Join(pf, ime, "jedro-step.exe"),
		filepath.Join(pf, staroIme, "jedro-step.exe"), filepath.Join(filepath.Dir(mapaPrograma()), staroIme, "jedro-step.exe"))
	for _, p := range poti {
		if b, err := os.ReadFile(p); err == nil && len(b) > 100000 && bytes.HasPrefix(b, []byte("MZ")) {
			c := filepath.Join(dir, "jedro-step.exe")
			if os.Remove(c) != nil {
				os.Rename(c, c+".old")
			}
			os.WriteFile(c, b, 0o755)
			return
		}
	}
}

func regStringLM(key, name string) string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, u16(key), 0, syscall.KEY_READ|0x0100, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var t, n uint32
	if syscall.RegQueryValueEx(h, u16(name), nil, &t, nil, &n) != nil || n < 2 {
		return ""
	}
	b := make([]uint16, n/2+1)
	if syscall.RegQueryValueEx(h, u16(name), nil, &t, (*byte)(unsafe.Pointer(&b[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(b)
}

func skrij(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// Pripravi predpomnilnik jeder in izmeri hitrost na vzorcu STEP: vrne MB, ki se odprejo v ~10 s.
func izmeri(dir string) int {
	exe := filepath.Join(dir, "3dcadpreview.exe")
	skrij(exec.Command(exe, "--pripravi")).Run()
	zr, err := zip.NewReader(bytes.NewReader(paket), int64(len(paket)))
	if err != nil {
		return privzetiMB
	}
	f, err := zr.Open("test/hitrost.stp")
	if err != nil {
		return privzetiMB
	}
	vzorec, _ := io.ReadAll(f)
	f.Close()
	best := 0.0
	for i := 0; i < 2; i++ { // prvi zagon segreje predpomnilnik diska
		c := skrij(exec.Command(exe, "-", "-", "64"))
		c.Stdin = bytes.NewReader(vzorec)
		t := time.Now()
		if c.Run() != nil {
			return privzetiMB
		}
		if s := time.Since(t).Seconds(); best == 0 || s < best {
			best = s
		}
	}
	if best <= 0 {
		return privzetiMB
	}
	mb := 10 * float64(len(vzorec)) / best / (1 << 20)
	switch {
	case mb < 2:
		return 2
	case mb > 150:
		return 150
	case mb > 20:
		return int(mb/5) * 5
	}
	return int(mb)
}

func namesti(dir string, izbrane []string, mb int) error {
	// Nedokončana prejšnja odstranitev ne sme ob prijavi pobrisati nove namestitve.
	regDeleteValue(kljucRunOnce, imeRunOnce)
	if err := razpakiraj(dir); err != nil {
		return err
	}
	// Jedro STEP lahko pride tudi iz stare mape, zato pred odstranitvijo stare namestitve.
	kopirajJedro(dir)
	odstraniStaro()
	self, _ := os.Executable()
	if b, err := os.ReadFile(self); err == nil {
		c := filepath.Join(dir, "odstrani.exe")
		if !strings.EqualFold(self, c) {
			if os.Remove(c) != nil {
				os.Rename(c, c+".old")
			}
			os.WriteFile(c, b, 0o755)
		}
	}
	// Ponovna namestitev: najprej vrnemo staro stanje, da se prejšnje vrednosti ne izgubijo.
	stari := beriZapisnik(dir)
	vrni(stari)
	z := &zapisnik{}
	dll := filepath.Join(dir, "3dcadpreview.dll")
	cls := func(c, opis string) error {
		k := `Software\Classes\CLSID\` + c
		z.Kljuc = append(z.Kljuc, k)
		if err := regWrite(k, "", syscall.REG_SZ, sz(opis)); err != nil {
			return err
		}
		if c == clsPred {
			regWrite(k, "AppID", syscall.REG_SZ, sz(appIDHost))
			regWrite(k, "DisplayName", syscall.REG_SZ, sz(ime))
		}
		regWrite(k+`\InprocServer32`, "", syscall.REG_SZ, sz(dll))
		return regWrite(k+`\InprocServer32`, "ThreadingModel", syscall.REG_SZ, sz("Apartment"))
	}
	if err := cls(clsPred, ime+" – predogled"); err != nil {
		return err
	}
	if err := cls(clsSlik, ime+" – sličice"); err != nil {
		return err
	}
	z.nastavi(kljucPrev, clsPred, syscall.REG_SZ, sz(ime))
	for _, e := range izbrane {
		var prog []string
		if p := hkcrDefault(e); p != "" {
			prog = append(prog, p)
		}
		if p := regString(`Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\`+e+`\UserChoice`, "ProgId"); p != "" {
			prog = append(prog, p)
		}
		for _, par := range [][2]string{{iidPred, clsPred}, {iidSlik, clsSlik}} {
			if par[0] == iidSlik && brezSlicic[e] {
				continue
			}
			for _, k := range []string{`Software\Classes\` + e + `\ShellEx\` + par[0], `Software\Classes\SystemFileAssociations\` + e + `\ShellEx\` + par[0]} {
				if err := z.nastavi(k, "", syscall.REG_SZ, sz(par[1])); err != nil {
					return err
				}
			}
			// Program z lastnim predogledom (npr. SolidWorks) bi preglasil našega.
			for _, g := range prog {
				if hkcrDefault(g+`\ShellEx\`+par[0]) != "" {
					z.nastavi(`Software\Classes\`+g+`\ShellEx\`+par[0], "", syscall.REG_SZ, sz(par[1]))
				}
			}
		}
	}
	// Nastavitve za program in vtičnik.
	z.Kljuc = append(z.Kljuc, kljucNast)
	regWrite(kljucNast, "Jezik", syscall.REG_SZ, sz(jezik))
	regWrite(kljucNast, "MaxMB", syscall.REG_DWORD, dw(uint32(mb)))
	regWrite(kljucNast, "Enota", syscall.REG_SZ, sz(enota))
	regDeleteValue(kljucIzbire, "Palci") // nova namestitev določi enoto znova
	regWrite(kljucNast, "Koncnice", syscall.REG_SZ, sz(strings.Join(izbrane, " ")))
	regWrite(kljucNast, "BesediloPrevelika", syscall.REG_SZ, sz(T("Datoteka je večja od nastavljene meje (MB): ")))
	regWrite(kljucNast, "BesediloBranje", syscall.REG_SZ, sz(T("Datoteke ni mogoče prebrati.")))
	regWrite(kljucNast, "BesediloNiPrograma", syscall.REG_SZ, sz(T("3D CAD Preview: programa ni mogoče zagnati.")))
	regWrite(kljucNast, "BesediloNapaka", syscall.REG_SZ, sz(T("Predogled se je ustavil (koda ")))
	regWrite(kljucNast, "BesediloOdpri", syscall.REG_SZ, sz(T("Vseeno odpri")))
	// Vnos v Nastavitve > Aplikacije.
	z.Kljuc = append(z.Kljuc, kljucOdst)
	odst := `"` + filepath.Join(dir, "odstrani.exe") + `" /odstrani`
	for _, v := range [][2]string{{"DisplayName", ime}, {"DisplayVersion", verzija}, {"Publisher", "LUXTYUM (luxtyum.si)"},
		{"InstallLocation", dir}, {"UninstallString", odst}, {"QuietUninstallString", odst + " /tiho"},
		{"DisplayIcon", filepath.Join(dir, "odstrani.exe")}, {"URLInfoAbout", "https://luxtyum.si"}} {
		regWrite(kljucOdst, v[0], syscall.REG_SZ, sz(v[1]))
	}
	regWrite(kljucOdst, "NoModify", syscall.REG_DWORD, dw(1))
	regWrite(kljucOdst, "NoRepair", syscall.REG_DWORD, dw(1))
	regWrite(kljucOdst, "EstimatedSize", syscall.REG_DWORD, dw(uint32(velikostMape(dir)/1024)))
	if err := shraniZapisnik(dir, z); err != nil {
		return err
	}
	pChangeNotify.Call(0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED
	return nil
}

func velikostMape(dir string) int64 {
	var n int64
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() {
			n += i.Size()
		}
		return nil
	})
	return n
}

const (
	kljucIzbire  = `Software\AppDataLow\3D CAD Preview` // izbire v podoknu (Temno, Robovi …)
	kljucRunOnce = `Software\Microsoft\Windows\CurrentVersion\RunOnce`
	imeRunOnce   = "3DCADPreviewUninstall"
)

// Datoteke brišemo samo v mapi, kamor namestitev piše: odstrani.exe /odstrani, zagnan
// drugje (npr. namestitev iz mape Prenosi), ne sme pobrisati tuje mape.
func jeMapaPrograma(dir string) bool {
	return strings.EqualFold(filepath.Clean(dir), filepath.Clean(mapaPrograma()))
}

// Odstrani nastavitve in datoteke programa (razen sebe). Vrne false, če je kaj ostalo
// zasedeno; to pobriše pobrisiMapo ob naslednji prijavi.
func odstrani(dir string) bool {
	vrni(beriZapisnik(dir))
	// Prazni ključi starejših različic (tudi .sldasm/.slddrw iz 1.5), ki niso v zapisniku.
	for _, e := range append(append([]string{}, koncnice...), ".sldasm", ".slddrw") {
		for _, i := range []string{iidPred, iidSlik} {
			pobrisiNaso(`Software\Classes\` + e + `\ShellEx\` + i)
			pobrisiNaso(`Software\Classes\SystemFileAssociations\` + e + `\ShellEx\` + i)
			// Vrste drugih programov (ProgID), kamor namestitev zapiše naš predogled.
			for _, g := range []string{hkcrDefault(e), regString(`Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\`+e+`\UserChoice`, "ProgId")} {
				if g != "" {
					pobrisiNaso(`Software\Classes\` + g + `\ShellEx\` + i)
				}
			}
		}
	}
	regDeleteTree(`Software\Classes\CLSID\` + clsPred)
	regDeleteTree(`Software\Classes\CLSID\` + clsSlik)
	regDeleteValue(kljucPrev, clsPred)
	regDeleteTree(kljucOdst)
	regDeleteTree(kljucNast)
	regDeleteTree(kljucIzbire)
	pChangeNotify.Call(0x08000000, 0, 0, 0)
	// Vtičnik je naložen v prevhost.exe, 3dcadpreview.exe teče za vsak odprt predogled:
	// oba zadržita datoteke. Raziskovalec prevhost.exe ob naslednji izbiri zažene sam.
	for _, p := range []string{"prevhost.exe", "3dcadpreview.exe", "jedro-step.exe"} {
		skrij(exec.Command("taskkill", "/f", "/im", p)).Run()
	}
	if !jeMapaPrograma(dir) {
		return true
	}
	self, _ := os.Executable()
	cisto := false
	for i := 0; i < 10 && !cisto; i++ {
		if i > 0 {
			time.Sleep(300 * time.Millisecond)
		}
		cisto = pobrisiRazen(dir, self)
	}
	return cisto
}

// Pobriše datoteke in prazne podmape v dir, razen datoteke self. Vrne true, če je uspelo.
func pobrisiRazen(dir, self string) bool {
	cisto := true
	var mape []string
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		switch {
		case err != nil:
			cisto = false
		case i.IsDir():
			if p != dir {
				mape = append(mape, p)
			}
		case !strings.EqualFold(p, self):
			if os.Remove(p) != nil {
				cisto = false
			}
		}
		return nil
	})
	for i := len(mape) - 1; i >= 0; i-- { // najgloblje najprej
		if os.Remove(mape[i]) != nil {
			cisto = false
		}
	}
	return cisto
}

// Mapo s tem programom vred pobriše ukazna vrstica, ko se program konča (sebe ne more).
// Kliči tik pred koncem programa. Če je kaj ostalo zasedeno (npr. vtičnik v procesu
// sličic), isti ukaz počaka v RunOnce in se izvede ob naslednji prijavi.
func pobrisiMapo(dir string, cisto bool) {
	if !jeMapaPrograma(dir) {
		return
	}
	brisi := `rmdir /s /q "` + dir + `"`
	ukaz := `ping -n 3 127.0.0.1 >nul & ` + brisi
	if !cisto {
		regWrite(kljucRunOnce, imeRunOnce, syscall.REG_SZ, sz(`cmd.exe /d /c `+brisi))
		ukaz += ` & if not exist "` + dir + `" reg delete "HKCU\` + kljucRunOnce + `" /v ` + imeRunOnce + ` /f >nul 2>&1`
	}
	c := skrij(exec.Command("cmd.exe"))
	// Ukazno vrstico podamo surovo: exec.Command bi narekovaje zapisal kot \", česar
	// cmd.exe ne razume – rmdir je končal s kodo 123 in mapa je ostala (preizkus v Windows).
	c.SysProcAttr.CmdLine = `cmd.exe /d /c "` + ukaz + `"`
	c.Start()
}

func ponovnoRaziskovalec() {
	skrij(exec.Command("taskkill", "/f", "/im", "prevhost.exe")).Run()
	skrij(exec.Command("taskkill", "/f", "/im", "explorer.exe")).Run()
	time.Sleep(800 * time.Millisecond)
	exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe")).Start()
}

func ponovnoRacunalnik() { skrij(exec.Command("shutdown", "/r", "/t", "5")).Run() }

// ---------------------------------------------------------------- okno

type wndClassEx struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	iconSm                             uintptr
}
type msgT struct {
	hwnd             uintptr
	message          uint32
	wParam, lParam   uintptr
	time             uint32
	ptX, ptY, unused int32
}

const (
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabstop     = 0x00010000
	wsVScroll     = 0x00200000
	wsBorder      = 0x00800000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimize    = 0x00020000
	wsGroup       = 0x00020000
	bsAutoCheck   = 3
	bsAutoRadio   = 9
	bsDefPush     = 1
	lbsNotify     = 1
	wmCommand     = 0x0111
	wmDestroy     = 2
	wmClose       = 0x10
	wmSetFont     = 0x30
	wmHScroll     = 0x114
	wmCtlColorSt  = 0x138
	wmApp         = 0x8000
	bmGetCheck    = 0xF0
	bmSetCheck    = 0xF1
	lbAddString   = 0x180
	lbSetCurSel   = 0x186
	lbGetCurSel   = 0x188
	tbmSetRange   = 0x406
	tbmSetPos     = 0x405
	tbmGetPos     = 0x400
	tbmSetTicFreq = 0x414
	pbmSetMarquee = 0x40A
	lbnDblClk     = 2
)

type ctl struct {
	h    uintptr
	page int
}

type carovnik struct {
	mu           sync.Mutex
	okno         uintptr
	dpi          float64
	font         uintptr
	bold         uintptr
	stran        int
	ctls         []ctl
	naslov       uintptr
	opis         uintptr
	seznam       uintptr
	kljukice     []uintptr
	drsnik       uintptr
	drsnikTxt    uintptr
	enotaTxt     uintptr
	enota        [2]uintptr
	priporoc     uintptr
	napredek     uintptr
	stanje       uintptr
	radio        [3]uintptr
	nazaj        uintptr
	naprej       uintptr
	preklici     uintptr
	vseDa        uintptr
	vseNe        uintptr
	dir          string
	merjeno      int // 0 = še merim
	pripravljeno chan struct{}
	napaka       error
	koncano      bool
}

var cv = &carovnik{}

// Enota za prikaz mer: "mm" (privzeto) ali "in".
var enota = "mm"

func (c *carovnik) px(v float64) int32 { return int32(v * c.dpi) }

func (c *carovnik) nov(cls, txt string, style uint32, x, y, w, h float64, id int, page int) uintptr {
	hw, _, _ := pCreateWindow.Call(0, up(cls), up(txt), uintptr(wsChild|style), uintptr(c.px(x)), uintptr(c.px(y)), uintptr(c.px(w)), uintptr(c.px(h)), c.okno, uintptr(id), 0, 0)
	pSendMessage.Call(hw, wmSetFont, c.font, 1)
	c.ctls = append(c.ctls, ctl{hw, page})
	return hw
}

func besedilo(h uintptr, s string) { pSetWindowText.Call(h, up(s)) }

func (c *carovnik) pokazi(p int) {
	c.stran = p
	for _, k := range c.ctls {
		show := uintptr(0)
		if k.page == p || k.page == -1 {
			show = 5
		}
		pShowWindow.Call(k.h, show)
	}
	c.prevedi()
}

// Besedila v izbranem jeziku (ob vsaki menjavi strani ali jezika).
func (c *carovnik) prevedi() {
	besedilo(c.okno, T("Namestitev programa 3D CAD Preview"))
	besedilo(c.nazaj, T("Nazaj"))
	besedilo(c.preklici, T("Prekliči"))
	switch c.stran {
	case 0:
		besedilo(c.naslov, T("Jezik"))
		besedilo(c.opis, T("Izberi jezik programa in namestitve."))
		besedilo(c.naprej, T("Naprej"))
	case 1:
		besedilo(c.naslov, T("Katere datoteke naj Raziskovalec prikazuje?"))
		besedilo(c.opis, T("Predogled in sličice v Raziskovalcu za izbrane vrste datotek. Skrbniške pravice niso potrebne."))
		besedilo(c.vseDa, T("Izberi vse"))
		besedilo(c.vseNe, T("Počisti vse"))
		besedilo(c.naprej, T("Namesti"))
		besedilo(c.enotaTxt, T("Enote mer:"))
		besedilo(c.enota[0], T("milimetri (mm)"))
		besedilo(c.enota[1], T("palci (in)"))
		c.osveziDrsnik()
	case 2:
		besedilo(c.naslov, T("Nameščam …"))
		besedilo(c.opis, "")
	case 3:
		besedilo(c.naslov, T("Namestitev je končana."))
		besedilo(c.opis, T("Da se spremembe pokažejo, je treba znova zagnati Raziskovalca."))
		besedilo(c.radio[0], T("Znova zaženi Raziskovalca (priporočeno)"))
		besedilo(c.radio[1], T("Znova zaženi računalnik"))
		besedilo(c.radio[2], T("Ne zdaj"))
		besedilo(c.naprej, T("Končaj"))
	}
}

func (c *carovnik) osveziDrsnik() {
	v, _, _ := pSendMessage.Call(c.drsnik, tbmGetPos, 0, 0)
	besedilo(c.drsnikTxt, T("Največja velikost datoteke: {1} MB", strconv.Itoa(int(v))))
	c.mu.Lock()
	m := c.merjeno
	c.mu.Unlock()
	if m == 0 {
		besedilo(c.priporoc, T("Merim hitrost računalnika …"))
	} else {
		besedilo(c.priporoc, T("Priporočeno: do {1} MB (datoteka STEP se odpre v približno 10 sekundah). Večje datoteke se ne prikažejo.", strconv.Itoa(m)))
	}
}

func (c *carovnik) izbrane() []string {
	var o []string
	for i, h := range c.kljukice {
		if r, _, _ := pSendMessage.Call(h, bmGetCheck, 0, 0); r == 1 {
			o = append(o, koncnice[i])
		}
	}
	return o
}

const (
	idNaprej = 1 + iota
	idNazaj
	idPreklici
	idSeznam
	idVseDa
	idVseNe
	idKljukica = 100
)

func (c *carovnik) zgradi() {
	c.naslov = c.nov("STATIC", "", wsVisible, 20, 14, 520, 24, 0, -1)
	pSendMessage.Call(c.naslov, wmSetFont, c.bold, 1)
	c.opis = c.nov("STATIC", "", wsVisible, 20, 42, 520, 36, 0, -1)
	// stran 0: jeziki
	c.seznam = c.nov("LISTBOX", "", wsVisible|wsTabstop|wsVScroll|wsBorder|lbsNotify, 20, 84, 520, 290, idSeznam, 0)
	izbran := 5
	r, _, _ := pUILang.Call()
	sys := langIDs[uint16(r)&0x3ff]
	if s := regString(prejNast(), "Jezik"); s != "" {
		sys = s
	}
	for i, j := range jeziki {
		t := j[1]
		if j[2] != "" {
			t += "  (" + j[2] + ")"
		}
		pSendMessage.Call(c.seznam, lbAddString, 0, up(t))
		if j[0] == sys {
			izbran = i
		}
	}
	pSendMessage.Call(c.seznam, lbSetCurSel, uintptr(izbran), 0)
	nastaviJezik(jeziki[izbran][0])
	// stran 1: vrste datotek in velikost
	prej := map[string]bool{}
	if s := regString(prejNast(), "Koncnice"); s != "" {
		for _, e := range strings.Fields(s) {
			prej[e] = true
		}
	}
	for i, e := range koncnice {
		x, y := 20+float64(i%5)*104, 84+float64(i/5)*26
		h := c.nov("BUTTON", e, wsVisible|wsTabstop|bsAutoCheck, x, y, 100, 22, idKljukica+i, 1)
		if len(prej) == 0 || prej[e] || noveKoncnice[e] {
			pSendMessage.Call(h, bmSetCheck, 1, 0)
		}
		c.kljukice = append(c.kljukice, h)
	}
	c.vseDa = c.nov("BUTTON", "", wsVisible|wsTabstop, 20, 192, 120, 26, idVseDa, 1)
	c.vseNe = c.nov("BUTTON", "", wsVisible|wsTabstop, 146, 192, 120, 26, idVseNe, 1)
	c.enotaTxt = c.nov("STATIC", "", wsVisible, 20, 232, 150, 22, 0, 1)
	c.enota[0] = c.nov("BUTTON", "", wsVisible|wsTabstop|bsAutoRadio|wsGroup, 170, 230, 180, 24, 0, 1)
	c.enota[1] = c.nov("BUTTON", "", wsVisible|wsTabstop|bsAutoRadio, 356, 230, 180, 24, 0, 1)
	if regString(prejNast(), "Enota") == "in" {
		pSendMessage.Call(c.enota[1], bmSetCheck, 1, 0)
	} else {
		pSendMessage.Call(c.enota[0], bmSetCheck, 1, 0)
	}
	c.drsnikTxt = c.nov("STATIC", "", wsVisible|wsGroup, 20, 266, 520, 22, 0, 1)
	pSendMessage.Call(c.drsnikTxt, wmSetFont, c.bold, 1)
	c.drsnik = c.nov("msctls_trackbar32", "", wsVisible|wsTabstop, 14, 290, 532, 34, 0, 1)
	pSendMessage.Call(c.drsnik, tbmSetRange, 1, uintptr(najvecMB)<<16|1)
	pSendMessage.Call(c.drsnik, tbmSetTicFreq, 50, 0)
	mb := privzetiMB
	if v, ok := regDword(prejNast(), "MaxMB"); ok && v >= 1 && v <= najvecMB {
		mb = int(v)
	}
	pSendMessage.Call(c.drsnik, tbmSetPos, 1, uintptr(mb))
	c.priporoc = c.nov("STATIC", "", wsVisible, 20, 330, 520, 54, 0, 1)
	// stran 2: napredek
	c.napredek = c.nov("msctls_progress32", "", wsVisible|0x08, 20, 120, 520, 20, 0, 2) // PBS_MARQUEE
	pSendMessage.Call(c.napredek, pbmSetMarquee, 1, 30)
	c.stanje = c.nov("STATIC", "", wsVisible, 20, 150, 520, 60, 0, 2)
	// stran 3: konec
	for i := range c.radio {
		st := uint32(wsVisible | wsTabstop | bsAutoRadio)
		if i == 0 {
			st |= wsGroup
		}
		c.radio[i] = c.nov("BUTTON", "", st, 20, 100+float64(i)*30, 520, 26, 0, 3)
	}
	pSendMessage.Call(c.radio[0], bmSetCheck, 1, 0)
	// gumbi
	c.nazaj = c.nov("BUTTON", "", wsVisible|wsTabstop|wsGroup, 250, 414, 90, 30, idNazaj, -1)
	c.naprej = c.nov("BUTTON", "", wsVisible|wsTabstop|bsDefPush, 346, 414, 100, 30, idNaprej, -1)
	c.preklici = c.nov("BUTTON", "", wsVisible|wsTabstop, 452, 414, 90, 30, idPreklici, -1)
}

func (c *carovnik) nastaviPisavo() {
	f := "Segoe UI"
	switch jezik {
	case "zh":
		f = "Microsoft YaHei UI"
	case "ja":
		f = "Yu Gothic UI"
	case "ko":
		f = "Malgun Gothic"
	case "hi":
		f = "Nirmala UI"
	case "th":
		f = "Leelawadee UI"
	}
	mk := func(w int) uintptr {
		h, _, _ := pCreateFont.Call(uintptr(int32(-c.px(15))), 0, 0, 0, uintptr(w), 0, 0, 0, 1, 0, 0, 5, 0, up(f))
		return h
	}
	c.font, c.bold = mk(400), mk(700)
	for _, k := range c.ctls {
		pSendMessage.Call(k.h, wmSetFont, c.font, 1)
	}
	if c.naslov != 0 {
		pSendMessage.Call(c.naslov, wmSetFont, c.bold, 1)
		pSendMessage.Call(c.drsnikTxt, wmSetFont, c.bold, 1)
	}
}

// Ko je jezik izbran: v ozadju razpakiraj v začasno mapo, pripravi jedra in izmeri hitrost.
func (c *carovnik) zacniMerjenje() {
	if c.pripravljeno != nil {
		return
	}
	c.pripravljeno = make(chan struct{})
	go func() {
		defer close(c.pripravljeno)
		tmp := filepath.Join(c.dir, ".priprava")
		os.RemoveAll(tmp)
		mb := privzetiMB
		if razpakiraj(tmp) == nil {
			kopirajJedro(tmp)
			mb = izmeri(tmp)
			// Pripravljen predpomnilnik se prenese ob namestitvi.
		}
		c.mu.Lock()
		c.merjeno = mb
		c.mu.Unlock()
		if _, ok := regDword(prejNast(), "MaxMB"); !ok {
			pSendMessage.Call(c.drsnik, tbmSetPos, 1, uintptr(mb))
		}
		pPostMessage.Call(c.okno, wmApp+1, 0, 0)
	}()
}

func (c *carovnik) zacniNamestitev() {
	izb := c.izbrane()
	v, _, _ := pSendMessage.Call(c.drsnik, tbmGetPos, 0, 0)
	enota = "mm"
	if r, _, _ := pSendMessage.Call(c.enota[1], bmGetCheck, 0, 0); r == 1 {
		enota = "in"
	}
	c.pokazi(2)
	pEnableWindow.Call(c.naprej, 0)
	pEnableWindow.Call(c.nazaj, 0)
	go func() {
		<-c.pripravljeno
		besedilo(c.stanje, T("Nameščam …"))
		err := namesti(c.dir, izb, int(v))
		if err == nil {
			// Pripravljen predpomnilnik jeder iz začasne mape.
			tmp := filepath.Join(c.dir, ".priprava")
			src := filepath.Join(tmp, "predpomnilnik")
			if _, e := os.Stat(src); e == nil {
				dst := filepath.Join(c.dir, "predpomnilnik")
				os.RemoveAll(dst)
				if os.Rename(src, dst) != nil {
					skrij(exec.Command(filepath.Join(c.dir, "3dcadpreview.exe"), "--pripravi")).Run()
				}
			} else {
				skrij(exec.Command(filepath.Join(c.dir, "3dcadpreview.exe"), "--pripravi")).Run()
			}
			os.RemoveAll(tmp)
		}
		c.mu.Lock()
		c.napaka = err
		c.mu.Unlock()
		pPostMessage.Call(c.okno, wmApp+2, 0, 0)
	}()
}

func (c *carovnik) proc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		id, code := int(wp&0xffff), int(wp>>16)
		switch {
		case id == idSeznam && code == 1: // LBN_SELCHANGE
			i, _, _ := pSendMessage.Call(c.seznam, lbGetCurSel, 0, 0)
			if int(i) >= 0 && int(i) < len(jeziki) {
				nastaviJezik(jeziki[i][0])
				c.nastaviPisavo()
				c.prevedi()
			}
		case id == idSeznam && code == lbnDblClk:
			pPostMessage.Call(h, wmCommand, idNaprej, 0)
		case id == idVseDa || id == idVseNe:
			for _, k := range c.kljukice {
				pSendMessage.Call(k, bmSetCheck, map[bool]uintptr{true: 1, false: 0}[id == idVseDa], 0)
			}
		case id == idNazaj:
			if c.stran == 1 {
				c.pokazi(0)
				pEnableWindow.Call(c.nazaj, 0)
			}
		case id == idPreklici:
			if !c.koncano && c.stran != 2 {
				os.RemoveAll(filepath.Join(c.dir, ".priprava"))
			}
			pDestroyWindow.Call(h)
		case id == idNaprej:
			switch c.stran {
			case 0:
				c.zacniMerjenje()
				c.pokazi(1)
				pEnableWindow.Call(c.nazaj, 1)
			case 1:
				if len(c.izbrane()) == 0 {
					pMessageBox.Call(h, up(T("Izberi vsaj eno vrsto datotek.")), up(ime), 0x30)
					return 0
				}
				c.zacniNamestitev()
			case 3:
				izbira := 2
				for i, r := range c.radio {
					if v, _, _ := pSendMessage.Call(r, bmGetCheck, 0, 0); v == 1 {
						izbira = i
					}
				}
				pDestroyWindow.Call(h)
				switch izbira {
				case 0:
					ponovnoRaziskovalec()
				case 1:
					ponovnoRacunalnik()
				}
			}
		}
		return 0
	case wmHScroll:
		c.osveziDrsnik()
		return 0
	case wmApp + 1:
		c.osveziDrsnik()
		return 0
	case wmApp + 2:
		c.mu.Lock()
		err := c.napaka
		c.mu.Unlock()
		if err != nil {
			besedilo(c.stanje, T("Namestitev ni uspela: {1}", err.Error()))
			pShowWindow.Call(c.napredek, 0)
			pEnableWindow.Call(c.preklici, 1)
			return 0
		}
		c.koncano = true
		c.pokazi(3)
		pShowWindow.Call(c.nazaj, 0)
		pShowWindow.Call(c.preklici, 0)
		pEnableWindow.Call(c.naprej, 1)
		return 0
	case wmClose:
		if c.stran == 2 && !c.koncano {
			return 0 // med nameščanjem ne zapiraj
		}
	case wmDestroy:
		pPostQuit.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(msg), wp, lp)
	return r
}

func carovnik_() int {
	runtime.LockOSThread()
	pSetDpiAware.Call(^uintptr(3))  // PER_MONITOR_AWARE_V2
	icc := [2]uint32{8, 0x4 | 0x20} // ICC_BAR_CLASSES | ICC_PROGRESS_CLASS
	pInitCommon.Call(uintptr(unsafe.Pointer(&icc)))
	c := cv
	c.dir = mapaPrograma()
	c.dpi = 1
	if d, _, _ := pGetDpiForSystem.Call(); d > 0 {
		c.dpi = float64(d) / 96
	}
	inst, _, _ := pGetModule.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32512)
	ico, _, _ := pLoadIcon.Call(inst, 1)
	bg, _, _ := pGetSysColor.Call(15) // COLOR_BTNFACE
	wc := wndClassEx{proc: syscall.NewCallback(c.proc), instance: inst, cursor: cur, icon: ico, iconSm: ico, background: bg, name: u16("3DCADPreviewSetup")}
	wc.size = uint32(unsafe.Sizeof(wc))
	pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
	w, h := c.px(560)+c.px(16), c.px(460)+c.px(39)
	sw, _, _ := pGetSysMetrics.Call(0)
	shh, _, _ := pGetSysMetrics.Call(1)
	c.okno, _, _ = pCreateWindow.Call(0, up("3DCADPreviewSetup"), up(ime), wsCaption|wsSysMenu|wsMinimize|wsVisible,
		uintptr((int32(sw)-w)/2), uintptr((int32(shh)-h)/2), uintptr(w), uintptr(h), 0, 0, inst, 0)
	c.nastaviPisavo()
	c.zgradi()
	c.nastaviPisavo()
	c.pokazi(0)
	pEnableWindow.Call(c.nazaj, 0)
	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			break
		}
		if d, _, _ := pIsDialogMessage.Call(c.okno, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	return 0
}

func main() {
	zr, err := zip.NewReader(bytes.NewReader(paket), int64(len(paket)))
	if err == nil {
		prevZip = zr
	}
	args := strings.Join(os.Args[1:], " ")
	if strings.Contains(args, "/odstrani") {
		k := regString(kljucNast, "Jezik")
		if k == "" {
			k = "en"
		}
		nastaviJezik(k)
		self, _ := os.Executable()
		dir := filepath.Dir(self)
		if !strings.Contains(args, "/tiho") {
			if r, _, _ := pMessageBox.Call(0, up(T("Ali res želiš odstraniti 3D CAD Preview?")), up(ime), 0x24); r != 6 {
				return
			}
		}
		cisto := odstrani(dir)
		if !strings.Contains(args, "/tiho") {
			pMessageBox.Call(0, up(T("3D CAD Preview je odstranjen. Spremembe bodo vidne po ponovnem zagonu Raziskovalca.")), up(ime), 0x40)
		}
		pobrisiMapo(dir, cisto) // šele zdaj, ko se program takoj konča
		return
	}
	os.Exit(carovnik_())
}

var _ = errors.New
var _ = sort.Strings
