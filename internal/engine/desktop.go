// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ExportAppSpec describes an application inside a container to expose in the host app menu.
type ExportAppSpec struct {
	Container string
	AppName   string
	Command   string
	Category  string
	Icon      string
}

// DesktopPreset describes a desktop environment that can be auto-installed and launched.
type DesktopPreset struct {
	Label      string
	Package    string
	AptCmd     []string
	DnfCmd     []string
	ApkCmd     []string
	PacmanCmd  []string
	SessionCmd []string
}

// DesktopPresets lists supported desktop environments for auto-install and launch.
var DesktopPresets = []DesktopPreset{
	{Label: "Nenhum"},
	{
		Label:      "LXQt",
		Package:    "lxqt",
		AptCmd:     aptInstallCmd("lxqt openbox qterminal pcmanfm-qt papirus-icon-theme fonts-noto-core fonts-dejavu-core locales dbus-x11 x11-xkb-utils"),
		DnfCmd:     []string{"dnf", "install", "-y", "@lxqt-desktop-environment", "openbox", "qterminal", "papirus-icon-theme", "dbus-x11", "setxkbmap"},
		ApkCmd:     []string{"apk", "add", "--no-cache", "lxqt-desktop", "openbox", "qterminal", "dbus", "setxkbmap"},
		PacmanCmd:  []string{"pacman", "-Sy", "--noconfirm", "lxqt", "openbox", "qterminal", "papirus-icon-theme", "xorg-server", "xorg-setxkbmap"},
		SessionCmd: []string{"startlxqt"},
	},
	{
		Label:      "MATE",
		Package:    "mate-desktop-environment",
		AptCmd:     aptInstallCmd("mate-desktop-environment mate-terminal papirus-icon-theme fonts-noto-core fonts-dejavu-core locales dbus-x11 x11-xkb-utils"),
		DnfCmd:     []string{"dnf", "install", "-y", "@mate-desktop-environment", "mate-terminal", "papirus-icon-theme", "dbus-x11", "setxkbmap"},
		ApkCmd:     []string{"apk", "add", "--no-cache", "mate-desktop-environment", "dbus", "setxkbmap"},
		PacmanCmd:  []string{"pacman", "-Sy", "--noconfirm", "mate", "mate-extra", "papirus-icon-theme", "xorg-setxkbmap"},
		SessionCmd: []string{"mate-session"},
	},
	{
		Label:      "Openbox",
		Package:    "openbox",
		AptCmd:     aptInstallCmd("openbox obconf tint2 xterm papirus-icon-theme fonts-noto-core fonts-dejavu-core locales dbus-x11 x11-xkb-utils"),
		DnfCmd:     []string{"dnf", "install", "-y", "openbox", "tint2", "xterm", "papirus-icon-theme", "dbus-x11", "setxkbmap"},
		ApkCmd:     []string{"apk", "add", "--no-cache", "openbox", "xterm", "dbus", "setxkbmap"},
		PacmanCmd:  []string{"pacman", "-Sy", "--noconfirm", "openbox", "tint2", "xterm", "papirus-icon-theme", "xorg-setxkbmap"},
		SessionCmd: []string{"openbox-session"},
	},
}

func aptInstallCmd(packages string) []string {
	script := fmt.Sprintf(
		"export DEBIAN_FRONTEND=noninteractive DEBCONF_NONINTERACTIVE_SEEN=true TZ=Etc/UTC; "+
			"dpkg --configure -a >/dev/null 2>&1 || true; "+
			"apt-get -o DPkg::Lock::Timeout=60 update && "+
			"apt-get -o DPkg::Lock::Timeout=60 -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install -y --no-install-recommends %s && "+
			"if [ -f /etc/locale.gen ]; then sed -i 's/^# *pt_BR.UTF-8/pt_BR.UTF-8/' /etc/locale.gen && locale-gen pt_BR.UTF-8 >/dev/null 2>&1 || true; fi",
		packages,
	)
	return []string{"sh", "-c", script}
}

// FindDesktopPreset returns the matching DesktopPreset by label (case-insensitive).
func FindDesktopPreset(label string) (DesktopPreset, bool) {
	label = strings.TrimSpace(label)
	for _, p := range DesktopPresets {
		if strings.EqualFold(p.Label, label) && p.Package != "" {
			return p, true
		}
	}
	return DesktopPreset{}, false
}

// InstallDesktop detects the container's package manager and installs the requested desktop as root.
func (r *Runtime) InstallDesktop(ctx context.Context, containerName, desktopLabel string) error {
	return r.InstallDesktopWithProgress(ctx, containerName, desktopLabel, nil)
}

