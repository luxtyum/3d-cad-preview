# Preizkus v Windows – CAD predogled 1.5

Datum: 11.–12. 12. 2026. Preizkus poteka; dokument se dopolnjuje.

## Povzetek

**Dela:**
- nadgradnja 1.5 → 1.5.1 brez skrbnika, brez napak; SHA-256 se ujemata; založnik LUXTYUM
- `HKCU\Software\CAD predogled`: Jezik, MaxMB, Enota (mm), Koncnice (18)
- 159 odpiranj (16 končnic + .CATProduct, 30 datotek) – vsa uspešna, mere in surovec pravilni
- sličice v Raziskovalcu za vse 3D/2D formate; predogled se zažene ob izbiri datoteke
- jezika de in zh iz registra; vrnjeno na sl
- podokno Predogled (uporabnik potrdil 12. 12. 2026): 2D/3D, mere, surovec, gumbi,
  preklop mm/in, merjenje s klikom na črto v DXF – **vse deluje**

**Ne dela / težave:**
- stare sličice iz `thumbcache` ostanejo po zamenjavi ponudnika (A3D/1.4 → 1.5.1)
- STEP brez `jedro-step.exe` ~11 s/MB → nad ~4 MB preseže 45 s za sličico
- IGES vedno prek OCCT v WebAssembly (~6–8 s/MB)
- sestavi (.sldasm, .CATProduct), risbe in nov Creo: samo shranjena slika (znano)
- **odstranitev:** register počiščen in `.stl` vrnjen, a mapa programa (~241 MB) ostane cela
  (narekovaji v ukazu za `cmd.exe`, koda 123), `AppDataLow` ostane – **popravljeno v kodi**
- **procesi predogleda ostanejo** po uničenju okna gostitelja (3 od 5 brez okna) – **popravljeno v kodi**


**Še ni preizkušeno:** okno namestitve (izbire, merjenje hitrosti, drsnik), `.x_b`, `.sab`,
hindi in tajščina, odstranitev prek Nastavitve → Aplikacije.

## Sistem

- Windows 11 Pro 24H2, gradnja 26100.4652 (register `ProductName` napačno piše »Windows 10 Pro«, kar je pri Windows 11 običajno)
- Na računalniku so tudi AutoCAD 2025, SOLIDWORKS (deljene datoteke za sličice), KiCad, OpenSCAD

## Preizkušeni paket

- `CAD-predogled-1.5-namestitev.zip` (11. 12. 2026 06:59), v njem `CAD-predogled-1.5-namestitev.exe`
  (12 590 592 B, SHA-256 `506158A1C95370CE75FEC5480023721A99A87C691059C8BAAB44612A8121DF90`)
- Zip ima oznako prenosa iz interneta (`Zone.Identifier`, `ZoneId=3`).

**Paket je starejši od izvorne kode.** Zadnja commita (`12cee95` »Enota mm ali palci« in
`ec40b87`, 11. 12. 2026 23:45) sta nastala ~17 ur po gradnji zipa. Nameščeni `cadpredogled.exe`
ne vsebuje nizov `Enota`, `Palci` in `CADP_ENOTA`, vsebuje pa `CADP_JEZIK`, `Temno` in `Najmanjsi`.
Preizkušamo torej gradnjo **brez izbire mm/in**. Te funkcije s tem paketom ni mogoče preizkusiti.

## Stanje pred preizkusom (nič ni bilo odstranjeno)

| Program | Različica | Mesto | Opomba |
|---|---|---|---|
| A3D STEP Preview | 2.4.1 | `C:\Program Files\A3D\STEP Preview` (HKLM) | založnik »Unofficial build based on A3D STEP Thumbnails« |
| CAD predogled (stari) | 1.4 | `C:\Program Files\CAD predogled` (HKLM) | odstranitev prek `powershell -ExecutionPolicy Bypass odstrani.ps1` |
| CAD predogled | **1.5 že nameščen** | `%LOCALAPPDATA%\Programs\CAD predogled` (HKCU) | datoteke z dne 11. 12. 2026 06:59:46, `odstrani.exe` ima isti SHA-256 kot namestitveni program iz zipa |

Registracije za Raziskovalca:

- HKLM `{3B967527-…}` »A3D STEP 3D Preview« in `{AE41D446-…}` »A3D STEP Thumbnails« kažeta na
  `C:\Program Files\CAD predogled\step-preview-2.dll` / `stepthumb.dll` (dll iz 1.4, ne iz mape A3D),
  povezana s .step .stp .dxf .dwg .stl .sldprt .catpart .sat.
- HKCU `{99514F9C-…}` (predogled) in `{07D9E7DA-…}` (sličice) kažeta na `cadpredogled.dll` 1.5.
  HKCU ima prednost pred HKLM, zato Raziskovalec uporabi 1.5.
- `.sldprt`: predogled 1.5, sličica ostane SOLIDWORKS (`sldthumbnailprovider.dll`), ker 1.5 za
  .sldprt ne registrira sličic.
- `.stl`: pred 1.5 je bila v HKCU že sličica `{77257004-6F25-4521-B602-50ECC6EC62A6}` (shranjena v
  `prejsnje-nastavitve.json` za obnovitev ob odstranitvi).

`HKCU\Software\CAD predogled`: `Jezik=sl`, `MaxMB=20`, `Koncnice` (18 končnic), `Besedilo*` (4).
**Vrednosti `Enota` ni** (pričakovano za to gradnjo).
`HKCU\Software\AppDataLow\CAD predogled`: `Temno=0 Robovi=1 Surovec=0 Najmanjsi=1 Dodatek=0`.

Opombe za namestitveni program:

- Vnos za odstranitev: `Publisher` je »CAD predogled« (ne LUXTYUM), `URLInfoAbout` je samo
  `https://github.com/`.

## Rezultati

Preizkušamo **1.5.1** (`CAD-predogled-1.5.1-namestitev.zip`, koda `v1.5.1` = `efa4e41`).
Stari paket 1.5 ni bil uporabljen. 1.4 (Program Files) in A3D STEP Preview 2.4.1 sta med
preizkusom ostala nameščena; 1.5.1 se namešča čez obstoječo 1.5 (preizkus nadgradnje).

### Namestitev 1.5.1

- SHA-256 namestitvenega programa: `434c875de5ed0c2ebc2dea9a2a2d0dd4c1884bce5946b8eab713f821a9bbdc3c` – **ujema se**.
- Oznaka prenosa (`Zone.Identifier`, `ZoneId=3`) je bila kopirana z zipa na .exe, kot jo ob
  razpakiranju prenese Raziskovalec.
- **SmartScreen:** ob zagonu (`Start-Process`, 11. 12. 2026 23:57) se je zagnal `smartscreen.exe`,
  `Start-Process` pa je vrnil napako *»The operation was canceled by the user.«*
  Pričakovano: program ni podpisan. Uporabnik mora sam klikniti »Več informacij« → »Vseeno zaženi«.
  (Tudi ob namestitvi 1.5 ob 06:59 je bil zagnan SmartScreen.)
- Po kliku »Vseeno zaženi« je uporabnik namestitev opravil sam; izbir v oknu (jezik, kljukice,
  mm/in, predlagani MB, drsnik) zato nisem videl. **Te točke je treba ponoviti** (npr. ob
  preizkusu na čistem računalniku ali po odstranitvi).
- Nadgradnja 1.5 → 1.5.1 čez obstoječo namestitev: **uspela, brez sporočil o napakah.**
  Datoteke zamenjane 11. 12. 2026 23:58:18, predpomnilnik jeder ponovno pripravljen (23:58:07–17,
  dve datoteki 108 MB in 78 MB).
