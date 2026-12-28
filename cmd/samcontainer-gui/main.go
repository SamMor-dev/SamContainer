// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"

	"samcontainer/internal/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
