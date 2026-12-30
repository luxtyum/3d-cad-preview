# 3D CAD Preview – navodila za Claude Code in agente

Ta dokument je izhodišče za vsako delo na projektu. Preberi ga v celoti, preden kaj
spremeniš. Podrobnosti so v povezanih dokumentih.

## 1. Kaj je projekt

**3D CAD Preview** je brezplačen odprtokoden program za Windows, ki v Raziskovalcu
prikaže predogled (podokno »Predogled«) in sličice CAD datotek, z merami, najmanjšim
surovcem in podatki za razrez. Razvija ga **LUXTYUM (luxtyum.si)** kot odprtokodno
pobudo za širšo javnost.

- Lastnik kode in imetnik pravic: LUXTYUM (luxtyum.si) – glej `NOTICE`.
- Različica: 1.5.3 (`main.go` → `version`, `namestitev/verzija.go`).
- Ime programa: **3D CAD Preview** (do 1.5.1 »CAD predogled«; nova namestitev staro
  odstrani v `odstraniStaro()`, `namestitev/main_windows.go`). Datoteke: `3dcadpreview.exe`,
  `3dcadpreview.dll`, namestitev `3D-CAD-Preview-<v>-setup.exe`.
- Jezik: `README.md` v angleščini, `README.sl.md` v slovenščini (oba vzdržuj skupaj).
  Komentarji v kodi, interna navodila in commiti so v **slovenščini**. Imena v kodi so
  slovenska ali angleška, kot je že v datoteki; ne prevajaj obstoječih imen.
- Obvezna pravila projekta: `docs/RAZVOJNA-NAVODILA.md` (namen, grafična podoba,
  licenca, prispevki, davki, seznam pred objavo). Pravno: `PRAVNO.md`.

## 2. Podprti formati

| Format | Končnice | Bralnik | Prikaz |
|---|---|---|---|
| STEP | .step .stp | `occt.go` (OCCT v WebAssembly) ali `native.go` (hitro jedro iz A3D, če je nameščeno) | 3D |
| IGES | .igs .iges | `occt.go` | 3D |
| ACIS | .sat .sab | `sat.go` (lasten) | 3D |
| Parasolid | .x_t .x_b | `xt.go` (lasten → STEP) | 3D |
| SolidWorks | .sldprt | `sw.go` (vsebnik + Parasolid, tudi v kosih po 1 MiB; če je telo dela prazno, telesa iz `FeatureBodies`) | 3D (sestavi .sldasm in risbe .slddrw niso registrirani, ker kažejo le shranjeno sliko) |
| CATIA V5 | .catpart | `catia.go` (prikazna mreža iz datoteke) | 3D, sicer shranjena slika |
| Pro/ENGINEER (Release 14 – 2001) | .prt | `proe.go` (besedilo; do Release 20 stisnjeno z LZW `compress`) | 3D, enota iz `@unit_arr` |
| Pro/E 2000i–2001 (stisnjeni deli `1f 9d 10`), Creo | .prt | `other.go` | shranjena slika (zapis ni javen) |
| STL, 3MF, AMF, OBJ | .stl .3mf .amf .obj | `load.go`, `threemf.go`, `amf.go`, `obj.go` | 3D z barvami (OBJ: barve oglišč, brez .mtl) |
| DXF, DWG | .dxf .dwg | `dxf.go`, `dwg*.go` (lasten bralnik DWG po specifikaciji ODA, R13–2018) | 2D, merjenje, izbor kontur, razrez, zapolnjevanje kontur |

Znane omejitve: 3 od 79 preizkušenih CATIA datotek uporabljajo drugačen zapis tabele
točk (oznaka `ff ff 02 00 01` z drugim načinom) in pokažejo samo sliko; Creo `kos.prt.5`
Windows vidi kot končnico `.5`.

## 3. Zgradba repozitorija

