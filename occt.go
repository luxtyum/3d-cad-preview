// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Branje IGES (in rezervno STEP) z jedrom Open CASCADE, prevedenim v WebAssembly
// (projekt occt-import-js). Modul teče v peskovniku wazero, zato pokvarjena datoteka
// ne more zrušiti ničesar drugega. Spodaj je najmanjši del vmesnika "embind", ki ga
// modul potrebuje: ročaji za JS-vrednosti (handle) in nekaj funkcij datotečnega sistema.

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/experimental/table"
)

//go:embed assets/occt.wasm
var occtWasm []byte

// Knjižnica OCCT je pod LGPL-2.1, zato jo lahko uporabnik zamenja: če je ob programu
// datoteka occt.wasm, se uporabi ta namesto vgrajene.
func occtModule() []byte {
	if exe, err := os.Executable(); err == nil {
		if d, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "occt.wasm")); err == nil && len(d) > 8 {
			return d
		}
	}
	return occtWasm
}

type jsObj map[string]any
type jsArr struct {
	num []float64 // polje števil
	any []any     // polje objektov
}
type jsView struct{ size, ptr uint32 }
type jsUndef struct{}

type embType struct {
	kind string // int, float, bool, string, emval, view, void
	size uint32
	uns  bool
}

type occtHost struct {
	mem     api.Memory
	mod     api.Module
	vals    []any
	refs    []int32
	free    []uint32
	types   map[uint32]embType
	funcs   map[string][2]uint32
	callers [][]uint32
	files   map[string]*memFile
	fds     map[int32]*openFile
	nextFd  int32
	freeFn  api.Function
}

func newHost() *occtHost {
	h := &occtHost{types: map[uint32]embType{}, funcs: map[string][2]uint32{}, files: map[string]*memFile{}, fds: map[int32]*openFile{}, nextFd: 3}
	// Rezervirani ročaji kot v emscripten: 2 undefined, 4 null, 6 true, 8 false.
	h.vals = make([]any, 10)
	h.refs = make([]int32, 10)
	h.vals[2], h.vals[4], h.vals[6], h.vals[8] = jsUndef{}, nil, true, false
	return h
}

func (h *occtHost) put(v any) uint32 {
	switch x := v.(type) {
	case jsUndef:
		return 2
	case nil:
		return 4
	case bool:
		if x {
			return 6
		}
		return 8
	}
	if n := len(h.free); n > 0 {
		i := h.free[n-1]
		h.free = h.free[:n-1]
		h.vals[i], h.refs[i] = v, 1
		return i
	}
	h.vals = append(h.vals, v)
	h.refs = append(h.refs, 1)
	return uint32(len(h.vals) - 1)
}

func (h *occtHost) decref(i uint32) {
	if i > 9 {
		if h.refs[i]--; h.refs[i] == 0 {
			h.vals[i] = nil
			h.free = append(h.free, i)
		}
	}
}

func (h *occtHost) u32(p uint32) uint32 { v, _ := h.mem.ReadUint32Le(p); return v }

func (h *occtHost) cstr(p uint32) string {
	var b []byte
	for {
		c, ok := h.mem.ReadByte(p)
		if !ok || c == 0 {
			return string(b)
		}
		b = append(b, c)
		p++
	}
}

// Prebere vrednost danega tipa s kazalca (readValueFromPointer v embind).
func (h *occtHost) read(ctx context.Context, t embType, p uint32) any {
	switch t.kind {
	case "int":
		switch t.size {
		case 1:
			b, _ := h.mem.ReadByte(p)
			if t.uns {
				return float64(b)
			}
			return float64(int8(b))
		case 2:
			v, _ := h.mem.ReadUint16Le(p)
			if t.uns {
				return float64(v)
			}
			return float64(int16(v))
		}
		v := h.u32(p)
		if t.uns {
			return float64(v)
		}
		return float64(int32(v))
	case "float":
		if t.size == 4 {
			v, _ := h.mem.ReadFloat32Le(p)
			return float64(v)
		}
		v, _ := h.mem.ReadFloat64Le(p)
		return v
	case "bool":
		b, _ := h.mem.ReadByte(p)
		return b != 0
	case "string":
		s := h.u32(p)
		b, _ := h.mem.Read(s+4, h.u32(s))
		str := string(b)
		h.freeFn.Call(ctx, uint64(s))
		return str
	case "emval":
		i := h.u32(p)
		v := h.vals[i]
		h.decref(i)
		return v
	case "view":
		return jsView{h.u32(p), h.u32(p + 4)}
	}
	panic("embind: neznan tip " + t.kind)
}