- SHA-256 nameščenega `cadpredogled.exe`: `43351157…0e9f0b` – **ujema se**;
  `odstrani.exe` je kopija namestitvenega programa (`434c875d…`).
- Vnos za odstranitev: različica 1.5.1, založnik »LUXTYUM (luxtyum.si)«, povezava
  `https://luxtyum.si` – popravek glede na 1.5 deluje.
- `HKCU\Software\CAD predogled`: `Jezik=sl`, `MaxMB=20`, **`Enota=mm`**, `Koncnice` (vseh 18).
  `MaxMB` je enak kot pred nadgradnjo (namestitev meri hitrost le, če vrednosti še ni).
- Registracije HKCU za predogled in sličice ostanejo na `cadpredogled.dll` 1.5.1.
- Takoj po namestitvi je Raziskovalec zagnal predogled (`cadpredogled.exe - --view <hwnd>`).
- `AppDataLow`: `Temno=1 Robovi=1 Surovec=1 Najmanjsi=1 Dodatek=0 Palci=0` (uporabnik je v
  predogledu vklopil temno ozadje in surovec; vrednost `Palci` obstaja).

### Odpiranje datotek z nameščenim `cadpredogled.exe` (1.5.1)

Datoteke iz uporabnikovih map (samo branje, nič spremenjeno, nič naloženo drugam). Vsaka
datoteka 3-krat v načinu `--slika` (izris pogleda 1000×560) in 3-krat v načinu sličice
`- - 256` (podatki na stdin, kot jih pošlje vtičnik). Časi so mediane, s ponovno zagnanim
procesom vsakič. Podrobna analiza časov: [ANALIZA-HITROSTI.md](ANALIZA-HITROSTI.md).

| Format | Velikost | Izris | Sličica | Prikaz | Opombe |
|---|---|---|---|---|---|
| STEP | 71 KB | 0,28 s | 0,32 s | 3D | |
| STEP (.stp) | 2,0 MB | 1,76 s | 1,87 s | 3D | mere 180×100×280, surovec 284×184×104 |
| STEP | 4,5 MB | 2,22 s | 2,20 s | 3D | mere 85×80,6×65, surovec 89×84×67, najmanjši poševno |
| SolidWorks | 203 KB | 0,30 s | 0,34 s | 3D | rdeče: »Približno prikazane zaokrožitve: 1« (znano) |
| SolidWorks | 2,3 MB | 0,39 s | 0,52 s | **samo shranjena slika** | »slika, shranjena v datoteki (3D-telesa ni v datoteki)« |
| DXF | 9 KB | 0,07 s | 0,14 s | 2D | mere, plošča 96×95, besedila, izvrtine |
| DWG | 10 KB | 0,34 s | 0,40 s | 2D | »Pozor: 1 nesklenjena kontura (rdeči krogi)«, rez 101,59 m, masa jekla |
| STL | 157 KB | 0,08 s | 0,13 s | 3D | »STL nima enote, računam v mm« |
| CATIA | 151 KB | 0,08 s | 0,16 s | 3D | surovec valj Ø55×14 |
| CATIA | 417 KB | 0,11 s | 0,15 s | 3D | surovec valj Ø264×92 |
| ACIS (.sat) | 184 KB | 0,29 s | 0,38 s | 3D | |

Vseh 66 zagonov je uspelo (izhodna koda 0, sličica TGA 256×256 = 262 162 B).
STEP odpira hitro jedro `jedro-step.exe`, ki ga namestitev prekopira iz že nameščenega
A3D STEP Preview (ni del paketa CAD predogled).

Opažanje pri preizkušanju (ni napaka programa): če se podatki na stdin pišejo prek .NET
`Process.StandardInput`, ta ob zapiranju doda oznako BOM in binarni formati vrnejo kodo 3.
Vtičnik piše s `WriteFile` neposredno, zato ga to ne zadeva.

Posnetki izrisa so v lokalni mapi preizkusa in **niso v repozitoriju** (modeli tretjih oseb).

### Vse končnice iz namestitve in sestavi

Namestitev registrira 18 končnic: .step .stp .igs .iges .sat .sab .x_t .x_b .stl .3mf .amf
.dxf .dwg .sldprt .sldasm .slddrw .catpart .prt. Dodatno je preizkušen .CATProduct (ni
registriran). Kjer Windows končnice ne bi prepoznal (`.prt.1` → `.prt`, `.igs` → `.iges`),
je bila v začasni mapi narejena kopija.

Javni vzorci s spleta (licenca MIT, Ansys; v repozitorij niso dodani):

| Datoteka | Repozitorij | Commit |
|---|---|---|
| `LONGBAR.x_t` (17 KB) | ansys/example-data `pymechanical/embedding/` | `a097ff9d` |
| `gingerbread.x_t` (1,1 MB) | ansys/example-data `pyaedt/oven/` | `42cb0848` |
| `bracket.iges` (556 KB) | ansys/example-data `geometry/` | `2a7ce6bf` |
| `implant_rod.sat` (3 KB) | ansys/example-data `pyaedt/mri/` | `574650c8` |
| `blockhole_M.x_t` (20 KB) | ansys/pyansys-geometry `tests/integration/files/import/Parasolid/` | `e1c3a21e` |
| `rci_std.x_t` (65 KB) | ansys/pyansys-geometry `tests/integration/files/` | `f82160dc` |

| Format | Velikost | Izris | Sličica | Prikaz | Opombe |
|---|---|---|---|---|---|
| IGES (.igs/.iges) | 611 KB | 5,1 s | 4,9 s | 3D | barve iz datoteke, surovec valj Ø38×12 |
| IGES (javni) | 556 KB | 3,40 s | 3,23 s | 3D | |
| Parasolid .x_t (javni) | 17 KB | 0,26 s | 0,21 s | 3D | model v metrih (10 m), pretvorba pravilna |
| Parasolid .x_t (javni) | 20 KB | 0,30 s | 0,25 s | 3D | v datoteki `2.5 0 0` → 2500 mm, pravilno |
| Parasolid .x_t (javni) | 65 KB | 0,41 s | 0,33 s | 3D | |
| Parasolid .x_t (javni) | 1,1 MB | 0,85 s | 0,85 s | 3D | |
| ACIS .sat (javni) | 3 KB | 0,25 s | 0,21 s | 3D | |
| 3MF | 150 KB | 0,19 s | 0,14 s | 3D | |
| 3MF | 168 KB | 0,18 s | 0,12 s | 3D | |
| AMF | 356 KB | 0,15 s | 0,11 s | 3D | |
| AMF | 2,7 MB | 0,27 s | 0,21 s | 3D | |
| SolidWorks sestav .sldasm | 257 KB | 0,17 s | 0,12 s | shranjena slika | »3D-telesa ni v datoteki« (pričakovano) |
| SolidWorks sestav .sldasm | 11,5 MB | 1,69 s | 1,62 s | shranjena slika | |
| SolidWorks risba .slddrw | 584 KB | 0,17 s | 0,13 s | shranjena slika risbe | |
| SolidWorks risba .slddrw | 745 KB | 0,15 s | 0,12 s | shranjena slika risbe | |
| Pro/ENGINEER 2000 (.prt) | 533 KB | 1,01 s | 0,58 s | 3D | |
| Pro/E Wildfire / Creo (.prt) | 1,5 MB | 0,14 s | 0,10 s | shranjena slika | »3D-zapis tega programa ni javen« |
| CATIA .CATProduct | 24 KB | 0,13 s | 0,09 s | shranjena slika | končnica ni registrirana |

