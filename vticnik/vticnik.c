// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
// 3D CAD Preview – vtičnik za Raziskovalca (predogled v podoknu in sličice).
//
// DLL ne vsebuje nobene kode za CAD: datoteko pošlje programu 3dcadpreview.exe iz iste mape
// in mu da svoje okno (predogled) ali od njega dobi sliko TGA (sličica). Tako napaka pri
// branju datoteke ustavi samo ta program, ne Raziskovalca. Zasnova po projektu
// Poliakh/step-preview (MIT), napisano znova v C brez knjižnice C, da se prevede s clang.
//
// Nastavitve (HKCU\Software\3D CAD Preview): MaxMB = največja velikost datoteke,
// Besedilo* = prevedena sporočila, ki jih zapiše namestitev.

#include "win.h"

static const GUID CLSID_Predogled = {0x99514f9c, 0x9fba, 0x4845, {0xb2, 0x68, 0x97, 0xb3, 0x83, 0x69, 0x37, 0x1f}};
static const GUID CLSID_Slicica = {0x07d9e7da, 0xddce, 0x4f4c, {0xbc, 0xee, 0x0e, 0x92, 0xc5, 0x4b, 0x28, 0xf5}};
static const GUID IID_IUnknown_ = {0x00000000, 0x0000, 0x0000, {0xc0, 0, 0, 0, 0, 0, 0, 0x46}};
static const GUID IID_IClassFactory_ = {0x00000001, 0x0000, 0x0000, {0xc0, 0, 0, 0, 0, 0, 0, 0x46}};
static const GUID IID_IOleWindow_ = {0x00000114, 0x0000, 0x0000, {0xc0, 0, 0, 0, 0, 0, 0, 0x46}};
static const GUID IID_IPreviewHandler_ = {0x8895b1c6, 0xb41f, 0x4c1c, {0xa5, 0x62, 0x0d, 0x56, 0x42, 0x50, 0x83, 0x6f}};
static const GUID IID_IInitializeWithStream_ = {0xb824b49d, 0x22ac, 0x4161, {0xac, 0x8a, 0x99, 0x16, 0xe8, 0xfa, 0x3f, 0x7f}};
static const GUID IID_IObjectWithSite_ = {0xfc4801a3, 0x2ba9, 0x11cf, {0xa2, 0x29, 0x00, 0xaa, 0x00, 0x3d, 0x73, 0x52}};
static const GUID IID_IPreviewHandlerFrame_ = {0xfec87aaf, 0x35f9, 0x447a, {0xad, 0xb7, 0x20, 0x23, 0x44, 0x91, 0x40, 0x1a}};
static const GUID IID_IThumbnailProvider_ = {0xe357fccd, 0xa995, 0x4576, {0xb0, 0x1f, 0x23, 0x46, 0x30, 0x15, 0x4e, 0x96}};

static HINSTANCE modul;
static volatile LONG objekti;

static int enak(const GUID *a, const GUID *b) {
	const unsigned char *x = (const unsigned char *)a, *y = (const unsigned char *)b;
	for (int i = 0; i < 16; i++)
		if (x[i] != y[i]) return 0;
	return 1;
}

// ---- pomnilnik in nizi (brez knjižnice C)

void *memset(void *d, int c, size_t n) {
	unsigned char *p = d;
	while (n--) *p++ = (unsigned char)c;
	return d;
}
void *memcpy(void *d, const void *s, size_t n) {
	unsigned char *p = d;
	const unsigned char *q = s;
	while (n--) *p++ = *q++;
	return d;
}
static void *nov(size_t n) { return HeapAlloc(GetProcessHeap(), HEAP_ZERO_MEMORY, n); }
static void prost(void *p) {
	if (p) HeapFree(GetProcessHeap(), 0, p);
}
static size_t dolz(const WCHAR *s) {
	size_t n = 0;
	while (s[n]) n++;
	return n;
}
static void dodaj(WCHAR *d, size_t cap, const WCHAR *s) {
	size_t n = dolz(d);
	while (*s && n + 1 < cap) d[n++] = *s++;
	d[n] = 0;
}
static void stevilo(WCHAR *d, size_t cap, unsigned long long v) {
	WCHAR t[24];
	int n = 0;
	do {
		t[n++] = (WCHAR)('0' + v % 10);
		v /= 10;
	} while (v && n < 23);
	WCHAR o[24];
	for (int i = 0; i < n; i++) o[i] = t[n - 1 - i];
	o[n] = 0;
	dodaj(d, cap, o);
}

// Mapa tega DLL + ime programa.
static void pot_programa(WCHAR *p, DWORD cap) {
	DWORD n = GetModuleFileNameW(modul, p, cap);
	if (!n || n >= cap) {
		p[0] = 0;
		return;
	}
	while (n && p[n - 1] != L'\\') n--;
	p[n] = 0;
	dodaj(p, cap, L"3dcadpreview.exe");
}

// ---- nastavitve

static const WCHAR kljuc[] = L"Software\\3D CAD Preview";