func getProp(v any, key any) any {
	switch o := v.(type) {
	case []byte:
		if key == "length" {
			return float64(len(o))
		}
		if i, ok := key.(float64); ok && int(i) < len(o) {
			return float64(o[int(i)])
		}
	case jsObj:
		if k, ok := key.(string); ok {
			if r, ok := o[k]; ok {
				return r
			}
		}
	}
	return jsUndef{}
}

func setProp(v, key, val any) {
	switch o := v.(type) {
	case jsObj:
		o[key.(string)] = val
	case *jsArr:
		i := int(key.(float64))
		if n, ok := val.(float64); ok && o.any == nil {
			for len(o.num) <= i {
				o.num = append(o.num, 0)
			}
			o.num[i] = n
			return
		}
		for len(o.any) <= i {
			o.any = append(o.any, nil)
		}
		o.any[i] = val
	}
}

func (h *occtHost) imports() map[string]any {
	type C = context.Context
	return map[string]any{
		"w": func(ctx C, t, name, size, a, b, c, d uint32) { h.types[t] = embType{"void", 0, false} },
		"V": func(ctx C, t, name, a, b uint32) { h.types[t] = embType{"bool", 1, false} },
		"U": func(ctx C, t uint32) { h.types[t] = embType{"emval", 4, false} },
		"n": func(ctx C, t, name, size uint32) { h.types[t] = embType{"float", size, false} },
		"b": func(ctx C, t, name, size, min, max uint32) { h.types[t] = embType{"int", size, min == 0} },
		"a": func(ctx C, t, idx, name uint32) { h.types[t] = embType{"view", 8, false} },
		"m": func(ctx C, t, name uint32) { h.types[t] = embType{"string", 4, false} },
		"i": func(ctx C, t, size, name uint32) { h.types[t] = embType{"wstring", 4, false} },
		"W": func(ctx C, t, name uint32) { h.types[t] = embType{"void", 0, false} },
		"f": func(ctx C, name, argc, args, sig, invoker, fn, async, nonnull uint32) {
			h.funcs[h.cstr(name)] = [2]uint32{invoker, fn}
		},
		"e": func(ctx C, handle, typ, destr uint32) float64 {
			switch v := h.vals[handle].(type) {
			case float64:
				return v
			case bool:
				if v {
					return 1
				}
			}
			return 0
		},
		"q": func(ctx C, caller, obj, name, destr, args uint32) float64 {
			m := h.cstr(name)
			view, ok := h.vals[obj].(jsView)
			if m == "set" && ok {
				if src, ok := h.read(ctx, h.types[h.callers[caller][1]], args).([]byte); ok {
					if uint32(len(src)) > view.size {
						panic("embind: premajhen medpomnilnik")
					}
					h.mem.Write(view.ptr, src)
				}
				return 0
			}
			if m == "hasOwnProperty" {
				return 0 // parametri so vedno null
			}
			panic("embind: neznana metoda " + m)
		},
		"T": func(ctx C, i uint32) { h.decref(i) },
		"u": func(ctx C, name uint32) uint32 { return h.put(jsObj{}) },
		"p": func(ctx C, argc, types, kind uint32) uint32 {
			l := make([]uint32, argc)
			for i := range l {
				l[i] = h.u32(types + uint32(i)*4)
			}
			h.callers = append(h.callers, l)
			return uint32(len(h.callers) - 1)
		},
		"k": func(ctx C, obj, key uint32) uint32 { return h.put(getProp(h.vals[obj], h.vals[key])) },
		"Y": func(ctx C, i uint32) {
			if i > 9 {
				h.refs[i]++
			}
		},
		"X": func(ctx C) uint32 { return h.put(&jsArr{}) },
		"r": func(ctx C, s uint32) uint32 { return h.put(h.cstr(s)) },
		"Z": func(ctx C) uint32 { return h.put(jsObj{}) },
		"o": func(ctx C, i uint32) { h.decref(i) },
		"c": func(ctx C, obj, key, val uint32) { setProp(h.vals[obj], h.vals[key], h.vals[val]) },
		"d": func(ctx C, t, p uint32) uint32 { return h.put(h.read(ctx, h.types[t], p)) },
		"A": func(ctx C) { panic("jedro je prekinilo branje") },
		"S": func(ctx C, code uint32) { panic("jedro se je končalo") },
		"J": func(ctx C) uint32 { return 1 },
		"K": func(ctx C) float64 { return float64(time.Now().UnixMilli()) },
		"L": func(ctx C, dst, src, n uint32) {
			b, _ := h.mem.Read(src, n)
			h.mem.Write(dst, append([]byte(nil), b...))
		},
		"R": func(ctx C, a, b, c uint32) uint32 { return 0 },
		"z": func(ctx C) uint32 { return 2147483648 },
		"y": func(ctx C, want uint32) uint32 {
			have := h.mem.Size()
			if want <= have {
				return 1
			}
			if want > 2147483648 {
				return 0
			}
			target := max(uint64(want), min(uint64(have)+uint64(have)/5, uint64(have)+96<<20))
			if _, ok := h.mem.Grow(uint32((target - uint64(have) + 65535) / 65536)); ok {
				return 1
			}
			if _, ok := h.mem.Grow((want - have + 65535) / 65536); ok {
				return 1
			}
			return 0
		},
		"x": func(ctx C, a uint32) uint32 { return 0 },
		"D": func(ctx C, a, b uint32) uint32 { return 0 },
		"E": func(ctx C, cnt, size uint32) uint32 {
			h.mem.WriteUint32Le(cnt, 0)
			h.mem.WriteUint32Le(size, 0)
			return 0
		},
		"t": func(ctx C, lo, hi, p uint32) {
			b := make([]byte, 44)
			b[12], b[20] = 1, 120
			h.mem.Write(p, b)
		},
		"O": func(ctx C, a, b, c, d uint32) {},
		"s": func(ctx C, a, b, c, d, e, f, g uint32) uint32 { return 0 },
		// Datotečni sistem v pomnilniku
		"M": func(ctx C, a, b uint32) uint32 { return 0 },
		"N": func(ctx C, dir, path, mode, flags uint32) int32 { return h.exists(path) },
		"B": func(ctx C, p uint32) uint32 { return 0 },
		"C": func(ctx C, dir, path, flags uint32) uint32 { delete(h.files, h.cstr(path)); return 0 },
		"h": func(ctx C, fd, cmd, arg uint32) uint32 { return 0 },
		"Q": func(ctx C, fd, op, arg uint32) int32 { return -59 },
		"I": func(ctx C, fd, buf uint32) int32 {
			if f := h.fds[int32(fd)]; f != nil {
				return h.stat(f.f, buf)
			}
			return -8
		},
		"F": func(ctx C, path, buf uint32) int32 { return h.stat(h.files[h.cstr(path)], buf) },
		"H": func(ctx C, path, buf uint32) int32 { return h.stat(h.files[h.cstr(path)], buf) },
		"G": func(ctx C, dir, path, buf, flags uint32) int32 { return h.stat(h.files[h.cstr(path)], buf) },
		"j": func(ctx C, dir, path, flags, varargs uint32) int32 { return h.open(h.cstr(path), flags) },
		"g": func(ctx C, fd uint32) uint32 { delete(h.fds, int32(fd)); return 0 },
		"P": h.fdRead,
		"v": h.fdSeek,
		"l": h.fdWrite,
	}
}

