#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
# Manifest za WinGet (paket LUXTYUM.3DCADPreview) za objavljeno izdajo.
#   winget/manifest.sh <različica> <sha256 namestitvenega programa> [izhodna mapa]
# SHA-256 je v SHA256SUMS.txt ob izdaji. Izid: <mapa>/manifests/l/LUXTYUM/3DCADPreview/<različica>/
# Postopek oddaje: winget/README.md. Tiha namestitev (/tiho) obstaja od 1.5.3 naprej.
set -e
v=$1
sha=$(echo "$2" | tr a-f A-F)
[ -n "$v" ] && [ ${#sha} -eq 64 ] || { echo "uporaba: $0 <različica> <sha256> [mapa]" >&2; exit 2; }
o=${3:-winget/izhod}/manifests/l/LUXTYUM/3DCADPreview/$v
mkdir -p "$o"
id=LUXTYUM.3DCADPreview
mv=1.28.0
cat > "$o/$id.yaml" <<K
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $v
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $mv
K
cat > "$o/$id.installer.yaml" <<K
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $v
InstallerType: exe
Scope: user
InstallModes:
- interactive
- silent
- silentWithProgress
InstallerSwitches:
  Silent: /tiho
  SilentWithProgress: /tiho
UpgradeBehavior: install
ProductCode: 3DCADPreview
AppsAndFeaturesEntries:
- DisplayName: 3D CAD Preview
  Publisher: LUXTYUM (luxtyum.si)
  ProductCode: 3DCADPreview
ReleaseDate: $(date +%Y-%m-%d)
Installers:
- Architecture: x64
  InstallerUrl: https://github.com/luxtyum/3d-cad-preview/releases/download/v$v/3D-CAD-Preview-$v-setup.exe
  InstallerSha256: $sha
ManifestType: installer
ManifestVersion: $mv
K
cat > "$o/$id.locale.en-US.yaml" <<K
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $v
PackageLocale: en-US
Publisher: LUXTYUM
PublisherUrl: https://luxtyum.si
PublisherSupportUrl: https://github.com/luxtyum/3d-cad-preview/issues
PackageName: 3D CAD Preview
PackageUrl: https://github.com/luxtyum/3d-cad-preview
License: MIT
LicenseUrl: https://github.com/luxtyum/3d-cad-preview/blob/main/LICENSE
Copyright: Copyright (c) 2026 LUXTYUM (luxtyum.si)
ShortDescription: Preview pane and thumbnails for CAD files in Windows File Explorer.
Description: |-
  See inside CAD files right in File Explorer: STEP, IGES, ACIS, Parasolid, SolidWorks, CATIA V5,
  Pro/ENGINEER, STL, 3MF, AMF, OBJ, DXF and DWG. 3D models and drawings with dimensions, the
  smallest stock and cutting data. 34 languages, no administrator rights, sends nothing over the network.
Tags:
- cad
- step
- iges
- dwg
- dxf
- stl
- 3mf
- solidworks
- catia
- parasolid
- preview
- thumbnails
- file-explorer
ReleaseNotesUrl: https://github.com/luxtyum/3d-cad-preview/releases/tag/v$v
Documentations:
- DocumentLabel: User guide
  DocumentUrl: https://github.com/luxtyum/3d-cad-preview/blob/main/docs/GUIDE.md
ManifestType: defaultLocale
ManifestVersion: $mv
K
echo "$o"
