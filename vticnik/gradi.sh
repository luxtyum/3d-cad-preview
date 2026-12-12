#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
# Prevede vtičnik za Windows x64 s clang in lld (brez Windows SDK in brez knjižnice C).
set -e
cd "$(dirname "$0")"
o=${1:-3dcadpreview.dll}
t=$(mktemp -d)
imp() { n=$1; shift; { echo "LIBRARY $n.dll"; echo EXPORTS; for f in "$@"; do echo "  $f"; done; } > $t/$n.def; llvm-dlltool -m i386:x86-64 -d $t/$n.def -l $t/$n.lib; }
imp kernel32 HeapAlloc HeapReAlloc HeapFree GetProcessHeap GetModuleFileNameW DisableThreadLibraryCalls CreatePipe SetHandleInformation CreateFileW CloseHandle WriteFile ReadFile CreateJobObjectW SetInformationJobObject AssignProcessToJobObject CreateProcessW ResumeThread TerminateProcess WaitForSingleObject GetExitCodeProcess CreateThread InitializeCriticalSection EnterCriticalSection LeaveCriticalSection DeleteCriticalSection
imp advapi32 RegOpenKeyExW RegQueryValueExW RegCloseKey
imp user32 RegisterClassW UnregisterClassW CreateWindowExW DestroyWindow DefWindowProcW SetWindowLongPtrW GetWindowLongPtrW FindWindowExW SetWindowPos MoveWindow SetParent InvalidateRect BeginPaint EndPaint FillRect DrawTextW GetClientRect SetTimer KillTimer PostMessageW SetFocus GetFocus LoadCursorW
imp gdi32 CreateSolidBrush DeleteObject SetBkMode SetTextColor CreateDIBSection
printf 'LIBRARY 3dcadpreview.dll\nEXPORTS\n  DllGetClassObject PRIVATE\n  DllCanUnloadNow PRIVATE\n' > $t/v.def
clang -target x86_64-pc-windows-msvc -O2 -Wall -Wno-unused-parameter -ffreestanding -fno-builtin -fno-stack-protector -mno-stack-arg-probe -c vticnik.c -o $t/v.obj
lld-link /nologo /dll /entry:DllMain /nodefaultlib /def:$t/v.def /out:$o /machine:x64 /brepro /opt:ref $t/v.obj $t/kernel32.lib $t/advapi32.lib $t/user32.lib $t/gdi32.lib
rm -rf $t
