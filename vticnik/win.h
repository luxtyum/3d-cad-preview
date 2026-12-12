// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
// Najmanjši nabor deklaracij Win32 in COM za vtičnik (prevajanje brez Windows SDK).
#pragma once

typedef unsigned long long size_t;
typedef long long LONG_PTR;
typedef unsigned long long ULONG_PTR, UINT_PTR, WPARAM;
typedef long long LPARAM, LRESULT;
typedef int BOOL;
typedef unsigned char BYTE;
typedef unsigned short WCHAR;
typedef unsigned short WORD;
typedef unsigned long DWORD, ULONG;
typedef long LONG, HRESULT;
typedef unsigned int UINT;
typedef void *HANDLE, *HWND, *HINSTANCE, *HDC, *HBRUSH, *HBITMAP, *HKEY, *HCURSOR, *HICON, *HMENU, *HGDIOBJ;
typedef const WCHAR *LPCWSTR;
typedef WCHAR *LPWSTR;
typedef struct { DWORD a; WORD b, c; BYTE d[8]; } GUID;
typedef const GUID *REFIID, *REFCLSID;
typedef union { struct { DWORD lo; LONG hi; } s; long long QuadPart; } LARGE_INTEGER;
typedef struct { LONG left, top, right, bottom; } RECT;
typedef struct { LONG x, y; } POINT;
typedef struct { HWND hwnd; UINT message; WPARAM wParam; LPARAM lParam; DWORD time; POINT pt; DWORD priv; } MSG;

#define WINAPI __stdcall
#define CALLBACK __stdcall
#define STDMETHODCALLTYPE __stdcall
#define S_OK 0
#define S_FALSE 1
#define E_NOTIMPL ((HRESULT)0x80004001)
#define E_NOINTERFACE ((HRESULT)0x80004002)
#define E_POINTER ((HRESULT)0x80004003)
#define E_FAIL ((HRESULT)0x80004005)
#define E_UNEXPECTED ((HRESULT)0x8000FFFF)
#define E_OUTOFMEMORY ((HRESULT)0x8007000E)
#define E_INVALIDARG ((HRESULT)0x80070057)
#define CLASS_E_NOAGGREGATION ((HRESULT)0x80040110)
#define CLASS_E_CLASSNOTAVAILABLE ((HRESULT)0x80040111)
#define INFINITE 0xFFFFFFFF
#define INVALID_HANDLE_VALUE ((HANDLE)(LONG_PTR)-1)
#define HEAP_ZERO_MEMORY 8
#define HANDLE_FLAG_INHERIT 1
#define GENERIC_WRITE 0x40000000
#define OPEN_EXISTING 3
#define STARTF_USESTDHANDLES 0x100
#define CREATE_SUSPENDED 4
#define CREATE_NO_WINDOW 0x08000000
#define BELOW_NORMAL_PRIORITY_CLASS 0x4000
#define JOB_OBJECT_LIMIT_PROCESS_MEMORY 0x100
#define JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE 0x2000
#define HKEY_CURRENT_USER ((HKEY)(ULONG_PTR)0x80000001)
#define KEY_READ 0x20019
#define REG_SZ 1
#define REG_DWORD 4
#define GWLP_USERDATA (-21)
#define WM_SIZE 5
#define WM_SETFOCUS 7
#define WM_PAINT 15
#define WM_ERASEBKGND 20
#define WM_NCCREATE 0x81
#define WM_TIMER 0x113
#define WM_KEYDOWN 0x100
#define WM_LBUTTONUP 0x202
#define WS_CHILD 0x40000000
#define WS_VISIBLE 0x10000000
#define WS_TABSTOP 0x00010000
#define WS_CLIPCHILDREN 0x02000000
#define SWP_NOZORDER 4
#define SWP_NOACTIVATE 0x10
#define SWP_ASYNCWINDOWPOS 0x4000
#define DT_CENTER 1
#define DT_VCENTER 4
#define DT_WORDBREAK 0x10
#define DT_SINGLELINE 0x20
#define DT_CALCRECT 0x400
#define LOWORD(l) ((WORD)((ULONG_PTR)(l)&0xffff))
#define HIWORD(l) ((WORD)(((ULONG_PTR)(l) >> 16) & 0xffff))

