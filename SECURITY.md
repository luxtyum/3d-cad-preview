<!-- SPDX-License-Identifier: MIT -->
# Security policy

3D CAD Preview opens CAD files from many sources inside Windows File Explorer, so a
malformed or malicious file is the main risk. We take such reports seriously.

## Supported versions

Only the [latest release](https://github.com/luxtyum/3d-cad-preview/releases/latest)
receives security fixes. Please check that the problem still happens there.

## Reporting a vulnerability

**Please do not report security problems in public issues.** Report them privately:

1. **GitHub (preferred):** [Report a vulnerability](https://github.com/luxtyum/3d-cad-preview/security/advisories/new)
   (repository tab *Security* → *Report a vulnerability*). Only the maintainers see it.
2. **E-mail:** info@luxtyum.si with the subject “3D CAD Preview security”.

Please include the program version, Windows version, the steps and, if possible, a small
file that shows the problem. Send a file only if you may share it; it is used only to fix
the problem and is deleted afterwards.

We aim to confirm the report within 7 days and to agree with you on a date for the fix and
the public advisory. Credit is given in the advisory unless you prefer otherwise.

## In scope

- A CAD file that makes the preview handler, the thumbnail handler or `3dcadpreview.exe`
  run code, read or write files outside what it needs, or access the network.
- A file that crashes or hangs File Explorer instead of only failing to show a preview.
- The installer or uninstaller changing anything outside the current user's settings
  (`HKCU`) and `%LOCALAPPDATA%\Programs\3D CAD Preview`.
- The browser demo sending a file anywhere (it must stay in the browser).

A file that simply does not open, or opens wrongly, is a normal bug: use the
[bug report form](https://github.com/luxtyum/3d-cad-preview/issues/new/choose).

---

# Varnostna pravila (slovensko)

Varnostnih težav (npr. datoteka, ki povzroči izvajanje kode, zruši Raziskovalca ali pošlje
podatke po omrežju) **ne objavljajte v javnih prijavah**. Prijavite jih zasebno na GitHubu
(*Security* → *Report a vulnerability*) ali po e-pošti na info@luxtyum.si z zadevo
»3D CAD Preview varnost«. Navedite različico programa in Windows, korake in, če smete, majhno
datoteko, ki težavo pokaže. Popravke dobi samo zadnja izdaja. Prijavo poskušamo potrditi v
7 dneh.
