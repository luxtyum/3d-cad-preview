# 3D CAD Preview

Predogled in sličice CAD datotek v Raziskovalcu (Windows) z merami, najmanjšim surovcem in
podatki za razrez – brezplačno in odprtokodno (licenca MIT). Vmesnik je v 34 jezikih.

*[English](README.md)*

Projekt je razvil LUXTYUM (luxtyum.si) kot odprtokodno pobudo za širšo javnost.

## Prenos in namestitev

Namestitveni program `3D-CAD-Preview-<različica>-setup.exe` prenesi z
[Izdaje (Releases)](https://github.com/luxtyum/3d-cad-preview/releases) in ga zaženi.

- Skrbniške pravice niso potrebne; program se namesti samo za trenutnega uporabnika.
- Ob namestitvi izbereš jezik, vrste datotek in največjo velikost datoteke (program
  izmeri računalnik in predlaga velikost, ki se odpre v približno 10 s).
- Odstraniš ga v Nastavitvah → Aplikacije.
- Dokler namestitveni program ni podpisan, Windows ob zagonu pokaže opozorilo SmartScreen
  (»Več informacij« → »Vseeno zaženi«).
- Program se je prej imenoval »CAD predogled«; nova namestitev staro samodejno odstrani.

## Vrste datotek

| Vrsta | Končnice | Kaj se pokaže |
|---|---|---|
| STEP, IGES | .step .stp .igs .iges | 3D |
| ACIS | .sat .sab | 3D |
| Parasolid | .x_t .x_b | 3D |
| SolidWorks | .sldprt | 3D (če v datoteki ni 3D-telesa: shranjena slika) |
| CATIA V5 | .catpart | 3D iz prikazne mreže v datoteki, sicer shranjena slika |
| Pro/ENGINEER, Creo | .prt | Pro/ENGINEER do 2001 v 3D (tudi stisnjene datoteke do Release 20), Pro/ENGINEER 2000i–2001 s stisnjenimi deli in Creo: shranjena slika |
| 3D tisk, mreže | .stl .3mf .amf .obj | 3D z barvami |
| Risbe | .dxf .dwg | 2D z merjenjem, izborom kontur in podatki za razrez |

Pri vseh 3D modelih se izpiše najmanjši surovec (kvader ali valj, po oseh ali poševno)
z nastavljivim dodatkom. S klikom na ravno ploskev modela surovec leži na njej. Pri risbah
lahko nesklenjene konture skriješ z gumbom »Nesklenjene«, sklenjene pa zapolniš z
»Zapolni konture«. Datoteko, večjo od nastavljene meje, odpreš v podoknu z gumbom
»Vseeno odpri«. Enote: milimetri ali palci.

## Hitrost

Približni časi prvega odprtja (podokno Predogled) na procesorju AMD Ryzen 5 5600X
(6 jeder, 2020). Na starejših ali prenosnih procesorjih računaj 1,5- do 3-krat več.

| Vrsta | Velikost datoteke | Čas |
|---|---|---|
| STL, 3MF, AMF | do 1,5 MB | pod 0,3 s |
| DXF, DWG | do 0,7 MB | pod 1 s |
| CATIA V5 | do 2 MB | pod 0,3 s |
| Pro/ENGINEER | do 0,5 MB | pod 1 s |
| STEP, Parasolid, SolidWorks, ACIS – s hitrim jedrom* | do 1 MB | pod 1 s |
| | 1–5 MB | 1–3 s (izjemoma do 11 s) |
| | 80 MB | približno 45 s |
| STEP, Parasolid, SolidWorks, ACIS – brez hitrega jedra | 0,2 MB | približno 4 s |
| | 1 MB | 10–15 s |
| | 3 MB | približno 20 s |
| IGES | 0,2 MB | približno 2 s |
| | 0,5 MB | približno 5 s |
| | 7 MB | približno 55 s |
| | 100 MB | se ne odpre |

\* Hitro jedro program uporabi, če je na računalniku nameščen A3D STEP Preview; sicer
model prebere OCCT v WebAssembly (približno 7 s na MB).

Sličice imajo omejitev 45 s. Datoteke, večje od nastavljene največje velikosti
(privzeto 20 MB), program ne odpira.

## Zasebnost

Program ne pošilja ničesar po omrežju. Nastavitve so shranjene samo v registru
trenutnega uporabnika.

## Gradnja

Glej [GRADNJA.md](GRADNJA.md). Na kratko: `./gradi.sh` (Go 1.25, clang, lld, llvm-windres);
gradnja je ponovljiva bit za bitom.

## Preizkusi

```
go test ./...
vzorci/prenesi.sh && go test -run TestCATIAVzorci -v .   # 20 javnih modelov CATIA
```

V Windows najprej zaženi `./gradi.sh` (namestitev vgradi paket, ki ga ta zgradi).

## Licence in viri

- Naša izvorna koda: MIT ([LICENSE](LICENSE)), Copyright (c) 2026 LUXTYUM (luxtyum.si).
- STEP in IGES bere **Open CASCADE Technology** (https://dev.opencascade.org) prek
  occt-import-js, pod LGPL-2.1 z izjemo Open CASCADE. Knjižnico lahko zamenjate: svoj
  `occt.wasm` postavite v mapo programa ali ga zamenjajte v `assets/` in program zgradite
  znova (GRADNJA.md). Izvorna koda knjižnice je priložena vsaki izdaji.
- Bralnik DWG je naš, napisan po javni specifikaciji Open Design Alliance.
- Bralnik CATIA je napisan po javni specifikaciji projekta
  [cadmpeg](https://github.com/cadmpeg/cadmpeg) (CC-BY-4.0).
- Vse knjižnice in licence: mapa `licence/` (`TRETJE-OSEBE.txt`), GRADNJA.md in
  [docs/LICENCA.md](docs/LICENCA.md). Pravno obvestilo in blagovne znamke: [PRAVNO.md](PRAVNO.md).
- Prispevki: [CONTRIBUTING.md](CONTRIBUTING.md). Podpisovanje: [SIGNING.md](SIGNING.md).

## Code signing policy (podpisovanje kode)

Free code signing provided by SignPath.io, certificate by SignPath Foundation.
Vloge, kaj se podpiše in zasebnost: [SIGNING.md](SIGNING.md).

Razvoj: [docs/RAZVOJNA-NAVODILA.md](docs/RAZVOJNA-NAVODILA.md).

## Podpora

Če ti je projekt koristen, lahko njegov razvoj podpreš s kavo. Vsi prispevki so povsem
prostovoljni in se porabijo za razvoj in stroške projekta.

[☕ Buy Me a Coffee](https://buymeacoffee.com/luxtyum)
