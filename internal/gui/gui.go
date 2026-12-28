// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package gui

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"samcontainer/internal/assets"
	"samcontainer/internal/engine"
)

const appVersion = "v0.1.0-mvp"

var (
	colBg       = color.NRGBA{R: 18, G: 20, B: 23, A: 255}
	colSurface  = color.NRGBA{R: 26, G: 29, B: 35, A: 255}
	colBorder   = color.NRGBA{R: 42, G: 46, B: 55, A: 255}
	colAccent   = color.NRGBA{R: 59, G: 130, B: 246, A: 255}
	colText     = color.NRGBA{R: 236, G: 239, B: 244, A: 255}
	colMuted    = color.NRGBA{R: 148, G: 163, B: 184, A: 255}
	colRunning  = color.NRGBA{R: 34, G: 197, B: 94, A: 255}
	colStopped  = color.NRGBA{R: 239, G: 68, B: 68, A: 255}
	colCreated  = color.NRGBA{R: 234, G: 179, B: 8, A: 255}
	colUnknown  = color.NRGBA{R: 100, G: 116, B: 139, A: 255}
	presetImage = []struct {
		Label       string
		DefaultName string
		Image       string
	}{
		{"Debian", "dev-debian", "docker.io/library/debian:stable"},
		{"Ubuntu", "dev-ubuntu", "docker.io/library/ubuntu:24.04"},
		{"Fedora", "dev-fedora", "registry.fedoraproject.org/fedora:latest"},
		{"Alpine", "dev-alpine", "docker.io/library/alpine:latest"},
		{"Arch", "dev-arch", "docker.io/library/archlinux:latest"},
	}
)

