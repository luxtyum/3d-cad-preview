#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
# Zgradi namestitveni program 3D-CAD-Preview-<verzija>-setup.exe za Windows x64.
# Potrebno: Go 1.25, clang + lld (vtičnik), llvm-windres (ikona in manifest).
set -e
cd "$(dirname "$0")"
v=$(sed -n 's/^const verzija = "\(.*\)"/\1/p' namestitev/verzija.go)
o=${1:-3D-CAD-Preview-$v-setup.exe}
case "$o" in /*) ;; *) o="$PWD/$o" ;; esac
t=$(mktemp -d)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o $t/3dcadpreview.exe .
vticnik/gradi.sh $t/3dcadpreview.dll
mkdir -p $t/p/licence $t/p/prevodi $t/p/test
cp $t/3dcadpreview.exe $t/3dcadpreview.dll $t/p/
cp licence/* $t/p/licence/
cp prevodi/*.txt $t/p/prevodi/
cp namestitev/hitrost.stp $t/p/test/
(cd namestitev && llvm-windres-18 -O coff --target=pe-x86-64 -o rsrc_windows_amd64.syso vir.rc)
mkdir -p namestitev/vgrajeno
# Stalni čas v ZIP, da je gradnja ponovljiva.
python3 - "$t/p" namestitev/vgrajeno/paket.zip <<'P'
import os, sys, zipfile
src, out = sys.argv[1], sys.argv[2]
z = zipfile.ZipFile(out, 'w', zipfile.ZIP_DEFLATED, compresslevel=9)
for r, d, f in sorted(os.walk(src)):
    d.sort()
    for x in sorted(f):
        p = os.path.join(r, x)
        i = zipfile.ZipInfo(os.path.relpath(p, src).replace(os.sep, '/'), (2026, 1, 1, 0, 0, 0))
        i.compress_type = zipfile.ZIP_DEFLATED
        i.external_attr = 0o644 << 16
        z.writestr(i, open(p, 'rb').read())
z.close()
P
(cd namestitev && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o "$o" .)
rm -rf $t
echo "$o"
