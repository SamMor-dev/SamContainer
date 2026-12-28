// Copyright (c) 2026 Sam Moreno
// SPDX-License-Identifier: MIT

package assets

import _ "embed"

// LogoSVG is the official minimalist SVG icon for SamContainer.
//
//go:embed samcontainer.svg
var LogoSVG []byte

// WallpaperSVG is the default SVG desktop wallpaper for isolated LXQt sessions.
//
//go:embed wallpaper.svg
var WallpaperSVG []byte
