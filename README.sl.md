<div align="center">

<img src="docs/slike/ikona.png" width="120" alt="3D CAD Preview">

# 3D CAD Preview za Raziskovalca Windows

**Doda predogled in sličice CAD datotek kar v Raziskovalca.<br>Izberi datoteko STEP, STL, DXF ali drugo podprto datoteko in jo poglej – brez ločenega CAD programa.**

3D modeli in risbe z merami, najmanjšim surovcem in podatki za razrez.

<a href="https://github.com/luxtyum/3d-cad-preview/releases/latest"><img src="https://img.shields.io/github/v/release/luxtyum/3d-cad-preview?filter=v*&label=prenos&color=C9A24D&style=for-the-badge" alt="Prenos"></a>
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0D1726?style=for-the-badge&logo=windows" alt="Windows 10 in 11">
<a href="LICENSE"><img src="https://img.shields.io/github/license/luxtyum/3d-cad-preview?label=licenca&color=29C6E6&style=for-the-badge" alt="Licenca MIT"></a>
<br>
<a href="https://github.com/luxtyum/3d-cad-preview/actions/workflows/preizkusi.yml"><img src="https://github.com/luxtyum/3d-cad-preview/actions/workflows/preizkusi.yml/badge.svg?branch=main" alt="Preizkusi"></a>
<a href="https://github.com/luxtyum/3d-cad-preview/actions/workflows/izdaja.yml"><img src="https://github.com/luxtyum/3d-cad-preview/actions/workflows/izdaja.yml/badge.svg" alt="Gradnja izdaje"></a>
<img src="https://img.shields.io/badge/jeziki-34-0D1726" alt="34 jezikov">
<img src="https://img.shields.io/badge/omre%C5%BEje-brez-0D1726" alt="Brez omrežja">
<img src="https://img.shields.io/badge/skrbni%C5%A1ke%20pravice-niso%20potrebne-0D1726" alt="Brez skrbniških pravic">
<a href="https://github.com/luxtyum/3d-cad-preview/releases"><img src="https://img.shields.io/github/downloads/luxtyum/3d-cad-preview/total?label=prenosi&color=0D1726" alt="Prenosi"></a>

<br>

<img src="docs/slike/raziskovalec.png" width="900" alt="Raziskovalec Windows z izbranim zobnikom 3MF in njegovim 3D predogledom z najmanjšim surovcem v podoknu Predogled">