// InstallDesktopWithProgress installs a desktop environment while streaming live progress lines.
func (r *Runtime) InstallDesktopWithProgress(ctx context.Context, containerName, desktopLabel string, onProgress func(string)) error {
	name := strings.TrimSpace(containerName)
	if name == "" {
		return fmt.Errorf("install desktop: empty container name")
	}

	preset, ok := FindDesktopPreset(desktopLabel)
	if !ok {
		return fmt.Errorf("install desktop: unsupported desktop %q", desktopLabel)
	}

	if err := r.StartIfStopped(ctx, name); err != nil {
		return err
	}

	var installCmd []string
	switch {
	case r.hasCommandInContainer(ctx, name, "apt-get"):
		installCmd = preset.AptCmd
	case r.hasCommandInContainer(ctx, name, "dnf"):
		installCmd = preset.DnfCmd
	case r.hasCommandInContainer(ctx, name, "apk"):
		installCmd = preset.ApkCmd
	case r.hasCommandInContainer(ctx, name, "pacman"):
		installCmd = preset.PacmanCmd
	default:
		return fmt.Errorf("install desktop: no supported package manager (apt-get/dnf/apk/pacman) found in %q", name)
	}

	args := append([]string{"exec", "-u", "root", name}, installCmd...)
	if err := r.RunStream(ctx, onProgress, args...); err != nil {
		return fmt.Errorf("install %s in %q: %w", preset.Label, name, err)
	}
	return nil
}

