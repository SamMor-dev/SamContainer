// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"samcontainer/internal/engine"
	"samcontainer/internal/tui"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return usageError()
	}

	rt := engine.NewRuntime()

	switch args[0] {
	case "create":
		if len(args) < 2 || len(args) > 3 {
			return fmt.Errorf("usage: samcontainer create <name> [image]")
		}
		image := "docker.io/library/debian:stable"
		if len(args) == 3 {
			image = args[2]
		}
		if err := rt.Create(ctx, engine.CreateSpec{
			Name:        args[1],
			Image:       image,
			EnableGUI:   true,
			EnableAudio: true,
		}); err != nil {
			return err
		}
		fmt.Printf("created container %s (%s)\n", args[1], image)
		return nil

	case "list":
		containers, err := rt.List(ctx)
		if err != nil {
			return err
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tIMAGE\tSTATE\tSTATUS")
		for _, c := range containers {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", c.PrimaryName(), c.Image, c.State, c.Status)
		}
		return w.Flush()

	case "enter":
		if len(args) < 2 {
			return fmt.Errorf("usage: samcontainer enter [--root] <name> [command...]")
		}
		asRoot := false
		idx := 1
		if args[idx] == "--root" || args[idx] == "-r" {
			asRoot = true
			idx++
			if len(args) <= idx {
				return fmt.Errorf("usage: samcontainer enter [--root] <name> [command...]")
			}
		}
		name := args[idx]
		var cmd []string
		if len(args) > idx+1 {
			cmd = args[idx+1:]
		}
		return rt.Enter(ctx, engine.EnterSpec{Name: name, Command: cmd, AsRoot: asRoot})

	case "stop":
		if len(args) != 2 {
			return fmt.Errorf("usage: samcontainer stop <name>")
		}
		if err := rt.Stop(ctx, args[1]); err != nil {
			return err
		}
		fmt.Printf("stopped container %s\n", args[1])
		return nil

	case "rm":
		if len(args) != 2 {
			return fmt.Errorf("usage: samcontainer rm <name>")
		}
		if err := rt.Remove(ctx, args[1]); err != nil {
			return err
		}
		fmt.Printf("removed container %s\n", args[1])
		return nil

	case "doctor":
		report := rt.Doctor(ctx)
		fmt.Printf("podman found: %t\n", report.PodmanFound)
		if report.BinaryPath != "" {
			fmt.Printf("binary:       %s\n", report.BinaryPath)
		}
		if report.Version != "" {
			fmt.Printf("version:      %s\n", report.Version)
		}
		if report.PodmanFound {
			fmt.Printf("rootless:     %t\n", report.Rootless)
		}
		for _, msg := range report.Errors {
			fmt.Fprintf(os.Stderr, "check error: %s\n", msg)
		}
		if !report.PodmanFound {
			return fmt.Errorf("podman is required")
		}
		return nil

	case "export":
		if len(args) < 4 {
			return fmt.Errorf("usage: samcontainer export <container> <app-name> <command...>")
		}
		path, err := engine.ExportApp(engine.ExportAppSpec{
			Container: args[1],
			AppName:   args[2],
			Command:   strings.Join(args[3:], " "),
		})
		if err != nil {
			return err
		}
		fmt.Printf("exported desktop entry: %s\n", path)
		return nil

	case "desktop":
		if len(args) < 3 || len(args) > 6 {
			return fmt.Errorf("usage: samcontainer desktop <container> <install|launch> [LXQt] [WinXP|Win7] [1366x768]")
		}
		desktop := "LXQt"
		if len(args) >= 4 {
			desktop = args[3]
		}
		layout := "WinXP"
		if len(args) >= 5 {
			layout = args[4]
		}
		resolution := "1366x768"
		if len(args) == 6 {
			resolution = args[5]
		}
		switch args[2] {
		case "install":
			if err := rt.InstallDesktop(ctx, args[1], desktop); err != nil {
				return err
			}
			fmt.Printf("installed %s in %s\n", desktop, args[1])
			return nil
		case "launch":
			if err := rt.LaunchDesktopWithLayout(ctx, args[1], desktop, layout, resolution); err != nil {
				return err
			}
			fmt.Printf("launched %s (%s, %s) in %s\n", desktop, layout, resolution, args[1])
			return nil
		default:
			return fmt.Errorf("usage: samcontainer desktop <container> <install|launch> [LXQt] [WinXP|Win7] [1366x768]")
		}

	case "tui":
		return tui.Run()

	default:
		return usageError()
	}
}

func usageError() error {
	return fmt.Errorf("usage: samcontainer <create|list|enter|stop|rm|export|desktop|doctor|tui>")
}
