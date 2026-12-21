// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
//
// Izris z grafičnim čipom (v delovni niti): model 3D z WebGL 2, mere, gumbi in risbe
// DXF/DWG z ukazi platna. Ukaze zapiše program (zapis.go, splet.go); osvetlitev je
// enaka kot v programskem izrisu (scene.go).
"use strict";

const SENCILNIK_MREZE = [`#version 300 es
precision highp float;
layout(location=0) in vec3 p; layout(location=1) in vec3 n; layout(location=2) in vec4 c;
uniform mat3 R; uniform vec4 T; // x0, y0, ppu, -
uniform vec2 P;
out float s; flat out vec3 b;
void main() {
  vec3 m = R * n, q = R * p;
  if (m.z < 0.0) m = -m;
  float d = max(0.0, dot(m, vec3(-0.40, 0.56, 0.725)));
  float e = max(0.0, dot(m, vec3(0.75, -0.45, 0.48)));
  float h = max(0.0, dot(m, vec3(-0.215, 0.30, 0.929)));
  s = 0.30 + 0.66 * d + 0.16 * e + 0.14 * pow(h, 32.0);
  b = c.bgr;
  vec2 t = vec2(T.x + T.z * q.x, T.y - T.z * q.y) / P;
  gl_Position = vec4(t.x * 2.0 - 1.0, 1.0 - t.y * 2.0, -q.z / 8.0, 1.0);
}`, `#version 300 es
precision highp float;
in float s; flat in vec3 b; out vec4 o;
void main() { o = vec4(min(b * s, 1.0), 1.0); }`];

// Vsaka črta je pravokotnik širine w točk (4 oglišča, ena črta na primerek).
const SENCILNIK_CRT = [`#version 300 es
precision highp float;
layout(location=0) in vec3 a; layout(location=1) in vec3 b;
uniform mat3 R; uniform vec4 T; uniform vec2 P; uniform float odmik;
out float u;
void main() {
  vec3 A = R * a, B = R * b;
  vec2 p = vec2(T.x + T.z * A.x, T.y - T.z * A.y), q = vec2(T.x + T.z * B.x, T.y - T.z * B.y);
  vec2 d = q - p; float l = length(d); d = l > 1e-4 ? d / l : vec2(1.0, 0.0);
  float k = float(gl_VertexID & 1), v = float(gl_VertexID >> 1) * 2.0 - 1.0, h = T.w * 0.5 + 0.5;
  vec2 t = (mix(p, q, k) + vec2(-d.y, d.x) * v * h) / P;
  u = v * h;
  gl_Position = vec4(t.x * 2.0 - 1.0, 1.0 - t.y * 2.0, -(mix(A.z, B.z, k) + odmik) / 8.0, 1.0);
}`, `#version 300 es
precision highp float;
in float u; uniform vec4 T; uniform vec4 barva; out vec4 o;
void main() { o = vec4(barva.rgb, barva.a * clamp(T.w * 0.5 + 0.5 - abs(u), 0.0, 1.0)); }`];

class Izris {
  constructor(platnoGl, platno) {
    this.platnoGl = platnoGl;
    this.platno = platno;
    this.ctx = platno.getContext("2d");
    this.gl = platnoGl.getContext("webgl2", { antialias: true, alpha: false, powerPreference: "high-performance" });
    if (!this.gl) throw new Error("WebGL 2");
    this.mreza = null; // zadnji poslani model, tudi za obnovo po izgubi konteksta
    this.zadnji = null;
    platnoGl.addEventListener("webglcontextlost", e => { e.preventDefault(); this.g = null; });
    platnoGl.addEventListener("webglcontextrestored", () => { this.pripravi(); if (this.zadnji) this.narisi(this.zadnji); });
    this.pripravi();
  }

