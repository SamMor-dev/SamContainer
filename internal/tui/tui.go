// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package tui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"samcontainer/internal/engine"
)

const defaultImage = "docker.io/library/debian:stable"

// Run starts the minimalist interactive terminal menu for SamContainer.
func Run() error {
	ctx := context.Background()
	rt := engine.NewRuntime()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nSamContainer | Podman rootless")
		fmt.Println("------------------------------")
		containers, err := rt.List(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro ao listar containers: %v\n", err)
		} else {
			printContainers(containers)
		}

		fmt.Println("\n[1] Atualizar  [2] Novo  [3] Entrar  [4] Root  [5] Parar  [6] Remover  [0] Sair")
		choice, err := prompt(reader, "> ")
		if err != nil {
			return nil
		}

		switch choice {
		case "1", "":
			continue
		case "2":
			name, err := prompt(reader, "Nome do ambiente: ")
			if err != nil || name == "" {
				continue
			}
			image, err := prompt(reader, fmt.Sprintf("Imagem [%s]: ", defaultImage))
			if err != nil {
				continue
			}
			if image == "" {
				image = defaultImage
			}
			if err := rt.Create(ctx, engine.CreateSpec{Name: name, Image: image}); err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			} else {
				fmt.Printf("criado %s (%s)\n", name, image)
			}
		case "3":
			name, err := selectContainer(reader, containers, "Entrar")
			if err != nil || name == "" {
				continue
			}
			if err := rt.Enter(ctx, engine.EnterSpec{Name: name}); err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			}
		case "4":
			name, err := selectContainer(reader, containers, "Entrar como root")
			if err != nil || name == "" {
				continue
			}
			if err := rt.Enter(ctx, engine.EnterSpec{Name: name, AsRoot: true}); err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			}
		case "5":
			name, err := selectContainer(reader, containers, "Parar")
			if err != nil || name == "" {
				continue
			}
			if err := rt.Stop(ctx, name); err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			} else {
				fmt.Printf("parado %s\n", name)
			}
		case "6":
			name, err := selectContainer(reader, containers, "Remover")
			if err != nil || name == "" {
				continue
			}
			confirm, err := prompt(reader, fmt.Sprintf("Confirmar remoção de %q? (s/N): ", name))
			if err != nil || !strings.EqualFold(confirm, "s") {
				continue
			}
			if err := rt.Remove(ctx, name); err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			} else {
				fmt.Printf("removido %s\n", name)
			}
		case "0", "q", "exit":
			return nil
		default:
			fmt.Println("Opção inválida.")
		}
	}
}

func printContainers(containers []engine.Container) {
	if len(containers) == 0 {
		fmt.Println("(nenhum ambiente encontrado)")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "#\tNAME\tIMAGE\tSTATE\tSTATUS")
	for i, c := range containers {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", i+1, c.PrimaryName(), c.Image, c.State, c.Status)
	}
	_ = w.Flush()
}

func selectContainer(reader *bufio.Reader, containers []engine.Container, action string) (string, error) {
	raw, err := prompt(reader, fmt.Sprintf("%s (número ou nome): ", action))
	if err != nil || raw == "" {
		return "", err
	}
	if idx, convErr := strconv.Atoi(raw); convErr == nil {
		if idx >= 1 && idx <= len(containers) {
			return containers[idx-1].PrimaryName(), nil
		}
		fmt.Println("Índice fora do intervalo.")
		return "", nil
	}
	return raw, nil
}

func prompt(reader *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
