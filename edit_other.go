//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func editorWindowsOptions(t *Tray) application.WindowsOptions {
	return application.WindowsOptions{DisableQuitOnLastWindowClosed: true}
}
