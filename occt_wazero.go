// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build !js

package main

// Jedro OCCT v peskovniku wazero (Windows, Linux).

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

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
	h.mem = mod.ExportedMemory("_")
	free := mod.ExportedFunction("da")
	h.freeStr = func(p uint32) { free.Call(ctx, uint64(p)) }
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

// Prevod vgrajenega jedra v strojno kodo; rezultat ostane v predpomnilniku.
func compileAll() error {
	ctx := context.Background()
	rt := newRuntime(ctx)
	defer rt.Close(ctx)
	_, err := rt.CompileModule(ctx, occtModule())
	return err
}
