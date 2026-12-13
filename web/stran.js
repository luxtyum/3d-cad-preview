// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Stran za preizkus v brskalniku: platno, miška, povleci in spusti, vzorci.
// Datoteke se berejo samo lokalno (FileReader); nič se ne pošlje po omrežju.
"use strict";

const VZORCI = [
  ["znak-luxtyum.3mf", "LUXTYUM 3MF"],
  ["nosilec.stl", "STL"],
  ["zobnik.3mf", "3MF"],
  ["nist-ftc-06.stp", "STEP"],
  ["prirobnica.dxf", "DXF"],
  ["ploscica.dxf", "DXF *"],
];

// Besedila strani (program sam ima 34 jezikov v prevodi/).
const BESEDILA = {
  en: { sub: "Try the Windows File Explorer preview in your browser", open: "Open your file…",
    dl: "Download for Windows", samples: "Samples:", drop: "Drop the file here",
    loading: "Loading the viewer…", reading: "Opening {1}…",
    privacy: "🔒 Your file is opened only in this browser – nothing is uploaded.",
    drag: "Drag a CAD file onto the view", slow: "STEP and IGES are read by Open CASCADE and can take a while in the browser; the Windows program is faster.",
    gap: "* drawing with open contours" },
  sl: { sub: "Preizkusi predogled iz Raziskovalca kar v brskalniku", open: "Odpri svojo datoteko …",
    dl: "Prenos za Windows", samples: "Vzorci:", drop: "Spusti datoteko sem",
    loading: "Nalagam predogled …", reading: "Odpiram {1} …",
    privacy: "🔒 Datoteka se odpre samo v tem brskalniku – nič se ne naloži na strežnik.",
    drag: "Povleci CAD datoteko na pogled", slow: "STEP in IGES bere Open CASCADE, kar v brskalniku lahko traja; program v Windows je hitrejši.",
    gap: "* risba z nesklenjenimi konturami" },
};

const platno = document.getElementById("platno");
const ctx = platno.getContext("2d");
const okno = document.getElementById("okno");
const stanje = document.getElementById("stanje");
const sporocilo = document.getElementById("sporocilo");
const izbJezik = document.getElementById("jezik");
let jezik = "en", pripravljen = false, vLetu = 0, zadnjiPremik = null, odpiram = false;

function t(k, a) {
  const s = (BESEDILA[jezik] || BESEDILA.en)[k] || BESEDILA.en[k];
  return a === undefined ? s : s.replace("{1}", a);
}

function prevedi() {
  document.documentElement.lang = jezik;
  for (const e of document.querySelectorAll("[data-t]")) e.textContent = t(e.dataset.t);
}

function pokazi(besedilo) {
  if (besedilo === null) { stanje.style.display = "none"; return; }
  stanje.style.display = "flex";
  sporocilo.textContent = besedilo;
}

// Predogled teče v delovni niti (delavec.js); vsak ukaz vrne sliko, če se je kaj spremenilo.
const delavec = new Worker("delavec.js");
let stevec = 0;
function poslji(fn, args, slika = true, prenos = []) {
  vLetu++;
  delavec.postMessage({ id: ++stevec, fn, args, slika }, prenos);
}
// Premiki miške se ne nabirajo: pošlje se le zadnji, ko je prejšnja slika narisana.
function premik(args, slika) {
  if (vLetu > 0) { zadnjiPremik = [args, slika]; return; }
  poslji("premik", args, slika);
}

delavec.onmessage = e => {
  const m = e.data;
  if (m.tip === "pripravljen") { zagon(m.jeziki); return; }
  if (m.tip === "napaka") { pokazi(m.napaka); return; }
  vLetu--;
  if (m.pix && m.w === platno.width && m.h === platno.height) {
    ctx.putImageData(new ImageData(new Uint8ClampedArray(m.pix), m.w, m.h), 0, 0);
  }
  if (m.fn === "odpri") {
    odpiram = false;
    if (m.napaka) console.warn(m.napaka); // napako izriše tudi predogled sam
    pokazi(null);
  }
  if (vLetu === 0 && zadnjiPremik) {
    const [a, s] = zadnjiPremik;
    zadnjiPremik = null;
    poslji("premik", a, s);
  }
};

function velikost() {
  const r = okno.getBoundingClientRect(), d = window.devicePixelRatio || 1;
  platno.width = Math.max(50, Math.round(r.width * d));
  platno.height = Math.max(50, Math.round(r.height * d));
  if (pripravljen) poslji("velikost", [platno.width, platno.height, d], "polno");
}

function xy(e) {
  const r = platno.getBoundingClientRect(), d = window.devicePixelRatio || 1;
  return [Math.round((e.clientX - r.left) * d), Math.round((e.clientY - r.top) * d)];
}

