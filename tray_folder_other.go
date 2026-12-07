//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

type trayFolderClick struct{}

func (t *Tray) windowsOptions() application.WindowsOptions { return application.WindowsOptions{} }

func (t *Tray) showTrayMenu() { t.icon.ShowMenu() }
