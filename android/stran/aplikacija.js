// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Dodatek k web/stran.js za aplikacijo Android: vzorci, besedila, meni in datoteke,
// ki jih odpre druga aplikacija (Pregledovalnik.java pokliče cadpOdpri).
"use strict";

window.CADP_APP = {
  vzorci: [
    ["zobnik.3mf", "3MF"],
    ["nosilec.stl", "STL"],
    ["nist-ftc-06.stp", "STEP"],
    ["prirobnica.dxf", "DXF"],
    ["ploscica.dxf", "DXF *"],
  ],
  besedila: {
    en: { open: "Open", licence: "Legal notice", knjiznice: "Libraries and licences (Open CASCADE, LGPL-2.1)", privacy: "🔒 The app has no network permission. Your files stay on this device.",
      slow: "STEP and IGES are read by Open CASCADE and can take a while on a phone.",
      kretnje: "One finger rotates (moves a drawing), two fingers zoom and move, three fingers rotate around the part in the middle of the screen (for long models), double tap resets.",
      podpora: "The app is free and open source. If you find it useful, you can support its development. Contributions are entirely voluntary and unlock nothing.",
      old: "STEP, IGES and Parasolid files need a newer Android System WebView. Update it in Google Play and try again.",
      noread: "The file {1} cannot be read." },
    sl: { open: "Odpri", licence: "Pravno obvestilo", knjiznice: "Knjižnice in licence (Open CASCADE, LGPL-2.1)", privacy: "🔒 Aplikacija nima dovoljenja za omrežje. Datoteke ostanejo v tej napravi.",
      slow: "STEP in IGES bere Open CASCADE, kar na telefonu lahko traja.",
      kretnje: "En prst vrti (risbo premika), dva prsta povečata in premakneta, trije vrtijo okoli dela na sredini slike (za dolge modele), dvojni dotik ponastavi.",
      podpora: "Aplikacija je brezplačna in odprtokodna. Če ti koristi, lahko podpreš njen razvoj. Prispevki so povsem prostovoljni in ne odklenejo ničesar.",
      old: "Datoteke STEP, IGES in Parasolid potrebujejo novejši Android System WebView. Posodobi ga v Trgovini Play in poskusi znova.",
      noread: "Datoteke {1} ni mogoče prebrati." },
  },
};

const meni = document.getElementById("meni");
document.getElementById("meniGumb").onclick = () => { meni.hidden = !meni.hidden; };
document.getElementById("vzorci").addEventListener("click", () => { meni.hidden = true; });

// Gumb Nazaj: true, če je zaprl meni.
window.cadpNazaj = () => { const o = !meni.hidden; meni.hidden = true; return o; };

window.cadpOdpri = async (ime, naslov) => {
  meni.hidden = true;
  try {
    const r = await fetch(naslov);
    if (!r.ok) throw new Error(r.status);
    odpri(ime, await r.arrayBuffer());
  } catch (e) {
    console.warn(e);
    pokazi(t("noread", ime));
    setTimeout(() => { if (!odpiram && pripravljen) pokazi(null); }, 4000);
  }
};
