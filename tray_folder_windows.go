package main

import (
	"slices"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	folderUser32   = windows.NewLazySystemDLL("user32.dll")
	setMenuFilter  = folderUser32.NewProc("SetWindowsHookExW")
	removeMenuHook = folderUser32.NewProc("UnhookWindowsHookEx")
	nextMenuHook   = folderUser32.NewProc("CallNextHookEx")
	getSubMenu     = folderUser32.NewProc("GetSubMenu")
	endTrayMenu    = folderUser32.NewProc("EndMenu")
)

const menuFilterCode = 2 // MSGF_MENU

type trayFolderClick struct {
	callback uintptr
	showing  bool
	owner    uintptr
	popups   []w32.HMENU
	armed    w32.HMENU
	chosen   []int
}

func (t *Tray) windowsOptions() application.WindowsOptions {
	return application.WindowsOptions{
		DisableQuitOnLastWindowClosed: true,
		WndProcInterceptor:            t.folderClick.trackPopup,
	}
}

func (t *Tray) showTrayMenu() {
	application.InvokeSync(func() {
		f := &t.folderClick
		if f.showing {
			return
		}
		source := t.menuSource
		path := f.show(t.icon.ShowMenu)
		if len(path) > 0 {
			t.revealFolder(source, path)
		}
	})
}

func (f *trayFolderClick) show(showNative func()) []int {
	if f.callback == 0 {
		f.callback = syscall.NewCallback(f.filter)
	}
	f.showing = true
	defer func() {
		*f = trayFolderClick{callback: f.callback}
	}()

	// Listen only on the UI thread and only while the tray menu is tracking.
	kind := w32.WH_MSGFILTER
	hook, _, _ := setMenuFilter.Call(uintptr(kind), f.callback, 0, uintptr(windows.GetCurrentThreadId()))
	if hook != 0 {
		defer removeMenuHook.Call(hook)
	}
	showNative()
	return f.chosen
}

func (f *trayFolderClick) trackPopup(hwnd uintptr, message uint32, wParam, lParam uintptr) (uintptr, bool) {
	if !f.showing {
		return 0, false
	}
	menu := w32.HMENU(wParam)
	switch message {
	case w32.WM_INITMENUPOPUP:
		if lParam>>16 != 0 || (f.owner != 0 && f.owner != hwnd) {
			break
		}
		f.owner = hwnd
		if !slices.Contains(f.popups, menu) {
			f.popups = append(f.popups, menu)
		}
	case w32.WM_UNINITMENUPOPUP:
		if f.owner == hwnd {
			f.popups = slices.DeleteFunc(f.popups, func(open w32.HMENU) bool { return open == menu })
		}
	}
	return 0, false
}

func (f *trayFolderClick) filter(code int, wParam uintptr, msg *w32.MSG) uintptr {
	if int32(code) == menuFilterCode {
		switch msg.Message {
		case w32.WM_LBUTTONDBLCLK:
			if f.armed = f.folderAt(msg.Pt); f.armed != 0 {
				// Windows detects the double-click; consume the matching release too.
				return 1
			}
		case w32.WM_LBUTTONUP:
			if folder := f.armed; folder != 0 {
				f.armed = 0
				if f.folderAt(msg.Pt) == folder {
					if path, found := nativeFolderPath(f.popups[0], folder); found {
						if ended, _, _ := endTrayMenu.Call(); ended != 0 {
							f.chosen = path
						}
					}
				}
				return 1
			}
		}
	}
	result, _, _ := nextMenuHook.Call(0, uintptr(code), wParam, uintptr(unsafe.Pointer(msg)))
	return result
}

func (f *trayFolderClick) folderAt(point w32.POINT) w32.HMENU {
	for i := len(f.popups) - 1; i >= 0; i-- {
		menu := f.popups[i]
		for row := 0; row < w32.GetMenuItemCount(menu); row++ {
			var bounds w32.RECT
			if w32.GetMenuItemRect(0, menu, uint32(row), &bounds) &&
				point.X >= bounds.Left && point.X < bounds.Right && point.Y >= bounds.Top && point.Y < bounds.Bottom {
				child, _, _ := getSubMenu.Call(uintptr(menu), uintptr(row))
				return w32.HMENU(child)
			}
		}
	}
	return 0
}

func nativeFolderPath(root, target w32.HMENU) ([]int, bool) {
	if root == target {
		return nil, true
	}
	for i := 0; i < w32.GetMenuItemCount(root); i++ {
		child, _, _ := getSubMenu.Call(uintptr(root), uintptr(i))
		if child != 0 {
			if path, found := nativeFolderPath(w32.HMENU(child), target); found {
				return append([]int{i}, path...), true
			}
		}
	}
	return nil, false
}
