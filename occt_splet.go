// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build js && wasm

package main

// Jedro OCCT v brskalniku: isti modul occt.wasm, ki ga prevede in izvaja brskalnik.
// Vmesnik embind je v web/occt-gostitelj.js (occtBeri); delovna nit modul prevede
// vnaprej v globalno occtModul. Sem pride le rezultat, ki ga pretvori convertOcct.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"syscall/js"
)

func occtRead(format string, data []byte) (m *Mesh, err error) {
	defer func() {
		if r := recover(); r != nil {
			m, err = nil, fmt.Errorf("%v", r)
		}
	}()
	g := js.Global()
	modul := g.Get("occtModul")
	if modul.IsUndefined() || modul.IsNull() || g.Get("occtBeri").IsUndefined() {
		return nil, errors.New("jedro OCCT ni naloženo")
	}
	u := g.Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u, data)
	res, _ := izJS(g.Call("occtBeri", modul, format, u)).(jsObj)
	if ok, _ := res["success"].(bool); !ok {
		return nil, errors.New("datoteke ni mogoče prebrati")
	}
	return convertOcct(res)
}

// Vrednost JavaScript v obliko, ki jo da gostitelj v occt.go.
func izJS(v js.Value) any {
	g := js.Global()
	switch v.Type() {
	case js.TypeUndefined:
		return jsUndef{}
	case js.TypeNull:
		return nil
	case js.TypeBoolean:
		return v.Bool()
	case js.TypeNumber:
		return v.Float()
	case js.TypeString:
		return v.String()
	}
	if v.InstanceOf(g.Get("Float64Array")) {
		n := v.Length()
		b := make([]byte, 8*n)
		js.CopyBytesToGo(b, g.Get("Uint8Array").New(v.Get("buffer"), v.Get("byteOffset"), 8*n))
		a := &jsArr{num: make([]float64, n)}
		for i := range a.num {
			a.num[i] = math.Float64frombits(binary.LittleEndian.Uint64(b[8*i:]))
		}
		return a
	}
	if g.Get("Array").Call("isArray", v).Bool() {
		a := &jsArr{any: make([]any, v.Length())}
		for i := range a.any {
			a.any[i] = izJS(v.Index(i))
		}
		return a
	}
	o := jsObj{}
	k := g.Get("Object").Call("keys", v)
	for i := 0; i < k.Length(); i++ {
		s := k.Index(i).String()
		o[s] = izJS(v.Get(s))
	}
	return o
}

func compileAll() error { return nil }