Vseh 93 odpiranj je uspelo (izhodna koda 0). Sličice v Raziskovalcu so pravilne za .x_t,
.igs, .iges, .sat, Pro/E 2000; za Creo se pokaže shranjena slika.

**Ni preizkušeno:** `.x_b` (binarni Parasolid) in `.sab` (binarni ACIS). Javnih vzorcev z
jasno licenco ni bilo mogoče najti. `.x_b` se lahko izvozi iz SOLIDWORKS (»Shrani kot«
→ Parasolid *.x_b); `.sab` SOLIDWORKS ne izvaža.

### Sličice v Raziskovalcu (pogled »Velike ikone«)

V izvirni mapi (datoteke so bile v Raziskovalcu prikazane že pred 1.5.1):

| Datoteka | Sličica | Izvor |
|---|---|---|
| .sat, .step, .amf | siv 3D model | CAD predogled ✓ |
| .catpart (2×) | slika z modrim ozadjem | **stara sličica iz `thumbcache`** (ni naša) |
| .sldprt | rumena splošna ikona | SOLIDWORKS (`sldthumbnailprovider.dll`) – 1.5.1 sličic za .sldprt ne registrira |
| .prt.1 (Creo) | prazna ikona | znana omejitev: Windows vidi končnico `.1` |

Isti tip datotek, kopiran v novo mapo (Raziskovalec jih še ni videl): **.catpart, .stl, .dxf,
.dwg pokažejo sličico CAD predogleda**; .sldprt pokaže sliko SOLIDWORKS.

**Ugotovitev (nadgradnja):** Raziskovalec ob zamenjavi ponudnika sličic ne zavrže že
shranjenih sličic. Kdor je imel prej nameščen A3D, CAD predogled 1.4 ali kak drug ponudnik,
po namestitvi za že ogledane datoteke vidi stare sličice, dokler ne počisti predpomnilnika
(Čiščenje diska → »Sličice«). Predlog: namestitev naj to omeni ali ponudi brisanje
predpomnilnika sličic.

### Jeziki (nastavitev v registru)

`HKCU\Software\CAD predogled\Jezik` je bil nastavljen na `de`, nato na `zh`, vsakič s
ponovnim zagonom Raziskovalca, nato vrnjen na `sl` (preverjeno). Nameščeni
`cadpredogled.exe` brez spremenljivke `CADP_JEZIK` bere jezik iz registra:

- **de:** gumbi in besedila prevedeni (»Einpassen«, »Rohteil«, »Aufmaß 2 mm«,
  »Linie anklicken: messen«) – [posnetek](preizkus/jezik-de.png)
- **zh:** kitajski znaki pravilno izrisani, brez kvadratkov (»等轴测«, »毛坯«, »余量 2 mm«,
  »拖动：旋转«) – [posnetek](preizkus/jezik-zh.png)

Posnetka sta narejena z javnim modelom `rci_std.x_t` (Ansys, MIT). Hindi in tajščina še
nista preizkušena. Besedila v samem podoknu (okno drugega procesa) mora potrditi uporabnik.

### Podokno Predogled

Ob izbiri datoteke Raziskovalec zažene `prevhost.exe` → `cadpredogled.exe - --view <hwnd>`
(nov proces za vsako izbiro). Vsebine podokna orodje za preizkušanje ne more zajeti (okno
drugega procesa), zato je podokno pregledal uporabnik: prikaz 2D in 3D, mere, surovec,
gumbi, preklop mm/in in merjenje s klikom na črto v DXF **delujejo**.

Ob 00:17 sta tekla dva procesa predogleda, vsak za svoje odprto okno Raziskovalca; obe
okni za prikaz (`hwnd`) sta še obstajali, zato to ni zapuščen proces. Še preveriti: ali se
proces konča, ko se podokno zapre.

Ob odstranitvi (12. 12. 2026) je teklo **5 procesov** `cadpredogled.exe - --view`, vsi
otroci `prevhost.exe`. Pri treh okno za prikaz (`hwnd` iz ukazne vrstice) **ne obstaja več**
(`IsWindow` = false; najstarejši od 23:59, Raziskovalec je bil vmes ponovno zagnan ob 00:28),
proces pa še teče. **Napaka:** proces predogleda se ne konča, ko se uniči okno gostitelja.
Popravljeno z `varuh()` v `win.go` (glej Odstranitev).

### Odstranitev

Zagnano `odstrani.exe /odstrani` (enako kot `UninstallString` v Nastavitvah → Aplikacije).
Okno vpraša »Ali res želiš odstraniti CAD predogled?« (Da/Ne); uporabnik je kliknil **Da**.

