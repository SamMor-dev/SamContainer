// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package assets

import _ "embed"

// LogoSVG is the official minimalist SVG icon for SamContainer.
//
//go:embed samcontainer.svg
var LogoSVG []byte

// WallpaperSVG is the source SVG desktop wallpaper for SamContainer.
//
//go:embed wallpaper.svg
var WallpaperSVG []byte

// WallpaperPNG is the pre-rendered 1920x1080 PNG wallpaper for isolated LXQt sessions
// so it renders reliably even without Qt SVG plugins installed.
//
//go:embed wallpaper.png
var WallpaperPNG []byte