// Run starts the polished minimalist Fyne v2 interface for SamContainer.
func Run() error {
	logoRes := fyne.NewStaticResource("samcontainer.svg", assets.LogoSVG)

	a := app.New()
	a.SetIcon(logoRes)
	a.Settings().SetTheme(minimalDarkTheme{})

	w := a.NewWindow("SamContainer")
	w.SetIcon(logoRes)
	w.Resize(fyne.NewSize(860, 540))

	rt := engine.NewRuntime()
	ctx := context.Background()

	var containers []engine.Container

	counterText := canvas.NewText("Carregando...", colMuted)
	counterText.TextSize = 12

	statusDot := canvas.NewCircle(colUnknown)
	statusDotWrap := container.NewGridWrap(fyne.NewSize(8, 8), statusDot)
	statusText := canvas.NewText("Verificando Podman...", colMuted)
	statusText.TextSize = 12

	var (
		list      *widget.List
		emptyView fyne.CanvasObject
		bodyStack *fyne.Container
	)

	syncBody := func() {
		if len(containers) == 0 {
			list.Hide()
			emptyView.Show()
			counterText.Text = "0 ambientes"
		} else {
			emptyView.Hide()
			list.Show()
			active := 0
			for _, c := range containers {
				if strings.EqualFold(strings.TrimSpace(c.State), "running") {
					active++
				}
			}
			counterText.Text = fmt.Sprintf("%d ambiente(s) | %d ativo(s)", len(containers), active)
		}
		counterText.Refresh()
		list.Refresh()
		bodyStack.Refresh()
	}

	setStatus := func(msg string, dotColor color.Color) {
		statusText.Text = msg
		statusText.Refresh()
		statusDot.FillColor = dotColor
		statusDot.Refresh()
	}

	refresh := func() {
		go func() {
			items, err := rt.List(ctx)
			fyne.Do(func() {
				if err != nil {
					setStatus("Erro ao listar containers", colStopped)
					return
				}
				containers = items
				syncBody()
			})
		}()
	}

	checkDoctor := func() {
		go func() {
			report := rt.Doctor(ctx)
			fyne.Do(func() {
				if !report.PodmanFound {
					setStatus("Podman não encontrado no PATH", colStopped)
					return
				}
				mode := "rootful"
				dot := colCreated
				if report.Rootless {
					mode = "rootless"
					dot = colRunning
				}
				ver := report.Version
				if ver == "" {
					ver = "ativo"
				}
				setStatus(fmt.Sprintf("Podman %s | %s", ver, mode), dot)
			})
		}()
	}

	openCreateDialog := func() {
		nameEntry := widget.NewEntry()
		nameEntry.SetPlaceHolder("ex.: dev-debian")
		imageEntry := widget.NewEntry()
		imageEntry.SetText(presetImage[0].Image)

		guiCheck := widget.NewCheck("Integração gráfica (X11/Wayland + GPU)", nil)
		guiCheck.SetChecked(true)
		audioCheck := widget.NewCheck("Integração de áudio (PipeWire/PulseAudio)", nil)
		audioCheck.SetChecked(true)
		autoInstallCheck := widget.NewCheck("Instalar desktop automaticamente após criar", nil)
		autoInstallCheck.SetChecked(true)
		autoInstallCheck.Hide()

		desktopLabels := make([]string, 0, len(engine.DesktopPresets))
		for _, p := range engine.DesktopPresets {
			desktopLabels = append(desktopLabels, p.Label)
		}
		desktopHint := canvas.NewText("", colMuted)
		desktopHint.TextSize = 11
		desktopSelect := widget.NewSelect(desktopLabels, func(choice string) {
			if p, ok := engine.FindDesktopPreset(choice); ok {
				desktopHint.Text = fmt.Sprintf("Instala %s automaticamente (apt/dnf/apk/pacman).", p.Package)
				desktopHint.Refresh()
				autoInstallCheck.Show()
				return
			}
			desktopHint.Text = ""
			desktopHint.Refresh()
			autoInstallCheck.Hide()
		})
		desktopSelect.SetSelected("Nenhum")

		presetBtns := make([]fyne.CanvasObject, 0, len(presetImage))
		for _, p := range presetImage {
			preset := p
			btn := widget.NewButton(preset.Label, func() {
				imageEntry.SetText(preset.Image)
				if strings.TrimSpace(nameEntry.Text) == "" {
					nameEntry.SetText(preset.DefaultName)
				}
			})
			btn.Importance = widget.LowImportance
			presetBtns = append(presetBtns, btn)
		}

		content := container.NewVBox(
			widget.NewLabel("Nome do ambiente"),
			nameEntry,
			widget.NewLabel("Imagem"),
			imageEntry,
			widget.NewLabel("Perfis rápidos"),
			container.NewHBox(presetBtns...),
			widget.NewSeparator(),
			guiCheck,
			audioCheck,
			container.NewBorder(nil, nil, widget.NewLabel("Desktop"), nil, desktopSelect),
			autoInstallCheck,
			desktopHint,
		)

		d := dialog.NewCustomConfirm("Novo ambiente", "Criar", "Cancelar", content, func(ok bool) {
			if !ok {
				return
			}
			name := strings.TrimSpace(nameEntry.Text)
			image := strings.TrimSpace(imageEntry.Text)
			selectedDesktop := desktopSelect.Selected
			shouldInstallDesktop := autoInstallCheck.Checked && selectedDesktop != "Nenhum"
			if name == "" || image == "" {
				dialog.ShowInformation("Campos obrigatórios", "Informe nome e imagem.", w)
				return
			}
			setStatus(fmt.Sprintf("Criando %s...", name), colCreated)
			go func() {
				err := rt.Create(ctx, engine.CreateSpec{
					Name:        name,
					Image:       image,
					EnableGUI:   guiCheck.Checked,
					EnableAudio: audioCheck.Checked,
				})
				if err != nil {
					fyne.Do(func() {
						setStatus("Falha ao criar ambiente", colStopped)
						dialog.ShowError(err, w)
					})
					return
				}

				if shouldInstallDesktop {
					fyne.Do(func() {
						setStatus(fmt.Sprintf("Instalando %s em %s...", selectedDesktop, name), colCreated)
						refresh()
					})
					if instErr := rt.InstallDesktopWithProgress(ctx, name, selectedDesktop, func(line string) {
						if len(line) > 72 {
							line = line[:69] + "..."
						}
						fyne.Do(func() {
							setStatus(fmt.Sprintf("%s: %s", selectedDesktop, line), colCreated)
						})
					}); instErr != nil {
						fyne.Do(func() {
							setStatus("Ambiente criado, mas falha ao instalar desktop", colCreated)
							dialog.ShowError(instErr, w)
						})
						return
					}
				}

				fyne.Do(func() {
					if shouldInstallDesktop {
						setStatus(fmt.Sprintf("%s pronto com %s", name, selectedDesktop), colRunning)
					} else {
						setStatus(fmt.Sprintf("Ambiente %s pronto", name), colRunning)
					}
					refresh()
				})
			}()
		}, w)
		d.Resize(fyne.NewSize(500, 460))
		d.Show()
	}

	openDesktopDialog := func(containerName string) {
		layoutSel := widget.NewSelect(engine.LXQtLayouts, nil)
		layoutSel.SetSelected("WinXP")

		resSel := widget.NewSelect(engine.DesktopResolutions, nil)
		resSel.SetSelected("1366x768")

		layoutHint := canvas.NewText("WinXP: barra azul clássica (38px), janelas sem agrupar.", colMuted)
		layoutHint.TextSize = 11
		layoutSel.OnChanged = func(choice string) {
			if choice == "Win7" {
				layoutHint.Text = "Win7: barra escura translúcida (46px), superbar agrupada."
			} else {
				layoutHint.Text = "WinXP: barra azul clássica (38px), janelas sem agrupar."
			}
			layoutHint.Refresh()
		}

		installFirst := widget.NewCheck("Instalar LXQt se ainda não estiver instalado", nil)
		installFirst.SetChecked(false)

		content := container.NewVBox(
			widget.NewLabel("Estilo da barra de tarefas (LXQt)"),
			layoutSel,
			layoutHint,
			widget.NewLabel("Resolução widescreen (Xephyr)"),
			resSel,
			installFirst,
		)

		d := dialog.NewCustomConfirm(fmt.Sprintf("Desktop LXQt - %s", containerName), "Iniciar", "Cancelar", content, func(ok bool) {
			if !ok {
				return
			}
			selectedLayout := layoutSel.Selected
			selectedRes := resSel.Selected
			doInstall := installFirst.Checked
			go func() {
				if doInstall {
					fyne.Do(func() {
						setStatus(fmt.Sprintf("Instalando LXQt em %s...", containerName), colCreated)
					})
					if err := rt.InstallDesktopWithProgress(ctx, containerName, "LXQt", func(line string) {
						if len(line) > 72 {
							line = line[:69] + "..."
						}
						fyne.Do(func() {
							setStatus(fmt.Sprintf("LXQt: %s", line), colCreated)
						})
					}); err != nil {
						fyne.Do(func() {
							setStatus("Falha ao instalar LXQt", colStopped)
							dialog.ShowError(err, w)
						})
						return
					}
				}
				fyne.Do(func() {
					setStatus(fmt.Sprintf("Iniciando LXQt (%s, %s) em %s...", selectedLayout, selectedRes, containerName), colAccent)
				})
				if err := rt.LaunchDesktopWithLayout(ctx, containerName, "LXQt", selectedLayout, selectedRes); err != nil {
					fyne.Do(func() {
						setStatus("Falha ao iniciar LXQt", colStopped)
						dialog.ShowError(err, w)
					})
					return
				}
				fyne.Do(func() {
					setStatus(fmt.Sprintf("LXQt (%s, %s) iniciado em %s", selectedLayout, selectedRes, containerName), colRunning)
				})
			}()
		}, w)
		d.Resize(fyne.NewSize(460, 310))
		d.Show()
	}

	openExportDialog := func(containerName string) {
		appEntry := widget.NewEntry()
		appEntry.SetPlaceHolder("ex.: GIMP, Firefox, Code")
		cmdEntry := widget.NewEntry()
		cmdEntry.SetPlaceHolder("ex.: gimp, firefox, code")
		catSelect := widget.NewSelect([]string{"Utility", "Development", "Graphics", "AudioVideo", "Network"}, nil)
		catSelect.SetSelected("Utility")

		hint := canvas.NewText("Cria um atalho .desktop em ~/.local/share/applications/ do host.", colMuted)
		hint.TextSize = 11

		content := container.NewVBox(
			hint,
			widget.NewLabel("Nome do aplicativo"),
			appEntry,
			widget.NewLabel("Comando no container"),
			cmdEntry,
			widget.NewLabel("Categoria"),
			catSelect,
		)

		d := dialog.NewCustomConfirm(fmt.Sprintf("Exportar app de %s", containerName), "Exportar", "Cancelar", content, func(ok bool) {
			if !ok {
				return
			}
			path, err := engine.ExportApp(engine.ExportAppSpec{
				Container: containerName,
				AppName:   appEntry.Text,
				Command:   cmdEntry.Text,
				Category:  catSelect.Selected,
			})
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			setStatus(fmt.Sprintf("Atalho criado: %s", appEntry.Text), colRunning)
			dialog.ShowInformation("App exportado", fmt.Sprintf("Atalho salvo em:\n%s", path), w)
		}, w)
		d.Resize(fyne.NewSize(460, 290))
		d.Show()
	}

	openCloneDialog := func(srcName string) {
		cloneEntry := widget.NewEntry()
		cloneEntry.SetText(srcName + "-clone")

		hint := canvas.NewText("Cria um snapshot local (podman commit) e inicia uma cópia isolada.", colMuted)
		hint.TextSize = 11

		content := container.NewVBox(
			hint,
			widget.NewLabel("Nome do novo ambiente"),
			cloneEntry,
		)

		d := dialog.NewCustomConfirm(fmt.Sprintf("Clonar %s", srcName), "Clonar", "Cancelar", content, func(ok bool) {
			if !ok {
				return
			}
			dstName := strings.TrimSpace(cloneEntry.Text)
			if dstName == "" {
				dialog.ShowInformation("Campo obrigatório", "Informe o nome do clone.", w)
				return
			}
			tag := fmt.Sprintf("localhost/samcontainer-snap-%s:%s", dstName, time.Now().Format("20060102-150405"))
			setStatus(fmt.Sprintf("Clonando %s -> %s...", srcName, dstName), colCreated)
			go func() {
				if err := rt.Snapshot(ctx, srcName, tag); err != nil {
					fyne.Do(func() {
						setStatus("Falha ao gerar snapshot", colStopped)
						dialog.ShowError(err, w)
					})
					return
				}
				err := rt.Create(ctx, engine.CreateSpec{Name: dstName, Image: tag})
				fyne.Do(func() {
					if err != nil {
						setStatus("Falha ao iniciar clone", colStopped)
						dialog.ShowError(err, w)
						return
					}
					setStatus(fmt.Sprintf("Clone %s pronto", dstName), colRunning)
					refresh()
				})
			}()
		}, w)
		d.Resize(fyne.NewSize(460, 190))
		d.Show()
	}

	openAboutDialog := func() {
		makeCreditCard := func(name, license, author, note string) fyne.CanvasObject {
			bg := canvas.NewRectangle(colSurface)
			bg.CornerRadius = 8
			bg.StrokeColor = colBorder
			bg.StrokeWidth = 1

			n := canvas.NewText(name, colText)
			n.TextStyle = fyne.TextStyle{Bold: true}
			n.TextSize = 13

			lic := canvas.NewText(license, colAccent)
			lic.TextSize = 11
			lic.TextStyle = fyne.TextStyle{Bold: true}

			meta := canvas.NewText(fmt.Sprintf("%s - %s", author, note), colMuted)
			meta.TextSize = 11

			top := container.NewHBox(n, layout.NewSpacer(), lic)
			inner := container.NewPadded(container.NewVBox(top, meta))
			return container.NewStack(bg, inner)
		}

		aboutLogo := canvas.NewImageFromResource(logoRes)
		aboutLogo.FillMode = canvas.ImageFillContain
		aboutLogo.SetMinSize(fyne.NewSize(52, 52))

		headerTitle := canvas.NewText("SamContainer "+appVersion, colText)
		headerTitle.TextStyle = fyne.TextStyle{Bold: true}
		headerTitle.TextSize = 18

		headerSub := canvas.NewText("Alternativa clean-room, minimalista e permissiva ao Distrobox.", colMuted)
		headerSub.TextSize = 12

		aboutHeader := container.NewHBox(aboutLogo, container.NewVBox(headerTitle, headerSub))

		integrity := widget.NewLabel("Licença MIT - (c) 2026 Sam Moreno\nImplementação original em Go, sem scripts ou código copiado de projetos GPL/LGPL.")
		integrity.Wrapping = fyne.TextWrapWord

		credits := container.NewVBox(
			makeCreditCard("Go (Standard Library)", "BSD 3-Clause", "The Go Authors", "Linguagem, CLI, concorrência e encoding/json"),
			makeCreditCard("Fyne v2", "BSD 3-Clause", "Fyne.io Developers", "Toolkit gráfico nativo multiplataforma"),
			makeCreditCard("Podman", "Apache 2.0", "Red Hat / Containers Org", "Runtime rootless invocado externamente via os/exec"),
		)

		body := container.NewVBox(
			aboutHeader,
			widget.NewSeparator(),
			integrity,
			widget.NewLabel("Créditos e Atribuições Open Source"),
			credits,
		)

		d := dialog.NewCustom("Sobre e Créditos", "Fechar", container.NewPadded(body), w)
		d.Resize(fyne.NewSize(520, 420))
		d.Show()
	}

	emptyTitle := canvas.NewText("Nenhum ambiente criado", colText)
	emptyTitle.TextSize = 16
	emptyTitle.TextStyle = fyne.TextStyle{Bold: true}
	emptyTitle.Alignment = fyne.TextAlignCenter

	emptySub := canvas.NewText("Crie um container Linux rootless com home compartilhada, rede do host e snapshots em 1 clique.", colMuted)
	emptySub.TextSize = 12
	emptySub.Alignment = fyne.TextAlignCenter

	emptyBtn := widget.NewButtonWithIcon("Criar primeiro ambiente", theme.ContentAddIcon(), openCreateDialog)
	emptyBtn.Importance = widget.HighImportance

	emptyView = container.NewCenter(container.NewVBox(
		emptyTitle,
		emptySub,
		container.NewCenter(emptyBtn),
	))

	list = widget.NewList(
		func() int {
			return len(containers)
		},
		func() fyne.CanvasObject {
			cardBg := canvas.NewRectangle(colSurface)
			cardBg.CornerRadius = 10
			cardBg.StrokeColor = colBorder
			cardBg.StrokeWidth = 1

			dot := canvas.NewCircle(colUnknown)
			dotWrap := container.NewGridWrap(fyne.NewSize(10, 10), dot)

			name := canvas.NewText("name", colText)
			name.TextStyle = fyne.TextStyle{Bold: true}
			name.TextSize = 14

			image := canvas.NewText("image", colMuted)
			image.TextSize = 11

			badgeBg := canvas.NewRectangle(colUnknown)
			badgeBg.CornerRadius = 6
			badgeBg.SetMinSize(fyne.NewSize(72, 22))
			badgeText := canvas.NewText("unknown", color.White)
			badgeText.Alignment = fyne.TextAlignCenter
			badgeText.TextSize = 10
			badgeText.TextStyle = fyne.TextStyle{Bold: true}
			badge := container.NewStack(badgeBg, container.NewCenter(badgeText))

			termBtn := widget.NewButtonWithIcon("Terminal", theme.ComputerIcon(), nil)
			rootBtn := widget.NewButton("Root", nil)
			rootBtn.Importance = widget.LowImportance
			desktopBtn := widget.NewButtonWithIcon("", theme.MediaPlayIcon(), nil)
			desktopBtn.Importance = widget.LowImportance
			exportBtn := widget.NewButtonWithIcon("", theme.UploadIcon(), nil)
			exportBtn.Importance = widget.LowImportance
			cloneBtn := widget.NewButtonWithIcon("", theme.ContentCopyIcon(), nil)
			cloneBtn.Importance = widget.LowImportance
			stopBtn := widget.NewButtonWithIcon("", theme.MediaStopIcon(), nil)
			rmBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
			rmBtn.Importance = widget.DangerImportance

			info := container.NewVBox(name, image)
			left := container.NewHBox(container.NewCenter(dotWrap), container.NewPadded(info))
			actions := container.NewHBox(badge, termBtn, rootBtn, desktopBtn, exportBtn, cloneBtn, stopBtn, rmBtn)
			row := container.NewPadded(container.NewBorder(nil, nil, left, actions))
			return container.NewPadded(container.NewStack(cardBg, row))
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(containers) {
				return
			}
			c := containers[id]
			name := c.PrimaryName()
			state := strings.ToLower(strings.TrimSpace(c.State))
			if state == "" {
				state = "unknown"
			}
			clr := stateColor(state)

			outer := obj.(*fyne.Container)
			stack := outer.Objects[0].(*fyne.Container)
			row := stack.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
			left := row.Objects[0].(*fyne.Container)
			actions := row.Objects[1].(*fyne.Container)

			dot := left.Objects[0].(*fyne.Container).Objects[0].(*fyne.Container).Objects[0].(*canvas.Circle)
			dot.FillColor = clr
			dot.Refresh()

			info := left.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
			nameTxt := info.Objects[0].(*canvas.Text)
			imageTxt := info.Objects[1].(*canvas.Text)
			nameTxt.Text = name
			imageTxt.Text = c.Image
			nameTxt.Refresh()
			imageTxt.Refresh()

			badge := actions.Objects[0].(*fyne.Container)
			badgeBg := badge.Objects[0].(*canvas.Rectangle)
			badgeText := badge.Objects[1].(*fyne.Container).Objects[0].(*canvas.Text)
			badgeBg.FillColor = clr
			badgeText.Text = state
			badgeBg.Refresh()
			badgeText.Refresh()

			launch := func(asRoot bool) {
				role := "usuário"
				if asRoot {
					role = "root"
				}
				setStatus(fmt.Sprintf("Abrindo terminal (%s) em %s...", role, name), colAccent)
				go func() {
					err := openTerminal(ctx, rt, name, asRoot)
					fyne.Do(func() {
						if err != nil {
							setStatus("Erro ao abrir terminal", colStopped)
							dialog.ShowError(err, w)
							return
						}
						setStatus(fmt.Sprintf("Terminal aberto em %s", name), colRunning)
					})
				}()
			}

			termBtn := actions.Objects[1].(*widget.Button)
			termBtn.OnTapped = func() { launch(false) }

			rootBtn := actions.Objects[2].(*widget.Button)
			rootBtn.OnTapped = func() { launch(true) }

			desktopBtn := actions.Objects[3].(*widget.Button)
			desktopBtn.OnTapped = func() { openDesktopDialog(name) }

			exportBtn := actions.Objects[4].(*widget.Button)
			exportBtn.OnTapped = func() { openExportDialog(name) }

			cloneBtn := actions.Objects[5].(*widget.Button)
			cloneBtn.OnTapped = func() { openCloneDialog(name) }

			stopBtn := actions.Objects[6].(*widget.Button)
			if state == "running" {
				stopBtn.Enable()
			} else {
				stopBtn.Disable()
			}
			stopBtn.OnTapped = func() {
				setStatus(fmt.Sprintf("Parando %s...", name), colCreated)
				go func() {
					err := rt.Stop(ctx, name)
					fyne.Do(func() {
						if err != nil {
							setStatus("Falha ao parar ambiente", colStopped)
							dialog.ShowError(err, w)
							return
						}
						setStatus(fmt.Sprintf("Ambiente %s parado", name), colMuted)
						refresh()
					})
				}()
			}

			rmBtn := actions.Objects[7].(*widget.Button)
			rmBtn.OnTapped = func() {
				dialog.ShowConfirm("Remover ambiente", fmt.Sprintf("Deseja remover permanentemente %q?", name), func(ok bool) {
					if !ok {
						return
					}
					setStatus(fmt.Sprintf("Removendo %s...", name), colCreated)
					go func() {
						err := rt.Remove(ctx, name)
						fyne.Do(func() {
							if err != nil {
								setStatus("Falha ao remover ambiente", colStopped)
								dialog.ShowError(err, w)
								return
							}
							setStatus(fmt.Sprintf("Ambiente %s removido", name), colMuted)
							refresh()
						})
					}()
				}, w)
			}
		},
	)
	list.HideSeparators = true

	headerLogo := canvas.NewImageFromResource(logoRes)
	headerLogo.FillMode = canvas.ImageFillContain
	headerLogo.SetMinSize(fyne.NewSize(36, 36))

	title := canvas.NewText("SamContainer", colText)
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 20

	titleBlock := container.NewHBox(headerLogo, container.NewVBox(title, counterText))

	aboutBtn := widget.NewButtonWithIcon("", theme.InfoIcon(), openAboutDialog)
	aboutBtn.Importance = widget.LowImportance

	refreshBtn := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), func() {
		refresh()
		checkDoctor()
	})
	refreshBtn.Importance = widget.LowImportance

	newBtn := widget.NewButtonWithIcon("Novo", theme.ContentAddIcon(), openCreateDialog)
	newBtn.Importance = widget.HighImportance

	header := container.NewPadded(container.NewHBox(
		titleBlock,
		layout.NewSpacer(),
		aboutBtn,
		refreshBtn,
		newBtn,
	))
	topBar := container.NewVBox(header, widget.NewSeparator())

	footer := container.NewPadded(container.NewHBox(
		container.NewCenter(statusDotWrap),
		statusText,
		layout.NewSpacer(),
		canvas.NewText("MIT | Podman rootless | ABNT2", colMuted),
	))
	bottomBar := container.NewVBox(widget.NewSeparator(), footer)

	bodyStack = container.NewStack(list, emptyView)
	bg := canvas.NewRectangle(colBg)
	root := container.NewStack(bg, container.NewBorder(topBar, bottomBar, nil, nil, container.NewPadded(bodyStack)))

	w.SetContent(root)
	checkDoctor()
	refresh()
	w.ShowAndRun()
	return nil
}

