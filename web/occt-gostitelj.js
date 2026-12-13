// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Jedro Open CASCADE (occt.wasm, projekt occt-import-js, LGPL-2.1) v brskalniku.
// To je isti najmanjši vmesnik "embind" kot v occt.go, prepisan v JavaScript, da
// klici med jedrom in gostiteljem ne prehajajo prek Go (tako je ~20-krat hitreje).
// occtBeri(modul, "step"|"iges", Uint8Array) vrne rezultat occt-import-js
// (meshes[].attributes.position.array …); polja števil so Float64Array.
"use strict";

function occtBeri(modul, format, data) {
  let mem = null, u8 = null, dv = null;
  const pogled = () => {
    if (!u8 || u8.buffer !== mem.buffer) { u8 = new Uint8Array(mem.buffer); dv = new DataView(mem.buffer); }
  };
  const u32 = p => { pogled(); return dv.getUint32(p, true); };
  const dek = new TextDecoder();
  const cstr = p => {
    pogled();
    let e = p;
    while (e < u8.length && u8[e] !== 0) e++;
    return dek.decode(u8.subarray(p, e));
  };

  // Ročaji JS-vrednosti kot v emscripten: 2 undefined, 4 null, 6 true, 8 false.
  const vals = new Array(10).fill(undefined), refs = new Array(10).fill(0), prosti = [];
  vals[4] = null; vals[6] = true; vals[8] = false;
  const put = v => {
    if (v === undefined) return 2;
    if (v === null) return 4;
    if (v === true) return 6;
    if (v === false) return 8;
    if (prosti.length) { const i = prosti.pop(); vals[i] = v; refs[i] = 1; return i; }
    vals.push(v); refs.push(1);
    return vals.length - 1;
  };
  const decref = i => {
    if (i > 9 && --refs[i] === 0) { vals[i] = undefined; prosti.push(i); }
  };

  const tipi = new Map(), funkcije = new Map(), klicatelji = [];
  let prosto = null; // free() v modulu

  const beri = (t, p) => {
    pogled();
    switch (t.kind) {
      case "int":
        if (t.size === 1) return t.uns ? dv.getUint8(p) : dv.getInt8(p);
        if (t.size === 2) return t.uns ? dv.getUint16(p, true) : dv.getInt16(p, true);
        return t.uns ? dv.getUint32(p, true) : dv.getInt32(p, true);
      case "float":
        return t.size === 4 ? dv.getFloat32(p, true) : dv.getFloat64(p, true);
      case "bool":
        return dv.getUint8(p) !== 0;
      case "string": {
        const s = dv.getUint32(p, true), n = dv.getUint32(s, true);
        const str = dek.decode(u8.subarray(s + 4, s + 4 + n));
        prosto(s);
        return str;
      }
      case "emval": {
        const i = dv.getUint32(p, true), v = vals[i];
        decref(i);
        return v;
      }
      case "view":
        return { pogled: true, size: dv.getUint32(p, true), ptr: dv.getUint32(p + 4, true) };
    }
    throw new Error("embind: neznan tip " + (t && t.kind));
  };

  const navaden = o => o !== null && typeof o === "object" && !Array.isArray(o) && !(o instanceof Uint8Array) && !o.pogled;
  const getProp = (v, k) => {
    if (v instanceof Uint8Array) {
      if (k === "length") return v.length;
      if (typeof k === "number" && k < v.length) return v[k];
    } else if (navaden(v) && typeof k === "string" && Object.prototype.hasOwnProperty.call(v, k)) {
      return v[k];
    }
    return undefined;
  };
  const setProp = (v, k, x) => {
    if (Array.isArray(v)) v[k] = x;
    else if (navaden(v)) v[k] = x;
  };

  // Datotečni sistem v pomnilniku
  const datoteke = new Map(), odprte = new Map();
  let naslednji = 3;
  const stat = (f, buf) => {
    if (!f) return -44;
    pogled();
    u8.fill(0, buf, buf + 96);
    dv.setUint32(buf + 4, 0o100666, true);
    dv.setUint32(buf + 8, 1, true);
    dv.setBigUint64(buf + 24, BigInt(f.n), true);
    dv.setUint32(buf + 32, 4096, true);
    return 0;
  };
  const odpri = (ime, zast) => {
    let f = datoteke.get(ime);
    if (!f) {
      if (!(zast & 64)) return -44;
      f = { buf: new Uint8Array(0), n: 0 };
      datoteke.set(ime, f);
    }
    if (zast & 512) f.n = 0;
    const fd = naslednji++;
    odprte.set(fd, { f, pos: zast & 1024 ? f.n : 0 });
    return fd;
  };
  const fdRead = (fd, iov, n, out) => {
    const o = odprte.get(fd);
    if (!o) return 8;
    let skupaj = 0;
    for (let i = 0; i < n; i++) {
      const p = u32(iov + i * 8), l = u32(iov + i * 8 + 4);
      if (o.pos >= o.f.n) break;
      const b = o.f.buf.subarray(o.pos, Math.min(o.pos + l, o.f.n));
      pogled();
      u8.set(b, p);
      o.pos += b.length;
      skupaj += b.length;
    }
    pogled();
    dv.setUint32(out, skupaj, true);
    return 0;
  };
  const fdWrite = (fd, iov, n, out) => {
    const o = odprte.get(fd);
    let skupaj = 0;
    for (let i = 0; i < n; i++) {
      const p = u32(iov + i * 8), l = u32(iov + i * 8 + 4);
      pogled();
      const b = u8.subarray(p, p + l);
      skupaj += b.length;
      if (!o) continue;
      const f = o.f;
      let zac = o.pos;
      if (o.pos + b.length > f.n) zac = Math.min(o.pos, f.n);
      const konec = zac + b.length;
      if (konec > f.buf.length) {
        const nb = new Uint8Array(Math.max(konec, 2 * f.buf.length));
        nb.set(f.buf.subarray(0, f.n));
        f.buf = nb;
      }
      f.buf.set(b, zac);
      if (konec > f.n) f.n = konec;
      o.pos = zac + b.length;
    }
    pogled();
    dv.setUint32(out, skupaj, true);
    return 0;
  };
  const fdSeek = (fd, lo, hi, kje, out) => {
    const o = odprte.get(fd);
    if (!o) return 8;
    let off = (hi | 0) * 4294967296 + lo;
    if (kje === 1) off += o.pos;
    else if (kje === 2) off += o.f.n;
    if (off < 0) return 28;
    o.pos = off;
    pogled();
    dv.setBigUint64(out, BigInt(off), true);
    return 0;
  };

  const tip = (kind, size = 0, uns = false) => ({ kind, size, uns });
  const uvozi = {
    w: (t) => { tipi.set(t, tip("void")); },
    V: (t) => { tipi.set(t, tip("bool", 1)); },
    U: (t) => { tipi.set(t, tip("emval", 4)); },
    n: (t, ime, size) => { tipi.set(t, tip("float", size)); },
    b: (t, ime, size, min) => { tipi.set(t, tip("int", size, min === 0)); },
    a: (t) => { tipi.set(t, tip("view", 8)); },
    m: (t) => { tipi.set(t, tip("string", 4)); },
    i: (t) => { tipi.set(t, tip("wstring", 4)); },
    W: (t) => { tipi.set(t, tip("void")); },
    f: (ime, argc, args, sig, invoker, fn) => { funkcije.set(cstr(ime), [invoker, fn]); },
    e: (h) => { const v = vals[h]; return typeof v === "number" ? v : v === true ? 1 : 0; },
    q: (klic, obj, ime, destr, args) => {
      const m = cstr(ime), pg = vals[obj];
      if (m === "set" && pg && pg.pogled) {
        const src = beri(tipi.get(klicatelji[klic][1]), args);
        if (src instanceof Uint8Array) {
          if (src.length > pg.size) throw new Error("embind: premajhen medpomnilnik");
          pogled();
          u8.set(src, pg.ptr);
        }
        return 0;
      }
      if (m === "hasOwnProperty") return 0; // parametri so vedno null
      throw new Error("embind: neznana metoda " + m);
    },
    T: decref,
    u: () => put({}),
    p: (argc, types) => {
      const l = [];
      for (let i = 0; i < argc; i++) l.push(u32(types + i * 4));
      klicatelji.push(l);
      return klicatelji.length - 1;
    },
    k: (obj, key) => put(getProp(vals[obj], vals[key])),
    Y: (i) => { if (i > 9) refs[i]++; },
    X: () => put([]),
    r: (s) => put(cstr(s)),
    Z: () => put({}),
    o: decref,
    c: (obj, key, val) => setProp(vals[obj], vals[key], vals[val]),
    d: (t, p) => put(beri(tipi.get(t), p)),
    A: () => { throw new Error("jedro je prekinilo branje"); },
    S: () => { throw new Error("jedro se je končalo"); },
    J: () => 1,
    K: () => Date.now(),
    L: (dst, src, n) => { pogled(); u8.copyWithin(dst, src, src + n); },
    R: () => 0,
    z: () => 2147483648,
    y: (want) => {
      const have = mem.buffer.byteLength;
      if (want <= have) return 1;
      if (want > 2147483648) return 0;
      const cilj = Math.max(want, Math.min(have + Math.floor(have / 5), have + 96 * 1048576));
      for (const v of [cilj, want]) {
        try { mem.grow(Math.ceil((v - have) / 65536)); return 1; } catch (e) { /* manj */ }
      }
      return 0;
    },
    x: () => 0,
    D: () => 0,
    E: (cnt, size) => { pogled(); dv.setUint32(cnt, 0, true); dv.setUint32(size, 0, true); return 0; },
    t: (lo, hi, p) => { pogled(); u8.fill(0, p, p + 44); u8[p + 12] = 1; u8[p + 20] = 120; },
    O: () => {},
    s: () => 0,
    M: () => 0,
    N: (dir, path) => (datoteke.has(cstr(path)) ? 0 : -44),
    B: () => 0,
    C: (dir, path) => { datoteke.delete(cstr(path)); return 0; },
    h: () => 0,
    Q: () => -59,
    I: (fd, buf) => { const o = odprte.get(fd); return o ? stat(o.f, buf) : -8; },
    F: (path, buf) => stat(datoteke.get(cstr(path)), buf),
    H: (path, buf) => stat(datoteke.get(cstr(path)), buf),
    G: (dir, path, buf) => stat(datoteke.get(cstr(path)), buf),
    j: (dir, path, zast) => odpri(cstr(path), zast),
    g: (fd) => { odprte.delete(fd); return 0; },
    P: fdRead,
    v: fdSeek,
    l: fdWrite,
  };
  // Kazalci pridejo kot predznačena števila i32; vmesnik jih bere nepredznačeno.
  const a = {};
  for (const [ime, f] of Object.entries(uvozi)) {
    a[ime] = (...x) => { for (let i = 0; i < x.length; i++) x[i] >>>= 0; return f(...x); };
  }

  const inst = new WebAssembly.Instance(modul, { a });
  const ex = inst.exports;
  mem = ex._;
  prosto = ex.da;
  ex.$();
  const ime = { iges: "ReadIgesFile", step: "ReadStepFile" }[format];
  const f = funkcije.get(ime);
  if (!f) throw new Error("jedro nima funkcije " + ime);
  const tabela = Object.values(ex).find(v => v instanceof WebAssembly.Table);
  const r = tabela.get(f[0])(f[1], put(data), 4);
  const res = vals[r >>> 0];
  // Polja števil kot Float64Array: Go jih prebere v enem kosu.
  const stisni = v => {
    if (Array.isArray(v)) {
      if (v.length && v.every(x => typeof x === "number")) return Float64Array.from(v);
      return v.map(stisni);
    }
    if (navaden(v)) {
      const o = {};
      for (const k of Object.keys(v)) o[k] = stisni(v[k]);
      return o;
    }
    return v;
  };
  return stisni(res);
}

if (typeof module !== "undefined") module.exports = { occtBeri };