static DWORD najvec_mb(void) {
	HKEY k;
	DWORD v = 50, t = 0, n = sizeof(v);
	if (RegOpenKeyExW(HKEY_CURRENT_USER, kljuc, 0, KEY_READ, &k) == 0) {
		DWORD x = 0;
		n = sizeof(x);
		if (RegQueryValueExW(k, L"MaxMB", 0, &t, (BYTE *)&x, &n) == 0 && t == REG_DWORD && x >= 1) v = x;
		RegCloseKey(k);
	}
	return v;
}

static void besedilo(const WCHAR *ime, const WCHAR *privzeto, WCHAR *out, DWORD cap) {
	HKEY k;
	out[0] = 0;
	if (RegOpenKeyExW(HKEY_CURRENT_USER, kljuc, 0, KEY_READ, &k) == 0) {
		DWORD t = 0, n = (cap - 1) * sizeof(WCHAR);
		if (RegQueryValueExW(k, ime, 0, &t, (BYTE *)out, &n) != 0 || t != REG_SZ) out[0] = 0;
		out[n / sizeof(WCHAR) < cap ? n / sizeof(WCHAR) : cap - 1] = 0;
		RegCloseKey(k);
	}
	if (!out[0]) {
		out[0] = 0;
		dodaj(out, cap, privzeto);
	}
}

// ---- branje toka v pomnilnik

typedef struct {
	unsigned char *p;
	size_t n, cap;
} Buf;

static int buf_dodaj(Buf *b, const void *s, size_t n) {
	if (b->n + n > b->cap) {
		size_t c = b->cap ? b->cap * 2 : 1 << 20;
		while (c < b->n + n) c *= 2;
		void *q = b->p ? HeapReAlloc(GetProcessHeap(), 0, b->p, c) : HeapAlloc(GetProcessHeap(), 0, c);
		if (!q) return 0;
		b->p = q;
		b->cap = c;
	}
	memcpy(b->p + b->n, s, n);
	b->n += n;
	return 1;
}

// 0 = v redu, 1 = prevelika, 2 = napaka
static int preberi(IStream *s, unsigned long long meja, Buf *b) {
	unsigned char stat[128];
	memset(stat, 0, sizeof(stat));
	if (s->lpVtbl->Stat(s, stat, 1) == 0) {
		unsigned long long n = *(unsigned long long *)(stat + 16);
		if (n > meja) return 1;
	}
	LARGE_INTEGER nic = {0};
	s->lpVtbl->Seek(s, nic, 0, 0);
	unsigned char *t = nov(1 << 16);
	if (!t) return 2;
	for (;;) {
		ULONG got = 0;
		HRESULT hr = s->lpVtbl->Read(s, t, 1 << 16, &got);
		if (hr < 0) {
			prost(t);
			return 2;
		}
		if (!got) break;
		if (b->n + got > meja) {
			prost(t);
			return 1;
		}
		if (!buf_dodaj(b, t, got)) {
			prost(t);
			return 2;
		}
		if (hr == 1) break;
	}
	prost(t);
	return b->n ? 0 : 2;
}

// ---- zagon programa: vhod po cevi, izhod po cevi, v opravilu, ki se konča skupaj z nami

typedef struct {
	HANDLE proces, vpis, izpis, opravilo;
} Otrok;

static int zazeni(const WCHAR *argumenti, Otrok *o, int omejitev_pomnilnika) {
	WCHAR exe[1024], ukaz[1300];
	pot_programa(exe, 1024);
	if (!exe[0]) return 0;
	ukaz[0] = 0;
	dodaj(ukaz, 1300, L"\"");
	dodaj(ukaz, 1300, exe);
	dodaj(ukaz, 1300, L"\" ");
	dodaj(ukaz, 1300, argumenti);
	SECURITY_ATTRIBUTES sa = {sizeof(sa), 0, 1};
	HANDLE inR, inW, outR, outW;
	if (!CreatePipe(&inR, &inW, &sa, 1 << 20)) return 0;
	if (!CreatePipe(&outR, &outW, &sa, 1 << 20)) {
		CloseHandle(inR);
		CloseHandle(inW);
		return 0;
	}
	SetHandleInformation(inW, HANDLE_FLAG_INHERIT, 0);
	SetHandleInformation(outR, HANDLE_FLAG_INHERIT, 0);
	HANDLE nul = CreateFileW(L"NUL", GENERIC_WRITE, 3, &sa, OPEN_EXISTING, 0, 0);
	STARTUPINFOW si;
	memset(&si, 0, sizeof(si));
	si.cb = sizeof(si);
	si.dwFlags = STARTF_USESTDHANDLES;
	si.hStdInput = inR;
	si.hStdOutput = outW;
	si.hStdError = nul != INVALID_HANDLE_VALUE ? nul : outW;
	o->opravilo = CreateJobObjectW(0, 0);
	if (o->opravilo) {
		JOBOBJECT_EXTENDED_LIMIT_INFORMATION li;
		memset(&li, 0, sizeof(li));
		li.BasicLimitInformation.LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
		if (omejitev_pomnilnika) {
			li.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_PROCESS_MEMORY;
			li.ProcessMemoryLimit = (size_t)4 << 30;
		}
		SetInformationJobObject(o->opravilo, 9, &li, sizeof(li));
	}
	PROCESS_INFORMATION pi;
	memset(&pi, 0, sizeof(pi));
	BOOL ok = CreateProcessW(exe, ukaz, 0, 0, 1, CREATE_NO_WINDOW | BELOW_NORMAL_PRIORITY_CLASS | CREATE_SUSPENDED, 0, 0, &si, &pi);
	CloseHandle(inR);
	CloseHandle(outW);
	if (nul != INVALID_HANDLE_VALUE) CloseHandle(nul);
	if (!ok) {
		CloseHandle(inW);
		CloseHandle(outR);
		if (o->opravilo) CloseHandle(o->opravilo);
		o->opravilo = 0;
		return 0;
	}
	if (o->opravilo) AssignProcessToJobObject(o->opravilo, pi.hProcess);
	ResumeThread(pi.hThread);
	CloseHandle(pi.hThread);
	o->proces = pi.hProcess;
	o->vpis = inW;
	o->izpis = outR;
	return 1;
}

