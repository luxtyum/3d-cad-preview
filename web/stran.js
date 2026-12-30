// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Stran za preizkus v brskalniku: platno, miška, povleci in spusti, vzorci.
// Datoteke se berejo samo lokalno (FileReader); nič se ne pošlje po omrežju.
"use strict";

// Aplikacija za Android (android/index.html) določi svoje vzorce in besedila v CADP_APP.
const APP = window.CADP_APP || null;

const VZORCI = APP ? APP.vzorci : [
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
    old: "This browser is too old for STEP, IGES and Parasolid files. Update it and try again.",
    gap: "* drawing with open contours" },
  sl: { sub: "Preizkusi predogled iz Raziskovalca kar v brskalniku", open: "Odpri svojo datoteko …",
    dl: "Prenos za Windows", samples: "Vzorci:", drop: "Spusti datoteko sem",
    loading: "Nalagam predogled …", reading: "Odpiram {1} …",
    privacy: "🔒 Datoteka se odpre samo v tem brskalniku – nič se ne naloži na strežnik.",
    drag: "Povleci CAD datoteko na pogled", slow: "STEP in IGES bere Open CASCADE, kar v brskalniku lahko traja; program v Windows je hitrejši.",
    old: "Ta brskalnik je prestar za datoteke STEP, IGES in Parasolid. Posodobi ga in poskusi znova.",
    gap: "* risba z nesklenjenimi konturami" },
};

if (APP) for (const j in APP.besedila) Object.assign(BESEDILA[j] || (BESEDILA[j] = {}), APP.besedila[j]);

const platno = document.getElementById("platno");
// Z grafičnim čipom riše delovna nit (izris.js), sicer dobi stran narisano sliko.
let ctx = null, sirina = 0, visina = 0;
function imaGpe() {
  if (!platno.transferControlToOffscreen || /[?&]gpe=0/.test(location.search)) return false;
  const gl = document.createElement("canvas").getContext("webgl2");
  if (gl) gl.getExtension("WEBGL_lose_context")?.loseContext();
  return !!gl;
}
const okno = document.getElementById("okno");
const stanje = document.getElementById("stanje");
const sporocilo = document.getElementById("sporocilo");
const izbJezik = document.getElementById("jezik");
let jezik = "en", pripravljen = false, vLetu = 0, zadnjiPremik = null, odpiram = false;
let zaOcct = false; // odprta datoteka potrebuje jedro OCCT
let scip = null; // ščip z dvema prstoma, ki še ni poslan: { f, x, y, dx, dy }
let vrti = null; // premik kretnje s tremi ali štirimi prsti, ki še ni poslan: { dx, dy }
let brezOcct = false; // brskalnik ne zna prevesti jedra OCCT (izjeme exnref)
let cakaOdpri = null; // datoteka, ki čaka na zagon ali konec prejšnjega branja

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
  if (m.tip === "brezGpe") { console.warn(m.napaka); location.search = "?gpe=0"; return; } // znova brez grafičnega čipa
  if (m.tip === "brezOcct") { brezOcct = true; return; }
  if (m.tip === "napaka") { pokazi(m.napaka); return; }
  vLetu--;
  if (m.pix && ctx && m.w === sirina && m.h === visina) {
    ctx.putImageData(new ImageData(new Uint8ClampedArray(m.pix), m.w, m.h), 0, 0);
  }
  if (m.fn === "odpri") {
    odpiram = false;
    if (m.napaka) console.warn(m.napaka); // napako izriše tudi predogled sam
    pokazi(m.napaka && brezOcct && zaOcct ? t("old") : null);
    if (cakaOdpri) { const [i, p] = cakaOdpri; cakaOdpri = null; odpri(i, p); }
  }
  if (vLetu === 0 && scip) posljiScip();
  if (vLetu === 0 && vrti) posljiVrti();
  if (vLetu === 0 && zadnjiPremik) {
    const [a, s] = zadnjiPremik;
    zadnjiPremik = null;
    poslji("premik", a, s);
  }
};

