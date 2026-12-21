# Licenca

Stanje 12. 12. 2026: naša koda je pod licenco **MIT** (LICENSE), imetnik pravic je
LUXTYUM (luxtyum.si). Odločitev je sprejel lastnik kode.

Do različice 1.5.1 je bil program pod GPL-3.0-or-later, ker je vseboval bralnik DWG iz
knjižnice LibreDWG. Ta je odstranjen in nadomeščen z lastnim bralnikom DWG (`dwg*.go`),
napisanim po javni specifikaciji Open Design Alliance. Izdaje do vključno 1.5.1 ostanejo
pod GPL-3.0-or-later.

MIT dovoljuje zasebno in komercialno rabo, spreminjanje in vgradnjo v druge sisteme;
ohraniti je treba avtorsko in licenčno obvestilo.

## Komponente in njihove licence

| Komponenta | Kje | Licenca | Združljivo z MIT za našo kodo |
|---|---|---|---|
| Naša koda (Go, C vtičnik, namestitev, prevodi) | koren, `vticnik/`, `namestitev/`, `prevodi/` | MIT | – |
| Lasten bralnik DWG (po specifikaciji ODA 5.4.1) | `dwg*.go` | MIT | – |
| occt-import-js / Open CASCADE (STEP, IGES) | `assets/occt.wasm` | LGPL-2.1 z izjemo OCCT | da, ob ohranjenih obvestilih in možnosti zamenjave knjižnice |
| wazero (z našim popravkom) | `third_party/` | Apache-2.0 | da (ohraniti NOTICE) |
| golang.org/x/sys | `third_party/` | BSD-3-Clause | da |
| Izvajalni del Go, `wasm_exec.js` (brskalnik, Android) | vgrajen ob gradnji | BSD-3-Clause | da |
| Shema Parasolid XT iz Poliakh/step-preview | `assets/xt_schema.inc` | MIT | da |
| Emscripten, musl, libc++ (izvajalni del v occt.wasm) | `assets/occt.wasm` | MIT / Apache-2.0 z izjemo LLVM | da |
| Pisava DejaVu | vgrajena | prosta (Bitstream Vera, Arev; uradna datoteka LICENSE) | da |
| Specifikacija CATIA (cadmpeg) | samo dokumentacija, koda ni uporabljena | CC-BY-4.0 | da (navedba vira) |

Knjižnice tretjih oseb ostanejo pod svojimi licencami; njihova obvestila so v `licence/`
(pregled: `licence/TRETJE-OSEBE.txt`). Pri LGPL (Open CASCADE v `assets/occt.wasm`) mora
ostati možnost zamenjave knjižnice: program uporabi `occt.wasm` iz svoje mape, če obstaja
(GRADNJA.md, »Zamenjava knjižnice Open CASCADE«). V aplikaciji za Android je `occt.wasm`
ločena datoteka v paketu: zamenjaš jo v `assets/`, zgradiš z `android/gradi.sh` in podpišeš s
svojim ključem. Aplikacija drugih knjižnic nima.

Ureditev po pravnem pregledu (12. 12. 2026, agent luxtyum-pravnik, ni odvetniško mnenje):
glave SPDX v vseh lastnih datotekah, oznaka spremembe v wazero, obvestila OCCT,
occt-import-js, Emscripten/musl, NOTICE wazero, PATENTS x/sys, popravljen pripis cadmpeg,
`LegalCopyright` v `vir.rc`, CONTRIBUTING.md, pripis SignPath, zamenljiv `occt.wasm`.

## Prostovoljni prispevki

Povezava https://buymeacoffee.com/luxtyum je v README in v `.github/FUNDING.yml`.
Prispevki niso prodaja licence. Pred prejemanjem nakazil preveri davčno obravnavo pri
računovodji oziroma FURS; prejemke podjetja je treba evidentirati.