  pripravi() {
    const gl = this.gl, g = { };
    const program = ([v, f]) => {
      const p = gl.createProgram();
      for (const [t, s] of [[gl.VERTEX_SHADER, v], [gl.FRAGMENT_SHADER, f]]) {
        const h = gl.createShader(t);
        gl.shaderSource(h, s);
        gl.compileShader(h);
        gl.attachShader(p, h);
      }
      gl.linkProgram(p);
      if (!gl.getProgramParameter(p, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(p));
      const u = {};
      for (const i of ["R", "T", "P", "odmik", "barva"]) u[i] = gl.getUniformLocation(p, i);
      return { p, u };
    };
    g.mreza = program(SENCILNIK_MREZE);
    g.crte = program(SENCILNIK_CRT);
    g.vao = gl.createVertexArray();
    for (const i of ["tocke", "normale", "barve", "trikotniki"]) g[i] = gl.createBuffer();
    gl.bindVertexArray(g.vao);
    gl.bindBuffer(gl.ARRAY_BUFFER, g.tocke);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);
    gl.bindBuffer(gl.ARRAY_BUFFER, g.normale);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);
    gl.bindBuffer(gl.ARRAY_BUFFER, g.barve);
    gl.vertexAttribPointer(2, 4, gl.UNSIGNED_BYTE, true, 0, 0);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, g.trikotniki);
    gl.bindVertexArray(null);
    for (const i of ["robovi", "mehki", "okvir"]) {
      const c = g[i] = { vao: gl.createVertexArray(), b: gl.createBuffer(), n: 0 };
      gl.bindVertexArray(c.vao);
      gl.bindBuffer(gl.ARRAY_BUFFER, c.b);
      for (const k of [0, 1]) {
        gl.enableVertexAttribArray(k);
        gl.vertexAttribPointer(k, 3, gl.FLOAT, false, 24, 12 * k);
        gl.vertexAttribDivisor(k, 1);
      }
    }
    gl.bindVertexArray(null);
    this.g = g;
    if (this.mreza) this.nalozi(this.mreza);
  }

  crteVPomnilnik(c, u8, raba) {
    const gl = this.gl;
    gl.bindBuffer(gl.ARRAY_BUFFER, c.b);
    gl.bufferData(gl.ARRAY_BUFFER, u8, raba);
    c.n = u8.byteLength / 24;
  }

  nalozi(m) {
    this.mreza = m;
    if (!this.g) return;
    const gl = this.gl, g = this.g;
    gl.bindVertexArray(null);
    for (const i of ["tocke", "normale", "barve"]) {
      gl.bindBuffer(gl.ARRAY_BUFFER, g[i]);
      gl.bufferData(gl.ARRAY_BUFFER, m[i], gl.STATIC_DRAW);
    }
    // Barvo trikotnika določa prvo oglišče, WebGL pa pri »flat« vzame zadnje: zavrtimo vrstni red.
    const t = new Uint32Array(m.trikotniki.slice().buffer);
    for (let i = 0; i + 2 < t.length; i += 3) {
      const a = t[i];
      t[i] = t[i + 1];
      t[i + 1] = t[i + 2];
      t[i + 2] = a;
    }
    gl.bindVertexArray(g.vao);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, t, gl.STATIC_DRAW);
    if (m.barve.length) gl.enableVertexAttribArray(2); else gl.disableVertexAttribArray(2);
    gl.bindVertexArray(null);
    g.n = t.length - t.length % 3;
    this.crteVPomnilnik(g.robovi, m.robovi, gl.STATIC_DRAW);
    this.crteVPomnilnik(g.mehki, m.mehki, gl.STATIC_DRAW);
  }

  velikost(w, h) {
    for (const p of [this.platnoGl, this.platno]) { p.width = w; p.height = h; }
  }

  narisi(z) {
    this.zadnji = z;
    if (z.mreza) { this.nalozi(z.mreza); z.mreza = null; }
    if (z.slika) this.naloziSliko(z);
    if (this.g) this.model(z);
    this.ukazi(new Float32Array(z.ukazi.buffer), z.napisi);
  }

  model(z) {
    const gl = this.gl, g = this.g, W = this.platno.width, H = this.platno.height;
    const barva = c => [(c >> 16 & 255) / 255, (c >> 8 & 255) / 255, (c & 255) / 255];
    gl.viewport(0, 0, W, H);
    gl.clearColor(...barva(z.ozadje), 1);
    gl.depthMask(true);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    if (!z.zasuk) return;
    const R = new Float32Array(z.zasuk.buffer);
    const nastavi = p => {
      gl.useProgram(p.p);
      gl.uniformMatrix3fv(p.u.R, true, R); // po vrsticah
      gl.uniform4f(p.u.T, z.x0, z.y0, z.ppu, z.sirina);
      gl.uniform2f(p.u.P, W, H);
    };
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.disable(gl.BLEND);
    nastavi(g.mreza);
    const c = this.mreza.barva;
    gl.vertexAttrib4f(2, (c & 255) / 255, (c >> 8 & 255) / 255, (c >> 16 & 255) / 255, 1);
    gl.bindVertexArray(g.vao);
    gl.drawElements(gl.TRIANGLES, g.n, gl.UNSIGNED_INT, 0);
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
    gl.depthMask(false);
    nastavi(g.crte);
    gl.uniform1f(g.crte.u.odmik, 1.2 / z.ppu + 0.0008);
    this.crteVPomnilnik(g.okvir, z.okvir, gl.DYNAMIC_DRAW);
    const crte = (s, c, a) => {
      if (!s.n) return;
      gl.uniform4f(g.crte.u.barva, ...barva(c), a);
      gl.bindVertexArray(s.vao);
      gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, s.n);
    };
    crte(g.okvir, 0xC9A24D, 1);
    if (z.robovi) {
      crte(g.robovi, 0x0B0F14, 0.85);
      crte(g.mehki, 0x0B0F14, 0.22);
    }
    gl.bindVertexArray(null);
  }

  naloziSliko(z) {
    const n = z.slikaW * z.slikaH, d = new Uint8ClampedArray(4 * n), s = z.slika;
    for (let i = 0; i < 4 * n; i += 4) { d[i] = s[i + 2]; d[i + 1] = s[i + 1]; d[i + 2] = s[i]; d[i + 3] = 255; }
    this.bitna = new OffscreenCanvas(z.slikaW, z.slikaH);
    this.bitna.getContext("2d").putImageData(new ImageData(d, z.slikaW, z.slikaH), 0, 0);
    z.slika = null;
  }

  ukazi(n, napisi) {
    const c = this.ctx;
    const barva = (v, a) => a >= 1 ? "#" + v.toString(16).padStart(6, "0") : `rgba(${v >> 16 & 255},${v >> 8 & 255},${v & 255},${a})`;
    c.clearRect(0, 0, this.platno.width, this.platno.height);
    c.lineCap = "butt";
    c.lineJoin = "round";
    c.imageSmoothingQuality = "high";
    for (let i = 0; i < n.length;) {
      switch (n[i]) {
        case 1: { // zaporedne črte enakega videza v eni poti
          const w = n[i + 5], b = n[i + 6], a = n[i + 7];
          c.beginPath();
          let x = NaN, y = NaN, k = 0;
          while (n[i] === 1 && n[i + 5] === w && n[i + 6] === b && n[i + 7] === a && k < 2000) {
            if (n[i + 1] !== x || n[i + 2] !== y) c.moveTo(n[i + 1], n[i + 2]);
            c.lineTo(x = n[i + 3], y = n[i + 4]);
            i += 8;
            k++;
          }
          c.lineWidth = w;
          c.strokeStyle = barva(b, a);
          c.stroke();
          break;
        }
        case 2:
          c.fillStyle = barva(n[i + 4], n[i + 5]);
          c.beginPath();
          c.arc(n[i + 1], n[i + 2], n[i + 3] / 2, 0, 7);
          c.fill();
          i += 6;
          break;
        case 3:
          c.fillStyle = barva(n[i + 5], n[i + 6]);
          c.fillRect(n[i + 1], n[i + 2], n[i + 3] - n[i + 1], n[i + 4] - n[i + 2]);
          i += 7;
          break;
        case 4:
          c.font = `${n[i + 4] / 0.729}px CadPisava, sans-serif`; // višina velikih črk (font.go)
          c.fillStyle = barva(n[i + 5], 1);
          c.fillText(napisi[n[i + 1]], n[i + 2], n[i + 3]);
          i += 6;
          break;
        case 5: {
          c.fillStyle = barva(n[i + 1], n[i + 2]);
          c.beginPath();
          let z = n[i + 3];
          i += 4;
          for (; z > 0; z--) {
            const m = n[i++];
            for (let k = 0; k < m; k++, i += 2) k ? c.lineTo(n[i], n[i + 1]) : c.moveTo(n[i], n[i + 1]);
            c.closePath();
          }
          c.fill("evenodd");
          break;
        }
        case 6:
          if (this.bitna) c.drawImage(this.bitna, n[i + 1], n[i + 2], this.bitna.width * n[i + 3], this.bitna.height * n[i + 3]);
          i += 4;
          break;
        default:
          throw new Error("ukaz " + n[i]);
      }
    }
  }
}

// Pisava programa, da se širine napisov ujemajo z izračunanimi.
async function naloziPisavo() {
  const f = new FontFace("CadPisava", "url(pisava.ttf)");
  await f.load();
  self.fonts.add(f);
}