```
*.go                 program 3dcadpreview.exe (Go, en paket main)
  load.go            prepoznava formata (detect) in nalaganje (load)
  view.go, raster.go, scene.go, font.go   izris (lasten programski rasterizator, brez GPU)
  stock.go, cut.go, select.go, group.go   surovec, razrez, merjenje, izbor kontur
  face.go            surovec na kliknjeni ploskvi
  kretnje.go, rez.go kretnje na dotik (vrtenje po oseh, poravnava na ploskev) in prerez (samo brskalnik in Android)
  i18n.go            prevodi (T), enota mm/in (palci, ln)
  win.go, win_text.go   okno Windows, nastavitve v registru, besedilo prek GDI (CJK, hindi, taj)
  occt.go          vmesnik embind za occt.wasm; occt_wazero.go (Windows/Linux) ali occt_splet.go (brskalnik)
  zapis.go         ukazi za izris z grafičnim čipom (samo brskalnik in Android; riše web/izris.js)
  splet.go         vstop za brskalnik (GOOS=js): funkcije cadPredogled.* za web/
vticnik/             vtičnik za Raziskovalca (C, brez CRT): IPreviewHandler + IThumbnailProvider
namestitev/          namestitveni program (Go, Win32 GUI), embed paket.zip
prevodi/             kljuci.txt + <jezik>.txt (34 jezikov)
assets/              occt.wasm, xt_schema.inc, pisava
third_party/         wazero (s popravkom wazero-izjeme.patch), golang.org/x/sys
licence/             licence knjižnic, PRAVNO-OBVESTILO.txt, NOTICE.txt
vzorci/              catia.txt (20 javnih modelov za preizkus), prenesi.sh
docs/                RAZVOJNA-NAVODILA.md, LICENCA.md, GUIDE.md + NAVODILA.md (slikovna navodila),
                     slike/ (slike za README in navodila: izdelaj.sh, lastni modeli v slike/modeli)
web/                 preizkus v brskalniku: index.html, stran.js, delavec.js (delovna nit),
                     occt-gostitelj.js (embind iz occt.go v JS – spremembe vnašaj v oba);
                     web/gradi.sh → web/izhod (GitHub Pages: .github/workflows/stran.yml)
android/             preizkusna aplikacija za Android: WebView + web/ brez dovoljenj (README.md, gradi.sh → izhod/, različica v VERZIJA, izdaja z oznako android-<v>)
.github/             ISSUE_TEMPLATE (napaka, predlog; brez zaupnih CAD datotek), izdaja.yml (gradnja, opis iz CHANGELOG.md, SHA256SUMS.txt), preizkusi.yml
                     (gofmt, vet, test; značka v README), stran.yml (GitHub Pages), FUNDING.yml
```

Program `3dcadpreview.exe` ima načine:

- `3dcadpreview.exe - --view <hwnd>` – predogled v oknu (podatki na stdin, izpiše `ready`)
- `3dcadpreview.exe - - <velikost>` – sličica TGA na stdout
- `3dcadpreview.exe --slika <datoteka> <izhod.png> [š v]` – slika za preizkuse (deluje tudi v Linuxu)
- `3dcadpreview.exe --pripravi` – predpomnilnik prevedenih jeder WebAssembly

Namestitveni program: brez argumentov čarovnik; `/tiho [/jezik sl] [/formati step,dxf|vse] [/mb 20]
[/enota mm|in]` tiha namestitev (`namestitev/argumenti.go`, `tiho_windows.go`; koda 0/1/2, dnevnik
`%TEMP%\3D-CAD-Preview-setup.log`); `odstrani.exe /odstrani [/tiho]`. Manifest WinGet:
`winget/manifest.sh` (postopek v `winget/README.md`, oddaja samo s potrditvijo lastnika).

Vtičnik (`3dcadpreview.dll`, CLSID predogled `{99514F9C-9FBA-4845-B268-97B38369371F}`,
sličice `{07D9E7DA-DDCE-4F4C-BCEE-0E92C54B28F5}`) zažene `3dcadpreview.exe` iz svoje mape.

## 4. Gradnja in preizkusi

Potrebno: Go 1.25, clang + lld (`lld-link`, `llvm-dlltool`), `llvm-windres-18`, Python 3.

