#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
# Prenese javne modele CATIA (vzorci/catia.txt) in Pro/ENGINEER (vzorci/proe.txt) v mapo (privzeto ../vzorci-catia).
# Potem: CADP_VZORCI=../vzorci-catia go test -run 'TestCATIAVzorci|TestProEVzorci' -v .
set -e
cd "$(dirname "$0")/.."
cilj=${1:-../vzorci-catia}
mkdir -p "$cilj"
grep -v '^#' vzorci/catia.txt | cut -d'|' -f1,2 | sort -u | while IFS='|' read -r repo zapis; do
	d="$cilj/$(echo "$repo" | tr / _)"
	if [ ! -d "$d/.git" ]; then git clone -q "https://github.com/$repo" "$d"; fi
	git -C "$d" checkout -q "$zapis"
done
# Pro/ENGINEER: repozitorij NIST je prevelik za kloniranje, zato samo izbrane datoteke.
grep -v '^#' vzorci/proe.txt | tr -d '\r' | cut -d'|' -f1,2,3 | while IFS='|' read -r repo zapis pot; do
	f="$cilj/nist-proe/$(echo "$pot" | tr / _)"
	mkdir -p "$cilj/nist-proe"
	[ -s "$f" ] || curl -sSfL -o "$f" "https://raw.githubusercontent.com/$repo/$zapis/$pot"
done
echo "$cilj"
