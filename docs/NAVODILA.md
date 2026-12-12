<div align="center">

<img src="slike/ikona.png" width="80" alt="3D CAD Preview">

# 3D CAD Preview – navodila

*[English](GUIDE.md)* · [Nazaj na README](../README.sl.md)

</div>

Vse slike v navodilih izriše program sam iz modelov v [`slike/modeli`](slike/modeli)
(skript [`slike/izdelaj.sh`](slike/izdelaj.sh)).

- [1. Vklop predogleda](#1-vklop-predogleda)
- [2. 3D modeli: najmanjši surovec](#2-3d-modeli-najmanjši-surovec)
- [3. Surovec na kliknjeni ploskvi](#3-surovec-na-kliknjeni-ploskvi)
- [4. Risbe: merjenje](#4-risbe-merjenje)
- [5. Risbe: izbor kontur](#5-risbe-izbor-kontur)
- [6. Nesklenjene konture](#6-nesklenjene-konture)
- [7. Zapolnjevanje kontur](#7-zapolnjevanje-kontur)
- [8. Gumbi na kratko](#8-gumbi-na-kratko)

## 1. Vklop predogleda

1. Namesti 3D CAD Preview (skrbniške pravice niso potrebne).
2. V Raziskovalcu izberi **Pogled → Podokno za predogled** (ali pritisni `Alt+P`).
3. Izberi CAD datoteko. Model se pokaže v podoknu na desni; sličice se pokažejo v vseh
   pogledih z ikonami.

Gumbi na vrhu podokna spreminjajo prikaz; izbire (tema, robovi, surovec, dodatek, enote …)
si program zapomni za naslednjo datoteko.

## 2. 3D modeli: najmanjši surovec

Vsak 3D model je prikazan z **najmanjšim surovcem**, v katerega se prilega – zlato, z
merami. Vrstica spodaj izpiše velikost surovca z dodatkom in za primerjavo še drugo obliko
(kvader ↔ valj).

<img src="slike/sl/nosilec.png" alt="Nosilec s surovcem v obliki kvadra">

- **Kvader / Valj** – zamenja obliko surovca.
- **− Dodatek 2 mm +** – dodatek na stran, prišteje se vsaki meri.
- **Najmanjši / Po oseh** – pokaže se samo, kadar je poševni surovec manjši od surovca po
  oseh; preklaplja med najmanjšim (lahko poševnim) in surovcem po oseh.
- **Os** – pri valju: vzdolž katere osi leži valj.
- **Robovi**, **Svetlo/Temno**, **mm/in** – robovi, tema, enote.
- Vlečenje vrti, desni gumb premika, kolešček povečuje, dvoklik vrne začetni pogled.

<img src="slike/sl/znak.png" alt="Barvni model 3MF z najmanjšim poševnim valjem">

*Barvni model 3MF: najmanjši surovec je valj, poševen glede na osi.*

## 3. Surovec na kliknjeni ploskvi

Kos se navadno obdeluje, ko leži na ravni ploskvi. **Klikni ravno ploskev** in surovec se
obrne tako, da leži na njej; ploskev se obarva, pokaže se gumb **Po ploskvi**. Ponoven klik
na **Po ploskvi** ali klik mimo modela vrne najmanjši surovec.

<img src="slike/sl/ploskev.png" alt="Surovec na kliknjeni ploskvi">

## 4. Risbe: merjenje

V risbah DXF in DWG **klikni črto, lok ali krog**. Okvirček izpiše dolžino, polmer in
premer, kot, središče, konturo, ki ji element pripada (obseg in površina), in sloj.

<img src="slike/sl/mera.png" alt="Merjenje kroga">

Vrstice spodaj vedno veljajo za vso risbo: plošča (ali krog) surovca, skupna dolžina reza,
število kontur, luknje po premerih, površina in masa jekla na milimeter debeline.

## 5. Risbe: izbor kontur

Kadar je v risbi več kosov, izberi samo tiste, ki jih potrebuješ:

- **Ctrl+klik** na konturo jo doda ali odstrani,
- **Ctrl+vlečenje** okna okrog kontur,
- ali pritisni **Izberi več** in klikaj brez Ctrl.

Izbrane konture so zelene; surovec, dolžina reza in površina veljajo **samo za izbor**.
**Počisti izbor** začne znova.

<img src="slike/sl/izbor.png" alt="Dve izbrani konturi s surovcem">

## 6. Nesklenjene konture

Laser ali CNC potrebuje sklenjene konture. 3D CAD Preview najde konture, ki se **skoraj
sklenejo**, in oba prosta konca označi z **rdečima krogoma**; opozorilo pove, koliko jih je.

<img src="slike/sl/odprta.png" alt="Nesklenjene konture z rdečimi krogi">

Klikni črto take konture: okvirček izpiše **»Kontura ni sklenjena«** in njeno dolžino. S
koleščkom povečaj, da vidiš vrzel:

<img src="slike/sl/vrzel.png" alt="Povečana vrzel v konturi">

Gumb **Nesklenjene** (pokaže se samo, če jih risba ima) skrije ali pokaže oznake – na primer
pri risbah, kjer so odprte črte namerne, kot so simetrale.

## 7. Zapolnjevanje kontur

**Zapolni konture** zapolni vse sklenjene konture po sodo-lihem pravilu, zato luknje ostanejo
prazne. Tako najhitreje vidiš, kateri deli risbe so res pripravljeni za razrez.

<img src="slike/sl/prirobnica.png" alt="Prirobnica z zapolnjenimi konturami">

## 8. Gumbi na kratko

| Gumb | 3D | Risba |
|---|---|---|
| Izometrija, Spredaj, Zgoraj, Desno | standardni pogledi | – |
| Prilagodi | – | prilagodi risbo oknu |
| Robovi | pokaže robove | – |
| Surovec | pokaže surovec | pokaže surovec |
| Kvader / Valj, Plošča / Krog | oblika surovca | oblika surovca |
| Najmanjši / Po oseh | poševni ali surovec po oseh | – |
| Os | os valja | – |
| Po ploskvi | surovec na kliknjeni ploskvi | – |
| Izberi več, Počisti izbor | – | izbor kontur |
| Nesklenjene | – | rdeče oznake |
| Zapolni konture | – | zapolni sklenjene konture |
| − Dodatek + | dodatek na stran | dodatek na stran |
| mm / in | enote | enote |
| Svetlo / Temno | tema | tema |
