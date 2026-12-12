# 3D CAD Preview

Free, open-source preview pane and thumbnails for CAD files in Windows File Explorer —
with dimensions, the smallest stock and cutting data. MIT licence. The user interface is
available in 34 languages.

*[Slovenščina](README.sl.md)*

This project was developed by LUXTYUM (luxtyum.si) as an open-source initiative for the wider public.

## Download and installation

Download `3D-CAD-Preview-<version>-setup.exe` from
[Releases](https://github.com/luxtyum/3d-cad-preview/releases) and run it.

- No administrator rights are needed: it installs for the current user only.
- During setup you choose the language, the file types and the largest file size (setup
  measures your computer and suggests a size that opens in about 10 seconds).
- Uninstall in Settings → Apps.
- Until the installer is code-signed, Windows shows a SmartScreen warning
  (“More info” → “Run anyway”).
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

For every 3D model the smallest stock is shown (box or cylinder, axis-aligned or oblique)
with an adjustable allowance. Click a flat face of the model to put the stock on it. In
drawings, open contours can be hidden with the “Open contours” button and closed loops filled
with “Fill Closed Loops”. A file larger than the set limit can be opened in the pane with
“Open anyway”. Units: millimetres or inches.

## Speed

Approximate time to first display (preview pane) on an AMD Ryzen 5 5600X (6 cores, 2020).
On older or laptop processors expect 1.5 to 3 times longer.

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

Thumbnails have a 45 s limit. Files larger than the set maximum size (default 20 MB) are
not opened.

## Privacy

The program sends nothing over the network. Settings are stored in the current user's
registry only.

## Building

See [GRADNJA.md](GRADNJA.md) (Slovenian). In short: `./gradi.sh` (Go 1.25, clang, lld,
llvm-windres); the build is reproducible bit for bit.

## Tests

```
go test ./...
vzorci/prenesi.sh && go test -run TestCATIAVzorci -v .   # 20 public CATIA models
```

On Windows run `./gradi.sh` first (the installer embeds the package it builds).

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
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md). Code signing: [SIGNING.md](SIGNING.md).

## Code signing policy

Free code signing provided by SignPath.io, certificate by SignPath Foundation.
Team roles, what is signed and the privacy policy: [SIGNING.md](SIGNING.md).

Developer documentation (build notes, code comments) is in Slovenian.

## Support

If you find this project useful, you can support its development by buying us a coffee.
All contributions are entirely voluntary and are used for the development and costs of
the project.

[☕ Buy Me a Coffee](https://buymeacoffee.com/luxtyum)