| Kaj | Rezultat |
|---|---|
| `HKCU\Software\CAD predogled` | odstranjeno ✔ |
| `HKCU\…\Uninstall\CADPredogled` | odstranjeno ✔ |
| CLSID `{99514F9C…}`, `{07D9E7DA…}` v `HKCU\Software\Classes` | odstranjeno ✔ |
| vrednost v `PreviewHandlers` | odstranjena ✔ |
| registracije `shellex` (pred odstranitvijo 66) | 0 ✔ |
| `.stl` sličice → prejšnja vrednost `{77257004-6F25-4521-B602-50ECC6EC62A6}` | **vrnjena** ✔ |
| CAD predogled 1.4 in A3D STEP Preview 2.4.1 (HKLM, CLSID `{3B967527…}`, `{AE41D446…}`) | nedotaknjena ✔ |
| `HKCU\Software\AppDataLow\CAD predogled` (Temno, Robovi, …) | **ostane** ✗ |
| mapa `%LOCALAPPDATA%\Programs\CAD predogled` | **ostane cela** ✗ (vse datoteke, ~241 MB z `predpomnilnik\`) |
| procesi `cadpredogled.exe` (5) | **tečejo naprej** ✗ |

**Mapa ni bila pobrisana – vzrok najden.** `odstrani()` je zagnal
`exec.Command("cmd.exe", "/c", "ping … & rmdir /s /q \"<mapa>\"")`. Go notranje narekovaje
zapiše kot `\"`, česar `cmd.exe` ne razume: `rmdir` dobi pot `\"C:\…\CAD` in konča s kodo
**123** (neveljavno ime). Ponovljeno na preizkusni mapi s presledkom v imenu: z ukazno
vrstico, kot jo sestavi Go, koda 123 in mapa ostane; s surovo ukazno vrstico se pobriše.
Napaka se torej pokaže pri vsaki odstranitvi (pot vedno vsebuje »CAD predogled«), ne le v
okolju preizkusa. Poleg tega se je ukaz zagnal, ko je `odstrani.exe` še čakal na sporočilo
»odstranjen«, in nihče ni končal procesov, ki držijo `cadpredogled.exe` in `.dll`.

**Popravljeno v kodi** (12. 12. 2026):
- `namestitev/main_windows.go`, `odstrani()`: pobriše tudi `HKCU\Software\AppDataLow\CAD predogled`;
  konča `prevhost.exe`, `cadpredogled.exe`, `jedro-step.exe`; sam pobriše vse datoteke razen
  sebe (do 10 poskusov).
- `pobrisiMapo()`: `cmd.exe` dobi surovo ukazno vrstico (`SysProcAttr.CmdLine`) in se zažene
  šele po zadnjem sporočilu, tik pred koncem programa. Če je kaj ostalo zasedeno (npr.
  vtičnik v procesu sličic), isti `rmdir` počaka v `HKCU\…\RunOnce` (`CADPredogledOdstrani`)
  in se izvede ob naslednji prijavi; ob uspehu ga ukaz sam pobriše, nova namestitev pa ga
  vedno pobriše.
- Varovalo `jeMapaPrograma()`: datoteke se brišejo samo v `%LOCALAPPDATA%\Programs\CAD predogled`
  – `/odstrani`, zagnan iz druge mape (npr. Prenosi), ne sme pobrisati tuje mape.
- Obe ukazni vrstici (takojšnja in RunOnce) preizkušeni s `CreateProcess` na preizkusni mapi
  s presledkom: koda 0, mapa pobrisana, vrednost RunOnce odstranjena.
- `win.go`, `varuh()`: proces predogleda ima nit, ki ga konča (`os.Exit(0)`), ko se konča
  proces gostitelja (`prevhost.exe`, `WaitForSingleObject`) ali ko `IsWindow(gostitelj)`
  postane false (preverja vsako sekundo). Ne zanaša se na nit okna in `WM_DESTROY`, ki pri
  oknu drugega procesa očitno ni prišel.

**Preverjeno z Go 1.25.14** (windows/amd64, zip z go.dev, SHA-256 preverjen):
`gofmt` brez razlik (ne glede na CRLF iz `core.autocrlf`), `go vet ./...` za Windows in Linux
OK, `go test ./...` OK (`cadpredogled` 13 s; `namestitev` nima preizkusov in potrebuje
`vgrajeno/paket.zip` iz `gradi.sh` – za vet/test je bil začasno prazen). Oba programa se
prevedeta. `gradi.sh` (clang) ni bil zagnan, zato nov namestitveni paket še ni izdelan.

Preizkus varuha: preizkusni gostitelj (okno WinForms v svoji niti) zažene
`cadpredogled.exe - --view <hwnd>` z `blockhole_M.x_t`, prejme `ready`, nato:

| Primer | stara koda (HEAD) | nova koda |
|---|---|---|
| okno gostitelja zaprto normalno | – | proces končan v 16 ms, koda 0 |
| proces gostitelja nasilno končan | **teče naprej** (po 3 s še živ) | končan |

S tem je napaka iz preizkusa ponovljena in popravek potrjen.

Zakaj obstoječe preverjanje `IsWindow` v `WM_TIMER` ni delovalo, ni ugotovljeno (procesi so
bili že ustavljeni); najverjetneje je bilo z gostiteljem uničeno tudi naše okno in z njim
časovnik, `WM_QUIT` pa ni prišel.

**Ročno čiščenje po odstranitvi (z dovoljenjem uporabnika):** ustavljenih 5 procesov
`cadpredogled.exe`; `Remove-Item` je nato odpovedal pri `cadpredogled.dll` (»Access … is
denied«), ker je bil vtičnik še naložen v dveh procesih `prevhost.exe`. Po ustavitvi obeh
`prevhost.exe` se je mapa pobrisala. Pobrisan tudi `HKCU\Software\AppDataLow\CAD predogled`.
To potrjuje predlog 1: odstranitev mora pred brisanjem končati `prevhost.exe`.

---

# Preizkus 2 – popravljena različica (12. 12. 2026)

Preizkušena koda: commit `b00c45c` (popravek odstranitve in procesov predogleda) na `main`
(`1e2e04f`). Isti računalnik (Windows 11 Pro 24H2 26100.4652).

## Gradnja

- Go 1.25.14 (zip z go.dev) in LLVM 23.1.7 (prenosni arhiv z GitHuba), oba v
  `%USERPROFILE%\sdk`, brez skrbnika; SHA-256 obeh preverjen.
- `gradi.sh` v Git Bash: potreboval je `MSYS2_ARG_CONV_EXCL` za stikala `lld-link`
  (`/dll`, `/out:` …), `TMPDIR` v obliki `C:/…` in ime `llvm-windres-18` (ovoj).
- **Gradnja iz izvlečka s `core.autocrlf=true` je napačna:** prevodi, licence in vgrajena
  besedila dobijo CRLF (49 od 50 datotek v paketu drugačnih). Za izdajo vedno gradi iz
  čistega klona z `core.autocrlf=false`. Iz takega klona: 48/50 datotek enakih kot v 1.5.1;
  razlikujeta se `cadpredogled.exe` (popravek) in `cadpredogled.dll` (clang 23 namesto 18,
  koda enaka).
- Dve gradnji zapored: enak paket bit za bitom (`3fd2623e…`).
- Izdani `cadpredogled.exe` 1.5.1 je bil zgrajen z Go 1.25.1 iz drevesa z neshranjenimi
  spremembami (`go version -m`: `+dirty`, commit `5fc9a1e`), zato ga iz oznake `v1.5.1` ni
  mogoče ponoviti bit za bitom. Za izdaje: graditi iz čiste oznake in zapisati različico Go.

## Namestitev prek okna (uporabnik)

Brez napak. Zadnja stran: »Namestitev je končana.« z izbirami »Znova zaženi Raziskovalca
(priporočeno)«, »Znova zaženi računalnik«, »Ne zdaj«. Register: Jezik=sl, MaxMB=20,
Enota=mm, 18 končnic. Kontrolniki okna niso dostopni prek UI Automation (vsi so »Pane« brez
imen), zato prejšnjih strani (izbira jezika, kljukice, drsnik) ni bilo mogoče zapisati
samodejno.

## Jeziki: hindijščina in tajščina

Slika `--slika` (`docs/preizkus/jezik-hi.png`, `jezik-th.png`) in podokno Predogled v
Raziskovalcu (potrdil uporabnik): besedila berljiva, brez kvadratkov.

## Procesi predogleda (popravek `varuh()`)

- V Raziskovalcu: proces predogleda (starš `prevhost.exe`) se je po ponovnem zagonu
  Raziskovalca končal sam, `prevhost.exe` je ostal živ – prav ta primer je v preizkusu 1
  puščal procese.
- Preizkusni gostitelj z nameščenim programom: zaprto okno → konec; nasilno končan
  gostitelj → konec (stara koda v istem preizkusu teče naprej).

## Cikel namestitev → preizkus → odstranitev (samodejno)

Namestitev brez okna s preizkusno kopijo namestitve (le klic `namesti()`, zgrajena izven
repozitorija), `odstrani.exe` zamenjan s pravim paketom preizkus 2.

| Korak | Rezultat |
|---|---|
| namestitev | koda 0 v 17 s; 67 registracij, nastavitve, vnos 1.5.1 / LUXTYUM |
| sličice prek `IInitializeWithStream` + `IThumbnailProvider` (prava DLL) | .catpart .dwg .dxf .iges .igs .prt .sat .stl .x_t – vse 256×256, pravilne (33 ms – 4,7 s; IGES najpočasnejši) |
| predogled: zaprto okno / ubit gostitelj | proces se konča v obeh primerih |
| odstranitev `/odstrani /tiho` | koda 0 v 0,8 s; register takoj počiščen, `.stl` vrnjen na `{77257004…}`, mapa pobrisana po ~3 s, RunOnce prazen |
| odstranitev, ko drug proces drži `cadpredogled.dll` | koda 0 v 3,3 s; register počiščen; v mapi ostane samo `cadpredogled.dll`; v RunOnce `cmd.exe /d /c rmdir /s /q "…\CAD predogled"`; ta ukaz (kot ob prijavi) mapo pobriše, koda 0 |
| A3D po odstranitvi | `.step`/`.stp` spet kažeta na A3D, `.sldprt` na SOLIDWORKS |

Opomba: `IShellItemImageFactory::GetImage` iz procesa, ki ni Raziskovalec, vrne
`0x80040154` za vse vrste; neposredno ustvarjanje razreda deluje. To je omejitev načina
preizkusa (izolacija sličic v lupini), ne napaka – v preizkusu 1 so sličice v Raziskovalcu delale.

## Nastavitve → Aplikacije in »Programi in funkcije« (odprto)

1. **CAD predogled 1.4 je bil po pomoti odstranjen** (uporabnik je v Nastavitvah kliknil
   napačen vnos; sporočilo »Odstranjeno. Pritisni Enter za konec:« je iz `odstrani.ps1` 1.4).
   Oba programa sta v Nastavitvah imela isto ime »CAD predogled«. A3D je ostal nedotaknjen.
2. **Nastavitve so kazale zastarel seznam:** po odstranitvi 1.4 še vedno vnos »1.4«, vnosa
   1.5.1 pa ne; po ponovni namestitvi ga ni bilo niti v Nastavitvah niti v oknu »Programi in
   funkcije« (okno je kazalo 141 programov, lupina pa jih vrne 143 in vnos »CAD predogled |
   LUXTYUM | 270 MB« vsebuje). Verjeten vzrok: 1.4 (HKLM) in 1.5.x (HKCU) uporabljata isto ime
   ključa `Uninstall\CADPredogled`. **Predlog:** novo ime ključa (npr. `CADPredogled-LUXTYUM`),
   ob namestitvi pobrisati stari ključ.
3. Ena odstranitev prek Nastavitev (08:59) je pustila register in pobrisala mapo, brez
   kakršnegakoli okna; ena prek Win+R je pokazala vprašanje in sporočilo, a ni spremenila
   ničesar. Nadzor procesov (poizvedba vsakih ~150 ms + čas poizvedbe) `odstrani.exe` v drugem
   primeru ni zaznal. **Vzrok ni pojasnjen.** Ista koda, zagnana neposredno, deluje vsakič
   (zgoraj). Ponoviti z orodjem, ki zanesljivo beleži zagone (npr. Process Monitor), ko se
   seznam v Nastavitvah osveži.
4. Vnos nima `InstallDate`; Nastavitve so pokazale datum 11. 12. 2026 in 448 MB (vnos pravi
   ~271 MB). Predlog: zapisati `InstallDate` (yyyymmdd).

## Še ni preizkušeno

Izbire v oknu namestitve (kljukice, drsnik, predlagani MB – uporabnik ni sporočil),
`.x_b`, `.sab`, odstranitev prek Nastavitev z zanesljivim beleženjem.

# Preizkus 3 – Pro/ENGINEER in brez .sldasm/.slddrw (12. 12. 2026)

Paket `namestitev-preizkus3/CAD-predogled-1.5.1-preizkus3-namestitev.exe`, zgrajen z
`gradi.sh` iz čistega klona (`core.autocrlf=false`) na commitu `1333413`. Dve gradnji
zapored: enak paket bit za bitom (`ffbd1aa3…`). Prisotna na računalniku: A3D STEP Preview
(namestitev je prepisala `step-mesh.exe` kot `jedro-step.exe`); CAD predogled 1.4 ni več
nameščen (glej preizkus 2).

## Namestitev in nadgradnja (brez okna, preizkusna kopija `namesti()` kot v preizkusu 2)

| Korak | Rezultat |
|---|---|
| sveža namestitev (prej nič nameščeno) | koda 0 v 13 s; 16 končnic, `.sldprt` samo podokno; `.sldasm`, `.slddrw` brez naših registracij |
| nadgradnja čez nameščeno (paket s popravkom `1333413`) | koda 0 v 1 s; `cadpredogled.exe` zamenjan, nastavitve in registracije ostanejo |
| ponovni zagon Raziskovalca | brez napak, ni preostalih procesov `cadpredogled` |

Opomba: pod `.sldasm\shellex` in `.slddrw\shellex` ostaneta ključa predogleda s prazno
vrednostjo (ostanek prejšnje namestitve in odstranitve); prazna vrednost ne pomeni nobenega
obdelovalca. Jezik pri namestitvi brez okna je `en` (privzeto, okno ni bilo prikazano).

## Sličice (`IInitializeWithStream` + `IThumbnailProvider`, nameščena DLL) in predogled (`--slika`)

| Datoteka | Sličica | `--slika` |
|---|---|---|
| .3mf .catpart .dxf .stl .step .sat .x_t .sab | 256×256, 28–234 ms | 33–147 ms |
| .dwg | 256×256, 264 ms | 234 ms |
| .stp (bracket, 0,6 MB) | 632 ms | 587 ms |
| .iges / .igs (0,6 MB) | 2,9 s / 4,6 s | 2,8 s / 4,5 s |
| .x_b (Karman) | 1,9 s | 2,0 s |
| .sldprt (2JZ flange) | ni registrirano | 215 ms |
| Pro/E Release 18/20 (tol_box1, part_square_4in, punch_2000_rnd, bolt) | 256×256, 43–83 ms | 67–157 ms, mere pravilne (palci → mm) |
| Pro/E 2000 (proe2000.prt, nestisnjen) | 442 ms | 813 ms |
| Creo bracket.prt.1 | shranjena slika, 33 ms | 40 ms |
| Pro/E 2000i–2001 (gear_8, NIST kocka, roka) | ni sličice (0x80004005) | sporočilo »ni shranjene slike, 3D-zapis ni javen« |

**Najdena in popravljena napaka:** vijak NIST `zlevel/bolt` je imel čez model dolg klin
(86 mm namesto Ø12,9 mm). Pomožna ravnina je imela nezaprto zanko robov, ki je zašla na
drugo ploskev. Popravek `1333413`: zanka velja le, če se zapre po robovih iste ploskve. Na
45 vzorcih NIST Pro/E se spremenijo le trije vijaki (`bolt`, `clamp_bolt`, `clmp_blt`), vsi
zdaj okrogli in pravih dolžin (3,5 / 4 / 4,5 in).

Odstranitev ni bila preizkušena (čaka na dovoljenje). Okno namestitve (kljukice, jezik)
ni bilo preizkušeno.

# Preizkus 4 – odziv uporabnika na preizkus 3 (12. 12. 2026)

Paket `namestitev-preizkus4/CAD-predogled-1.5.1-preizkus4-namestitev.exe` iz čistega klona
na commitu `2f231ce`; dve gradnji enaki (`82b7e9d4…`). Nadgradnja čez preizkus 3 brez okna
(jezik `sl`): koda 0 v 2 s; zaklenjena `cadpredogled.exe`/`.dll` (odprt predogled v
Raziskovalcu) sta preimenovana v `*.old`, kot predvideva namestitev.

| Zahteva uporabnika | Rezultat |
|---|---|
| manjka .obj | registriran (predogled + sličica); OBJ iz Fillet Roller.STL: sličica 45 ms, `--slika` 70 ms |
| nekateri .sldprt le slika | Canopy (Parasolid v kosih po 1 MiB): 3D v 1,5 s; Karman (telesa v `FeatureBodies`): 3D v 3,6 s z opombo; drugi nespremenjeni |
| gumb za datoteke nad mejo | preizkusni gostitelj predogleda, MaxMB začasno 1 (vrnjen na 20): sporočilo in zlat gumb »Vseeno odpri«, po Enter pogled v 0,1 s, model se prikaže |
| surovec na kliknjeni ploskvi | preizkus `TestSurovecNaPloskvi`; na bracket_v1_1.stp obarvana cela ploskev, kvader 95 × 55 × 44 mm |
| DXF: nesklenjene konture na izbiro | gumb »Nesklenjene« (preizkus v `TestRazrez`), izbira se shrani v `Odprte` |
| ime programa pri namestitvi | ostane »CAD predogled«, v vseh jezikih enako (odločitev lastnika, LUXTYUM) |

Lastnik (LUXTYUM) je paket preizkusa 4 preizkusil ročno v Raziskovalcu (klik na ploskev, gumb
»Nesklenjene«, .obj, »Vseeno odpri«, SLDPRT): deluje.

# Preizkus 5 – odstranitev (12. 12. 2026)

Odstranitev z ukazom iz vnosa v Nastavitvah (`QuietUninstallString`:
`odstrani.exe /odstrani /tiho`; enaka pot kot gumb Odstrani, le brez obeh oken s sporočilom).

| Korak | Rezultat |
|---|---|
| odstrani.exe (paket preizkusa 4) | koda 0 v 0,7 s; mapa programa pobrisana po 3,2 s; brez zapisa v RunOnce |
| ključi `CAD predogled`, `AppDataLow\CAD predogled`, vnos `Uninstall\CADPredogled`, CLSID | pobrisani ✔ |
| prejšnji ponudniki | .step/.stp/.x_t/.x_b spet A3D (HKLM), sličica .stl spet Windows `{77257004…}` iz zapisnika, .3mf Windows, .dwg/.sldprt sličice spet AutoCAD/SolidWorks ✔ |
| A3D STEP Preview 2.4.1 | nedotaknjen ✔ (1.4 je bil odstranjen že prej, glej preizkus 2) |
| **napaka** | ostali so prazni ključi `HKCU\Software\Classes\<končnica>\ShellEx\{…}` (brez vrednosti; delovanja ne motijo) |

Popravek `3f33422`: po vrnitvi vrednosti se pobrišejo prazni ključi pod `Software\Classes`
(tudi ostanki `.sldasm`/`.slddrw` iz prejšnjih različic). Paket
`namestitev-preizkus5/…-preizkus5-namestitev.exe` (dve gradnji enaki, `50151523…`): namestitev
13 s, 17 končnic; odstranitev koda 0, mapa pobrisana po 3,2 s; v HKCU za naše končnice ostane
le prvotna vrednost `.stl` (Windows), dejanski ponudniki enaki kot po prvi odstranitvi ✔.
Program po preizkusu ni nameščen.

# Preizkus 6 – lasten bralnik DWG, licenca MIT (12. 12. 2026)

Paket `namestitev-preizkus6/CAD-predogled-1.5.1-preizkus6-namestitev.exe` iz čistega klona
na commitu `ab16571`; dve gradnji enaki (`3bbdd4a9…`). Namestil ga je lastnik prek okna
namestitve (nadgradnja čez prejšnjo mapo).

| Korak | Rezultat |
|---|---|
| namestitev | vnos »CAD predogled 1.5.1 / LUXTYUM (luxtyum.si)«, CLSID predogleda in sličic, `.dwg` in `.dxf` (predogled + sličica) registrirana ✔ |
| zaklenjeni datoteki prejšnje različice | preimenovani v `*.old`, kot predvideva namestitev ✔ |
| mapa `licence/` | nove licence (MIT, TRETJE-OSEBE, OCCT, Emscripten/musl, NOTICE wazero, DejaVu) ✔; **napaka:** ostala je `GPL-3.0-CAD-predogled.txt` iz prejšnje namestitve |
| sličice DWG (`- - 256`, nameščeni program) | ACadSharp R14, 2000, 2004, 2007, 2010, 2013, 2018: 256×256, 61–93 ms ✔ |
| sličice DXF | 6 datotek, 256×256, 57–76 ms ✔ |
| DWG brez prikazljivih elementov (3DSOLID, list SolidWorks) | brez sličice, sporočilo »v risbi ni prikazljivih elementov« (kot prej) |
| `--slika`, 44 datotek (DXF, DWG, SLDPRT, X_T, X_B, IGES, STEP, STL, 3MF, OBJ, CATPart, SAT, PRT) | 35 uspešnih; neuspešni enaki kot v 1.5.1 pred spremembami: `xt-nist-anc101.x_t` (Parasolid), CATPart brez slike, Pro/E 2000i–2001, NX, prazen STL, DWG brez elementov |
| IGES 101 MB | ne odpre se v 3 min (ustavljeno; znano, README; meja 20 MB v Raziskovalcu) |

Opomba: prvi poskus sličic DWG iz PowerShella (`Process.StandardInput`) je vrnil kodo 3,
ker .NET na začetek vhoda doda oznako BOM; s preusmeritvijo prek `cmd` (kot vtičnik, ki
piše surove bajte) delajo vse. To ni napaka programa.

Popravek `580d3d0`: namestitev pred razpakiranjem pobriše mapo `licence/`, da ne ostanejo
licence komponent, ki jih ni več. Paket `namestitev-preizkus7/…-preizkus7-namestitev.exe`
(dve gradnji enaki, `0f309add…`).

# Preizkus 7 in 8 – odstranitev po ročno pobrisani mapi (12. 12. 2026)

Lastnik je paket preizkus 7 namestil, preizkusil in odstranil. Po tem je bila mapa programa
prazna (ostal je le `cadpredogled.dll`, ki ga je držal Raziskovalec), register pa je ostal:
vnos v Nastavitvah, CLSID, nastavitve in 67 vrednosti predogleda in sličic za 17 končnic.
Odstranjevalnik očitno ni tekel (ni bilo ukaza v RunOnce, register ni bil počiščen); predogled
in sličice so tako kazali na program, ki ga ni bilo.

Čiščenje: v mapo sta bila postavljena `odstrani.exe` (paket preizkus 7) in zapisnik
prejšnjih vrednosti iz preizkusa 5 (prvotne vrednosti, nobena ni naša), nato
`odstrani.exe /odstrani /tiho`: koda 0, register počiščen, A3D (STEP), Windows (STL) in
AutoCAD (DWG) spet ponudniki; po ponovnem zagonu Raziskovalca je pobrisana še mapa.

Ugotovljeni napaki namestitve in popravka (`f605833`, `26b2309`):

1. Če zapisnika ni (pobrisana mapa), odstranitev ni pobrisala naših vrednosti. Zdaj pobriše
   vse vrednosti, ki kažejo na naš CLSID (končnice, `SystemFileAssociations`, ProgID drugih
   programov, npr. `stl_cxsw`), oba CLSID in vnos v `PreviewHandlers`.
2. Ponovna namestitev čez tako stanje bi naš CLSID zapisala kot »prejšnjo« vrednost in bi ga
   ob odstranitvi vrnila. Zdaj se naša vrednost nikoli ne zapiše kot prejšnja.

Preizkus s paketom preizkus 8 (dve gradnji enaki, `68dbb155…`) in preizkusno kopijo
namestitve brez okna:

| Korak | Rezultat |
|---|---|
| namestitev → običajna odstranitev | 67 → 0 naših vrednosti, mapa pobrisana ✔ |
| namestitev → ročno pobrisana mapa → ponovna namestitev | zapisnik brez našega CLSID kot prejšnje vrednosti ✔ |
| … → odstranitev | 0 naših vrednosti, CLSID in vnos pobrisana ✔ |
| namestitev → pobrisana mapa z zapisnikom → odstranitev | 0 naših vrednosti ✔; prvotna vrednost `.stl` (Windows) se brez zapisnika ne more vrniti – vrnjena ročno |
| končno stanje | enako kot pred preizkusom (0 razlik), CAD predogled ni nameščen, A3D STEP Preview 2.4.1 nedotaknjen ✔ |

## Namestitev preizkusa 8 prek okna (12. 12. 2026, 22:02)

| Korak | Rezultat |
|---|---|
| okno namestitve: slovenščina, vseh 17 končnic, mm, meritev hitrosti → predlog 40 MB, Namesti, ponovni zagon Raziskovalca | koda 0, brez napak ✔ |
| register | 67 naših vrednosti, vnos 1.5.1 / LUXTYUM, `MaxMB` 40, `Jezik` sl ✔; dejanski ponudnik (`AssocQueryString`) za .dwg .dxf .stl .step .x_t je CAD predogled, za sličice .sldprt ostane SolidWorks ✔ |
| zapisnik | prvotna vrednost `.stl` (Windows `{77257004…}`), noben naš CLSID kot prejšnja vrednost ✔ |
| mapa `licence/` | 16 datotek, brez stare GPL ✔ |
| sličice (`- - 256`, nameščeni program, 42 datotek vseh vrst) | 32 uspešnih, neuspešni isti znani primeri kot prej ✔ |
| vtičnik neposredno (`IInitializeWithStream` + `IPreviewHandler`, nameščena DLL) | DWG, DXF, STL: vsi klici S_OK, zažene se `cadpredogled.exe --view`, po `Unload` se konča ✔ |
| podokno Predogled v Raziskovalcu takoj po ponovnem zagonu | pri `dwg-acadsharp-r14.dwg` sporočilo »Ni mogoče prikazati predogleda te datoteke«; nadaljnji kliki niso prišli do okna (miška v uporabi), zato ni preverjeno – **preveri uporabnik** |

### Podokno Predogled ne dela po preizkusih 6–8 (analiza)

Uporabnik potrdi: v podoknu je za vse datoteke »Ni mogoče prikazati predogleda«. Ugotovitve:

| Preizkus | Rezultat |
|---|---|
| naš razred v procesu (`CLSCTX_INPROC_SERVER`) | S_OK, predogled se zažene ✔ |
| naš razred v `prevhost` (`CLSCTX_LOCAL_SERVER`, kot Raziskovalec) | `0x80040154` (razred ni registriran) ✘ |
| obdelovalci PowerToys, registrirani v HKCU že prej, isti AppID `{6d2b5079…}` | S_OK ✔ |
| **nov** začasen razred v HKCU (z našo ali s PowerToys DLL), tudi po 5 s | `0x80040154` ✘ (ključ nato pobrisan) |

Ključ našega razreda je enak kot pri PowerToys (AppID, InprocServer32, ThreadingModel).
Storitev COM (RPCSS) torej trenutno ne vidi **novih** registracij v
`HKCU\Software\Classes\CLSID`, stare pa; to ni odvisno od naše DLL. V preizkusu 4 je ista
registracija delovala. Verjetno je predpomnilnik RPCSS po mnogih zaporednih brisanjih in
vpisih istega razreda (preizkusi 6–8) zastarel; to bi popravila odjava ali ponovni zagon.
Še preveriti po ponovnem zagonu računalnika.

### Popravek analize: navidezni register orodja (12. 12. 2026, po ponovnem zagonu)

Domneva o predpomnilniku RPCSS je **napačna**. Ukazi, ki jih je zaganjalo orodje za
preizkušanje (namizna aplikacija Claude, paket MSIX), pišejo in berejo **zasebno kopijo**
`HKCU` te aplikacije. Preverjeno: ključ, ustvarjen v orodju, v pravi lupini uporabnika ne
obstaja. Zato:

- tihe namestitve/odstranitve preizkusa 8, ročno čiščenje registra in namestitev prek okna,
  ki jo je zagnalo orodje, so spremenile le zasebno kopijo; datoteke v
  `%LOCALAPPDATA%\Programs\CAD predogled` pa so prave;
- storitev COM (RPCSS) in Raziskovalec vidita pravi register, kjer so ostale vrednosti
  `ShellEx` z našim CLSID (iz preizkusa 7), ključa `CLSID\{99514F9C…}` pa ni →
  »Ni mogoče prikazati predogleda«; zato je tudi `CLSCTX_LOCAL_SERVER` vrnil `0x80040154`;
- vsi rezultati registra v razdelkih o preizkusih 7–8, ki jih je preverilo orodje, veljajo
  samo za zasebno kopijo in jih je treba ponoviti v pravi lupini (zavihek Terminal).

Napaka ni v programu. Namestitev preizkusa 8 se ponovi iz prave lupine.

### Preizkus 8 v pravem okolju (12. 12. 2026, 22:56)

Namestitveni program preizkus 8 (SHA-256 `68dbb155…`) zagnan iz prave lupine uporabnika,
namestil uporabnik. Preverjeno v pravi lupini: oba CLSID, `Software\CAD predogled`, vnos za
odstranitev, `ShellEx` za .dwg .dxf .stl .step kaže na naš predogled. Uporabnik potrdi:
**podokno Predogled deluje** ✔

Odstranitev (uporabnik, prek Nastavitev), preverjeno v pravi lupini: mapa programa
pobrisana, oba CLSID, `Software\CAD predogled`, izbire v `AppDataLow`, vnos za odstranitev,
`PreviewHandlers` in `RunOnce` brez naših vrednosti; **0 ostankov** `ShellEx` z našim CLSID
v `HKCU\Software\Classes` (končnice, ProgID, `SystemFileAssociations`); sličice `.stl`
vrnjene na Windows `{77257004…}` ✔

Ponovna namestitev (uporabnik, 23:01), preverjeno v pravi lupini: 16 datotek v `licence/`,
oba CLSID → `cadpredogled.dll`, `PreviewHandlers` = CAD predogled, vnos za odstranitev
»CAD predogled 1.5.1 / LUXTYUM (luxtyum.si)«, nastavitve `Jezik` sl, `Enota` mm, `MaxMB` 20;
vseh 17 končnic ima naš predogled, sličice vse razen `.sldprt` (ostane SolidWorks);
zapisnik 68 vrednosti, od tega ena prejšnja (sličice `.stl`, Windows `{77257004…}`) ✔
Program ostane nameščen.

## Končni paket 1.5.1 (12. 12. 2026)

- `go vet`, `gofmt`, `go test ./...` z vzorci (`TestCATIAVzorci` 20/20, `TestProEVzorci`) zeleni;
  popravljen preizkus CATIA, ki v Windows ni prebral zadnje mere zaradi CRLF.
- Zgrajen iz `0a76a1f` (oznaka `v1.5.1`) dvakrat iz čistega klona: obakrat SHA-256
  `3827a274448fcd5a953b4adb87eea4518d74a580a817a1217647b24fd72dc03b`.
- Od preizkusa 8 (`26b2309`) se razlikuje samo v dokumentaciji in preizkusu; razlika v
  zgoščeni vrednosti je vgrajena oznaka commita (`vcs.revision`), vsebina programa je enaka.

## Preizkus 9: novo ime 3D CAD Preview, nadgradnja s »CAD predogled« (13. 12. 2026)

Paket iz `2eec12b`, dvakrat enak (SHA-256 `52393d00…3808`). Nameščen je bil CAD predogled
1.5.1 (preizkus 8); uporabnik je namestil `3D-CAD-Preview-1.5.1-setup.exe`. Preverjeno v
pravi lupini:

| Preverjanje | Rezultat |
|---|---|
| stara mapa `Programs\CAD predogled`, `Software\CAD predogled`, `AppDataLow\CAD predogled`, vnos `Uninstall\CADPredogled`, `RunOnce` | vse odstranjeno ✔ |
| nova mapa `Programs\3D CAD Preview` | `3dcadpreview.exe`, `3dcadpreview.dll`, `jedro-step.exe`, `odstrani.exe`, licence, predpomnilnik ✔ |
| oba CLSID | → `3D CAD Preview\3dcadpreview.dll` ✔ |
| vnos za odstranitev | »3D CAD Preview 1.5.1 / LUXTYUM (luxtyum.si)« ✔ |
| končnice s predogledom | 17/17 ✔ |
| zapisnik | 68 vrednosti; prejšnja vrednost sličic `.stl` (Windows), ki jo je vrnil stari odstranjevalnik ✔ |
| izbire predogleda | stara namestitev jih ni imela, zato ni česa prenesti |
| podokno Predogled (DWG, DXF, STEP), ime v vmesniku | uporabnik potrdi: deluje ✔ |

## Preizkus 10: objavljeni paket z GitHuba (13. 12. 2026)

Namestitveni program iz izdaje v1.5.1 na GitHubu (gradnja GitHub Actions iz `164c60e`),
SHA-256 `06e145efc6ecd582a6f2bc08bca7bb822a92195dcc0b11fe0ba6337e8af18714` (enako kot kaže
GitHub). Nepodpisan, ker SignPath še ni odobril prijave.

Primerjava z lokalno gradnjo istega commita: `3dcadpreview.exe` je enak bit za bitom, če
lokalno gradimo z `CGO_ENABLED=0` in z oznako `v1.5.1` v klonu (Go iz nje vzame različico
modula); brez tega se razlikuje le v podatkih o gradnji. `3dcadpreview.dll` se razlikuje,
ker GitHub uporablja clang 18 iz Ubuntu 24.04, lokalno pa LLVM 23 – izvorna koda je enaka.

Uporabnik je paket namestil čez preizkus 9 (ista različica). Preverjeno v pravi lupini:

| Preverjanje | Rezultat |
|---|---|
| `3dcadpreview.exe` in `.dll` v mapi programa | enaka datotekam iz paketa z GitHuba ✔ |
| oba CLSID | → `3D CAD Preview\3dcadpreview.dll` ✔ |
| nastavitve | ohranjene (Jezik=sl, Enota=mm, MaxMB=20) ✔ |
| vnos za odstranitev | »3D CAD Preview 1.5.1 / LUXTYUM (luxtyum.si)« ✔ |
| končnice s predogledom | 17/17 ✔ |
| zapisnik | 68 vrednosti, prejšnja vrednost `.stl` ohranjena ✔ |
| ostanki starega imena | jih ni ✔ |
| podpis namestitvenega programa | `NotSigned` (pričakovano) |
| podokno Predogled | uporabnik potrdi: deluje ✔ |

Opozorila SmartScreen ni bilo, ker je bil paket prenesen z `curl`, ki datoteki ne doda
oznake izvora iz interneta (Mark of the Web). Ob prenosu z brskalnikom bo Windows do
podpisa opozoril.

## Preizkus 11: paket 1.5.2, nadgradnja čez 1.5.1 (13. 12. 2026)

Lokalna gradnja `./gradi.sh` (dvakrat enaka, SHA-256
`678b0e5933c603165ba48db5f6b8b74cf24b463bf078769221a0cc28a994e385`). Novo v programu:
luknje z enakim premerom so ena skupina, jedro OCCT ločeno od izvajalnika wazero
(`occt_wazero.go`). Uporabnik je paket namestil čez 1.5.1. Preverjeno v pravi lupini:

| Preverjanje | Rezultat |
|---|---|
| `3dcadpreview.exe` in `.dll` v mapi programa | enaka paketu 1.5.2 ✔ |
| oba CLSID | → `3D CAD Preview\3dcadpreview.dll` ✔ |
| vnos za odstranitev | »3D CAD Preview / 1.5.2 / LUXTYUM (luxtyum.si)« ✔ |
| nastavitve | ohranjene (Jezik=sl, Enota=mm, MaxMB=20) ✔ |
| končnice s predogledom | 17/17 ✔ |
| ostanki starega imena | jih ni ✔ |
| podokno Predogled | uporabnik potrdi: deluje ✔ |

Stari datoteki, ki ju je Raziskovalec uporabljal, sta preimenovani v `*.old` (pričakovano).

## Preizkus 12: tiha namestitev z argumenti (13. 12. 2026)

Lokalna gradnja s `/tiho` (še neizdano, oznaka različice 1.5.2). Zagon v pravi lupini
s `Start-Process -Wait`:

| Ukaz | Rezultat |
|---|---|
| `/tiho /jezik de /formati step,dxf /mb 35 /enota in` | koda 0, ~1 s; Jezik=de, Enota=in, MaxMB=35, Koncnice `.step .stp .dxf`, predogled samo za te 3 ✔ |
| `/tiho /formati pdf` | koda 2, okno se ne odpre, v dnevniku »neznana vrsta datotek "pdf"« ✔ |
| `/tiho /jezik sl /formati vse /mb 20 /enota mm` | koda 0; nastavitve uporabnika vrnjene, predogled 17/17 ✔ |

Dnevnik `%TEMP%\3D-CAD-Preview-setup.log` je UTF-8 z oznako (Get-Content prav prebere šumnike).
Ni preizkušeno: tiha namestitev brez `/mb` in brez prejšnje namestitve (meritev hitrosti, ista
funkcija `izmeri` kot v čarovniku) ter namestitev prek WinGet (manifest je prestal `winget validate`).

## Preizkus 13: paket 1.5.3 (13. 12. 2026)

Lokalna gradnja `./gradi.sh` (dvakrat enaka, SHA-256
`e2409d34c506ee21a118e8273e23a69b374871591ebe3691b85d281bd3492dfa`), nameščena tiho čez
preizkusno gradnjo iz preizkusa 12. Preverjeno v pravi lupini:

| Preverjanje | Rezultat |
|---|---|
| `setup.exe /tiho` brez drugih stikal | koda 0; nastavitve ohranjene (Jezik=sl, Enota=mm, MaxMB=20) ✔ |
| `3dcadpreview.exe` in `.dll` v mapi programa | enaka paketu 1.5.3 ✔ |
| oba CLSID | → `3D CAD Preview\3dcadpreview.dll` ✔ |
| vnos za odstranitev | »3D CAD Preview / 1.5.3 / LUXTYUM (luxtyum.si)« ✔ |
| končnice s predogledom | 17/17 ✔ |
| dnevnik `%TEMP%\3D-CAD-Preview-setup.log` | stikala in nastavitve zapisane ✔ |
| zagon brez stikal | odpre se čarovnik (uporabnik potrdi) ✔ |
| podokno Predogled | uporabnik potrdi: deluje ✔ |

## Preizkus 14: namestitev prek WinGet z lokalnim manifestom (17. 12. 2026)

`winget install --manifest winget/izhod/manifests/l/LUXTYUM/3DCADPreview/1.5.3 --force` (WinGet
1.30.320, začasno vklopljen `LocalManifestFiles`), čez že nameščeno 1.5.3:

| Preverjanje | Rezultat |
|---|---|
| prenos izdaje z GitHuba in SHA-256 | »Successfully verified installer hash« ✔ |
| SmartScreen | opozori (nepodpisano); uporabnik izbere »Vseeno zaženi« |
| tiha namestitev `/tiho` | uspela, WinGet: `Leaf command succeeded: root:install` ✔ |
| nastavitve (po dnevniku namestitve) | ohranjene: sl, mm, 20 MB, 17 končnic ✔ |
| povezava s programom | WinGet prepozna vnos »3D CAD Preview« / LUXTYUM (luxtyum.si) ✔ |

Ni preizkušeno: namestitev prek WinGet na računalnik brez prejšnje namestitve.
