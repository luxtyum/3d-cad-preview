// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Skupna oblika 3D-modela: trikotniki z normalami, barva na oglišče, robovi kot pari točk.

type Vec3 struct{ X, Y, Z float32 }

type Mesh struct {
	Pos   []Vec3
	Nor   []Vec3
	Col   []uint32 // 0xRRGGBB na oglišče; prazno = privzeta barva
	Tri   []uint32
	Edges []Vec3 // pari točk
	Soft  []Vec3 // pari točk: tangentni prehodi (svetlejše črte)
	YUp   bool
}
