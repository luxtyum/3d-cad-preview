<div align="center">

<img src="docs/slike/ikona.png" width="120" alt="3D CAD Preview">

# 3D CAD Preview for Windows File Explorer

**Adds CAD previews and thumbnails directly to File Explorer.<br>Select a STEP, STL, DXF or other supported file to preview it — without opening a separate CAD program.**

3D models and drawings with dimensions, the smallest stock and cutting data.

<a href="https://github.com/luxtyum/3d-cad-preview/releases/latest"><img src="https://img.shields.io/github/v/release/luxtyum/3d-cad-preview?filter=v*&label=download&color=C9A24D&style=for-the-badge" alt="Download"></a>
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0D1726?style=for-the-badge&logo=windows" alt="Windows 10 and 11">
<a href="LICENSE"><img src="https://img.shields.io/github/license/luxtyum/3d-cad-preview?color=29C6E6&style=for-the-badge" alt="MIT licence"></a>
<br>
<a href="https://github.com/luxtyum/3d-cad-preview/actions/workflows/preizkusi.yml"><img src="https://github.com/luxtyum/3d-cad-preview/actions/workflows/preizkusi.yml/badge.svg?branch=main" alt="Tests"></a>
<a href="https://github.com/luxtyum/3d-cad-preview/actions/workflows/izdaja.yml"><img src="https://github.com/luxtyum/3d-cad-preview/actions/workflows/izdaja.yml/badge.svg" alt="Release build"></a>
<img src="https://img.shields.io/badge/languages-34-0D1726" alt="34 languages">
<img src="https://img.shields.io/badge/network-none-0D1726" alt="No network">
<img src="https://img.shields.io/badge/admin%20rights-not%20needed-0D1726" alt="No admin rights">
<a href="https://github.com/luxtyum/3d-cad-preview/releases"><img src="https://img.shields.io/github/downloads/luxtyum/3d-cad-preview/total?color=0D1726" alt="Downloads"></a>

<br>

<img src="docs/slike/raziskovalec.png" width="900" alt="Windows File Explorer with a 3MF gear selected and its 3D preview with the smallest stock in the Preview pane">

