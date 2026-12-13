// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

package main

// Izvorno jedro Open CASCADE (jedro-step.exe, v izvirniku step-mesh.exe iz projekta
// step-preview). Teče kot ločen proces in izpiše mrežo.

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func nativeMesh(d []byte) (*Mesh, error) { return nativeMeshLimit(d, 5*time.Minute) }

func nativeMeshLimit(d []byte, limit time.Duration) (m *Mesh, err error) {
	defer func() {
		if r := recover(); r != nil {
			m, err = nil, errors.New("jedro je vrnilo neveljavne podatke")
		}
	}()
	// V brskalniku ni diska ne procesov (os.Stat bi v klicu iz JS obvisel).
	if runtime.GOOS == "js" {
		return nil, errors.New("jedro za STEP ni nameščeno")
	}
	p := filepath.Join(exeDir(), "jedro-step.exe")
	if _, err := os.Stat(p); err != nil {
		return nil, errors.New("jedro za STEP ni nameščeno")
	}
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	c := exec.CommandContext(ctx, p, "-", "--mesh")
	c.Stdin = bytes.NewReader(d)
	var out bytes.Buffer
	c.Stdout = &out
	hideWindow(c)
	if err := c.Run(); err != nil {
		return nil, errors.New("datoteke ni mogoče prebrati")
	}
	return parseSMP(out.Bytes())
}