typedef struct {
	HANDLE h;
	const unsigned char *p;
	size_t n;
} Pisanje;

static DWORD WINAPI pisi(void *a) {
	Pisanje *w = a;
	size_t off = 0;
	while (off < w->n) {
		DWORD kos = (DWORD)(w->n - off > (1 << 20) ? (1 << 20) : w->n - off), wr = 0;
		if (!WriteFile(w->h, w->p + off, kos, &wr, 0) || !wr) break;
		off += wr;
	}
	CloseHandle(w->h);
	w->h = 0;
	return 0;
}

// =====================================================================================
// Predogled v podoknu

typedef struct Predogled {
	const IPreviewHandlerVtbl *vPH;
	const IInitializeWithStreamVtbl *vIS;
	const IObjectWithSiteVtbl *vOS;
	const IOleWindowVtbl *vOW;
	volatile LONG refs;
	IStream *tok;
	IUnknown *mesto;
	HWND stars, okno;
	RECT pravok;
	HANDLE delavec;
	CRITICAL_SECTION cs;
	Otrok otrok;
	volatile LONG stanje; // 0 nalaga, 1 prikazano, 2 napaka, 3 prevelika (z gumbom)
	volatile LONG preklic;
	WCHAR sporocilo[512];
	WCHAR gumb[128]; // »Vseeno odpri«
	RECT gumbR;
	Buf podatki;
} Predogled;

#define PD_PH(p) ((Predogled *)((char *)(p) - __builtin_offsetof(Predogled, vPH)))
#define PD_IS(p) ((Predogled *)((char *)(p) - __builtin_offsetof(Predogled, vIS)))
#define PD_OS(p) ((Predogled *)((char *)(p) - __builtin_offsetof(Predogled, vOS)))
#define PD_OW(p) ((Predogled *)((char *)(p) - __builtin_offsetof(Predogled, vOW)))

static const WCHAR razred[] = L"3DCADPreviewWindow1";

static HWND pogled(Predogled *p) { return p->okno ? FindWindowExW(p->okno, 0, L"A3DModelView", 0) : 0; }

static void odpri_vseeno(Predogled *p);

