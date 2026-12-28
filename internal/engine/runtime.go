// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const defaultPodmanBinary = "podman"

// Runtime wraps rootless Podman invocations via os/exec.
type Runtime struct {
	Binary string
}

// NewRuntime returns a Runtime configured to use the podman binary in PATH.
func NewRuntime() *Runtime {
	return &Runtime{Binary: defaultPodmanBinary}
}

func (r *Runtime) binary() string {
	if r != nil && strings.TrimSpace(r.Binary) != "" {
		return r.Binary
	}
	return defaultPodmanBinary
}

// Run executes podman with the given arguments and returns stdout on success.
func (r *Runtime) Run(ctx context.Context, args ...string) ([]byte, error) {
	bin := r.binary()
	cmd := exec.CommandContext(ctx, bin, args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("%s %s: %s: %w", bin, strings.Join(args, " "), msg, err)
		}
		return nil, fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}

	return stdout.Bytes(), nil
}

// RunJSON executes podman with the given arguments and decodes JSON stdout into out.
func (r *Runtime) RunJSON(ctx context.Context, args []string, out any) error {
	data, err := r.Run(ctx, args...)
	if err != nil {
		return err
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}

	if err := json.Unmarshal(trimmed, out); err != nil {
		return fmt.Errorf("decode json from %s %s: %w", r.binary(), strings.Join(args, " "), err)
	}

	return nil
}

// RunInteractive executes podman with stdin, stdout, and stderr attached.
func (r *Runtime) RunInteractive(ctx context.Context, args ...string) error {
	bin := r.binary()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}

	return nil
}

// RunStream executes podman and invokes onLine for each stdout/stderr line as it arrives.
func (r *Runtime) RunStream(ctx context.Context, onLine func(string), args ...string) error {
	bin := r.binary()
	cmd := exec.CommandContext(ctx, bin, args...)

	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		_ = pr.Close()
		return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}

	var lastLine string
	done := make(chan struct{})
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(pr)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			lastLine = line
			if onLine != nil {
				onLine(line)
			}
		}
	}()

	waitErr := cmd.Wait()
	_ = pw.Close()
	<-done
	_ = pr.Close()

	if waitErr != nil {
		if lastLine != "" {
			return fmt.Errorf("%s %s: %s: %w", bin, strings.Join(args, " "), lastLine, waitErr)
		}
		return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), waitErr)
	}
	return nil
}
