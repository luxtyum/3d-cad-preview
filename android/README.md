# 3D CAD Preview za Android

Pregledovalnik CAD datotek za telefon in tablico: »Odpri s« ali »Deli« iz Datotek, Gmaila,
Drive … ali gumb **Odpri**. Bere iste formate in kaže iste mere, surovec in razrez kot
program za Windows, ker je to ista koda (Go in Open CASCADE v WebAssembly, `web/`).

- **Brez dovoljenj**, tudi brez `INTERNET`. Strani in odprto datoteko streže aplikacija sama.
- Brez Gradla in brez tujih knjižnic: ena dejavnost (`src/…/Pregledovalnik.java`) z WebView.
- Android 8.0 (API 26) ali novejši. STEP, IGES in Parasolid potrebujejo Android System WebView,
  ki zna izjeme WebAssembly `exnref` (Chromium 137 ali novejši; posodablja se v Trgovini Play).

## Gradnja

```sh
android/gradi.sh    # → android/izhod/3D-CAD-Preview-Android-<v>-preizkus.apk
```

Potrebno: Go 1.25, JDK 17+, Python 3, Android SDK (`platforms/android-35`, `build-tools/35.0.0`).
Ta APK je podpisan s skupnim razvojnim ključem SDK in je **samo za preizkus, ne za objavo**.

## Izdaja

1. Različico povečaj v `android/VERZIJA`, v `CHANGELOG.md` dodaj razdelek `## Android <v> – datum`.
2. `android/gradi.sh`, preizkus v emulatorju in na telefonu.
3. Lastnik podpiše: `powershell -ExecutionPolicy Bypass -File android\podpisi.ps1` (geslo vpiše sam).
4. Po potrditvi lastnika oznaka `android-<v>`: `.github/workflows/android.yml` pripravi **osnutek**
   izdaje z opisom in izvorno kodo LGPL.
5. V osnutek dodaj podpisan APK in `SHA256SUMS.txt`, pusti izklopljeno »Set as the latest release«
   (povezave »Prenos« kažejo na program za Windows) in objavi.

**Ključ:** z njim mora biti podpisana vsaka naslednja različica. Če se izgubi, uporabniki ne dobijo
več posodobitev čez obstoječo aplikacijo. Hrani ga lastnik na dveh mestih, nikoli v repozitoriju.

## Namestitev na telefon

APK prenesi na telefon in ga odpri (Android vpraša za dovoljenje za namestitev iz tega vira),
ali z USB in vklopljenim odpravljanjem napak: `adb install -r <apk>`.

## Prostovoljni prispevki

Povezava je v meniju (☰). Pred objavo v Google Play preveri pravila za plačila: povezava na
zunanje prispevke je lahko razlog za zavrnitev; za Play jo po potrebi odstrani.

## Kretnje

| Kretnja | Učinek |
|---|---|
| 1 prst | vrti okoli središča modela, risbo premika |
| 2 prsta | premik in ščip za povečavo |
| 3 prsti (eden se premika) | vrtenje okoli osi modela: levo-desno X, gor-dol Y, poševno Z; os gre skozi del na sredini slike |
| 4 prsti (eden se premika) | prerez po X, Y ali Z z istimi smermi; začne se na robu, od katerega se prst odmika, in na njem tudi izgine; izklopi ga tudi gumb »X 123 mm ×« |
| dotik ploskve / črte | surovec na ploskvi / mere |
| dvojni dotik ploskve | pogled pravokotno nanjo |
| trojni dotik | cel model |

Os se določi na novo, ko prst dvigneš in spet položiš. Rezna ploskev je pravilno zapolnjena pri
zaprtih modelih; pri odprtih ploskvah je lahko pobarvana tudi notranjost. Začetni dodatek surovca
je v aplikaciji 0 mm (v Windows 2 mm). Nekateri telefoni imajo potezo s tremi prsti za posnetek
zaslona; če moti, jo izklopi v nastavitvah telefona. Koda: `kretnje.go`, `rez.go`, `web/stran.js`.

## Preizkus v emulatorju (21. 12. 2026)

Android 15, x86_64, 1080 × 2400, WebView 124, program 1.5.3:

| Preverjanje | Rezultat |
|---|---|
| »Odpri s« (`content:`), »Deli«, gumb Odpri z izbirnikom datotek | ✔ |
| odpiranje: 3MF 0,9 s, STL 0,4 s, DXF 0,2 s, STEP 2 MB 3,6–3,9 s | ✔ (računalnik; telefon bo drugačen) |
| izris z grafičnim čipom (`web/izris.js`): 16,7 ms na sliko, prej 84 ms; risba s 60.000 črtami 35–50 ms | ✔ |
| izbira ploskve, vrnitev iz ozadja, izris brez WebGL (`?gpe=0`) | ✔ |
| kretnje s 3 in 4 prsti (premika se eden), prerez STL, 3MF in STEP, dvojni in trojni dotik (30. 12. 2026) | ✔ |
| povezava Buy Me a Coffee v meniju se odpre v brskalniku | ✔ |
| vrtenje, ščip, dvojni dotik, ležeči zaslon, meni in gumb Nazaj | ✔ |
| naslov `file:` in datoteka, ki je ni | zavrnjeno, sporočilo ✔ |
| omrežje iz strani | blokirano ✔ |
| STEP v WebView 124 | sporočilo, naj uporabnik posodobi WebView ✔ |

STEP je v tem emulatorju preizkušen z razvojno zastavico `--experimental-wasm-exnref`.
Ni preizkušeno: pravi telefon (hitrost novega izrisa, poraba pomnilnika), WebView 137+, DWG, CATIA in SolidWorks.
