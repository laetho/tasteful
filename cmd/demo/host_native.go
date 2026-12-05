//go:build !js

package main

import (
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/desktop"
)

// runHost drives the showcase on the desktop through the ui/desktop host.
func runHost(gogpuApp *gogpu.App, uiApp *app.App) error {
	return desktop.Run(gogpuApp, uiApp)
}
