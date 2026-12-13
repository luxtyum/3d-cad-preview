<!-- SPDX-License-Identifier: MIT -->
# Changes / Spremembe

Every release lists what is new, what is fixed and the known limitations. The section of a
version is used as the description of its release on GitHub.
Vsaka izdaja navede novosti, popravke in znane omejitve; razdelek različice je opis izdaje.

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
