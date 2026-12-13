#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
#
# Slike za README in navodila iz lastnih modelov (docs/slike/modeli) in javnega vzorca
# NIST (namestitev/hitrost.stp). Program ponovi klike s CADP_DEJANJA (main.go).
#   go build -o /tmp/cad . && docs/slike/izdelaj.sh /tmp/cad
# raziskovalec.png (prva slika v README) ni iz tega skripta: posnetek okna Raziskovalca z
# vzorci iz modeli/ (podokno za krmarjenje prekrito, brez poti v naslovni vrstici), 1600 px.
set -e
cad=${1:?pot do zgrajenega programa}
cd "$(dirname "$0")"
m=modeli
for j in en sl; do
	mkdir -p $j
	export CADP_JEZIK=$j
	s() { "$cad" --slika "$1" "$j/$2.png" 1150 720; }
	s $m/znak-luxtyum.3mf znak
	s $m/nosilec.stl nosilec
	CADP_DEJANJA="k 700 395" s $m/nosilec.stl ploskev
	s ../../namestitev/hitrost.stp step
	s $m/zobnik.3mf zobnik
	SVETLO=1 POLNI=1 s $m/prirobnica.dxf prirobnica
	SVETLO=1 s $m/ploscica.dxf risba
	SVETLO=1 CADP_DEJANJA="k 261 177" s $m/ploscica.dxf mera
	SVETLO=1 CADP_DEJANJA="c 430 345; c 261 177" s $m/ploscica.dxf izbor
	SVETLO=1 CADP_DEJANJA="k 300 611" s $m/ploscica.dxf odprta
	SVETLO=1 CADP_DEJANJA="v 575 611 575 330; g 12 575 330; k 700 330" s $m/ploscica.dxf vrzel
done
# sličice (enake v vseh jezikih)
for f in znak-luxtyum.3mf nosilec.stl zobnik.3mf prirobnica.dxf ploscica.dxf; do
	SLICICA=1 "$cad" --slika $m/$f "slicica-${f%.*}.png"
done
SLICICA=1 "$cad" --slika ../../namestitev/hitrost.stp slicica-step.png
