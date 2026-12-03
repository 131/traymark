package main

import (
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	setMenuFilter    = menuUser32.NewProc("SetWindowsHookExW")
	removeMenuFilter = menuUser32.NewProc("UnhookWindowsHookEx")
	nextMenuFilter   = menuUser32.NewProc("CallNextHookEx")
)

func (t *Tray) startMenuFilter() {
	if t.editor.filterCallback == 0 {
		t.editor.filterCallback = syscall.NewCallback(t.filterMenuMessage)
	}
	kind := w32.WH_MSGFILTER // Only this UI thread, while the launch menu is open.
	t.editor.filter, _, _ = setMenuFilter.Call(uintptr(kind), t.editor.filterCallback, 0, uintptr(windows.GetCurrentThreadId()))
}

func (t *Tray) stopMenuFilter() {
	if t.editor.filter != 0 {
		removeMenuFilter.Call(t.editor.filter)
		t.editor.filter = 0
	}
}

func (t *Tray) filterMenuMessage(code int, wParam uintptr, message *w32.MSG) uintptr {
	if int32(code) == 2 && !t.editor.context && t.editor.drag == nil { // MSGF_MENU
		if message.Message == w32.WM_RBUTTONUP {
			// An open submenu can swallow WM_MENURBUTTONUP for its folder.
			// Complete only that notification; let Windows keep tracking the tree.
			for menu := range t.editor.openMenus {
				for i := 0; i < w32.GetMenuItemCount(w32.HMENU(menu)); i++ {
					child, _, _ := getSubmenu.Call(menu, uintptr(i))
					if child == 0 || !t.editor.openMenus[child] {
						continue
					}
					var rect w32.RECT
					if w32.GetMenuItemRect(0, w32.HMENU(menu), uint32(i), &rect) &&
						message.Pt.X >= rect.Left && message.Pt.X < rect.Right &&
						message.Pt.Y >= rect.Top && message.Pt.Y < rect.Bottom {
						if _, handled := t.editMessage(t.editor.owner, w32.WM_MENURBUTTONUP, uintptr(i), menu); handled {
							return 1
						}
					}
				}
			}
		}
	}
	result, _, _ := nextMenuFilter.Call(0, uintptr(code), wParam, uintptr(unsafe.Pointer(message)))
	return result
}