func stateColor(state string) color.Color {
	switch state {
	case "running":
		return colRunning
	case "exited", "stopped":
		return colStopped
	case "created", "paused":
		return colCreated
	default:
		return colUnknown
	}
}

func openTerminal(ctx context.Context, rt *engine.Runtime, name string, asRoot bool) error {
	if err := rt.StartIfStopped(ctx, name); err != nil {
		return err
	}

	execArgs := []string{"podman", "exec", "-it"}
	if asRoot {
		execArgs = append(execArgs, "-u", "root")
	}
	for _, key := range []string{"DISPLAY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "PULSE_SERVER", "XKB_DEFAULT_LAYOUT", "XKB_DEFAULT_MODEL"} {
		if val := os.Getenv(key); val != "" {
			execArgs = append(execArgs, "-e", key+"="+val)
		}
	}
	term := os.Getenv("TERM")
	if term == "" || term == "dumb" {
		term = "xterm-256color"
	}
	execArgs = append(execArgs, "-e", "TERM="+term, "-e", "LANG=C.UTF-8", "-e", "LC_ALL=C.UTF-8")
	execArgs = append(execArgs, name, "sh", "-c", "if locale -a 2>/dev/null | grep -qi '^pt_br\\.utf'; then export LANG=pt_BR.UTF-8 LC_ALL=pt_BR.UTF-8; else export LANG=C.UTF-8 LC_ALL=C.UTF-8; fi; if command -v bash >/dev/null 2>&1; then exec bash -l; else exec sh; fi")

	candidates := [][]string{
		append([]string{"x-terminal-emulator", "-e"}, execArgs...),
		append([]string{"gnome-terminal", "--"}, execArgs...),
		append([]string{"konsole", "-e"}, execArgs...),
		append([]string{"xfce4-terminal", "-x"}, execArgs...),
		append([]string{"xterm", "-e"}, execArgs...),
	}

	for _, args := range candidates {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cmd := exec.Command(args[0], args[1:]...)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("launch terminal %s: %w", args[0], err)
		}
		return nil
	}

	return fmt.Errorf("nenhum emulador de terminal foi encontrado no PATH")
}

type minimalDarkTheme struct{}

func (minimalDarkTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBg
	case theme.ColorNameButton:
		return colSurface
	case theme.ColorNamePrimary:
		return colAccent
	case theme.ColorNameForeground:
		return colText
	case theme.ColorNamePlaceHolder:
		return colMuted
	case theme.ColorNameInputBackground:
		return colSurface
	case theme.ColorNameInputBorder:
		return colBorder
	case theme.ColorNameSeparator:
		return colBorder
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (minimalDarkTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (minimalDarkTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (minimalDarkTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInputRadius:
		return 8
	default:
		return theme.DefaultTheme().Size(name)
	}
}
