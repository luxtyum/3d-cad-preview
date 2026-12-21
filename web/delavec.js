// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Delovna nit: predogled (cad.wasm) bere datoteke in riše, da stran med branjem
// velikega modela ne zamrzne. Jedro OCCT (occt.wasm) se prevede vnaprej.
"use strict";
importScripts("wasm_exec.js", "occt-gostitelj.js");

const occt = WebAssembly.compileStreaming(fetch("occt.wasm"))
  .catch(() => fetch("occt.wasm").then(r => r.arrayBuffer()).then(b => WebAssembly.compile(b)))
  .then(m => { self.occtModul = m; })
  .catch(e => { console.warn("occt.wasm:", e); postMessage({ tip: "brezOcct" }); });

let cad = null, dim = [800, 500];
const cakajo = [];

self.cadPripravljen = () => {
  cad = self.cadPredogled;
  postMessage({ tip: "pripravljen", jeziki: cad.jeziki(), razlicica: cad.razlicica() });
  for (const m of cakajo.splice(0)) obdelaj(m);
};

async function obdelaj(m) {
  if (!cad) { cakajo.push(m); return; }
  let r = null, napaka = "";
  try {
    if (m.fn === "odpri") await occt;
    if (m.fn === "velikost") dim = m.args.slice(0, 2);
    r = cad[m.fn](...(m.args || []));
    if (m.fn === "odpri") napaka = r;
  } catch (e) {
    napaka = String(e);
  }
  const odg = { tip: "konec", id: m.id, fn: m.fn, napaka };
  if (m.slika && r !== false) {
    const pix = cad.slika(m.slika === "hitro");
    odg.pix = pix.buffer;
    [odg.w, odg.h] = dim;
    postMessage(odg, [pix.buffer]);
    return;
  }
  postMessage(odg);
}

// Sporočila se obdelajo po vrsti; branje datoteke (odpri) počaka na prejšnja.
let veriga = Promise.resolve();
self.onmessage = e => { veriga = veriga.then(() => obdelaj(e.data)); };

const go = new Go();
WebAssembly.instantiateStreaming(fetch("cad.wasm"), go.importObject)
  .catch(() => fetch("cad.wasm").then(r => r.arrayBuffer()).then(b => WebAssembly.instantiate(b, go.importObject)))
  .then(r => go.run(r.instance))
  .catch(e => postMessage({ tip: "napaka", napaka: String(e) }));