type memFile struct{ data []byte }
type openFile struct {
	f   *memFile
	pos int64
}

func (h *occtHost) exists(path uint32) int32 {
	if h.files[h.cstr(path)] != nil {
		return 0
	}
	return -44
}

func (h *occtHost) stat(f *memFile, buf uint32) int32 {
	if f == nil {
		return -44
	}
	h.mem.Write(buf, make([]byte, 96))
	h.mem.WriteUint32Le(buf+4, 0100666)
	h.mem.WriteUint32Le(buf+8, 1)
	h.mem.WriteUint64Le(buf+24, uint64(len(f.data)))
	h.mem.WriteUint32Le(buf+32, 4096)
	return 0
}

func (h *occtHost) open(name string, flags uint32) int32 {
	f := h.files[name]
	if f == nil {
		if flags&64 == 0 {
			return -44
		}
		f = &memFile{}
		h.files[name] = f
	}
	if flags&512 != 0 {
		f.data = nil
	}
	fd := h.nextFd
	h.nextFd++
	o := &openFile{f: f}
	if flags&1024 != 0 {
		o.pos = int64(len(f.data))
	}
	h.fds[fd] = o
	return fd
}

func (h *occtHost) fdRead(ctx context.Context, fd, iov, n, out uint32) uint32 {
	o := h.fds[int32(fd)]
	if o == nil {
		return 8
	}
	total := uint32(0)
	for i := uint32(0); i < n; i++ {
		p, l := h.u32(iov+i*8), h.u32(iov+i*8+4)
		if o.pos >= int64(len(o.f.data)) {
			break
		}
		b := o.f.data[o.pos:]
		if uint32(len(b)) > l {
			b = b[:l]
		}
		h.mem.Write(p, b)
		o.pos += int64(len(b))
		total += uint32(len(b))
	}
	h.mem.WriteUint32Le(out, total)
	return 0
}

