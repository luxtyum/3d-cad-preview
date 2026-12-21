# 3D CAD Preview za Android (preizkusna različica)

Pregledovalnik CAD datotek za telefon in tablico: »Odpri s« ali »Deli« iz Datotek, Gmaila,
Drive … ali gumb **Odpri**. Bere iste formate in kaže iste mere, surovec in razrez kot
program za Windows, ker je to ista koda (Go in Open CASCADE v WebAssembly, `web/`).

- **Brez dovoljenj**, tudi brez `INTERNET`. Strani in odprto datoteko streže aplikacija sama.
- Brez Gradla in brez tujih knjižnic: ena dejavnost (`src/…/Pregledovalnik.java`) z WebView.
- Android 8.0 (API 26) ali novejši. STEP, IGES in Parasolid potrebujejo Android System WebView,
  ki zna izjeme WebAssembly `exnref` (Chromium 137 ali novejši; posodablja se v Trgovini Play).

## Gradnja

```sh
android/gradi.sh    # → android/izhod/3D-CAD-Preview-<v>-preizkus.apk
```

Potrebno: Go 1.25, JDK 17+, Python 3, Android SDK (`platforms/android-35`, `build-tools/35.0.0`).
Privzeto podpiše s skupnim razvojnim ključem SDK: tak APK je **samo za preizkus, ne za objavo**.
Za objavo je potreben svoj ključ (`KLJUC`, `KLJUC_IME`), ki ne sme v repozitorij in ga ni
mogoče nadomestiti: brez njega posodobitev iste aplikacije ni več mogoča.

## Namestitev na telefon

APK prenesi na telefon in ga odpri (Android vpraša za dovoljenje za namestitev iz tega vira),
ali z USB in vklopljenim odpravljanjem napak: `adb install -r <apk>`.

## Prostovoljni prispevki

Povezava je v meniju (☰). Pred objavo v Google Play preveri pravila za plačila: povezava na
zunanje prispevke je lahko razlog za zavrnitev; za Play jo po potrebi odstrani.

## Kretnje

En prst vrti model (risbo premika), dva prsta povečata in premakneta, dotik ploskve položi
surovec nanjo, dotik črte pokaže mere, dvojni dotik ponastavi pogled.

## Preizkus v emulatorju (21. 12. 2026)

Android 15, x86_64, 1080 × 2400, WebView 124, program 1.5.3:

| Preverjanje | Rezultat |
|---|---|
| »Odpri s« (`content:`), »Deli«, gumb Odpri z izbirnikom datotek | ✔ |
| odpiranje: 3MF 0,9 s, STL 0,4 s, DXF 0,2 s, STEP 2 MB 3,6–3,9 s | ✔ (računalnik; telefon bo drugačen) |
| izris z grafičnim čipom (`web/izris.js`): 16,7 ms na sliko, prej 84 ms; risba s 60.000 črtami 35–50 ms | ✔ |
| izbira ploskve, vrnitev iz ozadja, izris brez WebGL (`?gpe=0`) | ✔ |
| povezava Buy Me a Coffee v meniju se odpre v brskalniku | ✔ |
| vrtenje, ščip, dvojni dotik, ležeči zaslon, meni in gumb Nazaj | ✔ |
| naslov `file:` in datoteka, ki je ni | zavrnjeno, sporočilo ✔ |
| omrežje iz strani | blokirano ✔ |
| STEP v WebView 124 | sporočilo, naj uporabnik posodobi WebView ✔ |

STEP je v tem emulatorju preizkušen z razvojno zastavico `--experimental-wasm-exnref`.
Ni preizkušeno: pravi telefon (hitrost novega izrisa, poraba pomnilnika), WebView 137+, DWG, CATIA in SolidWorks.
