<!-- SPDX-License-Identifier: MIT -->
# Changes / Spremembe

Every release lists what is new, what is fixed and the known limitations. The section of a
version is used as the description of its release on GitHub.
Vsaka izdaja navede novosti, popravke in znane omejitve; razdelek različice je opis izdaje.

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

- Preview pane and thumbnails for STEP, IGES, ACIS, Parasolid, SolidWorks, CATIA V5,
  Pro/ENGINEER, STL, 3MF, AMF, OBJ, DXF and DWG; smallest stock, cutting data, 34 languages.
- Upgrading from “CAD predogled” removes the old installation automatically.
- Not code-signed (SmartScreen warning). This release has no `SHA256SUMS.txt`; the SHA-256
  of the installer is shown by GitHub next to the file.
