# SamContainer

Alternativa clean-room, minimalista e permissiva (MIT) ao Distrobox, construída em Go com Podman rootless (`os/exec`), CLI, TUI e GUI em Fyne v2.

## Recursos

- **Ambientes rootless isolados**: `--network=host`, `--userns=keep-id`, `$HOME` compartilhada e integração opcional de vídeo (`X11/Wayland + /dev/dri`) e áudio (`PipeWire/PulseAudio + /dev/snd`).
- **Desktop isolado em janela (`Xephyr`)**: executa `XFCE`, `LXQt`, `MATE` ou `Openbox` dentro de uma janela redimensionável própria, sem sobrepor painéis ou apps do host e com D-Bus isolado (`dbus-run-session`).
- **Auto-instalação sem travar**: detecta `apt-get`, `dnf`, `apk` ou `pacman` e instala a interface gráfica com flags não-interativas (`DEBIAN_FRONTEND=noninteractive`, `DPkg::Lock::Timeout=60`) e progresso ao vivo no rodapé.
- **Exportar apps para o menu do host**: cria arquivos XDG `.desktop` em `~/.local/share/applications/` em Go puro (sem scripts bash).
- **Snapshot / Clone em 1 clique**: salva o estado atual via `podman commit` e cria uma cópia isolada.
- **CLI, TUI e GUI** integradas em um projeto enxuto.

## Requisitos

- Go 1.22+
- Podman rootless (`podman`)
- Para desktop isolado em janela: `xserver-xephyr` (`sudo apt install xserver-xephyr`)

## Build

```bash
go build -o samcontainer ./cmd/samcontainer
go build -o samcontainer-gui ./cmd/samcontainer-gui
```

## Uso rápido

```bash
# GUI
./samcontainer-gui

# TUI
./samcontainer tui

# CLI
./samcontainer doctor
./samcontainer create dev-debian docker.io/library/debian:stable
./samcontainer list
./samcontainer enter dev-debian
./samcontainer enter --root dev-debian
./samcontainer desktop dev-debian install XFCE
./samcontainer desktop dev-debian launch XFCE
./samcontainer export dev-debian GIMP gimp
./samcontainer stop dev-debian
./samcontainer rm dev-debian
```

## Licença e Créditos

- **SamContainer** — MIT License, © 2026 Sam Moreno
- **Go (Standard Library)** — BSD 3-Clause License, The Go Authors
- **Fyne v2** — BSD 3-Clause License, Fyne.io Developers
- **Podman** — Apache License 2.0, Red Hat / Containers Organization (invocado externamente via `os/exec`)

Implementação clean-room: nenhum código ou script GPL/LGPL foi copiado.
