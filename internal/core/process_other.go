//go:build !windows

package core

import (
	"os/exec"
)

func prepareCommand(*exec.Cmd) {}

func containProcess(*exec.Cmd) (func(), error) { return func() {}, nil }