// LaunchDesktop starts the container's desktop session inside an isolated nested Xephyr window
// so it never overlaps the host desktop panels, window manager, or apps.
func (r *Runtime) LaunchDesktop(ctx context.Context, containerName, desktopLabel string) error {
	name := strings.TrimSpace(containerName)
	if name == "" {
		return fmt.Errorf("launch desktop: empty container name")
	}

	preset, ok := FindDesktopPreset(desktopLabel)
	if !ok {
		return fmt.Errorf("launch desktop: unsupported desktop %q", desktopLabel)
	}

	xephyrPath, err := exec.LookPath("Xephyr")
	if err != nil {
		return fmt.Errorf("Xephyr não encontrado no host (instale com: sudo apt install xserver-xephyr) — sessão bloqueada para não sobrepor seu desktop")
	}

	if err := r.StartIfStopped(ctx, name); err != nil {
		return err
	}

	// Fail early with a clear message if the desktop session binary is not installed yet.
	sessionBin := preset.SessionCmd[0]
	if !r.hasCommandInContainer(ctx, name, sessionBin) {
		return fmt.Errorf("%s não está instalado em %q — marque \"Instalar interface\" ao iniciar", preset.Label, name)
	}

	// Verify /tmp/.X11-unix is available inside the container before opening Xephyr.
	if _, err := r.Run(ctx, "exec", name, "test", "-d", "/tmp/.X11-unix"); err != nil {
		return fmt.Errorf("integração gráfica (X11) não está ativa em %q — recrie o ambiente com \"Integração gráfica\" marcada", name)
	}

	displayNum := findFreeDisplay(2)
	display := ":" + strconv.Itoa(displayNum)
	sockPath := filepath.Join("/tmp/.X11-unix", "X"+strconv.Itoa(displayNum))

	xephyrCmd := exec.Command(
		xephyrPath,
		display,
		"-screen", "1280x720",
		"-ac",
		"-br",
		"-noreset",
		"-resizeable",
		"-title", fmt.Sprintf("SamContainer - %s (%s)", name, preset.Label),
	)
	if err := xephyrCmd.Start(); err != nil {
		return fmt.Errorf("start Xephyr on %s: %w", display, err)
	}

	if err := waitForSocket(sockPath, 3*time.Second); err != nil {
		_ = xephyrCmd.Process.Kill()
		return fmt.Errorf("Xephyr display %s did not become ready: %w", display, err)
	}

	// Verify the nested socket is visible inside the container.
	if _, err := r.Run(ctx, "exec", name, "test", "-S", sockPath); err != nil {
		_ = xephyrCmd.Process.Kill()
		return fmt.Errorf("socket %s não ficou visível dentro de %q — recrie o ambiente com \"Integração gráfica\" marcada", sockPath, name)
	}

	// Keep the desktop session isolated: use only the nested Xephyr DISPLAY,
	// drop WAYLAND_DISPLAY/XAUTHORITY/DBUS_SESSION_BUS_ADDRESS, use a private
	// XDG_RUNTIME_DIR, and apply ABNT2 (br) keyboard layout.
	lang := os.Getenv("LANG")
	if strings.TrimSpace(lang) == "" {
		lang = "pt_BR.UTF-8"
	}
	kbModel := os.Getenv("XKB_DEFAULT_MODEL")
	if strings.TrimSpace(kbModel) == "" {
		kbModel = "abnt2"
	}
	kbLayout := os.Getenv("XKB_DEFAULT_LAYOUT")
	if strings.TrimSpace(kbLayout) == "" {
		kbLayout = "br"
	}

	// Apply polished Windows-like configuration for LXQt on launch.
	if strings.EqualFold(preset.Label, "LXQt") {
		_ = r.configureLXQtWindowsLike(ctx, name)
	}

	args := []string{
		"exec", "-d",
		"-e", "DISPLAY=" + display,
		"-e", "NO_AT_BRIDGE=1",
		"-e", "LIBGL_ALWAYS_SOFTWARE=1",
		"-e", "QT_QPA_PLATFORM=xcb",
		"-e", "QT_X11_NO_MITSHM=1",
		"-e", "GDK_BACKEND=x11",
		"-e", "LANG=" + lang,
		"-e", "XKB_DEFAULT_MODEL=" + kbModel,
		"-e", "XKB_DEFAULT_LAYOUT=" + kbLayout,
	}
	for _, key := range []string{"PULSE_SERVER", "LC_ALL"} {
		if val := os.Getenv(key); val != "" {
			args = append(args, "-e", key+"="+val)
		}
	}
	args = append(args, name)

	slug := sanitizeSlug(name)
	logPath := "/tmp/samcontainer-desktop-" + slug + ".log"
	pidPath := "/tmp/samcontainer-desktop-" + slug + ".pid"
	session := strings.Join(preset.SessionCmd, " ")
	isolatedScript := fmt.Sprintf(
		"echo $$ >%s; "+
			"unset WAYLAND_DISPLAY XAUTHORITY DBUS_SESSION_BUS_ADDRESS SESSION_MANAGER; "+
			"export XDG_RUNTIME_DIR=\"/tmp/samcontainer-run-$(id -u)\"; "+
			"mkdir -p \"$XDG_RUNTIME_DIR\" && chmod 700 \"$XDG_RUNTIME_DIR\"; "+
			"if command -v setxkbmap >/dev/null 2>&1; then setxkbmap -model %s -layout %s >/dev/null 2>&1 || true; fi; "+
			"if command -v dbus-run-session >/dev/null 2>&1; then exec dbus-run-session -- %s >%s 2>&1; else exec %s >%s 2>&1; fi",
		pidPath, kbModel, kbLayout, session, logPath, session, logPath,
	)
	args = append(args, "sh", "-c", isolatedScript)

	if _, err := r.Run(ctx, args...); err != nil {
		_ = xephyrCmd.Process.Kill()
		return fmt.Errorf("launch %s in %q on %s: %w", preset.Label, name, display, err)
	}

	// Verify the exact launcher PID is still alive (no false positives from missing pgrep).
	time.Sleep(1500 * time.Millisecond)
	checkScript := fmt.Sprintf(
		"if [ -f %s ] && kill -0 \"$(cat %s)\" 2>/dev/null; then exit 0; fi; tail -n 12 %s 2>/dev/null || true",
		pidPath, pidPath, logPath,
	)
	if out, err := r.Run(ctx, "exec", name, "sh", "-c", checkScript); err == nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s encerrou ao iniciar (log: %s):\n%s", preset.Label, logPath, msg)
		}
	}
	return nil
}