function velikost() {
  const r = okno.getBoundingClientRect(), d = window.devicePixelRatio || 1;
  sirina = Math.max(50, Math.round(r.width * d));
  visina = Math.max(50, Math.round(r.height * d));
  if (ctx) { platno.width = sirina; platno.height = visina; }
  if (pripravljen) poslji("velikost", [sirina, visina, d], "polno");
}

function xy(e) {
  const r = platno.getBoundingClientRect(), d = window.devicePixelRatio || 1;
  return [Math.round((e.clientX - r.left) * d), Math.round((e.clientY - r.top) * d)];
}

function odpri(ime, podatki) {
  if (!pripravljen || odpiram) { cakaOdpri = [ime, podatki]; return; }
  odpiram = true;
  const st = zaOcct = /\.(step|stp|igs|iges|x_t|x_b|sldprt|sat|sab)$/i.test(ime);
  pokazi(t("reading", ime) + (st ? "\n" + t("slow") : ""));
  for (const b of document.querySelectorAll("#vzorci .btn")) b.classList.toggle("on", b.dataset.ime === ime);
  const napisIme = document.getElementById("ime");
  if (napisIme) napisIme.textContent = ime;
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
let vlecem = false, zadnjiDol = null;
const prsti = new Map(); // dotiki zaslona: pointerId → [x, y]
let dvaPrsta = false;    // ščip traja, dokler niso dvignjeni vsi prsti
let kretnja = 0;         // 3: vrtenje po osi, 4: prerez, prav tako do zadnjega (kretnje.go)
const premaknjen = new Map(); // pointerId → čas zadnjega premika prsta

function sredina() {
  const [a, b] = [...prsti.values()];
  return [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2, Math.max(1, Math.hypot(a[0] - b[0], a[1] - b[1]))];
}
function posljiScip() {
  const s = scip;
  scip = null;
  poslji("scip", [s.f, Math.round(s.x), Math.round(s.y), s.dx, s.dy], "hitro");
}
function posljiVrti() {
  const s = vrti;
  vrti = null;
  poslji("kretnjaPremik", [s.dx, s.dy], "hitro");
}
// Premik kretnje je povprečje prstov, ki se premikajo; mirujoči ga ne upočasnijo.
function premikKretnje(e) {
  const [x0, y0] = prsti.get(e.pointerId), [x, y] = xy(e);
  prsti.set(e.pointerId, [x, y]);
  if (x === x0 && y === y0) return;
  premaknjen.set(e.pointerId, e.timeStamp);
  let n = 0;
  for (const id of prsti.keys()) if (e.timeStamp - (premaknjen.get(id) ?? -1e9) < 120) n++;
  vrti = vrti || { dx: 0, dy: 0 };
  vrti.dx += (x - x0) / n; vrti.dy += (y - y0) / n;
  if (vLetu === 0) posljiVrti();
}
// Koliko klikov ali dotikov zapored je na istem mestu (pointerdown nima števca klikov).
function zapored(e, x, y) {
  const d = (window.devicePixelRatio || 1) * (e.pointerType === "touch" ? 24 : 5), p = zadnjiDol;
  const n = !p || e.timeStamp - p[0] > 350 || Math.hypot(x - p[1], y - p[2]) > d ? 1 : p[3] + 1;
  zadnjiDol = n === (e.pointerType === "touch" ? 3 : 2) ? null : [e.timeStamp, x, y, n];
  return n;
}

platno.addEventListener("pointerdown", e => {
  if (!pripravljen) return;
  platno.focus();
  platno.setPointerCapture(e.pointerId);
  const [x, y] = xy(e), gumb = e.button === 2 || e.button === 1 ? 2 : 1;
  if (e.pointerType === "touch") {
    if (e.isPrimary) { prsti.clear(); dvaPrsta = false; kretnja = 0; }
    prsti.set(e.pointerId, [x, y]);
    if (prsti.size > 1) {
      if (!dvaPrsta) {
        dvaPrsta = true;
        vlecem = false;
        zadnjiPremik = zadnjiDol = null;
        poslji("preklici", [], false);
      }
      // Ponovno položen prst določi smer na novo; po dvigu prsta kretnja ne postane ščip.
      if (prsti.size > 2 && prsti.size >= kretnja) {
        kretnja = Math.min(prsti.size, 4);
        premaknjen.clear();
        vrti = null;
        if (scip) posljiScip();
        poslji("kretnja", [kretnja], "hitro");
      }
      return;
    }
  }
  const n = gumb === 1 ? zapored(e, x, y) : 1;
  if (n > 1) { poslji(e.pointerType !== "touch" ? "dvoklik" : n === 2 ? "dvotap" : "tritap", [x, y], "polno"); return; }
  vlecem = true;
  poslji("dol", [gumb, x, y, e.ctrlKey || e.shiftKey || e.metaKey], "polno");
});
platno.addEventListener("pointermove", e => {
  if (!pripravljen) return;
  if (kretnja) {
    if (prsti.has(e.pointerId)) premikKretnje(e);
    return;
  }
  if (dvaPrsta) {
    if (prsti.size !== 2 || !prsti.has(e.pointerId)) {
      if (prsti.has(e.pointerId)) prsti.set(e.pointerId, xy(e));
      return;
    }
    const [x0, y0, d0] = sredina();
    prsti.set(e.pointerId, xy(e));
    const [x, y, d] = sredina();
    scip = scip || { f: 1, x, y, dx: 0, dy: 0 };
    scip.f *= d / d0; scip.dx += x - x0; scip.dy += y - y0; scip.x = x; scip.y = y;
    if (vLetu === 0) posljiScip();
    return;
  }
  if (prsti.has(e.pointerId)) prsti.set(e.pointerId, xy(e));
  premik(xy(e), vlecem ? "hitro" : "polno");
});
platno.addEventListener("pointercancel", e => {
  if (!pripravljen) return;
  prsti.delete(e.pointerId);
  if (prsti.size === 0) { dvaPrsta = false; kretnja = 0; }
  vlecem = false;
  zadnjiPremik = vrti = null;
  poslji("kretnjaDo", [], "polno");
  poslji("preklici", [], false);
  poslji("premik", [-1, -1], "polno");
});
platno.addEventListener("pointerup", e => {
  if (!pripravljen) return;
  const scipal = dvaPrsta;
  prsti.delete(e.pointerId);
  if (scipal) {
    if (prsti.size === 0) {
      dvaPrsta = false;
      kretnja = 0;
      if (scip) posljiScip();
      if (vrti) posljiVrti();
      poslji("kretnjaDo", [], "polno");
      poslji("scip", [1, 0, 0, 0, 0], "polno"); // ostra slika po koncu
    }
    return;
  }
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
  if (imaGpe()) {
    const gl = document.createElement("canvas"); // model je pod platnom z merami in gumbi
    gl.style.cssText = "position:absolute;inset:0";
    platno.style.position = "relative";
    platno.before(gl);
    const p = [gl.transferControlToOffscreen(), platno.transferControlToOffscreen()];
    poslji("platna", p, false, p);
    // Android lahko v ozadju sprosti pomnilnik grafičnega čipa.
    document.addEventListener("visibilitychange", () => { if (!document.hidden) velikost(); });
  } else {
    ctx = platno.getContext("2d");
  }
  if (APP) poslji("dodatek", [0], false);
  if (APP || matchMedia("(pointer: coarse)").matches) poslji("dotik", [true], false);
  velikost();
  if (cakaOdpri) { const [i, p] = cakaOdpri; cakaOdpri = null; odpri(i, p); }
  else vzorec(VZORCI[0][0]);
}

prevedi();
