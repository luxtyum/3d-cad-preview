#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
#
# Zgradi preizkus v brskalniku v mapo (privzeto web/izhod): predogled v WebAssembly,
# stran in vzorčne modele. Mapo objavi GitHub Pages (.github/workflows/stran.yml),
# isto vsebino lahko naložiš na luxtyum.si.
set -e
cd "$(dirname "$0")/.."
o=${1:-web/izhod}
rm -rf "$o"
mkdir -p "$o/vzorci"
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o "$o/cad.wasm" .
r=$(go env GOROOT)
cp "$r/lib/wasm/wasm_exec.js" "$o/" 2>/dev/null || cp "$r/misc/wasm/wasm_exec.js" "$o/"
cp web/index.html web/stran.js web/delavec.js web/occt-gostitelj.js web/izris.js assets/occt.wasm "$o/"
cp assets/DejaVuSansCondensed.ttf "$o/pisava.ttf"
cp docs/slike/ikona.png "$o/"
cp docs/slike/modeli/znak-luxtyum.3mf docs/slike/modeli/nosilec.stl docs/slike/modeli/zobnik.3mf \
   docs/slike/modeli/prirobnica.dxf docs/slike/modeli/ploscica.dxf "$o/vzorci/"
# NIST MBE PMI FTC-06, javna last (U.S. Government work), glej GRADNJA.md
cp namestitev/hitrost.stp "$o/vzorci/nist-ftc-06.stp"
cp LICENSE "$o/LICENSE.txt"
cp -r licence "$o/licence"
echo "$o: $(du -sh "$o" | cut -f1)"
