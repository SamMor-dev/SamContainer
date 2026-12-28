<div align="center">

<img title="" src="/home/sam/Downloads/samprojects/SamContainer/internal/assets/samcontainer.svg" alt="SamContainer Logo" width="96" height="96" />

# SamContainer

**Alternativa clean-room, minimalista e permissiva (MIT) ao Distrobox**  
Construída em **Go**, com **Podman rootless**, **CLI**, **TUI** e **GUI nativa em Fyne v2**.

<p>
  <img alt="Go 1.22+" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img alt="License MIT" src="https://img.shields.io/badge/License-MIT-22C55E?style=for-the-badge" />
  <img alt="Podman Rootless" src="https://img.shields.io/badge/Podman-Rootless-892CA0?style=for-the-badge&logo=podman&logoColor=white" />
  <img alt="Fyne v2" src="https://img.shields.io/badge/GUI-Fyne%20v2-3B82F6?style=for-the-badge" />
  <img alt="Linux" src="https://img.shields.io/badge/Platform-Linux-FCC624?style=for-the-badge&logo=linux&logoColor=black" />
  <img alt="Teclado ABNT2" src="https://img.shields.io/badge/Keyboard-ABNT2%20(BR)-16A34A?style=for-the-badge" />
  <img alt="Clean-room" src="https://img.shields.io/badge/Code-Clean--room%20Go-0F172A?style=for-the-badge" />
</p>

</div>

---

## Recursos principais

| Recurso                          | Descrição                                                                                                                                                                                          |
|:-------------------------------- |:-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Ambientes rootless**           | `--network=host`, `--userns=keep-id`, `$HOME` compartilhada e integração opcional de vídeo (`X11/Wayland + /dev/dri`) e áudio (`PipeWire/PulseAudio + /dev/snd`).                                  |
| **Desktop isolado em janela**    | Executa **LXQt** refinado com wallpaper SVG próprio em janela redimensionável (`Xephyr`), com opção de barra **WinXP-like** (padrão) ou **Win7-like**, sem sobrepor o host e com D-Bus isolado.    |
| **Suporte a ABNT2 e UTF-8**      | Configura automaticamente o teclado brasileiro (`setxkbmap -model abnt2 -layout br`) nas sessões isoladas e repassa `LANG`, `LC_ALL`, `XKB_DEFAULT_MODEL` e `XKB_DEFAULT_LAYOUT`.                  |
| **Auto-instalação sem travar**   | Detecta `apt-get`, `dnf`, `apk` ou `pacman`, aplica flags não-interativas (`DEBIAN_FRONTEND=noninteractive`, `DPkg::Lock::Timeout=60`, `dpkg --configure -a`) e exibe progresso ao vivo no rodapé. |
| **Apps nativos no menu do host** | Exporta arquivos XDG `.desktop` em `~/.local/share/applications/` em Go puro (sem scripts Bash).                                                                                                   |
| **Snapshot / Clone em 1 clique** | Gera imagem local via `podman commit` e inicia uma cópia isolada diretamente pela GUI.                                                                                                             |
| **CLI, TUI e GUI**               | Três interfaces integradas sobre o mesmo motor `internal/engine`.                                                                                                                                  |

---

## Requisitos (Debian / Ubuntu)

```bash
sudo apt update
sudo apt install -y git golang podman xserver-xephyr \
  gcc libgl1-mesa-dev xorg-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev
```

## Clonar e compilar

```bash
git clone https://github.com/SamMor-dev/SamContainer.git
cd SamContainer

go mod download
go build -o samcontainer ./cmd/samcontainer
go build -o samcontainer-gui ./cmd/samcontainer-gui
```

## Uso rápido

```bash
# Interface gráfica (Fyne v2)
./samcontainer-gui

# Interface de terminal (TUI)
./samcontainer tui

# CLI
./samcontainer doctor
./samcontainer create dev-debian docker.io/library/debian:stable
./samcontainer list
./samcontainer enter dev-debian
./samcontainer enter --root dev-debian
./samcontainer desktop dev-debian install LXQt
./samcontainer desktop dev-debian launch LXQt WinXP
./samcontainer desktop dev-debian launch LXQt Win7
./samcontainer export dev-debian GIMP gimp
./samcontainer stop dev-debian
./samcontainer rm dev-debian
```

### Instalação opcional no PATH do usuário

```bash
mkdir -p ~/.local/bin
cp samcontainer samcontainer-gui ~/.local/bin/
```

---

## Imagens do SamContainer

<details>
<summary>Clique para expandir as capturas (GUI Fyne e desktop LXQt)</summary>

<br>

- **GUI em Fyne:**
  ![SamContainer GUI](/home/sam/Downloads/samprojects/SamContainer/screenshots/SamContainerGUI.png)

- **Ambiente gráfico (`dev-debian` com LXQt):**
  ![SamContainer LXQt](/home/sam/Downloads/samprojects/SamContainer/screenshots/SamContainerDebian.png)

</details>

---

## Licença e Créditos Open Source

- **SamContainer** - MIT License, (c) 2026 **Sam Moreno**
- **Go (Standard Library)** - BSD 3-Clause License, *The Go Authors*
- **Fyne v2** - BSD 3-Clause License, *Fyne.io Developers*
- **Podman** - Apache License 2.0, *Red Hat / Containers Organization* (invocado externamente via `os/exec`)

> Implementação **clean-room** em Go: nenhum código ou script GPL/LGPL foi copiado.