typedef struct { DWORD nLength; void *lpSecurityDescriptor; BOOL bInheritHandle; } SECURITY_ATTRIBUTES;
typedef struct {
	DWORD cb; LPWSTR lpReserved, lpDesktop, lpTitle;
	DWORD dwX, dwY, dwXSize, dwYSize, dwXCountChars, dwYCountChars, dwFillAttribute, dwFlags;
	WORD wShowWindow, cbReserved2; BYTE *lpReserved2;
	HANDLE hStdInput, hStdOutput, hStdError;
} STARTUPINFOW;
typedef struct { HANDLE hProcess, hThread; DWORD dwProcessId, dwThreadId; } PROCESS_INFORMATION;
typedef struct {
	LARGE_INTEGER PerProcessUserTimeLimit, PerJobUserTimeLimit;
	DWORD LimitFlags; size_t MinimumWorkingSetSize, MaximumWorkingSetSize;
	DWORD ActiveProcessLimit; ULONG_PTR Affinity; DWORD PriorityClass, SchedulingClass;
} JOBOBJECT_BASIC_LIMIT_INFORMATION;
typedef struct { unsigned long long r[6]; } IO_COUNTERS;
typedef struct {
	JOBOBJECT_BASIC_LIMIT_INFORMATION BasicLimitInformation; IO_COUNTERS IoInfo;
	size_t ProcessMemoryLimit, JobMemoryLimit, PeakProcessMemoryUsed, PeakJobMemoryUsed;
} JOBOBJECT_EXTENDED_LIMIT_INFORMATION;
typedef struct { void *DebugInfo; LONG LockCount, RecursionCount; HANDLE OwningThread, LockSemaphore; ULONG_PTR SpinCount; } CRITICAL_SECTION;
typedef LRESULT(CALLBACK *WNDPROC)(HWND, UINT, WPARAM, LPARAM);
typedef struct { UINT style; WNDPROC lpfnWndProc; int cbClsExtra, cbWndExtra; HINSTANCE hInstance; HICON hIcon; HCURSOR hCursor; HBRUSH hbrBackground; LPCWSTR lpszMenuName, lpszClassName; } WNDCLASSW;
typedef struct { void *lpCreateParams; HINSTANCE hInstance; HMENU hMenu; HWND hwndParent; int cy, cx, y, x; LONG style; LPCWSTR lpszName, lpszClass; DWORD dwExStyle; } CREATESTRUCTW;
typedef struct { HDC hdc; BOOL fErase; RECT rcPaint; BOOL fRestore, fIncUpdate; BYTE rgbReserved[32]; } PAINTSTRUCT;
typedef struct { DWORD biSize; LONG biWidth, biHeight; WORD biPlanes, biBitCount; DWORD biCompression, biSizeImage; LONG biXPelsPerMeter, biYPelsPerMeter; DWORD biClrUsed, biClrImportant; } BITMAPINFOHEADER;
typedef struct { BITMAPINFOHEADER bmiHeader; DWORD bmiColors[1]; } BITMAPINFO;
typedef DWORD(WINAPI *THREADPROC)(void *);