static LRESULT CALLBACK okno_proc(HWND h, UINT msg, WPARAM wp, LPARAM lp) {
	Predogled *p = (Predogled *)GetWindowLongPtrW(h, GWLP_USERDATA);
	if (msg == WM_NCCREATE) {
		p = (Predogled *)((CREATESTRUCTW *)lp)->lpCreateParams;
		SetWindowLongPtrW(h, GWLP_USERDATA, (LONG_PTR)p);
	}
	if (!p) return DefWindowProcW(h, msg, wp, lp);
	switch (msg) {
	case WM_ERASEBKGND:
		return 1;
	case WM_SIZE: {
		HWND v = pogled(p);
		if (v) SetWindowPos(v, 0, 0, 0, LOWORD(lp), HIWORD(lp), SWP_NOZORDER | SWP_NOACTIVATE | SWP_ASYNCWINDOWPOS);
		InvalidateRect(h, 0, 0);
		return 0;
	}
	case WM_PAINT: {
		PAINTSTRUCT ps;
		HDC dc = BeginPaint(h, &ps);
		RECT r;
		GetClientRect(h, &r);
		HBRUSH b = CreateSolidBrush(0x0026170D); // ozadje programa (#0D1726)
		FillRect(dc, &r, b);
		DeleteObject(b);
		if (p->stanje == 2) {
			SetBkMode(dc, 1);
			SetTextColor(dc, 0x00F3EDE9);
			r.left += 12;
			r.right -= 12;
			DrawTextW(dc, p->sporocilo, -1, &r, DT_CENTER | DT_VCENTER | DT_WORDBREAK);
		} else if (p->stanje == 3) {
			// Sporočilo nad sredino, pod njim zlat gumb (barve programa: #C9A24D, #0D1726).
			SetBkMode(dc, 1);
			RECT t = r;
			t.left += 12;
			t.right -= 12;
			DrawTextW(dc, p->sporocilo, -1, &t, DT_CENTER | DT_WORDBREAK | DT_CALCRECT);
			int vt = t.bottom - t.top, sir = r.right - r.left, sred = (r.top + r.bottom) / 2;
			t.left = r.left + 12;
			t.right = r.right - 12;
			t.top = sred - vt - 10;
			t.bottom = sred - 10;
			SetTextColor(dc, 0x00F3EDE9);
			DrawTextW(dc, p->sporocilo, -1, &t, DT_CENTER | DT_WORDBREAK);
			RECT g = {0, 0, 0, 0};
			DrawTextW(dc, p->gumb, -1, &g, DT_SINGLELINE | DT_CALCRECT);
			int gw = g.right - g.left + 40, gh = g.bottom - g.top + 16;
			if (gw > sir - 24) gw = sir - 24;
			g.left = r.left + (sir - gw) / 2;
			g.right = g.left + gw;
			g.top = sred + 6;
			g.bottom = g.top + gh;
			p->gumbR = g;
			HBRUSH z = CreateSolidBrush(0x004DA2C9);
			FillRect(dc, &g, z);
			DeleteObject(z);
			SetTextColor(dc, 0x0026170D);
			DrawTextW(dc, p->gumb, -1, &g, DT_CENTER | DT_VCENTER | DT_SINGLELINE);
		}
		EndPaint(h, &ps);
		return 0;
	}
	case WM_LBUTTONUP: {
		int x = (short)LOWORD(lp), y = (short)HIWORD(lp);
		if (p->stanje == 3 && x >= p->gumbR.left && x < p->gumbR.right && y >= p->gumbR.top && y < p->gumbR.bottom) odpri_vseeno(p);
		return 0;
	}
	case WM_KEYDOWN:
		if (p->stanje == 3 && (wp == 0x0D || wp == 0x20)) odpri_vseeno(p); // Enter, preslednica
		return 0;
	case WM_SETFOCUS: {
		HWND v = pogled(p);
		if (v) SetFocus(v);
		return 0;
	}
	case WM_TIMER: {
		if (p->stanje == 1) {
			HWND v = pogled(p);
			if (v) {
				RECT r;
				GetClientRect(h, &r);
				SetWindowPos(v, 0, 0, 0, r.right, r.bottom, SWP_NOZORDER | SWP_NOACTIVATE | SWP_ASYNCWINDOWPOS);
			}
			KillTimer(h, 1);
		}
		InvalidateRect(h, 0, 0);
		return 0;
	}
	}
	return DefWindowProcW(h, msg, wp, lp);
}

static void ustavi(Predogled *p) {
	p->preklic = 1;
	EnterCriticalSection(&p->cs);
	if (p->otrok.proces) TerminateProcess(p->otrok.proces, 9);
	LeaveCriticalSection(&p->cs);
}

static DWORD WINAPI nalagaj(void *a) {
	Predogled *p = a;
	WCHAR arg[64] = L"- --view ";
	stevilo(arg, 64, (unsigned long long)(size_t)p->okno);
	Otrok o;
	memset(&o, 0, sizeof(o));
	EnterCriticalSection(&p->cs);
	int ok = !p->preklic && zazeni(arg, &o, 1);
	if (ok) p->otrok = o;
	LeaveCriticalSection(&p->cs);
	if (!ok) {
		if (!p->preklic) {
			besedilo(L"BesediloNiPrograma", L"3D CAD Preview: 3dcadpreview.exe ni mogoče zagnati.", p->sporocilo, 512);
			p->stanje = 2;
			PostMessageW(p->okno, WM_TIMER, 1, 0);
		}
		return 0;
	}
	Pisanje w = {o.vpis, p->podatki.p, p->podatki.n};
	HANDLE t = CreateThread(0, 0, pisi, &w, 0, 0);
	char st[8];
	DWORD got = 0, n = 0;
	while (got < 6 && ReadFile(o.izpis, st + got, 6 - got, &n, 0) && n) got += n;
	if (got == 6 && st[0] == 'r' && st[4] == 'y' && !p->preklic) {
		p->stanje = 1;
		PostMessageW(p->okno, WM_TIMER, 1, 0);
	}
	WaitForSingleObject(o.proces, INFINITE);
	DWORD koda = 1;
	GetExitCodeProcess(o.proces, &koda);
	if (t) {
		WaitForSingleObject(t, 5000);
		CloseHandle(t);
	}
	if (w.h) CloseHandle(w.h);
	EnterCriticalSection(&p->cs);
	p->otrok.proces = 0;
	LeaveCriticalSection(&p->cs);
	CloseHandle(o.izpis);
	CloseHandle(o.proces);
	if (o.opravilo) CloseHandle(o.opravilo);
	if (!p->preklic && (p->stanje != 1 || koda != 0)) {
		besedilo(L"BesediloNapaka", L"Predogled se je ustavil (koda ", p->sporocilo, 512);
		stevilo(p->sporocilo, 512, koda);
		dodaj(p->sporocilo, 512, L").");
		p->stanje = 2;
		PostMessageW(p->okno, WM_TIMER, 1, 0);
	}
	return 0;
}

