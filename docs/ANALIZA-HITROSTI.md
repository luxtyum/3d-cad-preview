# Analiza hitrosti odpiranja – CAD predogled 1.5.1

Meritve: 12. 12. 2026, nameščen CAD predogled 1.5.1 (`cadpredogled.exe`
SHA-256 `43351157…0e9f0b`), Windows 11 Pro 24H2 (26100.4652).

Računalnik: AMD Ryzen 5 5600X (6 jeder), 16 GB RAM, datoteke na SSD (SATA in NVMe).

## Način merjenja

- Vsaka datoteka je bila odprta 3-krat, vsakič v novem procesu. V tabelah je mediana.
- **Izris:** `cadpredogled.exe --slika <datoteka> <izhod.png> 1000 560` – branje, mreža,
  surovec in izris celotnega pogleda, kot ga pokaže podokno Predogled.
- **Sličica:** `cadpredogled.exe - - 256`, podatki na stdin – enako kot jih pošlje vtičnik
  za sličice v Raziskovalcu.
- Čas vključuje zagon procesa (~0,05 s). Predpomnilnik prevedenih jeder WebAssembly je bil
  pripravljen (namestitev ga pripravi sama).
- Preizkusne datoteke so resnični modeli uporabnika in tretjih oseb, zato v repozitoriju
  niso objavljene; navedena sta le format in velikost.

## Rezultati (nameščen program, s hitrim jedrom STEP)

| Format | Velikost | Izris | Sličica | Prikaz |
|---|---:|---:|---:|---|
| DXF | 9 KB | 0,07 s | 0,14 s | 2D |
| STL | 157 KB | 0,08 s | 0,13 s | 3D |
| CATIA V5 | 151 KB | 0,08 s | 0,16 s | 3D |
| CATIA V5 | 417 KB | 0,11 s | 0,15 s | 3D |
| ACIS (.sat) | 184 KB | 0,29 s | 0,38 s | 3D |
| SolidWorks | 203 KB | 0,30 s | 0,34 s | 3D |
| SolidWorks | 2,3 MB | 0,39 s | 0,52 s | shranjena slika (3D-telesa ni v datoteki) |
| DWG | 10 KB | 0,34 s | 0,40 s | 2D |
| STEP | 71 KB | 0,28 s | 0,32 s | 3D |
| STEP | 2,0 MB | 1,76 s | 1,87 s | 3D |
| STEP | 4,5 MB | 2,22 s | 2,20 s | 3D |

### Ostale končnice in sestavi

| Format | Velikost | Izris | Sličica | Prikaz |
|---|---:|---:|---:|---|
| CATIA .CATProduct | 24 KB | 0,13 s | 0,09 s | shranjena slika |
| Creo / Pro/E Wildfire | 1,5 MB | 0,14 s | 0,10 s | shranjena slika |
| AMF | 356 KB | 0,15 s | 0,11 s | 3D |
| SolidWorks risba .slddrw | 584–745 KB | 0,15–0,17 s | 0,12–0,13 s | shranjena slika |
| SolidWorks sestav .sldasm | 257 KB | 0,17 s | 0,12 s | shranjena slika |
| 3MF | 150–168 KB | 0,18–0,19 s | 0,12–0,14 s | 3D |
| ACIS .sat | 3 KB | 0,25 s | 0,21 s | 3D |
| Parasolid .x_t | 17–65 KB | 0,26–0,41 s | 0,21–0,33 s | 3D |
| AMF | 2,7 MB | 0,27 s | 0,21 s | 3D |
| Parasolid .x_t | 1,1 MB | 0,85 s | 0,85 s | 3D |
| Pro/ENGINEER 2000 | 533 KB | 1,01 s | 0,58 s | 3D |
| SolidWorks sestav .sldasm | 11,5 MB | 1,69 s | 1,62 s | shranjena slika |
| IGES | 556–611 KB | 3,4–5,1 s | 3,2–4,9 s | 3D |

Vzorci .x_t, .sat in en IGES so javni (Ansys, licenca MIT: repozitorija
`ansys/example-data` in `ansys/pyansys-geometry`). Ostalo so modeli uporabnika.

Vseh 159 odpiranj (66 + 93) je uspelo. `.x_b` in `.sab` nista izmerjena (ni bilo
javnih vzorcev). Vse datoteke razen STEP se odprejo v manj kot pol sekunde.
Pri DWG je bilo ~0,3 s časa zagon bralnika LibreDWG v WebAssembly; od lastnega bralnika (po 1.5.1) se risba prebere v nekaj ms.

## STEP: hitro jedro proti OCCT v WebAssembly

Namestitev prekopira `jedro-step.exe` (izvorni Open CASCADE) iz že nameščenega A3D STEP
Preview; ni del paketa CAD predogled. Če ga ni, program uporabi OCCT,
preveden v WebAssembly. Primerjava (izris, mediana):

| Velikost | Hitro jedro | OCCT v WebAssembly | Razmerje |
|---:|---:|---:|---:|
| 71 KB | 0,28 s | 2,6 s | ~9× |
| 2,0 MB | 1,76 s | 24,3 s | ~14× |
| 4,5 MB | 2,22 s | 49,2 s | ~22× |

Prvi zagon OCCT z novim predpomnilnikom traja dlje (71 KB: 13,2 s), ker se jedro
WebAssembly prevaja. Namestitev to opravi vnaprej (`--pripravi`).

## Ugotovitve

1. **S hitrim jedrom je STEP hiter:** 0,5–0,9 s na MB, 4,5 MB v ~2 s.
2. **Brez hitrega jedra je STEP ~11–12 s na MB.** Vtičnik sličico prekine po 45 s, zato STEP
   nad ~4 MB brez `jedro-step.exe` ne dobi sličice. To je pomembno, če jedro manjka ali ga
   protivirusni program blokira.
3. **Čas sličice je skoraj enak času izrisa.** Večino časa porabita branje in mreža, sam
   izris je hiter.
4. **SolidWorks** brez telesa Parasolid v datoteki pokaže shranjeno sliko. Odpiranje je
   kljub temu hitro (0,4–0,5 s). Enako velja za sestave (.sldasm), risbe (.slddrw),
   CATProduct in nov Creo: shranjena slika v 0,1–1,7 s.
5. **IGES je najpočasnejši** med pogostimi formati (~6–8 s na MB), ker gre vedno prek
   OCCT v WebAssembly; hitro jedro se zanj ne uporabi. IGES nad ~5 MB bi lahko presegel
   45-sekundni rok za sličice. Predlog: preveriti, ali `jedro-step.exe` zna brati IGES,
   in ga v tem primeru uporabiti tudi zanj (zdaj ga kliče le `readSTEP` v `load.go`).

## Ponovitev meritev

Na Windows z nameščenim programom (bash, npr. Git Bash):

```sh
exe="$LOCALAPPDATA/Programs/CAD predogled/cadpredogled.exe"
time "$exe" --slika model.step slika.png 1000 560
time "$exe" - - 256 < model.step > slicica.tga
```

Za pot OCCT kopirajte `cadpredogled.exe` v prazno mapo (brez `jedro-step.exe`) in
nastavite `CADPREDOGLED_CACHE` na mapo za predpomnilnik.

Opomba: v PowerShellu ne pošiljajte podatkov prek .NET `Process.StandardInput`. Ta ob
zapiranju doda oznako BOM, zato binarni formati vrnejo kodo 3.