// configureLXQtWindowsLike writes a clean Windows-like bottom taskbar and dark theme config
// for LXQt inside the container (~/.config/lxqt/).
func (r *Runtime) configureLXQtWindowsLike(ctx context.Context, containerName string) error {
	script := `set -e
CFG="$HOME/.config/lxqt"
mkdir -p "$CFG"

cat > "$CFG/lxqt.conf" <<'EOF'
[General]
__userfile__=true
theme=dark
icon_theme=Papirus-Dark
single_click_activate=false
tool_button_style=ToolButtonTextBesideIcon

[Qt]
font="Noto Sans,10,-1,5,50,0,0,0,0,0"
style=Fusion
doubleClickInterval=400
EOF

cat > "$CFG/session.conf" <<'EOF'
[General]
__userfile__=true
window_manager=openbox
EOF

cat > "$CFG/panel.conf" <<'EOF'
[General]
__userfile__=true
panels=panel1

[panel1]
alignment=0
animation-duration=0
background-color=@Variant(\0\0\0\x43\0\xff\xff\x18\x18\x1b\x1b\x20\x20\0\0)
background-image=
desktop=0
font-color=@Variant(\0\0\0\x43\0\xff\xff\xec\xec\xef\xef\xf4\xf4\0\0)
hidable=false
iconSize=24
lineCount=1
lockPanel=true
opacity=96
panelSize=42
plugins=mainmenu, quicklaunch, taskbar, tray, statusnotifier, clock
position=Bottom
reserve-space=true
show-delay=0
visible-margin=true
width=100
width-percent=true

[mainmenu]
type=mainmenu
text=Iniciar
showText=true
ownIcon=false

[quicklaunch]
type=quicklaunch
apps\size=0

[taskbar]
type=taskbar
buttonStyle=IconText
buttonWidth=180
closeOnMiddleClick=true
groupingEnabled=true
showOnlyCurrentScreenTasks=false

[tray]
type=tray

[statusnotifier]
type=statusnotifier

[clock]
type=worldclock
formatType=short-timeonly
showDate=true
dateFormatType=iso
EOF
`
	_, err := r.Run(ctx, "exec", containerName, "sh", "-c", script)
	return err
}

func findFreeDisplay(start int) int {
	for n := start; n < start+50; n++ {
		sock := filepath.Join("/tmp/.X11-unix", "X"+strconv.Itoa(n))
		lock := filepath.Join("/tmp", fmt.Sprintf(".X%d-lock", n))
		if _, err := os.Stat(sock); os.IsNotExist(err) {
			if _, lockErr := os.Stat(lock); os.IsNotExist(lockErr) {
				return n
			}
		}
	}
	return start
}

func waitForSocket(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for %s", path)
}

func (r *Runtime) hasCommandInContainer(ctx context.Context, containerName, bin string) bool {
	_, err := r.Run(ctx, "exec", containerName, "sh", "-c", "command -v "+bin+" >/dev/null 2>&1")
	return err == nil
}

// ExportApp creates an XDG .desktop entry in ~/.local/share/applications/ so a container app
// can be launched directly from the host desktop menu.
func ExportApp(spec ExportAppSpec) (string, error) {
	container := strings.TrimSpace(spec.Container)
	appName := strings.TrimSpace(spec.AppName)
	command := strings.TrimSpace(spec.Command)
	if container == "" || appName == "" || command == "" {
		return "", fmt.Errorf("export app: container, app name, and command are required")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("export app: resolve home dir: %w", err)
	}

	appsDir := filepath.Join(home, ".local", "share", "applications")
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		return "", fmt.Errorf("export app: create applications dir: %w", err)
	}

	bin := "samcontainer"
	if found, lookErr := exec.LookPath("samcontainer"); lookErr == nil {
		bin = found
	} else if exe, exeErr := os.Executable(); exeErr == nil {
		if strings.HasSuffix(exe, "samcontainer-gui") {
			sibling := filepath.Join(filepath.Dir(exe), "samcontainer")
			if _, statErr := os.Stat(sibling); statErr == nil {
				bin = sibling
			}
		} else {
			bin = exe
		}
	}

	category := strings.TrimSpace(spec.Category)
	if category == "" {
		category = "Utility"
	}
	icon := strings.TrimSpace(spec.Icon)
	if icon == "" {
		icon = "utilities-terminal"
	}

	slug := sanitizeSlug(container) + "-" + sanitizeSlug(appName)
	desktopPath := filepath.Join(appsDir, "samcontainer-"+slug+".desktop")

	execLine := fmt.Sprintf("%s enter %s %s", quoteDesktopArg(bin), quoteDesktopArg(container), command)
	content := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		fmt.Sprintf("Name=%s (%s)", appName, container),
		fmt.Sprintf("Comment=Aplicativo em %s via SamContainer", container),
		fmt.Sprintf("Exec=%s", execLine),
		fmt.Sprintf("Icon=%s", icon),
		fmt.Sprintf("Categories=%s;", category),
		"Terminal=false",
		"StartupNotify=true",
		"",
	}, "\n")

	if err := os.WriteFile(desktopPath, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("export app: write desktop file: %w", err)
	}

	return desktopPath, nil
}

func sanitizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_', r == ' ':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "app"
	}
	return out
}

func quoteDesktopArg(s string) string {
	if !strings.ContainsAny(s, " \t\"\\") {
		return s
	}
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}
