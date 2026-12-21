# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
#
# Podpise APK za objavo s kljucem lastnika. Geslo vprasa apksigner; skripta ga ne vidi in
# ga nikamor ne zapise. Kljuc ne sme v repozitorij.
#   powershell -ExecutionPolicy Bypass -File android\podpisi.ps1 [-Kljuc pot.jks]
# Prej zazeni android/gradi.sh. Nastaneta android\izhod\3D-CAD-Preview-Android-<v>.apk in
# SHA256SUMS.txt.
param(
    [string]$Kljuc = "$env:USERPROFILE\3D-CAD-Preview-kljuc\3d-cad-preview.jks",
    [string]$Ime = "3dcadpreview",
    [string]$Geslo = ""   # samo za preizkus skripte: oblika apksigner, npr. file:geslo.txt
)
$ErrorActionPreference = 'Stop'
$mapa = Join-Path $PSScriptRoot 'izhod'
$vir = Join-Path $mapa 'delo\poravnan.apk'
$v = (Get-Content (Join-Path $PSScriptRoot 'VERZIJA')).Trim()
$apk = Join-Path $mapa "3D-CAD-Preview-Android-$v.apk"
$sdk = $env:ANDROID_HOME
if (-not $sdk) { $sdk = "$env:LOCALAPPDATA\Android\Sdk" }
$jar = "$sdk\build-tools\35.0.0\lib\apksigner.jar"
if (-not (Test-Path $vir)) { throw "Ni $vir - najprej zazeni android/gradi.sh" }
if (-not (Test-Path $Kljuc)) { throw "Ni kljuca $Kljuc" }
$a = @('-jar', $jar, 'sign', '--ks', $Kljuc, '--ks-key-alias', $Ime, '--v4-signing-enabled', 'false', '--out', $apk)
if ($Geslo) { $a += @('--ks-pass', $Geslo) }
& java '--enable-native-access=ALL-UNNAMED' @a $vir
if ($LASTEXITCODE -ne 0) { throw 'Podpis ni uspel.' }
& java '--enable-native-access=ALL-UNNAMED' -jar $jar verify --print-certs $apk
if ($LASTEXITCODE -ne 0) { throw 'Preverjanje podpisa ni uspelo.' }
$h = (Get-FileHash $apk -Algorithm SHA256).Hash.ToLower()
[IO.File]::WriteAllText((Join-Path $mapa 'SHA256SUMS.txt'), "$h  $(Split-Path $apk -Leaf)`n")
Write-Host "Podpisano: $apk"
Write-Host "SHA-256:   $h"
