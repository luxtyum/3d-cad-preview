// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)

//go:build !windows

package main

import "os/exec"

func hideWindow(*exec.Cmd) {}
func runView(uintptr) int  { return 9 }