**[▶ Try it in your browser](https://luxtyum.github.io/3d-cad-preview/)** · *[Slovenščina](README.sl.md)* · [User guide](docs/GUIDE.md) · [Download](https://github.com/luxtyum/3d-cad-preview/releases/latest)

</div>

---

Select a CAD file in File Explorer and the **Preview pane** shows it — rotate it, measure it,
see the stock you need to make it. No CAD program has to be installed. Thumbnails show the
model in every folder view. Free and open source, made by
[LUXTYUM](https://luxtyum.si) for everyone.

## Contents

- [Features](#features)
- [Gallery](#gallery)
- [Download and installation](#download-and-installation)
- [File types](#file-types)
- [How to use](#how-to-use)
- [Speed](#speed)
- [Known limitations](#known-limitations)
- [Android app](#android-app)
- [Privacy](#privacy)
- [Building and tests](#building-and-tests)
- [Licences and sources](#licences-and-sources)
- [Code signing policy](#code-signing-policy)
- [Support](#support)

## Features

- Preview pane and thumbnails in File Explorer for **STEP, IGES, ACIS, Parasolid, SolidWorks,
  CATIA V5, Pro/ENGINEER, STL, 3MF, AMF, OBJ, DXF and DWG**.
- **Smallest stock** for every 3D model: box or cylinder, axis-aligned or oblique, with an
  adjustable allowance. Click a flat face to put the stock on that face.
- **Drawings (DXF, DWG):** click a line to measure it, select contours, see the cut length,
  holes, area and steel weight; **open contours are marked** with red circles.
- Colours from 3MF, AMF, OBJ and STL files; dark and light theme; millimetres or inches.
- **34 languages**, installs without administrator rights, sends **nothing** over the network.
- Own readers for DWG, ACIS, Parasolid, SolidWorks, CATIA and Pro/ENGINEER — no paid
  libraries; STEP and IGES through Open CASCADE.

## Gallery

<table>
<tr>
<td width="50%"><img src="docs/slike/en/step.png" alt="STEP model with stock"><br><sub><b>STEP</b> – public NIST test model, box stock with allowance</sub></td>
<td width="50%"><img src="docs/slike/en/zobnik.png" alt="3MF gear"><br><sub><b>3MF</b> – gear with the smallest cylinder stock</sub></td>
</tr>
<tr>
<td><img src="docs/slike/en/prirobnica.png" alt="DXF flange with filled contours"><br><sub><b>DXF</b> – flange: filled closed loops, holes, cut length, steel weight</sub></td>
<td><img src="docs/slike/en/odprta.png" alt="DXF drawing with open contours"><br><sub><b>DXF</b> – open contours marked in red, measured line</sub></td>
</tr>
</table>

**Thumbnails** in every File Explorer view:

<p>
<img src="docs/slike/slicica-znak-luxtyum.png" width="128" alt="thumbnail">
<img src="docs/slike/slicica-step.png" width="128" alt="thumbnail">
<img src="docs/slike/slicica-zobnik.png" width="128" alt="thumbnail">
<img src="docs/slike/slicica-nosilec.png" width="128" alt="thumbnail">
<img src="docs/slike/slicica-prirobnica.png" width="128" alt="thumbnail">
<img src="docs/slike/slicica-ploscica.png" width="128" alt="thumbnail">
</p>

All pictures are made by the program itself from our own models
([`docs/slike`](docs/slike), script `izdelaj.sh`) and one public-domain NIST test model.

## Download and installation

1. Download **`3D-CAD-Preview-<version>-setup.exe`** from
   [Releases](https://github.com/luxtyum/3d-cad-preview/releases/latest).
2. Run it and choose the language, the file types and the largest file size
   (setup measures your computer and suggests a size that opens in about 10 seconds).
3. In File Explorer turn on the Preview pane (**View → Preview pane**, or `Alt+P`) and
   select a CAD file.

- No administrator rights are needed: it installs for the current user only.
- Uninstall in **Settings → Apps**; the previous preview handlers are restored.
- Until the installer is code-signed, Windows shows a SmartScreen warning
  (“More info” → “Run anyway”).
- **Check the download:** the SHA-256 checksum is in `SHA256SUMS.txt` attached to the
  release (from 1.5.2 on; GitHub also shows it next to each file). In PowerShell,
  `Get-FileHash .\3D-CAD-Preview-<version>-setup.exe -Algorithm SHA256` must give the same value.
- What changed in each version: [CHANGELOG.md](CHANGELOG.md).

**Silent installation** (from version 1.5.3, for scripts and deployment): run the installer
with `/tiho` (or `/silent`); no window opens. Optional settings:

```
3D-CAD-Preview-<version>-setup.exe /tiho /jezik en /formati step,iges,dxf,dwg /mb 50 /enota mm
```

| Switch | Meaning | Default |
|---|---|---|
| `/jezik <code>` (`/language`) | language: `en`, `de`, `sl` … (the 34 codes in [`prevodi/`](prevodi)) | as before, else the Windows language |
| `/formati <list>` (`/formats`) | file types: `step`, `iges`, `acis`, `parasolid`, `solidworks`, `catia`, `prt`, `stl`, `3mf`, `amf`, `obj`, `dxf`, `dwg` or `vse` (all) | as before, else all |
| `/mb <1–500>` (`/maxmb`) | largest file size opened automatically | as before, else measured as in the wizard |
| `/enota mm\|in` (`/unit`) | millimetres or inches | as before, else mm |

Exit code 0 means success, 1 an installation error and 2 a wrong switch; details are written
to `%TEMP%\3D-CAD-Preview-setup.log`. Silent uninstall:
`"%LOCALAPPDATA%\Programs\3D CAD Preview\odstrani.exe" /odstrani /tiho`.
- Upgrading from the earlier name “CAD predogled” removes the old installation automatically.

## File types

| Type | Extensions | What is shown |
|---|---|---|
| STEP, IGES | .step .stp .igs .iges | 3D |
| ACIS | .sat .sab | 3D |
| Parasolid | .x_t .x_b | 3D |
| SolidWorks | .sldprt | 3D (if the file has no 3D body: the stored picture) |
| CATIA V5 | .catpart | 3D from the display mesh in the file, otherwise the stored picture |
| Pro/ENGINEER, Creo | .prt | Pro/ENGINEER up to 2001 in 3D (also compressed files up to Release 20); Pro/ENGINEER 2000i–2001 with compressed parts and Creo: stored picture |
| 3D printing, meshes | .stl .3mf .amf .obj | 3D with colours |
| Drawings | .dxf .dwg | 2D with measuring, contour selection and cutting data |

## How to use

The **[user guide](docs/GUIDE.md)** shows every step with pictures. In short:

| | 3D models | Drawings (DXF, DWG) |
|---|---|---|
| Drag | rotate | pan |
| Click | put the stock on a flat face | measure a line, arc or circle |
| Ctrl+click / Ctrl+drag | – | select contours, stock for the selection |
| Right button | pan | pan |
| Wheel | zoom | zoom |
| Double-click | reset the view | fit the drawing |

<p align="center">
<img src="docs/slike/en/ploskev.png" width="45%" alt="Stock on a clicked face">
<img src="docs/slike/en/izbor.png" width="45%" alt="Selected contours with their stock">
</p>

## Speed

Approximate time to first display (preview pane) on an AMD Ryzen 5 5600X (6 cores, 2020).
On older or laptop processors expect 1.5 to 3 times longer.

<details>
<summary>Show the table</summary>

| Type | File size | Time |
|---|---|---|
| STL, 3MF, AMF | up to 1.5 MB | under 0.3 s |
| DXF, DWG | up to 0.7 MB | under 1 s |
| CATIA V5 | up to 2 MB | under 0.3 s |
| Pro/ENGINEER | up to 0.5 MB | under 1 s |
| STEP, Parasolid, SolidWorks, ACIS – with the fast kernel* | up to 1 MB | under 1 s |
| | 1–5 MB | 1–3 s (exceptionally up to 11 s) |
| | 80 MB | about 45 s |
| STEP, Parasolid, SolidWorks, ACIS – without the fast kernel | 0.2 MB | about 4 s |
| | 1 MB | 10–15 s |
| | 3 MB | about 20 s |
| IGES | 0.2 MB | about 2 s |
| | 0.5 MB | about 5 s |
| | 7 MB | about 55 s |
| | 100 MB | does not open |

\* The fast kernel is used when A3D STEP Preview is installed on the computer; otherwise the
model is read by OCCT in WebAssembly (about 7 s per MB).

</details>

Thumbnails have a 45 s limit. Files larger than the set maximum size (default 20 MB) are
not opened automatically; the pane offers “Open anyway”.

## Known limitations

- **File size:** files larger than the set maximum (default **20 MB**, adjustable in setup
  up to 500 MB) are not opened automatically; the pane offers “Open anyway”. Thumbnails
  stop after 45 s.
- **Opening time:** STEP, IGES, Parasolid, SolidWorks and ACIS are read by Open CASCADE in
  WebAssembly, about 7 s per MB (much faster when A3D STEP Preview is installed). Very large
  IGES files (around 100 MB) do not open. See [Speed](#speed).
- **Real 3D model:** STEP, IGES, ACIS, Parasolid, SolidWorks parts, CATIA V5 parts (display
  mesh), Pro/ENGINEER up to 2001, STL, 3MF, AMF, OBJ; DXF and DWG in 2D.
- **Only the picture stored in the file:** Creo and Pro/ENGINEER 2000i–2001 with compressed
  parts, SolidWorks parts without a 3D body, and a few CATIA V5 files (3 of 79 tested) with
  a different point table.
- **Not supported:** assemblies (.sldasm, .CATProduct) and SolidWorks drawings (.slddrw).
  Creo files with a version extension (`part.prt.5`) are seen by Windows as `.5`.
- SolidWorks fillets are approximate; old Pro/ENGINEER models have no edges.
- OBJ colours come from vertex colours only (`.mtl` files are not read).
- The installer is not code-signed yet (SmartScreen warning).
- Silent installation does not restart File Explorer; after an upgrade the new preview may
  show only after Explorer is restarted or you sign in again.
- Browser demo: no Chinese, Japanese, Korean, Hindi and Thai (the built-in font has no such
  characters) and no fast kernel.

## Android app

<img src="docs/slike/en/android.png" width="230" align="right" alt="3D CAD Preview on an Android phone: 3MF gear with the smallest stock">

The same viewer for phones and tablets (Android 8.0 or newer): open a CAD file from Files,
Gmail or Drive with “Open with” or “Share”, or press **Open**. Same file types, dimensions,
stock and cutting data.

| Gesture | Effect |
|---|---|
| 1 finger | rotate around the centre of the part (moves a drawing) |
| 2 fingers | move; pinch to zoom |
| 3 fingers, move one | rotate about one axis: left-right X, up-down Y, diagonal Z |
| 4 fingers, move one | section along X, Y or Z (same directions); the gold button removes it |
| double tap a face | view it square-on |
| triple tap | fit |

- **No permissions, not even network access** — your files stay on the device.
- Download the `.apk` from [Releases](https://github.com/luxtyum/3d-cad-preview/releases?q=android)
  and allow installation from this source. It is not in Google Play.
- STEP, IGES, Parasolid, SolidWorks and ACIS need an up-to-date Android System WebView.

Source and build: [`android/`](android) (Slovenian).

<br clear="right">

## Privacy

The program sends nothing over the network; the Android app has no network permission at all. Settings are stored in the current user's
registry only. The [browser demo](https://luxtyum.github.io/3d-cad-preview/) opens your
file only in the browser (the same program, compiled to WebAssembly); nothing is uploaded
and there are no cookies or analytics. Source: [`web/`](web).

## Building and tests

See [GRADNJA.md](GRADNJA.md) (Slovenian). In short: `./gradi.sh` (Go 1.25, clang, lld,
llvm-windres); the build is reproducible bit for bit.

```
go test ./...
vzorci/prenesi.sh && go test -run TestCATIAVzorci -v .   # 20 public CATIA models
```

On Windows run `./gradi.sh` first (the installer embeds the package it builds).
Developer documentation (build notes, code comments) is in Slovenian.

## Licences and sources

- Our source code: MIT ([LICENSE](LICENSE)), Copyright (c) 2026 LUXTYUM (luxtyum.si).
- STEP and IGES are read by **Open CASCADE Technology** (https://dev.opencascade.org) via
  occt-import-js, under LGPL-2.1 with the Open CASCADE exception. You can replace the
  library: put your own `occt.wasm` in the program folder, or replace it in `assets/` and
  rebuild (GRADNJA.md). The library's source code is attached to every release.
- The DWG reader is our own, written from the public Open Design Alliance specification.
- The CATIA reader follows the public specification of the
  [cadmpeg](https://github.com/cadmpeg/cadmpeg) project (CC-BY-4.0).
- All libraries and licences: the `licence/` folder (`TRETJE-OSEBE.txt`), GRADNJA.md and
  [docs/LICENCA.md](docs/LICENCA.md). Legal notice and trademarks: [PRAVNO.md](PRAVNO.md).
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md). Bugs and ideas:
  [Issues](https://github.com/luxtyum/3d-cad-preview/issues/new/choose) (do not attach
  confidential CAD files). Security problems: report privately, see [SECURITY.md](SECURITY.md).

## Code signing policy

The installer is currently **not code-signed**, so Windows shows a SmartScreen warning the
first time it is run. Every release is built from this source code by GitHub Actions and
lists the SHA-256 checksum of the installer (`SHA256SUMS.txt`). Team roles, the build and
the privacy policy: [SIGNING.md](SIGNING.md).

## Support

If you find this project useful, you can support its development by buying us a coffee.
All contributions are entirely voluntary and are used for the development and costs of
the project.

<a href="https://buymeacoffee.com/luxtyum"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-support-C9A24D?style=for-the-badge&logo=buymeacoffee&logoColor=white" alt="Buy Me a Coffee"></a>

---

<div align="center"><sub>Made by <a href="https://luxtyum.si">LUXTYUM</a> · open source for everyone</sub></div>
