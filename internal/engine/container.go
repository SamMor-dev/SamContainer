// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Container represents a Podman container returned by `podman ps --format json`.
type Container struct {
	ID     string            `json:"Id"`
	Names  []string          `json:"Names"`
	Image  string            `json:"Image"`
	State  string            `json:"State"`
	Status string            `json:"Status"`
	Labels map[string]string `json:"Labels"`
}

// PrimaryName returns the first container name, or the short ID if unnamed.
func (c Container) PrimaryName() string {
	if len(c.Names) > 0 && strings.TrimSpace(c.Names[0]) != "" {
		return c.Names[0]
	}
	if len(c.ID) > 12 {
		return c.ID[:12]
	}
	return c.ID
}

// CreateSpec defines parameters for creating a new container.
type CreateSpec struct {
	Name        string
	Image       string
	EnableAudio bool
	EnableGUI   bool
}

// EnterSpec defines parameters for entering a container shell or command.
type EnterSpec struct {
	Name    string
	Command []string
	AsRoot  bool
}

// DoctorReport summarizes the local rootless Podman environment.
type DoctorReport struct {
	PodmanFound bool
	BinaryPath  string
	Version     string
	Rootless    bool
	Errors      []string
}

type podmanVersionJSON struct {
	Client struct {
		Version string `json:"Version"`
	} `json:"Client"`
}

type podmanInfoJSON struct {
	Host struct {
		Security struct {
			Rootless bool `json:"rootless"`
		} `json:"security"`
	} `json:"host"`
}

// List returns all containers known to rootless Podman.
func (r *Runtime) List(ctx context.Context) ([]Container, error) {
	var containers []Container
	if err := r.RunJSON(ctx, []string{"ps", "-a", "--format", "json"}, &containers); err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	if containers == nil {
		return []Container{}, nil
	}
	return containers, nil
}

// Create creates and starts a detached rootless Podman container with host networking and home sharing.
func (r *Runtime) Create(ctx context.Context, spec CreateSpec) error {
	name := strings.TrimSpace(spec.Name)
	image := strings.TrimSpace(spec.Image)
	if name == "" {
		return fmt.Errorf("create container: empty name")
	}
	if image == "" {
		return fmt.Errorf("create container: empty image")
	}

	args := []string{
		"run",
		"-d",
		"--network=host",
		"--userns=keep-id",
		"--hostname", name,
		"--name", name,
	}

	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		args = append(args, "-v", home+":"+home, "-w", home)
	}

	if spec.EnableGUI {
		if _, err := os.Stat("/tmp/.X11-unix"); err == nil {
			args = append(args, "-v", "/tmp/.X11-unix:/tmp/.X11-unix:ro")
		}
		if _, err := os.Stat("/dev/dri"); err == nil {
			args = append(args, "--device", "/dev/dri")
		}
	}

	if spec.EnableAudio {
		if _, err := os.Stat("/dev/snd"); err == nil {
			args = append(args, "--device", "/dev/snd")
		}
	}

	if spec.EnableGUI || spec.EnableAudio {
		if xdg := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); xdg != "" {
			if _, err := os.Stat(xdg); err == nil {
				args = append(args, "-v", xdg+":"+xdg)
			}
		}
	}

	args = append(args, image, "sh", "-c", "while :; do sleep 3600; done")

	if _, err := r.Run(ctx, args...); err != nil {
		return fmt.Errorf("create container %q: %w", name, err)
	}
	return nil
}

// StartIfStopped starts the container only when it is not already running.
func (r *Runtime) StartIfStopped(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("start container: empty name")
	}

	out, err := r.Run(ctx, "inspect", "-f", "{{.State.Running}}", name)
	if err == nil && strings.TrimSpace(string(out)) == "true" {
		return nil
	}

	if _, err := r.Run(ctx, "start", name); err != nil {
		return fmt.Errorf("start container %q: %w", name, err)
	}
	return nil
}

// Enter ensures the container is running and attaches an interactive session.
func (r *Runtime) Enter(ctx context.Context, spec EnterSpec) error {
	name := strings.TrimSpace(spec.Name)
	if name == "" {
		return fmt.Errorf("enter container: empty name")
	}

	if err := r.StartIfStopped(ctx, name); err != nil {
		return err
	}

	args := []string{"exec", "-it"}
	if spec.AsRoot {
		args = append(args, "-u", "root")
	}

	for _, key := range []string{"TERM", "DISPLAY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "PULSE_SERVER", "XKB_DEFAULT_LAYOUT", "XKB_DEFAULT_MODEL"} {
		if val := os.Getenv(key); val != "" {
			args = append(args, "-e", key+"="+val)
		}
	}
	args = append(args, "-e", "LANG=C.UTF-8", "-e", "LC_ALL=C.UTF-8")

	command := spec.Command
	if len(command) == 0 {
		command = []string{"sh", "-c", "if locale -a 2>/dev/null | grep -qi '^pt_br\\.utf'; then export LANG=pt_BR.UTF-8 LC_ALL=pt_BR.UTF-8; else export LANG=C.UTF-8 LC_ALL=C.UTF-8; fi; if command -v bash >/dev/null 2>&1; then exec bash -l; else exec sh; fi"}
	}

	args = append(args, name)
	args = append(args, command...)
	if err := r.RunInteractive(ctx, args...); err != nil {
		return fmt.Errorf("enter container %q: %w", name, err)
	}
	return nil
}

// Stop stops a running container by name.
func (r *Runtime) Stop(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("stop container: empty name")
	}

	if _, err := r.Run(ctx, "stop", name); err != nil {
		return fmt.Errorf("stop container %q: %w", name, err)
	}
	return nil
}

// Remove deletes a container by name.
func (r *Runtime) Remove(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("remove container: empty name")
	}

	if _, err := r.Run(ctx, "rm", name); err != nil {
		return fmt.Errorf("remove container %q: %w", name, err)
	}
	return nil
}

// Snapshot commits a container's current state to a local image tag.
func (r *Runtime) Snapshot(ctx context.Context, name, imageTag string) error {
	name = strings.TrimSpace(name)
	imageTag = strings.TrimSpace(imageTag)
	if name == "" {
		return fmt.Errorf("snapshot container: empty name")
	}
	if imageTag == "" {
		return fmt.Errorf("snapshot container: empty image tag")
	}

	if _, err := r.Run(ctx, "commit", name, imageTag); err != nil {
		return fmt.Errorf("snapshot container %q to %q: %w", name, imageTag, err)
	}
	return nil
}

// Doctor verifies that Podman is installed and reports its version and rootless status.
func (r *Runtime) Doctor(ctx context.Context) DoctorReport {
	report := DoctorReport{}

	path, err := exec.LookPath(r.binary())
	if err != nil {
		report.Errors = append(report.Errors, fmt.Errorf("podman binary not found: %w", err).Error())
		return report
	}

	report.PodmanFound = true
	report.BinaryPath = path

	var ver podmanVersionJSON
	if err := r.RunJSON(ctx, []string{"version", "--format", "json"}, &ver); err != nil {
		report.Errors = append(report.Errors, fmt.Errorf("read podman version: %w", err).Error())
	} else {
		report.Version = ver.Client.Version
	}

	var info podmanInfoJSON
	if err := r.RunJSON(ctx, []string{"info", "--format", "json"}, &info); err != nil {
		report.Errors = append(report.Errors, fmt.Errorf("read podman info: %w", err).Error())
	} else {
		report.Rootless = info.Host.Security.Rootless
	}

	return report
}
