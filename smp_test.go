// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSMP(t *testing.T) {
	var b bytes.Buffer
	w := func(v ...any) {
		for _, x := range v {
			binary.Write(&b, binary.LittleEndian, x)
		}
	}
	w([]uint32{0x31504D53, 3, 3, 7})
	w([]float32{0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 2, 0, 0, 0, 1}, []uint32{0, 1, 2})
	w(uint32(2), []float32{0, 0, 0, 1, 0, 0})
	w([]uint32{1, 3, 3}, []float32{0, 0, 0, 1, 0, 0, 0, 2, 0})
	m, err := parseSMP(b.Bytes())
	if err != nil || !m.YUp || len(m.Edges) != 2 || len(m.Soft) != 4 || m.Soft[3] != (Vec3{0, 2, 0}) {
		t.Fatal(err, m)
	}
	m.prepare()
	if m.Pos[2].Z <= m.Pos[0].Z {
		t.Error("os Y ni obrnjena navzgor")
	}
}
