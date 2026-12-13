<!-- SPDX-License-Identifier: MIT -->
# WinGet – paket LUXTYUM.3DCADPreview

Po objavi izdaje (prva z tiho namestitvijo je 1.5.3) se lahko program namesti z

```
winget install LUXTYUM.3DCADPreview
```

ko je manifest sprejet v uradni repozitorij https://github.com/microsoft/winget-pkgs.

## Postopek ob vsaki izdaji

1. Izdaja je objavljena na GitHubu kot celota (CLAUDE.md, kontrolni seznam).
2. SHA-256 namestitvenega programa vzemi iz `SHA256SUMS.txt` izdaje (enak je tistemu, ki ga
   GitHub kaže ob datoteki).
3. `winget/manifest.sh <različica> <sha256>` → `winget/izhod/manifests/l/LUXTYUM/3DCADPreview/<različica>/`
4. Preveri: `winget validate --manifest <mapa>`; po želji preizkusi namestitev v
   Windows Sandbox: `winget install --manifest <mapa>` (zahteva `winget settings --enable LocalManifestFiles`).
5. Oddaja (**samo s potrditvijo lastnika**, to je javna objava): fork `microsoft/winget-pkgs`,
   mapo iz koraka 3 dodaj na isto pot in odpri pull request, ali `wingetcreate submit <mapa>`.
   Microsoftov preverjalnik namestitev zažene tiho (`/tiho`) v peskovniku.

Namestitveni program ni podpisan; WinGet ga vseeno sprejme, preveri pa ga z Microsoft Defenderjem.

Prva oddaja: 1.5.3, pull request https://github.com/microsoft/winget-pkgs/pull/505224 (fork
`LuxtyumRD/winget-pkgs`, veja `LUXTYUM.3DCADPreview-<različica>`). Microsoft zahteva shemo
manifesta 1.28.0 (skripta jo uporablja) in podpis pogodbe CLA (enkrat, lastnik v komentarju PR).

## Kaj manifest pove

- `InstallerType: exe`, `Scope: user` (brez skrbniških pravic), stikalo za tiho namestitev `/tiho`.
- `ProductCode: 3DCADPreview` je ime ključa v `HKCU\…\Uninstall`, zato WinGet prepozna nameščeno
  različico (`winget list`, `winget upgrade`) in odstrani s `QuietUninstallString` (`/odstrani /tiho`).
- `UpgradeBehavior: install`: nova različica se namesti čez staro in ohrani nastavitve.