**[▶ Preizkusi v brskalniku](https://luxtyum.github.io/3d-cad-preview/)** · *[English](README.md)* · [Navodila](docs/NAVODILA.md) · [Prenos](https://github.com/luxtyum/3d-cad-preview/releases/latest)

</div>

---

Izberi CAD datoteko v Raziskovalcu in **podokno Predogled** jo pokaže – zavrti jo, izmeri,
poglej, kakšen surovec potrebuješ zanjo. CAD programa ni treba imeti nameščenega. Sličice
pokažejo model v vseh pogledih map. Brezplačno in odprtokodno, izdelal
[LUXTYUM](https://luxtyum.si) za vse.

## Vsebina

- [Zmožnosti](#zmožnosti)
- [Galerija](#galerija)
- [Prenos in namestitev](#prenos-in-namestitev)
- [Vrste datotek](#vrste-datotek)
- [Uporaba](#uporaba)
- [Hitrost](#hitrost)
- [Znane omejitve](#znane-omejitve)
- [Aplikacija za Android](#aplikacija-za-android)
- [Zasebnost](#zasebnost)
- [Gradnja in preizkusi](#gradnja-in-preizkusi)
- [Licence in viri](#licence-in-viri)
- [Code signing policy (podpisovanje kode)](#code-signing-policy-podpisovanje-kode)
- [Podpora](#podpora)

## Zmožnosti

- Predogled in sličice v Raziskovalcu za **STEP, IGES, ACIS, Parasolid, SolidWorks,
  CATIA V5, Pro/ENGINEER, STL, 3MF, AMF, OBJ, DXF in DWG**.
- **Najmanjši surovec** za vsak 3D model: kvader ali valj, po oseh ali poševno, z
  nastavljivim dodatkom. Klik na ravno ploskev postavi surovec na to ploskev.
- **Risbe (DXF, DWG):** klik na črto jo izmeri, izbor kontur, dolžina reza, luknje,
  površina in masa jekla; **nesklenjene konture so označene** z rdečimi krogi.
- Barve iz datotek 3MF, AMF, OBJ in STL; temna in svetla tema; milimetri ali palci.
- **34 jezikov**, namestitev brez skrbniških pravic, po omrežju ne pošilja **ničesar**.
- Lastni bralniki za DWG, ACIS, Parasolid, SolidWorks, CATIA in Pro/ENGINEER – brez plačljivih
  knjižnic; STEP in IGES prek Open CASCADE.

## Galerija

<table>
<tr>
<td width="50%"><img src="docs/slike/sl/step.png" alt="Model STEP s surovcem"><br><sub><b>STEP</b> – javni preizkusni model NIST, kvader z dodatkom</sub></td>
<td width="50%"><img src="docs/slike/sl/zobnik.png" alt="Zobnik 3MF"><br><sub><b>3MF</b> – zobnik z najmanjšim valjem</sub></td>
</tr>
<tr>
<td><img src="docs/slike/sl/prirobnica.png" alt="Prirobnica DXF z zapolnjenimi konturami"><br><sub><b>DXF</b> – prirobnica: zapolnjene konture, luknje, dolžina reza, masa jekla</sub></td>
<td><img src="docs/slike/sl/odprta.png" alt="Risba DXF z nesklenjenimi konturami"><br><sub><b>DXF</b> – nesklenjene konture rdeče, izmerjena črta</sub></td>
</tr>
</table>

**Sličice** v vseh pogledih Raziskovalca:

<p>
<img src="docs/slike/slicica-znak-luxtyum.png" width="128" alt="sličica">
<img src="docs/slike/slicica-step.png" width="128" alt="sličica">
<img src="docs/slike/slicica-zobnik.png" width="128" alt="sličica">
<img src="docs/slike/slicica-nosilec.png" width="128" alt="sličica">
<img src="docs/slike/slicica-prirobnica.png" width="128" alt="sličica">
<img src="docs/slike/slicica-ploscica.png" width="128" alt="sličica">
</p>

Vse slike izriše program sam iz naših modelov ([`docs/slike`](docs/slike), skript
`izdelaj.sh`) in enega javnega preizkusnega modela NIST (javna last).

## Prenos in namestitev

1. Prenesi **`3D-CAD-Preview-<različica>-setup.exe`** z
   [Izdaje (Releases)](https://github.com/luxtyum/3d-cad-preview/releases/latest).
2. Zaženi ga in izberi jezik, vrste datotek in največjo velikost datoteke (program izmeri
   računalnik in predlaga velikost, ki se odpre v približno 10 s).
3. V Raziskovalcu vklopi podokno Predogled (**Pogled → Podokno za predogled** ali `Alt+P`)
   in izberi CAD datoteko.

- Skrbniške pravice niso potrebne; program se namesti samo za trenutnega uporabnika.
- Odstraniš ga v **Nastavitvah → Aplikacije**; prejšnji predogledi se vrnejo.
- Dokler namestitveni program ni podpisan, Windows ob zagonu pokaže opozorilo SmartScreen
  (»Več informacij« → »Vseeno zaženi«).
- **Preverjanje prenosa:** kontrolna vsota SHA-256 je v `SHA256SUMS.txt`, priloženi izdaji
  (od 1.5.2 naprej; GitHub jo pokaže tudi ob vsaki datoteki). V PowerShellu mora
  `Get-FileHash .\3D-CAD-Preview-<različica>-setup.exe -Algorithm SHA256` dati isto vrednost.
- Spremembe vsake različice: [CHANGELOG.md](CHANGELOG.md).

**Tiha namestitev** (od različice 1.5.3, za skripte in namestitev na več računalnikov): zaženi
namestitveni program s stikalom `/tiho`; okno se ne odpre. Neobvezne nastavitve:

```
3D-CAD-Preview-<različica>-setup.exe /tiho /jezik sl /formati step,iges,dxf,dwg /mb 50 /enota mm
```

| Stikalo | Pomen | Privzeto |
|---|---|---|
| `/jezik <koda>` | jezik: `sl`, `en`, `de` … (34 kod v [`prevodi/`](prevodi)) | kot prej, sicer jezik Windows |
| `/formati <seznam>` | vrste datotek: `step`, `iges`, `acis`, `parasolid`, `solidworks`, `catia`, `prt`, `stl`, `3mf`, `amf`, `obj`, `dxf`, `dwg` ali `vse` | kot prej, sicer vse |
| `/mb <1–500>` | največja velikost datoteke, ki se odpre samodejno | kot prej, sicer izmerjeno kot v čarovniku |
| `/enota mm\|in` | milimetri ali palci | kot prej, sicer mm |

Izhodna koda 0 pomeni uspeh, 1 napako pri namestitvi, 2 napačno stikalo; podrobnosti so v
`%TEMP%\3D-CAD-Preview-setup.log`. Tiha odstranitev:
`"%LOCALAPPDATA%\Programs\3D CAD Preview\odstrani.exe" /odstrani /tiho`.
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

## Uporaba

**[Navodila](docs/NAVODILA.md)** pokažejo vsak korak s slikami. Na kratko:

| | 3D modeli | Risbe (DXF, DWG) |
|---|---|---|
| Vlečenje | vrtenje | premik |
| Klik | surovec na ravni ploskvi | mera črte, loka ali kroga |
| Ctrl+klik / Ctrl+vlečenje | – | izbor kontur, surovec za izbor |
| Desni gumb | premik | premik |
| Kolešček | povečava | povečava |
| Dvoklik | začetni pogled | prilagodi risbo |

<p align="center">
<img src="docs/slike/sl/ploskev.png" width="45%" alt="Surovec na kliknjeni ploskvi">
<img src="docs/slike/sl/izbor.png" width="45%" alt="Izbrane konture s surovcem">
</p>

## Hitrost

Približni časi prvega odprtja (podokno Predogled) na procesorju AMD Ryzen 5 5600X
(6 jeder, 2020). Na starejših ali prenosnih procesorjih računaj 1,5- do 3-krat več.

<details>
<summary>Pokaži tabelo</summary>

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

</details>

Sličice imajo omejitev 45 s. Datotek, večjih od nastavljene največje velikosti
(privzeto 20 MB), program ne odpre samodejno; podokno ponudi »Vseeno odpri«.

## Znane omejitve

- **Velikost datoteke:** datoteke, večje od nastavljene meje (privzeto **20 MB**, v namestitvi
  do 500 MB), se ne odprejo samodejno; podokno ponudi »Vseeno odpri«. Sličice se ustavijo
  po 45 s.
- **Čas odpiranja:** STEP, IGES, Parasolid, SolidWorks in ACIS bere Open CASCADE v
  WebAssembly, približno 7 s na MB (veliko hitreje, če je nameščen A3D STEP Preview). Zelo
  velike datoteke IGES (okoli 100 MB) se ne odprejo. Glej [Hitrost](#hitrost).
- **Pravi 3D model:** STEP, IGES, ACIS, Parasolid, deli SolidWorks, deli CATIA V5 (prikazna
  mreža), Pro/ENGINEER do 2001, STL, 3MF, AMF, OBJ; DXF in DWG v 2D.
- **Samo slika, shranjena v datoteki:** Creo in Pro/ENGINEER 2000i–2001 s stisnjenimi deli,
  deli SolidWorks brez 3D telesa in nekaj datotek CATIA V5 (3 od 79 preizkušenih) z
  drugačno tabelo točk.
- **Ni podprto:** sestavi (.sldasm, .CATProduct) in risbe SolidWorks (.slddrw). Datoteke
  Creo s številko različice v končnici (`kos.prt.5`) Windows vidi kot `.5`.
- Zaokrožitve v SolidWorks so približne; stari modeli Pro/ENGINEER nimajo robov.
- Barve OBJ so samo barve oglišč (datoteke `.mtl` se ne berejo).
- Namestitveni program še ni podpisan (opozorilo SmartScreen).
- Tiha namestitev ne zažene Raziskovalca znova; po nadgradnji se novi predogled lahko pokaže
  šele po ponovnem zagonu Raziskovalca ali ponovni prijavi.
- Preizkus v brskalniku: brez kitajščine, japonščine, korejščine, hindijščine in tajščine
  (vgrajena pisava teh znakov nima) in brez hitrega jedra.

## Aplikacija za Android

<img src="docs/slike/sl/android.png" width="230" align="right" alt="3D CAD Preview na telefonu Android: zobnik 3MF z najmanjšim surovcem">

Isti pregledovalnik za telefone in tablice (Android 8.0 ali novejši): CAD datoteko odpreš iz
Datotek, Gmaila ali Drive z »Odpri s« ali »Deli« ali z gumbom **Odpri**. Iste vrste datotek,
mere, surovec in razrez.

| Kretnja | Učinek |
|---|---|
| 1 prst | vrti okoli sredine kosa (risbo premika) |
| 2 prsta | premik; skupaj ali narazen za povečavo |
| 3 prsti, premikaš enega | vrti okoli ene osi: levo-desno X, gor-dol Y, poševno Z |
| 4 prsti, premikaš enega | prerez po X, Y ali Z (iste smeri); zlati gumb ga izklopi |
| dvojni dotik ploskve | pogled pravokotno nanjo |
| trojni dotik | cel model |

- **Brez dovoljenj, tudi brez dostopa do omrežja** – datoteke ostanejo v napravi.
- `.apk` prenesi z [izdaj](https://github.com/luxtyum/3d-cad-preview/releases?q=android) in
  dovoli namestitev iz tega vira. V Google Play je ni.
- STEP, IGES, Parasolid, SolidWorks in ACIS potrebujejo posodobljen Android System WebView.

Izvorna koda in gradnja: [`android/`](android).

<br clear="right">

## Zasebnost

Program ne pošilja ničesar po omrežju; aplikacija za Android dovoljenja za omrežje sploh nima. Nastavitve so shranjene samo v registru
trenutnega uporabnika. [Preizkus v brskalniku](https://luxtyum.github.io/3d-cad-preview/)
odpre datoteko samo v brskalniku (isti program, preveden v WebAssembly); nič se ne naloži,
ni piškotkov ne analitike. Izvorna koda: [`web/`](web).

## Gradnja in preizkusi

Glej [GRADNJA.md](GRADNJA.md). Na kratko: `./gradi.sh` (Go 1.25, clang, lld, llvm-windres);
gradnja je ponovljiva bit za bitom.

```
go test ./...
vzorci/prenesi.sh && go test -run TestCATIAVzorci -v .   # 20 javnih modelov CATIA
```

V Windows najprej zaženi `./gradi.sh` (namestitev vgradi paket, ki ga ta zgradi).
Razvoj: [docs/RAZVOJNA-NAVODILA.md](docs/RAZVOJNA-NAVODILA.md).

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
- Prispevki: [CONTRIBUTING.md](CONTRIBUTING.md). Napake in predlogi:
  [Issues](https://github.com/luxtyum/3d-cad-preview/issues/new/choose) (ne prilagajte zaupnih
  CAD datotek). Varnostne težave prijavite zasebno, glej [SECURITY.md](SECURITY.md).

## Code signing policy (podpisovanje kode)

Namestitveni program zaenkrat **ni podpisan**, zato Windows ob prvem zagonu pokaže
opozorilo SmartScreen. Vsako izdajo iz te izvorne kode zgradi GitHub Actions, priložena je
kontrolna vsota SHA-256 namestitvenega programa (`SHA256SUMS.txt`). Vloge, gradnja in
zasebnost: [SIGNING.md](SIGNING.md).

## Podpora

Če ti je projekt koristen, lahko njegov razvoj podpreš s kavo. Vsi prispevki so povsem
prostovoljni in se porabijo za razvoj in stroške projekta.

<a href="https://buymeacoffee.com/luxtyum"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-podpora-C9A24D?style=for-the-badge&logo=buymeacoffee&logoColor=white" alt="Buy Me a Coffee"></a>

---

<div align="center"><sub>Izdelal <a href="https://luxtyum.si">LUXTYUM</a> · odprta koda za vse</sub></div>
