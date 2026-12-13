<!-- SPDX-License-Identifier: MIT -->
# Code signing policy

**Current status:** releases are not code-signed yet. Windows therefore shows a
SmartScreen warning (“More info” → “Run anyway”). Each release lists the SHA-256
checksum of the installer in `SHA256SUMS.txt`, so you can check that the file you
downloaded is the one built by GitHub Actions. The rules below apply once signing is set up.

## What is signed

Only the installer `3D-CAD-Preview-<version>-setup.exe` is signed. It is built by
[`.github/workflows/izdaja.yml`](.github/workflows/izdaja.yml) on GitHub-hosted runners
from the source code in this repository, when a version tag (`v*`) is pushed. Files built
by hand are never signed. Every signing request is approved manually.

The installer contains unsigned binaries of upstream open source projects
(`occt.wasm`, built from [occt-import-js](https://github.com/kovacsv/occt-import-js) with
Open CASCADE Technology, LGPL-2.1); their source code is attached to every release.

## Team roles

- Committers and reviewers: [members of the LUXTYUM organization](https://github.com/orgs/luxtyum/people)
- Approvers: [owners of the LUXTYUM organization](https://github.com/orgs/luxtyum/people?query=role%3Aowner)

Changes proposed by anyone else (pull requests) are reviewed by a committer before they
are merged.

## Privacy policy

This program will not transfer any information to other networked systems unless
specifically requested by the user or the person installing or operating it.

3D CAD Preview sends nothing over the network. Its settings are stored only in the
current user's registry (`HKCU\Software\3D CAD Preview`).

---

# Podpisovanje kode (slovensko)

Izdaje zaenkrat niso podpisane, zato Windows pokaže opozorilo SmartScreen. Vsaki izdaji je
priložena kontrolna vsota SHA-256 (`SHA256SUMS.txt`). Ko bo podpisovanje urejeno, se podpiše samo namestitveni program, ki ga zgradi `.github/workflows/izdaja.yml` iz te
izvorne kode na strežnikih GitHub; ročno zgrajene datoteke se ne podpisujejo. Vsako
podpisovanje ročno odobri lastnik organizacije LUXTYUM. Program ne pošilja nobenih
podatkov po omrežju.
