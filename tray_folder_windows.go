package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	folderUser32       = windows.NewLazySystemDLL("user32.dll")
	getSubMenu         = folderUser32.NewProc("GetSubMenu")
	setMenuDefaultItem = folderUser32.NewProc("SetMenuDefaultItem")
)

type trayFolderClick struct{ showing, styled bool }

func (t *Tray) windowsOptions() application.WindowsOptions {
	return application.WindowsOptions{
		DisableQuitOnLastWindowClosed: true,
		WndProcInterceptor:            t.folderClick.setDefaults,
	}
}

func (t *Tray) showTrayMenu() {
	application.InvokeSync(func() {
		if t.folderClick.showing {
			return
		}
		t.folderClick.showing = true
		defer func() { t.folderClick = trayFolderClick{} }()
		t.icon.ShowMenu()
	})
}

func (f *trayFolderClick) setDefaults(_ uintptr, message uint32, menu, info uintptr) (uintptr, bool) {
	if f.showing && !f.styled && message == w32.WM_INITMENUPOPUP && info>>16 == 0 {
		f.styled = true
		setFolderDefaults(w32.HMENU(menu))
	}
	return 0, false
}

func setFolderDefaults(menu w32.HMENU) {
	for i := 0; i < w32.GetMenuItemCount(menu); i++ {
		if child, _, _ := getSubMenu.Call(uintptr(menu), uintptr(i)); child != 0 {
			// The first row is the editor action. Win32 dispatches it on a folder double-click.
			setMenuDefaultItem.Call(child, 0, 1)
			setFolderDefaults(w32.HMENU(child))
		}
	}
}