static ULONG STDMETHODCALLTYPE pd_addref(Predogled *p) { return (ULONG)__atomic_add_fetch(&p->refs, 1, __ATOMIC_SEQ_CST); }
static HRESULT STDMETHODCALLTYPE pd_unload(IPreviewHandler *t);
static ULONG STDMETHODCALLTYPE pd_release(Predogled *p) {
	LONG n = __atomic_sub_fetch(&p->refs, 1, __ATOMIC_SEQ_CST);
	if (!n) {
		pd_unload((IPreviewHandler *)&p->vPH);
		if (p->mesto) p->mesto->lpVtbl->Release(p->mesto);
		DeleteCriticalSection(&p->cs);
		prost(p);
		__atomic_sub_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	}
	return (ULONG)n;
}
static HRESULT pd_qi(Predogled *p, REFIID id, void **out) {
	if (!out) return E_POINTER;
	*out = 0;
	if (enak(id, &IID_IUnknown_) || enak(id, &IID_IPreviewHandler_)) *out = &p->vPH;
	else if (enak(id, &IID_IInitializeWithStream_)) *out = &p->vIS;
	else if (enak(id, &IID_IObjectWithSite_)) *out = &p->vOS;
	else if (enak(id, &IID_IOleWindow_)) *out = &p->vOW;
	else return E_NOINTERFACE;
	pd_addref(p);
	return S_OK;
}

