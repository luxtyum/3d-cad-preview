<!-- SPDX-License-Identifier: MIT -->
# Changes / Spremembe

Every release lists what is new, what is fixed and the known limitations. The section of a
version is used as the description of its release on GitHub.
Vsaka izdaja navede novosti, popravke in znane omejitve; razdelek različice je opis izdaje.

## Android 1.0.1 – 2026-12-30

First version for phones and tablets (Android 8.0 or newer). The Windows program is unchanged
(1.5.3) and has its own releases.

**New**
- Opens CAD files from Files, Gmail, Drive and other apps (“Open with”, “Share”) or with the
  **Open** button: the same file types, dimensions, stock and cutting data as in Windows.
- Drawn by the graphics chip (WebGL 2), smooth rotation.
- One finger rotates, two move and zoom, three (move one) rotate about X, Y or Z, four (move one)
  cut a **section** along X, Y or Z. Double tap a face to view it square-on, triple tap to fit.
- The stock allowance starts at 0 mm (2 mm in Windows).
- No permissions at all, not even network access: your files stay on the device.

**Install:** download `3D-CAD-Preview-Android-1.0.1.apk` below, open it on the phone and allow
installation from this source. Play Protect may warn about an unknown developer. The checksum is
in `SHA256SUMS.txt`. The source code of the LGPL libraries (occt-import-js, Open CASCADE) is attached.

**Known limitations**
- STEP, IGES, Parasolid, SolidWorks and ACIS need an up-to-date Android System WebView (Chromium 137
  or newer; update it in Google Play). Large files take a while to open.
- Tested on Android 15 and on one phone; DWG, CATIA and SolidWorks files were not tested on Android.
- The cut face of a section is filled correctly for closed solids only.
- Some phones use a three-finger swipe for screenshots; turn it off if it gets in the way.
- No Chinese, Japanese, Korean, Hindi and Thai yet; no thumbnails in file managers.
- No automatic updates: new versions are published here.

**Novo:** prva različica za telefone in tablice (Android 8.0 ali novejši). Odpre CAD datoteke iz
Datotek, Gmaila, Drive … z istimi merami, surovcem in razrezom kot v Windows. Brez dovoljenj, tudi
brez dostopa do omrežja.

**Namestitev:** prenesi `3D-CAD-Preview-Android-1.0.1.apk`, ga odpri na telefonu in dovoli namestitev
iz tega vira. Play Protect lahko opozori na neznanega razvijalca.

**Znane omejitve:** STEP, IGES, Parasolid, SolidWorks in ACIS potrebujejo posodobljen Android System
WebView; velike datoteke se odpirajo dlje; DWG, CATIA in SolidWorks na Androidu niso preizkušeni;
samodejnih posodobitev ni.

## 1.5.3 – 2026-12-13

**New**
- Silent installation with settings: `setup.exe /tiho [/jezik sl] [/formati step,dxf|vse]
  [/mb 20] [/enota mm|in]` (also `/silent`, `/language`, `/formats`, `/maxmb`, `/unit`).
  Exit codes 0, 1, 2; log in `%TEMP%\3D-CAD-Preview-setup.log`.
- The repository contains a WinGet manifest generator (`winget/`).

**Known limitations** – see [Known limitations](README.md#known-limitations).
- The installer is not code-signed yet: Windows shows a SmartScreen warning.
- In silent mode the installer does not restart File Explorer; a changed preview may show
  only after Explorer is restarted or you sign in again.

**Novo:** tiha namestitev z nastavitvami (`/tiho /jezik /formati /mb /enota`); v repozitoriju je
priprava manifesta za WinGet.

**Znane omejitve:** namestitveni program ni podpisan (opozorilo SmartScreen); tiha namestitev ne
zažene Raziskovalca znova.

## 1.5.2 – 2026-12-13

**New**
- Try it in your browser: https://luxtyum.github.io/3d-cad-preview/ – the same program,
  compiled to WebAssembly; your file stays in the browser.
- Every release now has `SHA256SUMS.txt` with the checksum of the installer.

**Fixed**
- Cutting data: holes with the same diameter are counted as one group
  (“8× Ø14” instead of “4× Ø14, 4× Ø14”).
- The STEP and IGES reader (Open CASCADE) was split from the WebAssembly runtime so the same
  code also runs in the browser; behaviour in File Explorer is unchanged.

**Known limitations** – see [Known limitations](README.md#known-limitations).
- The installer is not code-signed yet: Windows shows a SmartScreen warning.

**Novo:** preizkus v brskalniku; vsaki izdaji je priložen `SHA256SUMS.txt`.

**Popravljeno:** luknje z enakim premerom so ena skupina (»8× Ø14«); jedro za STEP in IGES je
ločeno od izvajalnika WebAssembly (deluje tudi v brskalniku), v Raziskovalcu ni sprememb.

**Znane omejitve:** namestitveni program ni podpisan (opozorilo SmartScreen).

## 1.5.1 – 2026-12-13

First public release under the name 3D CAD Preview (previously “CAD predogled”).
Prva javna izdaja z imenom 3D CAD Preview (prej »CAD predogled«).

- Preview pane and thumbnails in File Explorer for STEP, IGES, ACIS, Parasolid,
  SolidWorks (.sldprt), CATIA V5 (.catpart), Pro/ENGINEER (.prt), STL, 3MF, AMF, OBJ, DXF
  and DWG.
- Smallest stock for every 3D model: box or cylinder, axis-aligned or oblique, with an
  adjustable allowance; click a flat face to put the stock on it.
- Drawings (DXF, DWG): measuring, contour selection and cutting data; open contours can be
  hidden, closed loops filled.
- Millimetres or inches, 34 languages, colours from 3MF, AMF, OBJ and STL.
- Installs for the current user without administrator rights; setup suggests the largest
  file size for your computer; larger files open with “Open anyway”.
- Sends nothing over the network.
- Upgrading from “CAD predogled” removes the old installation automatically.

Slovensko: predogled in sličice za zgornje vrste datotek, najmanjši surovec (kvader ali valj,
tudi poševen, z dodatkom, na kliknjeni ploskvi), risbe z merjenjem, izborom kontur in
podatki za razrez, mm ali palci, 34 jezikov, namestitev brez skrbniških pravic, brez
omrežja; stara namestitev »CAD predogled« se odstrani samodejno.

**Known limitations**
- Not code-signed (SmartScreen warning). This release has no `SHA256SUMS.txt`; the SHA-256
  of the installer is shown by GitHub next to the file:
  `06e145efc6ecd582a6f2bc08bca7bb822a92195dcc0b11fe0ba6337e8af18714`.
