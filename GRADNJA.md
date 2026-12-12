# Gradnja programa 3D CAD Preview

Program: `GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o 3dcadpreview.exe .` (Go 1.25 ali novejši).

Uporabljene izvorne kode (GitHub, točna različica):

- tetratelabs/wazero 403749ff39e0dfbbee107d16f784595c16dfcae2, s popravkom `wazero-izjeme.patch`: ob vstopu v blok `try_table` se ne kopira cel sklad, ampak samo okvir funkcije.
- golang/sys 2008ee2ef3334d236dd298a485af97c9218181dd
- kovacsv/occt-import-js 41e470890ae0f9dc69ac50ffd5fc73e03576f4eb
- WebAssembly/binaryen 9db90750b6795d4bd6bac7ba15054634f5c17ffd

`assets/occt.wasm` je `dist/occt-import-js.wasm`, pretvorjen z
`wasm-opt --mvp-features --enable-exception-handling --enable-reference-types --enable-bulk-memory --enable-bulk-memory-opt --enable-sign-ext --enable-mutable-globals --enable-nontrapping-float-to-int --enable-multivalue --translate-to-exnref`.

DWG bere lasten bralnik (glej »Viri zapisov«); do različice 1.5.1 je bil to LibreDWG v
WebAssembly, ki je odstranjen.

Preizkusi: `go test .` (vzorci DWG v mapi `CADP_DWG`, privzeto `../Testni 3D/javni`).

`assets/xt_schema.inc` je `src/xt/xt_schema_data.inc` iz projekta Poliakh/step-preview (MIT).
Shema Parasolid XT (seznam razredov in polj) je zapisana tudi v glavi vsake datoteke `.x_t`
in v javnem opisu *Parasolid XT Format Reference* (Siemens); step-preview jo je povzel od tam.

## Zamenjava knjižnice Open CASCADE (LGPL-2.1 §6)

`assets/occt.wasm` (occt-import-js in Open CASCADE Technology) je pod LGPL-2.1 z izjemo
Open CASCADE. Uporabnik ga lahko zamenja s svojo ali spremenjeno gradnjo na dva načina:

1. brez ponovne gradnje: datoteko `occt.wasm` postavi v mapo programa
   (`%LOCALAPPDATA%\Programs\3D CAD Preview\occt.wasm`); program jo uporabi namesto
   vgrajene (`occtModule()` v `occt.go`). Po zamenjavi zaženi `3dcadpreview.exe --pripravi`;
2. zamenja `assets/occt.wasm` in program zgradi znova z `./gradi.sh`.

Vmesnik je izvoz `occt-import-js` (funkcije `ReadStepFile`, `ReadIgesFile` …), ki ga
`occt.go` kliče prek wazero. Vsaki izdaji na GitHubu se priloži izvorna koda
occt-import-js na zgornjem commitu skupaj z Open CASCADE, ki ga ta uporablja, in ukaz
`wasm-opt` od zgoraj.

## Izvor drugih gradiv

- **Ikona** `namestitev/ikona.ico`: narisana za ta projekt (barve LUXTYUM), brez predloge
  tujih ikon in brez logotipov proizvajalcev CAD programov.
- **Vzorci SolidWorks in CATIA za razvoj:** javni vzorci iz repozitorija
  [cadmpeg](https://github.com/cadmpeg/cadmpeg) (`corpus/sldprt`, `corpus/nist-pmi`) in
  NIST MBE PMI (javna last ZDA). Pri tem ni bila sprejeta nobena licenčna pogodba
  proizvajalca (EULA); programi SolidWorks in CATIA niso bili nameščeni.

## Namestitveni program (od 1.5)

`./gradi.sh` zgradi `3D-CAD-Preview-<verzija>-setup.exe`: program (Go), vtičnik
`vticnik/` (C, clang + lld-link, brez Windows SDK), ikono in manifest (`llvm-windres`).
Namestitev je za enega uporabnika v `%LOCALAPPDATA%\Programs\3D CAD Preview`, vse
nastavitve so v `HKCU`, zato skrbniške pravice niso potrebne. Prevodi so v `prevodi/`:
vrstica N v `<jezik>.txt` je prevod vrstice N v `kljuci.txt` (preveri `go test -run TestPrevodi`).
`namestitev/hitrost.stp` je vzorec NIST (javna last) za merjenje hitrosti ob namestitvi.

## Viri zapisov

- **Pro/ENGINEER (`proe.go`):** zapis je razbran iz javnih vzorcev NIST Engineering Design
  Model Repository (`usnistgov/engineering-design-models`, mapa `models/PTC`, javna last ZDA);
  izbor za preizkus je v `vzorci/proe.txt`. Stisnjene datoteke do Release 20 uporabljajo
  javni algoritem LZW programa Unix `compress` (format `.Z`). Programi PTC niso bili
  uporabljeni ne razstavljeni.
- **Wavefront OBJ (`obj.go`):** javni opis zapisa (Paul Bourke, »Object Files (.obj)«).
- **SolidWorks (`sw.go`):** zgradba vsebnika in delitev telesa Parasolid na stisnjene kose
  po 1 MiB (pred vsakim naslednjim kosom 4 + 4 bajte dolžin) ter telesa po značilkah
  (`FeatureBodies`) so razbrani iz vzorčnih datotek; zapis Parasolid po javni shemi
  (`assets/xt_schema.inc`). Program SolidWorks ni bil uporabljen ne razstavljen.
- **DWG (`dwgbits.go`, `dwgfile.go`, `dwg2007.go`, `dwghdr.go`, `dwgobj.go`, `dwgent.go`):**
  lasten bralnik, napisan samo po javni specifikaciji *Open Design Specification for .dwg
  files*, različica 5.4.1 (Open Design Alliance, prost prenos z opendesign.com). Besedilo
  specifikacije ni v repozitoriju. Kode LibreDWG, ODA ali Autodesk nismo uporabili.
  Kjer se vzorci razlikujejo od opisa, je to v kodi označeno »v vzorcih«: dolžina pri BLL
  ima vedno 3 bite, bit »vklopljen« pri sloju je obrnjen, barva iz knjige (0x4000) nima
  vrednosti RGB, od R2007 ni indeksa zunanje reference v tabelah, ime odseka R2007 ima
  dolžino v bajtih, podbloki pri razpakiranju R2007 se kopirajo rekurzivno po tabeli 5.10.1,
  nekateri pisalniki zapišejo rep zapisa razreda drugače (bralnik poišče naslednji razred).
  Preizkušeno na javnih vzorcih ACadSharp (MIT; R14, 2000, 2004, 2007, 2010, 2013, 2018)
  in NIST: rezultat je enak kot s prejšnjim bralnikom LibreDWG, ki je bil do 1.5.1
  (`dwg_test.go`, vzorci v `CADP_DWG`).
