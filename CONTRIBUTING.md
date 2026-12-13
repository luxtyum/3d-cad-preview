# Prispevki / Contributing

Hvala za vsak prispevek (popravek, prevod, opis napake).

- Napake in predlogi: obrazca na https://github.com/luxtyum/3d-cad-preview/issues/new/choose.
  Ne prilagajte zaupnih CAD datotek; prijave so javne. Varnostne težave prijavite zasebno
  (SECURITY.md).

- Prispevki k izvorni kodi se sprejemajo pod licenco **MIT** (LICENSE), enako kot preostala
  koda. Z oddajo spremembe (pull request) potrjujete, da imate pravico do prispevka in ga
  dajete pod to licenco (Developer Certificate of Origin, https://developercertificate.org;
  commit lahko podpišete z `git commit -s`).
- Ne dodajajte kode ali knjižnic pod GPL ali drugo licenco, ki ni združljiva z MIT.
- Ne dodajajte CAD datotek tujih avtorjev; preizkusi jih prenesejo (`vzorci/`).
- Zapise datotek razvozlavajte samo iz javne dokumentacije in javnih vzorcev; nikoli ne
  razstavljajte ali dekompilirajte komercialnih programov.
- Pred oddajo: `go vet ./...`, `gofmt -l .` (prazno) in `go test ./...` (zeleno).
- Nova besedila za uporabnika gredo prek `T()` in v vse datoteke `prevodi/`.

Bugs and ideas: use the forms at https://github.com/luxtyum/3d-cad-preview/issues/new/choose
and do not attach confidential CAD files. Security problems: report privately (SECURITY.md).

Contributions are accepted under the **MIT License**. By submitting a pull request you
certify that you have the right to submit it under this licence (DCO). Do not add GPL
code, third-party CAD files, or anything derived from disassembling commercial software.