func (h *occtHost) fdWrite(ctx context.Context, fd, iov, n, out uint32) uint32 {
	o := h.fds[int32(fd)]
	total := uint32(0)
	for i := uint32(0); i < n; i++ {
		b, _ := h.mem.Read(h.u32(iov+i*8), h.u32(iov+i*8+4))
		total += uint32(len(b))
		if o != nil {
			if end := o.pos + int64(len(b)); end > int64(len(o.f.data)) {
				o.f.data = append(o.f.data[:min(o.pos, int64(len(o.f.data)))], b...)
			} else {
				copy(o.f.data[o.pos:], b)
			}
			o.pos += int64(len(b))
		}
	}
	h.mem.WriteUint32Le(out, total)
	return 0
}

func (h *occtHost) fdSeek(ctx context.Context, fd, lo, hi, whence, out uint32) uint32 {
	o := h.fds[int32(fd)]
	if o == nil {
		return 8
	}
	off := int64(uint64(lo) | uint64(hi)<<32)
	switch whence {
	case 1:
		off += o.pos
	case 2:
		off += int64(len(o.f.data))
	}
	if off < 0 {
		return 28
	}
	o.pos = off
	h.mem.WriteUint64Le(out, uint64(off))
	return 0
}

// Okolje wazero s predpomnilnikom prevedene kode (prvi zagon traja nekaj sekund,
// naslednji so takojšnji). Namestitev predpomnilnik pripravi vnaprej.
func newRuntime(ctx context.Context) wazero.Runtime {
	cfg := wazero.NewRuntimeConfig().WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling)
	for _, dir := range cacheDirs() {
		if os.MkdirAll(dir, 0o755) != nil {
			continue
		}
		if c, err := wazero.NewCompilationCacheWithDir(dir); err == nil {
			cfg = cfg.WithCompilationCache(c)
			break
		}
	}
	return wazero.NewRuntimeWithConfig(ctx, cfg)
}

func occtRead(format string, data []byte) (m *Mesh, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	ctx := context.Background()
	rt := newRuntime(ctx)
	defer rt.Close(ctx)
	h := newHost()
	defer func() {
		if os.Getenv("CADP_DBG") != "" && h.mem != nil {
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			fmt.Fprintln(os.Stderr, "wasm MB", h.mem.Size()>>20, "sys MB", ms.Sys>>20)
		}
	}()
	b := rt.NewHostModuleBuilder("a")
	type gf = api.GoFunc
	i32 := api.ValueTypeI32
	fast := map[string]struct {
		f    gf
		p, r []api.ValueType
	}{ // najpogostejši klici brez refleksije
		"T": {func(_ context.Context, s []uint64) { h.decref(uint32(s[0])) }, []api.ValueType{i32}, nil},
		"c": {func(_ context.Context, s []uint64) {
			setProp(h.vals[uint32(s[0])], h.vals[uint32(s[1])], h.vals[uint32(s[2])])
		}, []api.ValueType{i32, i32, i32}, nil},
		"d": {func(ctx context.Context, s []uint64) {
			s[0] = uint64(h.put(h.read(ctx, h.types[uint32(s[0])], uint32(s[1]))))
		}, []api.ValueType{i32, i32}, []api.ValueType{i32}},
	}
	for name, fn := range h.imports() {
		if x, ok := fast[name]; ok {
			b.NewFunctionBuilder().WithGoFunction(x.f, x.p, x.r).Export(name)
			continue
		}
		b.NewFunctionBuilder().WithFunc(fn).Export(name)
	}
	if _, err = b.Instantiate(ctx); err != nil {
		return nil, err
	}
	cm, err := rt.CompileModule(ctx, occtModule())
	if err != nil {
		return nil, err
	}
	mod, err := rt.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithStartFunctions())
	if err != nil {
		return nil, err
	}
	h.mod, h.mem, h.freeFn = mod, mod.ExportedMemory("_"), mod.ExportedFunction("da")
	if _, err = mod.ExportedFunction("$").Call(ctx); err != nil {
		return nil, err
	}
	fn := map[string]string{"iges": "ReadIgesFile", "step": "ReadStepFile"}[format]
	f, ok := h.funcs[fn]
	if !ok {
		return nil, errors.New("jedro nima funkcije " + fn)
	}
	emval := i32
	inv := table.LookupFunction(mod, 0, f[0], []api.ValueType{i32, i32, i32}, []api.ValueType{emval})
	r, err := inv.Call(ctx, uint64(f[1]), uint64(h.put(data)), 4)
	if err != nil {
		return nil, err
	}
	res, _ := h.vals[uint32(r[0])].(jsObj)
	if ok, _ := res["success"].(bool); !ok {
		return nil, errors.New("datoteke ni mogoče prebrati")
	}
	return convertOcct(res)
}