```sh
export GOTOOLCHAIN=local GOFLAGS=-mod=mod
go vet ./... && GOOS=windows go vet ./...
go test ./...                       # vsi preizkusi (nekateri preskočijo, če ni vzorcev)
                                    # v Windows najprej ./gradi.sh (namestitev vgradi paket.zip)
vzorci/prenesi.sh /tmp/vzc && CADP_VZORCI=/tmp/vzc go test -run TestCATIAVzorci -v .
./gradi.sh                          # → 3D-CAD-Preview-1.5.3-setup.exe (ponovljivo, bit za bitom)
go build -o /tmp/cad . && /tmp/cad --slika model.step /tmp/a.png 1000 560
```

Spremenljivke za preizkuse: `CADP_JEZIK=de` (jezik), `CADP_ENOTA=in` (palci),
`CADP_CACHE=/pot` (predpomnilnik jeder), `CADP_DEJANJA="k x y; c x y; v x0 y0 x1 y1; g n x y"`
(`--slika` ponovi klike: slike za navodila). Slike v `docs/slike` po spremembi prikaza
izdelaj znova: `docs/slike/izdelaj.sh /tmp/cad`. Podrobnosti gradnje knjižnic: `GRADNJA.md`.

## 5. Pravila za spremembe

1. **Vsaka sprememba mora pustiti `go test ./...` zelen** in `gofmt -l .` prazen.
   Za nov format ali popravek bralnika dodaj preizkus (tudi s pokvarjenimi datotekami;
   `load()` mora ujeti napako, nikoli se ne sme zrušiti ali obviseti).
2. **Prevodi:** vsako novo uporabniško besedilo pišeš kot `T("slovensko besedilo {1}", vrednost)`.
   Ključ dodaj na konec `prevodi/kljuci.txt` in prevod v **isto vrstico** vseh 33
   datotek `prevodi/<jezik>.txt`. `TestPrevodi` preveri število vrstic in oznake `{n}`.
   Ime programa »3D CAD Preview« se ne prevaja.
3. **Enote:** dolžine v mm izpisuj z `ln(mm)` in v predlogi piši `mm` – v načinu palcev
   `T` sam zamenja `mm` → `in`. Besedila, kjer `mm` pomeni enoto datoteke, so v
   `enotaDatoteke` (i18n.go).
4. **Barve (grafična podoba LUXTYUM):** `luxNavy #0D1726`, `luxGold #C9A24D`,
   `luxCyan #29C6E6` v `view.go`. V programu ni logotipov ali napisov LUXTYUM.
5. **Brez skrbnika:** namestitev piše samo v `HKCU` in `%LOCALAPPDATA%\Programs\3D CAD Preview`.
   Nastavitve: `HKCU\Software\3D CAD Preview` (Jezik, MaxMB, Enota, Koncnice, Besedilo*),
   izbire v predogledu: `HKCU\Software\AppDataLow\3D CAD Preview` (Temno, Robovi, Surovec,
   Najmanjsi, Dodatek, Palci, Odprte, Zapolni).
6. **Brez omrežja:** program ne pošilja ničesar po omrežju. Tega ne spreminjaj. Tudi preizkus v
   brskalniku (`web/`) datoteke ne pošilja nikamor; brez piškotkov, analitike in tujih skript.
7. **Tuje vsebine:** ne dodajaj v repozitorij CAD datotek neznanih avtorjev (npr. z
   GrabCAD, ki so samo za osebno rabo). Preizkusi jih prenesejo (`vzorci/`).
8. **Vzvratni inženiring:** formate razvozlavaj samo iz javne dokumentacije in javnih
   vzorčnih datotek. Nikoli ne razstavljaj, dekompiliraj ali uporabljaj kode
   komercialnih programov (SolidWorks, CATIA, Creo …) ali njihove zaupne dokumentacije.
   Vir vsake specifikacije navedi v `GRADNJA.md` ali `licence/`.
9. **Licence:** ne kopiraj kode z nezdružljivo licenco. Vsaka nova knjižnica gre v
   tabelo v `docs/LICENCA.md` in njena licenca v `licence/`.
10. **Commiti:** v slovenščini, kratko, kaj in zakaj. Ne objavljaj na GitHub in ne
    ustvarjaj izdaj brez potrditve lastnika (LUXTYUM).

