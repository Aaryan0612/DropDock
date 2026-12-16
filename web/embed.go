package web

import "embed"

// Dist holds the compiled static React + TypeScript + Vite frontend assets.
//
//go:embed all:dist
var Dist embed.FS