func convertOcct(res jsObj) (*Mesh, error) {
	m := &Mesh{}
	arr, _ := res["meshes"].(*jsArr)
	if arr == nil {
		return nil, errors.New("datoteka je prazna")
	}
	color := func(v any, def uint32) uint32 {
		a, ok := v.(*jsArr)
		if !ok || len(a.num) < 3 {
			return def
		}
		c := uint32(0)
		for _, x := range a.num[:3] {
			c = c<<8 | uint32(math.Round(255*min(1, max(0, x))))
		}
		// IGES pogosto zapiše črno kot "brez barve"; na črnem modelu se ne vidi nič.
		if (c>>16&255)+(c>>8&255)+(c&255) < 120 {
			return def
		}
		return c
	}
	hasColor := false
	for _, mv := range arr.any {
		mo := mv.(jsObj)
		at := mo["attributes"].(jsObj)
		pos := at["position"].(jsObj)["array"].(*jsArr).num
		var nor []float64
		if n, ok := at["normal"].(jsObj); ok {
			nor = n["array"].(*jsArr).num
		}
		idx := mo["index"].(jsObj)["array"].(*jsArr).num
		base := uint32(len(m.Pos))
		meshCol := color(mo["color"], defaultColor)
		for i := 0; i+2 < len(pos); i += 3 {
			m.Pos = append(m.Pos, Vec3{float32(pos[i]), float32(pos[i+1]), float32(pos[i+2])})
			var n Vec3
			if i+2 < len(nor) {
				n = Vec3{float32(nor[i]), float32(nor[i+1]), float32(nor[i+2])}
			}
			m.Nor = append(m.Nor, n)
			m.Col = append(m.Col, meshCol)
		}
		if meshCol != defaultColor {
			hasColor = true
		}
		t0 := len(m.Tri)
		for _, i := range idx {
			if base+uint32(i) >= uint32(len(m.Pos)) {
				return nil, errors.New("poškodovana mreža")
			}
			m.Tri = append(m.Tri, base+uint32(i))
		}
		if fa, ok := mo["brep_faces"].(*jsArr); ok {
			for _, fv := range fa.any {
				fo := fv.(jsObj)
				first, last := int(fo["first"].(float64)), int(fo["last"].(float64))
				tris := m.Tri[min(len(m.Tri), t0+first*3):min(len(m.Tri), t0+(last+1)*3)]
				if c := color(fo["color"], meshCol); c != meshCol {
					hasColor = true
					for _, v := range tris {
						m.Col[v] = c
					}
				}
				faceOutline(m, tris)
			}
		}
	}
	if !hasColor {
		m.Col = nil
	}
	if len(m.Tri) == 0 {
		return nil, errors.New("v datoteki ni ploskev")
	}
	return m, nil
}

// Rob ploskve so stranice, ki pripadajo samo enemu trikotniku te ploskve. Primerjajo se
// koordinate, ne indeksi, zato šiv valja ali krogle (dva enaka roba) ne ostane v sliki.
func faceOutline(m *Mesh, tris []uint32) {
	less := func(a, b Vec3) bool {
		if a.X != b.X {
			return a.X < b.X
		}
		if a.Y != b.Y {
			return a.Y < b.Y
		}
		return a.Z < b.Z
	}
	count := make(map[[2]Vec3]int, len(tris))
	add := func(i, j uint32) {
		a, b := m.Pos[i], m.Pos[j]
		if less(b, a) {
			a, b = b, a
		}
		count[[2]Vec3{a, b}]++
	}
	for i := 0; i+2 < len(tris); i += 3 {
		add(tris[i], tris[i+1])
		add(tris[i+1], tris[i+2])
		add(tris[i+2], tris[i])
	}
	for k, n := range count {
		if n == 1 {
			m.Edges = append(m.Edges, k[0], k[1])
		}
	}
}

// Prevod vgrajenega jedra v strojno kodo; rezultat ostane v predpomnilniku.
func compileAll() error {
	ctx := context.Background()
	rt := newRuntime(ctx)
	defer rt.Close(ctx)
	_, err := rt.CompileModule(ctx, occtModule())
	return err
}