#define IMP __declspec(dllimport)
IMP void *WINAPI HeapAlloc(HANDLE, DWORD, size_t);
IMP void *WINAPI HeapReAlloc(HANDLE, DWORD, void *, size_t);
IMP BOOL WINAPI HeapFree(HANDLE, DWORD, void *);
IMP HANDLE WINAPI GetProcessHeap(void);
IMP DWORD WINAPI GetModuleFileNameW(HINSTANCE, LPWSTR, DWORD);
IMP BOOL WINAPI DisableThreadLibraryCalls(HINSTANCE);
IMP BOOL WINAPI CreatePipe(HANDLE *, HANDLE *, SECURITY_ATTRIBUTES *, DWORD);
IMP BOOL WINAPI SetHandleInformation(HANDLE, DWORD, DWORD);
IMP HANDLE WINAPI CreateFileW(LPCWSTR, DWORD, DWORD, SECURITY_ATTRIBUTES *, DWORD, DWORD, HANDLE);
IMP BOOL WINAPI CloseHandle(HANDLE);
IMP BOOL WINAPI WriteFile(HANDLE, const void *, DWORD, DWORD *, void *);
IMP BOOL WINAPI ReadFile(HANDLE, void *, DWORD, DWORD *, void *);
IMP HANDLE WINAPI CreateJobObjectW(SECURITY_ATTRIBUTES *, LPCWSTR);
IMP BOOL WINAPI SetInformationJobObject(HANDLE, int, void *, DWORD);
IMP BOOL WINAPI AssignProcessToJobObject(HANDLE, HANDLE);
IMP BOOL WINAPI CreateProcessW(LPCWSTR, LPWSTR, SECURITY_ATTRIBUTES *, SECURITY_ATTRIBUTES *, BOOL, DWORD, void *, LPCWSTR, STARTUPINFOW *, PROCESS_INFORMATION *);
IMP DWORD WINAPI ResumeThread(HANDLE);
IMP BOOL WINAPI TerminateProcess(HANDLE, UINT);
IMP DWORD WINAPI WaitForSingleObject(HANDLE, DWORD);
IMP BOOL WINAPI GetExitCodeProcess(HANDLE, DWORD *);
IMP HANDLE WINAPI CreateThread(SECURITY_ATTRIBUTES *, size_t, THREADPROC, void *, DWORD, DWORD *);
IMP void WINAPI InitializeCriticalSection(CRITICAL_SECTION *);
IMP void WINAPI EnterCriticalSection(CRITICAL_SECTION *);
IMP void WINAPI LeaveCriticalSection(CRITICAL_SECTION *);
IMP void WINAPI DeleteCriticalSection(CRITICAL_SECTION *);
IMP LONG WINAPI RegOpenKeyExW(HKEY, LPCWSTR, DWORD, DWORD, HKEY *);
IMP LONG WINAPI RegQueryValueExW(HKEY, LPCWSTR, DWORD *, DWORD *, BYTE *, DWORD *);
IMP LONG WINAPI RegCloseKey(HKEY);
IMP WORD WINAPI RegisterClassW(const WNDCLASSW *);
IMP BOOL WINAPI UnregisterClassW(LPCWSTR, HINSTANCE);
IMP HWND WINAPI CreateWindowExW(DWORD, LPCWSTR, LPCWSTR, DWORD, int, int, int, int, HWND, HMENU, HINSTANCE, void *);
IMP BOOL WINAPI DestroyWindow(HWND);
IMP LRESULT WINAPI DefWindowProcW(HWND, UINT, WPARAM, LPARAM);
IMP LONG_PTR WINAPI SetWindowLongPtrW(HWND, int, LONG_PTR);
IMP LONG_PTR WINAPI GetWindowLongPtrW(HWND, int);
IMP HWND WINAPI FindWindowExW(HWND, HWND, LPCWSTR, LPCWSTR);
IMP BOOL WINAPI SetWindowPos(HWND, HWND, int, int, int, int, UINT);
IMP BOOL WINAPI MoveWindow(HWND, int, int, int, int, BOOL);
IMP HWND WINAPI SetParent(HWND, HWND);
IMP BOOL WINAPI InvalidateRect(HWND, const RECT *, BOOL);
IMP HDC WINAPI BeginPaint(HWND, PAINTSTRUCT *);
IMP BOOL WINAPI EndPaint(HWND, const PAINTSTRUCT *);
IMP int WINAPI FillRect(HDC, const RECT *, HBRUSH);
IMP int WINAPI DrawTextW(HDC, LPCWSTR, int, RECT *, UINT);
IMP BOOL WINAPI GetClientRect(HWND, RECT *);
IMP UINT_PTR WINAPI SetTimer(HWND, UINT_PTR, UINT, void *);
IMP BOOL WINAPI KillTimer(HWND, UINT_PTR);
IMP BOOL WINAPI PostMessageW(HWND, UINT, WPARAM, LPARAM);
IMP HWND WINAPI SetFocus(HWND);
IMP HWND WINAPI GetFocus(void);
IMP HCURSOR WINAPI LoadCursorW(HINSTANCE, LPCWSTR);
IMP HBRUSH WINAPI CreateSolidBrush(DWORD);
IMP BOOL WINAPI DeleteObject(HGDIOBJ);
IMP int WINAPI SetBkMode(HDC, int);
IMP DWORD WINAPI SetTextColor(HDC, DWORD);
IMP HBITMAP WINAPI CreateDIBSection(HDC, const BITMAPINFO *, UINT, void **, HANDLE, DWORD);

// ---- COM vmesniki (samo, kar uporabljamo; vrstni red metod je obvezen)
typedef struct IUnknown IUnknown;
typedef struct { HRESULT(STDMETHODCALLTYPE *QueryInterface)(IUnknown *, REFIID, void **); ULONG(STDMETHODCALLTYPE *AddRef)(IUnknown *); ULONG(STDMETHODCALLTYPE *Release)(IUnknown *); } IUnknownVtbl;
struct IUnknown { const IUnknownVtbl *lpVtbl; };