// IPreviewHandler
static HRESULT STDMETHODCALLTYPE ph_qi(IPreviewHandler *t, REFIID id, void **o) { return pd_qi(PD_PH(t), id, o); }
static ULONG STDMETHODCALLTYPE ph_add(IPreviewHandler *t) { return pd_addref(PD_PH(t)); }
static ULONG STDMETHODCALLTYPE ph_rel(IPreviewHandler *t) { return pd_release(PD_PH(t)); }
static HRESULT STDMETHODCALLTYPE pd_setrect(IPreviewHandler *t, const RECT *r) {
	Predogled *p = PD_PH(t);
	if (!r) return E_POINTER;
	p->pravok = *r;
	if (p->okno) {
		int w = r->right - r->left, h = r->bottom - r->top;
		MoveWindow(p->okno, r->left, r->top, w > 0 ? w : 0, h > 0 ? h : 0, 1);
	}
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE pd_setwindow(IPreviewHandler *t, HWND h, const RECT *r) {
	Predogled *p = PD_PH(t);
	if (!h || !r) return E_INVALIDARG;
	p->stars = h;
	p->pravok = *r;
	if (p->okno) {
		SetParent(p->okno, h);
		return pd_setrect(t, r);
	}
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE pd_dopreview(IPreviewHandler *t) {
	Predogled *p = PD_PH(t);
	if (!p->tok || !p->stars || p->okno) return E_UNEXPECTED;
	WNDCLASSW wc;
	memset(&wc, 0, sizeof(wc));
	wc.lpfnWndProc = okno_proc;
	wc.hInstance = modul;
	wc.lpszClassName = razred;
	wc.hCursor = LoadCursorW(0, (LPCWSTR)32512);
	RegisterClassW(&wc);
	RECT r = p->pravok;
	p->okno = CreateWindowExW(0, razred, L"3D CAD Preview", WS_CHILD | WS_VISIBLE | WS_TABSTOP | WS_CLIPCHILDREN, r.left, r.top, r.right - r.left, r.bottom - r.top, p->stars, 0, modul, p);
	if (!p->okno) return E_FAIL;
	p->preklic = 0;
	p->stanje = 0;
	SetTimer(p->okno, 1, 200, 0);
	DWORD mb = najvec_mb();
	p->podatki.n = 0;
	int r2 = preberi(p->tok, (unsigned long long)mb << 20, &p->podatki);
	if (r2 != 0) {
		if (r2 == 1) {
			besedilo(L"BesediloPrevelika", L"Datoteka je večja od nastavljene meje (MB): ", p->sporocilo, 512);
			stevilo(p->sporocilo, 512, mb);
			besedilo(L"BesediloOdpri", L"Vseeno odpri", p->gumb, 128);
			p->stanje = 3;
		} else {
			besedilo(L"BesediloBranje", L"Datoteke ni mogoče prebrati.", p->sporocilo, 512);
			p->stanje = 2;
		}
		InvalidateRect(p->okno, 0, 0);
		return S_OK;
	}
	p->delavec = CreateThread(0, 0, nalagaj, p, 0, 0);
	return p->delavec ? S_OK : E_FAIL;
}

// Gumb »Vseeno odpri« pri datoteki nad mejo: prebere jo do 2 GB in odpre kot običajno.
#define NAJVEC_VSEENO 2048ull
static void odpri_vseeno(Predogled *p) {
	if (p->stanje != 3 || p->delavec || !p->tok) return;
	p->stanje = 0;
	InvalidateRect(p->okno, 0, 0);
	p->podatki.n = 0;
	int r = preberi(p->tok, NAJVEC_VSEENO << 20, &p->podatki);
	if (r != 0) {
		if (r == 1) {
			besedilo(L"BesediloPrevelika", L"Datoteka je večja od nastavljene meje (MB): ", p->sporocilo, 512);
			stevilo(p->sporocilo, 512, NAJVEC_VSEENO);
		} else {
			besedilo(L"BesediloBranje", L"Datoteke ni mogoče prebrati.", p->sporocilo, 512);
		}
		p->stanje = 2;
		InvalidateRect(p->okno, 0, 0);
		return;
	}
	p->preklic = 0;
	p->delavec = CreateThread(0, 0, nalagaj, p, 0, 0);
	if (!p->delavec) {
		besedilo(L"BesediloNiPrograma", L"3D CAD Preview: 3dcadpreview.exe ni mogoče zagnati.", p->sporocilo, 512);
		p->stanje = 2;
		InvalidateRect(p->okno, 0, 0);
	}
}
static HRESULT STDMETHODCALLTYPE pd_unload(IPreviewHandler *t) {
	Predogled *p = PD_PH(t);
	ustavi(p);
	if (p->delavec) {
		WaitForSingleObject(p->delavec, 10000);
		CloseHandle(p->delavec);
		p->delavec = 0;
	}
	if (p->okno) {
		KillTimer(p->okno, 1);
		DestroyWindow(p->okno);
		p->okno = 0;
	}
	if (p->tok) {
		p->tok->lpVtbl->Release(p->tok);
		p->tok = 0;
	}
	if (p->podatki.p) {
		prost(p->podatki.p);
		memset(&p->podatki, 0, sizeof(p->podatki));
	}
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE pd_setfocus(IPreviewHandler *t) {
	Predogled *p = PD_PH(t);
	if (p->okno) {
		HWND v = pogled(p);
		SetFocus(v ? v : p->okno);
	}
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE pd_queryfocus(IPreviewHandler *t, HWND *h) {
	if (!h) return E_POINTER;
	*h = GetFocus();
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE pd_accel(IPreviewHandler *t, MSG *m) {
	Predogled *p = PD_PH(t);
	if (!m) return E_POINTER;
	HRESULT hr = S_FALSE;
	IPreviewHandlerFrame *f = 0;
	if (p->mesto && p->mesto->lpVtbl->QueryInterface(p->mesto, &IID_IPreviewHandlerFrame_, (void **)&f) == 0 && f) {
		hr = f->lpVtbl->TranslateAccelerator(f, m);
		f->lpVtbl->Release(f);
	}
	return hr;
}
static const IPreviewHandlerVtbl vtPH = {ph_qi, ph_add, ph_rel, pd_setwindow, pd_setrect, pd_dopreview, pd_unload, pd_setfocus, pd_queryfocus, pd_accel};

// IInitializeWithStream
static HRESULT STDMETHODCALLTYPE is_qi(IInitializeWithStream *t, REFIID id, void **o) { return pd_qi(PD_IS(t), id, o); }
static ULONG STDMETHODCALLTYPE is_add(IInitializeWithStream *t) { return pd_addref(PD_IS(t)); }
static ULONG STDMETHODCALLTYPE is_rel(IInitializeWithStream *t) { return pd_release(PD_IS(t)); }
static HRESULT STDMETHODCALLTYPE is_init(IInitializeWithStream *t, IStream *s, DWORD m) {
	Predogled *p = PD_IS(t);
	if (!s) return E_INVALIDARG;
	if (p->tok) return 0x800704DF; // ERROR_ALREADY_INITIALIZED
	p->tok = s;
	s->lpVtbl->AddRef(s);
	return S_OK;
}
static const IInitializeWithStreamVtbl vtIS = {is_qi, is_add, is_rel, is_init};

// IObjectWithSite
static HRESULT STDMETHODCALLTYPE os_qi(IObjectWithSite *t, REFIID id, void **o) { return pd_qi(PD_OS(t), id, o); }
static ULONG STDMETHODCALLTYPE os_add(IObjectWithSite *t) { return pd_addref(PD_OS(t)); }
static ULONG STDMETHODCALLTYPE os_rel(IObjectWithSite *t) { return pd_release(PD_OS(t)); }
static HRESULT STDMETHODCALLTYPE os_set(IObjectWithSite *t, IUnknown *s) {
	Predogled *p = PD_OS(t);
	if (s) s->lpVtbl->AddRef(s);
	if (p->mesto) p->mesto->lpVtbl->Release(p->mesto);
	p->mesto = s;
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE os_get(IObjectWithSite *t, REFIID id, void **o) {
	Predogled *p = PD_OS(t);
	if (!o) return E_POINTER;
	*o = 0;
	return p->mesto ? p->mesto->lpVtbl->QueryInterface(p->mesto, id, o) : E_FAIL;
}
static const IObjectWithSiteVtbl vtOS = {os_qi, os_add, os_rel, os_set, os_get};

// IOleWindow
static HRESULT STDMETHODCALLTYPE ow_qi(IOleWindow *t, REFIID id, void **o) { return pd_qi(PD_OW(t), id, o); }
static ULONG STDMETHODCALLTYPE ow_add(IOleWindow *t) { return pd_addref(PD_OW(t)); }
static ULONG STDMETHODCALLTYPE ow_rel(IOleWindow *t) { return pd_release(PD_OW(t)); }
static HRESULT STDMETHODCALLTYPE ow_get(IOleWindow *t, HWND *h) {
	if (!h) return E_POINTER;
	*h = PD_OW(t)->okno;
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE ow_help(IOleWindow *t, BOOL b) { return E_NOTIMPL; }
static const IOleWindowVtbl vtOW = {ow_qi, ow_add, ow_rel, ow_get, ow_help};

static HRESULT nov_predogled(REFIID id, void **out) {
	Predogled *p = nov(sizeof(Predogled));
	if (!p) return E_OUTOFMEMORY;
	p->vPH = &vtPH;
	p->vIS = &vtIS;
	p->vOS = &vtOS;
	p->vOW = &vtOW;
	p->refs = 1;
	InitializeCriticalSection(&p->cs);
	__atomic_add_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	HRESULT hr = pd_qi(p, id, out);
	pd_release(p);
	return hr;
}

// =====================================================================================
// Sličice

typedef struct {
	const IInitializeWithStreamVtbl *vIS;
	const IThumbnailProviderVtbl *vTP;
	volatile LONG refs;
	IStream *tok;
} Slicica;

#define SL_IS(p) ((Slicica *)((char *)(p) - __builtin_offsetof(Slicica, vIS)))
#define SL_TP(p) ((Slicica *)((char *)(p) - __builtin_offsetof(Slicica, vTP)))

static ULONG sl_addref(Slicica *s) { return (ULONG)__atomic_add_fetch(&s->refs, 1, __ATOMIC_SEQ_CST); }
static ULONG sl_release(Slicica *s) {
	LONG n = __atomic_sub_fetch(&s->refs, 1, __ATOMIC_SEQ_CST);
	if (!n) {
		if (s->tok) s->tok->lpVtbl->Release(s->tok);
		prost(s);
		__atomic_sub_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	}
	return (ULONG)n;
}
static HRESULT sl_qi(Slicica *s, REFIID id, void **out) {
	if (!out) return E_POINTER;
	*out = 0;
	if (enak(id, &IID_IUnknown_) || enak(id, &IID_IInitializeWithStream_)) *out = &s->vIS;
	else if (enak(id, &IID_IThumbnailProvider_)) *out = &s->vTP;
	else return E_NOINTERFACE;
	sl_addref(s);
	return S_OK;
}
static HRESULT STDMETHODCALLTYPE sis_qi(IInitializeWithStream *t, REFIID id, void **o) { return sl_qi(SL_IS(t), id, o); }
static ULONG STDMETHODCALLTYPE sis_add(IInitializeWithStream *t) { return sl_addref(SL_IS(t)); }
static ULONG STDMETHODCALLTYPE sis_rel(IInitializeWithStream *t) { return sl_release(SL_IS(t)); }
static HRESULT STDMETHODCALLTYPE sis_init(IInitializeWithStream *t, IStream *st, DWORD m) {
	Slicica *s = SL_IS(t);
	if (!st) return E_INVALIDARG;
	if (s->tok) return 0x800704DF;
	s->tok = st;
	st->lpVtbl->AddRef(st);
	return S_OK;
}
static const IInitializeWithStreamVtbl vtSIS = {sis_qi, sis_add, sis_rel, sis_init};

typedef struct {
	HANDLE h;
	Buf *out;
} Branje;
static DWORD WINAPI beri(void *a) {
	Branje *r = a;
	unsigned char *t = nov(1 << 16);
	DWORD n = 0;
	if (!t) return 0;
	while (ReadFile(r->h, t, 1 << 16, &n, 0) && n)
		if (!buf_dodaj(r->out, t, n)) break;
	prost(t);
	return 0;
}

static HRESULT tga_v_bitmap(Buf *b, HBITMAP *out) {
	const unsigned char *h = b->p;
	if (b->n < 18 || h[2] != 2 || h[16] != 32) return E_FAIL;
	int w = h[12] | (h[13] << 8), ht = h[14] | (h[15] << 8);
	if (w <= 0 || ht <= 0 || b->n < 18 + (size_t)h[0] + (size_t)w * ht * 4) return E_FAIL;
	int zgoraj = (h[17] & 0x20) != 0;
	const unsigned char *px = h + 18 + h[0];
	BITMAPINFO bi;
	memset(&bi, 0, sizeof(bi));
	bi.bmiHeader.biSize = sizeof(BITMAPINFOHEADER);
	bi.bmiHeader.biWidth = w;
	bi.bmiHeader.biHeight = -ht;
	bi.bmiHeader.biPlanes = 1;
	bi.bmiHeader.biBitCount = 32;
	void *bits = 0;
	HBITMAP bm = CreateDIBSection(0, &bi, 0, &bits, 0, 0);
	if (!bm) return E_OUTOFMEMORY;
	for (int y = 0; y < ht; y++) {
		int sy = zgoraj ? y : ht - 1 - y;
		memcpy((unsigned char *)bits + (size_t)y * w * 4, px + (size_t)sy * w * 4, (size_t)w * 4);
	}
	*out = bm;
	return S_OK;
}

static HRESULT STDMETHODCALLTYPE tp_qi(IThumbnailProvider *t, REFIID id, void **o) { return sl_qi(SL_TP(t), id, o); }
static ULONG STDMETHODCALLTYPE tp_add(IThumbnailProvider *t) { return sl_addref(SL_TP(t)); }
static ULONG STDMETHODCALLTYPE tp_rel(IThumbnailProvider *t) { return sl_release(SL_TP(t)); }
static HRESULT STDMETHODCALLTYPE tp_get(IThumbnailProvider *t, UINT cx, HBITMAP *bm, DWORD *alfa) {
	Slicica *s = SL_TP(t);
	if (!bm || !alfa) return E_POINTER;
	*bm = 0;
	if (!s->tok) return E_UNEXPECTED;
	Buf in = {0}, out = {0};
	if (preberi(s->tok, (unsigned long long)najvec_mb() << 20, &in) != 0) {
		prost(in.p);
		return E_FAIL;
	}
	UINT size = cx < 16 ? 16 : (cx > 1024 ? 1024 : cx);
	WCHAR arg[40] = L"- - ";
	stevilo(arg, 40, size);
	Otrok o;
	memset(&o, 0, sizeof(o));
	if (!zazeni(arg, &o, 0)) {
		prost(in.p);
		return E_FAIL;
	}
	Pisanje w = {o.vpis, in.p, in.n};
	Branje r = {o.izpis, &out};
	HANDLE tw = CreateThread(0, 0, pisi, &w, 0, 0);
	HANDLE tr = CreateThread(0, 0, beri, &r, 0, 0);
	DWORD cakaj = WaitForSingleObject(o.proces, 45000), koda = 1;
	if (cakaj != 0) TerminateProcess(o.proces, 1);
	WaitForSingleObject(o.proces, 5000);
	GetExitCodeProcess(o.proces, &koda);
	if (tw) {
		WaitForSingleObject(tw, 5000);
		CloseHandle(tw);
	}
	if (tr) {
		WaitForSingleObject(tr, 5000);
		CloseHandle(tr);
	}
	if (w.h) CloseHandle(w.h);
	CloseHandle(o.izpis);
	CloseHandle(o.proces);
	if (o.opravilo) CloseHandle(o.opravilo);
	prost(in.p);
	HRESULT hr = E_FAIL;
	if (cakaj == 0 && koda == 0) hr = tga_v_bitmap(&out, bm);
	prost(out.p);
	if (hr == S_OK) *alfa = 2; // WTSAT_ARGB
	return hr;
}
static const IThumbnailProviderVtbl vtTP = {tp_qi, tp_add, tp_rel, tp_get};

static HRESULT nova_slicica(REFIID id, void **out) {
	Slicica *s = nov(sizeof(Slicica));
	if (!s) return E_OUTOFMEMORY;
	s->vIS = &vtSIS;
	s->vTP = &vtTP;
	s->refs = 1;
	__atomic_add_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	HRESULT hr = sl_qi(s, id, out);
	sl_release(s);
	return hr;
}

// =====================================================================================
// Tovarna razredov in izvozi

typedef struct {
	const IClassFactoryVtbl *v;
	int slicica;
} Tovarna;

static HRESULT STDMETHODCALLTYPE tv_qi(IClassFactory *t, REFIID id, void **o) {
	if (!o) return E_POINTER;
	*o = 0;
	if (!enak(id, &IID_IUnknown_) && !enak(id, &IID_IClassFactory_)) return E_NOINTERFACE;
	*o = t;
	return S_OK;
}
static ULONG STDMETHODCALLTYPE tv_add(IClassFactory *t) { return 2; }
static ULONG STDMETHODCALLTYPE tv_rel(IClassFactory *t) { return 1; }
static HRESULT STDMETHODCALLTYPE tv_create(IClassFactory *t, IUnknown *zunaj, REFIID id, void **o) {
	if (!o) return E_POINTER;
	*o = 0;
	if (zunaj) return CLASS_E_NOAGGREGATION;
	return ((Tovarna *)t)->slicica ? nova_slicica(id, o) : nov_predogled(id, o);
}
static HRESULT STDMETHODCALLTYPE tv_lock(IClassFactory *t, BOOL z) {
	if (z) __atomic_add_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	else __atomic_sub_fetch(&objekti, 1, __ATOMIC_SEQ_CST);
	return S_OK;
}
static const IClassFactoryVtbl vtTV = {tv_qi, tv_add, tv_rel, tv_create, tv_lock};
static Tovarna tovarna_predogled = {&vtTV, 0}, tovarna_slicica = {&vtTV, 1};

BOOL WINAPI DllMain(HINSTANCE h, DWORD razlog, void *r) {
	if (razlog == 1) {
		modul = h;
		DisableThreadLibraryCalls(h);
	}
	return 1;
}

HRESULT __stdcall DllGetClassObject(REFCLSID c, REFIID id, void **o) {
	if (!o) return E_POINTER;
	*o = 0;
	Tovarna *t = enak(c, &CLSID_Predogled) ? &tovarna_predogled : enak(c, &CLSID_Slicica) ? &tovarna_slicica : 0;
	if (!t) return CLASS_E_CLASSNOTAVAILABLE;
	return tv_qi((IClassFactory *)t, id, o);
}

HRESULT __stdcall DllCanUnloadNow(void) {
	if (objekti) return S_FALSE;
	UnregisterClassW(razred, modul);
	return S_OK;
}