## 6. Odprto (vrstni red po pomembnosti)

1. **Preizkus v Windows:** opravljeni preizkusi 1–8 (namestitev, nadgradnja, predogled,
   sličice, odstranitev, ročni preizkus uporabnika) so v `docs/PREIZKUS-WINDOWS.md`; preizkus 8
   (12. 12. 2026) je v pravem okolju uspel v celoti. Vsak nov paket preizkusi enako in
   rezultate dopiši tja.
   **Pozor:** ukazi, ki jih zaganja namizna aplikacija Claude (paket MSIX), pišejo in berejo
   **zasebno kopijo** `HKCU`. Namestitev, odstranitev in preverjanje registra zato zaganjaj v
   pravi lupini uporabnika (zavihek Terminal, `run_in_terminal`) ali jih opravi uporabnik;
   rezultati registra iz orodja Bash/PowerShell ne veljajo za Windows.
2. **Licenca:** naša koda je pod MIT (12. 12. 2026, `docs/LICENCA.md`); LibreDWG (GPL) je
   nadomeščen z lastnim bralnikom DWG. Ne dodajaj knjižnic pod GPL. Vsaka nova datoteka dobi glavo
   `SPDX-License-Identifier: MIT`. Ob vsaki izdaji priloži izvorno kodo occt-import-js + OCCT.
3. **Objava na GitHubu:** javni repozitorij `luxtyum/3d-cad-preview` z novo čisto zgodovino (polna zgodovina ostane samo lokalno v `koda/`; spremembe se v `objava-github/` prenesejo kot novi commiti), izdaje so
   **nepodpisane** (odločitev lastnika 13. 12. 2026): SignPath Foundation je prijavo zavrnil, ker
   projekt še ni dovolj znan (ponovna prijava, ko bo več zvezdic, omemb …); plačljiva možnost je
   Certum Open Source Code Signing. Windows ob zagonu opozori (SmartScreen); izdaji je priložen
   `SHA256SUMS.txt`. Korak SignPath v `izdaja.yml` ostane, brez skrivnosti se preskoči.
4. **Davki:** pred prejemanjem prispevkov (https://buymeacoffee.com/luxtyum) preveri
   davčno obravnavo pri računovodji oziroma FURS.
5. **Izboljšave:** preostale različice CATIA (3/79), hitrost STEP brez A3D (OCCT v
   WebAssembly je počasen: ~2 MB STEP v 10–18 s), zaokrožitve v SolidWorks (približne
   krpe), sestavi (.sldasm, .CATProduct) v 3D, robovi pri starem Pro/ENGINEER.

## 7. Kontrolni seznam pred izdajo

- [ ] `go test ./...` in `TestCATIAVzorci` zelena
- [ ] `./gradi.sh` dvakrat da enak .exe
- [ ] preizkus v Windows opravljen in zapisan
- [ ] različica povečana v `main.go` in `namestitev/verzija.go` (+ `vir.rc`, manifest)
- [ ] razdelek različice v `CHANGELOG.md` (novo, popravljeno, znane omejitve) – to je opis izdaje;
      brez njega se gradnja izdaje ustavi
- [ ] README.md (angl.) in README.sl.md (tudi »Znane omejitve«), PRAVNO.md, NOTICE, docs/LICENCA.md posodobljeni
- [ ] brez gesel, ključev in osebnih podatkov v repozitoriju
- [ ] izdaji priložena izvorna koda occt-import-js (commit iz GRADNJA.md) z Open CASCADE
- [ ] lastnik (LUXTYUM) je potrdil objavo
- [ ] izdaja se objavi **samo kot celota**: oznaka `v*` na točno tistem commitu, iz katerega je
      bil zgrajen in v Windows preizkušen paket; po gradnji preveri na GitHubu namestitveni
      program, `SHA256SUMS.txt` (enak GitHubovemu SHA-256), izvorno kodo LGPL in opis iz
      CHANGELOG; v opisu nobenih obljub o prihodnjih različicah
- [ ] če glavna veja prehiti zadnjo izdajo s spremembami programa, to pove opis zadnje izdaje