typedef struct IStream IStream;
typedef struct {
	HRESULT(STDMETHODCALLTYPE *QueryInterface)(IStream *, REFIID, void **);
	ULONG(STDMETHODCALLTYPE *AddRef)(IStream *);
	ULONG(STDMETHODCALLTYPE *Release)(IStream *);
	HRESULT(STDMETHODCALLTYPE *Read)(IStream *, void *, ULONG, ULONG *);
	HRESULT(STDMETHODCALLTYPE *Write)(IStream *, const void *, ULONG, ULONG *);
	HRESULT(STDMETHODCALLTYPE *Seek)(IStream *, LARGE_INTEGER, DWORD, void *);
	void *SetSize, *CopyTo, *Commit, *Revert, *LockRegion, *UnlockRegion;
	HRESULT(STDMETHODCALLTYPE *Stat)(IStream *, void *, DWORD);
	void *Clone;
} IStreamVtbl;
struct IStream { const IStreamVtbl *lpVtbl; };

typedef struct IPreviewHandlerFrame IPreviewHandlerFrame;
typedef struct {
	HRESULT(STDMETHODCALLTYPE *QueryInterface)(IPreviewHandlerFrame *, REFIID, void **);
	ULONG(STDMETHODCALLTYPE *AddRef)(IPreviewHandlerFrame *);
	ULONG(STDMETHODCALLTYPE *Release)(IPreviewHandlerFrame *);
	void *GetWindowContext;
	HRESULT(STDMETHODCALLTYPE *TranslateAccelerator)(IPreviewHandlerFrame *, MSG *);
} IPreviewHandlerFrameVtbl;
struct IPreviewHandlerFrame { const IPreviewHandlerFrameVtbl *lpVtbl; };

#define IFACE(N, ...) \
	typedef struct N N; \
	typedef struct { \
		HRESULT(STDMETHODCALLTYPE *QueryInterface)(N *, REFIID, void **); \
		ULONG(STDMETHODCALLTYPE *AddRef)(N *); \
		ULONG(STDMETHODCALLTYPE *Release)(N *); \
		__VA_ARGS__ \
	} N##Vtbl; \
	struct N { const N##Vtbl *lpVtbl; };

IFACE(IPreviewHandler,
      HRESULT(STDMETHODCALLTYPE *SetWindow)(IPreviewHandler *, HWND, const RECT *);
      HRESULT(STDMETHODCALLTYPE *SetRect)(IPreviewHandler *, const RECT *);
      HRESULT(STDMETHODCALLTYPE *DoPreview)(IPreviewHandler *);
      HRESULT(STDMETHODCALLTYPE *Unload)(IPreviewHandler *);
      HRESULT(STDMETHODCALLTYPE *SetFocus)(IPreviewHandler *);
      HRESULT(STDMETHODCALLTYPE *QueryFocus)(IPreviewHandler *, HWND *);
      HRESULT(STDMETHODCALLTYPE *TranslateAccelerator)(IPreviewHandler *, MSG *);)
IFACE(IInitializeWithStream, HRESULT(STDMETHODCALLTYPE *Initialize)(IInitializeWithStream *, IStream *, DWORD);)
IFACE(IObjectWithSite,
      HRESULT(STDMETHODCALLTYPE *SetSite)(IObjectWithSite *, IUnknown *);
      HRESULT(STDMETHODCALLTYPE *GetSite)(IObjectWithSite *, REFIID, void **);)
IFACE(IOleWindow,
      HRESULT(STDMETHODCALLTYPE *GetWindow)(IOleWindow *, HWND *);
      HRESULT(STDMETHODCALLTYPE *ContextSensitiveHelp)(IOleWindow *, BOOL);)
IFACE(IThumbnailProvider, HRESULT(STDMETHODCALLTYPE *GetThumbnail)(IThumbnailProvider *, UINT, HBITMAP *, DWORD *);)
IFACE(IClassFactory,
      HRESULT(STDMETHODCALLTYPE *CreateInstance)(IClassFactory *, IUnknown *, REFIID, void **);
      HRESULT(STDMETHODCALLTYPE *LockServer)(IClassFactory *, BOOL);)