function odpri(ime, podatki) {
  if (!pripravljen || odpiram) return;
  odpiram = true;
  const st = /\.(step|stp|igs|iges|x_t|x_b|sldprt|sat|sab)$/i.test(ime);
  pokazi(t("reading", ime) + (st ? "\n" + t("slow") : ""));
  for (const b of document.querySelectorAll("#vzorci .btn")) b.classList.toggle("on", b.dataset.ime === ime);
  document.title = ime + " – 3D CAD Preview";
  const u8 = new Uint8Array(podatki);
  poslji("odpri", [u8], "polno", [u8.buffer]);
}

async function vzorec(ime) {
  const r = await fetch("vzorci/" + ime);
  odpri(ime, await r.arrayBuffer());
}

function datoteka(f) {
  if (!f) return;
  const r = new FileReader();
  r.onload = () => odpri(f.name, r.result);
  r.readAsArrayBuffer(f);
}

// Miška in dotik
let vlecem = false;
platno.addEventListener("pointerdown", e => {
  if (!pripravljen) return;
  platno.focus();
  platno.setPointerCapture(e.pointerId);
  const [x, y] = xy(e), gumb = e.button === 2 || e.button === 1 ? 2 : 1;
  if (e.detail === 2 && gumb === 1) { poslji("dvoklik", [x, y], "polno"); return; }
  vlecem = true;
  poslji("dol", [gumb, x, y, e.ctrlKey || e.shiftKey || e.metaKey], "polno");
});
platno.addEventListener("pointermove", e => {
  if (!pripravljen) return;
  premik(xy(e), vlecem ? "hitro" : "polno");
});
platno.addEventListener("pointerup", () => {
  if (!pripravljen) return;
  vlecem = false;
  zadnjiPremik = null;
  poslji("gor", [], "polno");
});
platno.addEventListener("contextmenu", e => e.preventDefault());
platno.addEventListener("wheel", e => {
  if (!pripravljen) return;
  e.preventDefault();
  const [x, y] = xy(e);
  poslji("kolo", [-Math.sign(e.deltaY), x, y], "polno");
}, { passive: false });
platno.addEventListener("keydown", e => {
  if (!pripravljen) return;
  const k = { Escape: 0x1B, ArrowLeft: 0x25, ArrowUp: 0x26, ArrowRight: 0x27, ArrowDown: 0x28, Home: 0x24, "+": 0xBB, "-": 0xBD }[e.key];
  if (k !== undefined) { e.preventDefault(); poslji("tipka", [k], "polno"); }
});

// Povleci in spusti
let globina = 0;
document.addEventListener("dragenter", e => { e.preventDefault(); if (++globina === 1) okno.classList.add("nad"); });
document.addEventListener("dragleave", () => { if (--globina <= 0) { globina = 0; okno.classList.remove("nad"); } });
document.addEventListener("dragover", e => e.preventDefault());
document.addEventListener("drop", e => {
  e.preventDefault();
  globina = 0;
  okno.classList.remove("nad");
  datoteka(e.dataTransfer.files[0]);
});
document.getElementById("datoteka").addEventListener("change", e => datoteka(e.target.files[0]));

// Vzorci
const vrsta = document.getElementById("vzorci");
for (const [ime, oznaka] of VZORCI) {
  const b = document.createElement("button");
  b.className = "btn";
  b.dataset.ime = ime;
  b.textContent = oznaka;
  b.title = ime;
  b.onclick = () => vzorec(ime);
  vrsta.appendChild(b);
}
const opomba = document.createElement("span");
opomba.className = "lbl";
opomba.dataset.t = "gap";
vrsta.appendChild(opomba);

new ResizeObserver(velikost).observe(okno);

// Zagon, ko je predogled v delovni niti pripravljen.
function zagon(l) {
  const shranjen = localStorage.getItem("cadp-jezik");
  const brskalnik = (navigator.language || "en").slice(0, 2).toLowerCase();
  const kode = [];
  for (let i = 0; i < l.length; i += 2) {
    kode.push(l[i]);
    izbJezik.add(new Option(l[i + 1], l[i]));
  }
  jezik = kode.includes(shranjen) ? shranjen : kode.includes(brskalnik) ? brskalnik : "en";
  izbJezik.value = jezik;
  const palci = /^en-US$/i.test(navigator.language || "");
  poslji("jezik", [jezik, palci], false);
  izbJezik.onchange = () => {
    jezik = izbJezik.value;
    localStorage.setItem("cadp-jezik", jezik);
    poslji("jezik", [jezik, palci], "polno");
    prevedi();
  };
  prevedi();
  pripravljen = true;
  velikost();
  vzorec(VZORCI[0][0]);
}

prevedi();
