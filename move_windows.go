package main

import (
	"bytes"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

const (
	moveMessage       = editMessage + 1
	styledMenuMessage = editMessage + 2
	dragTimer         = 0x545459
)

var (
	getMenuInfo   = menuUser32.NewProc("GetMenuInfo")
	activeProbe   *dropProbe
	probeCallback = syscall.NewCallback(probeMenu)
)

func enableMenuDrag(menu uintptr) bool {
	info := w32.MENUINFO{FMask: 0x10}
	info.CbSize = uint32(unsafe.Sizeof(info))
	if ok, _, _ := getMenuInfo.Call(menu, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return true
	}
	alreadyStyled := info.DwStyle&0x20000000 != 0
	info.DwStyle |= 0x20000000 // MNS_DRAGDROP supplies WM_MENUDRAG.
	w32.SetMenuInfo(w32.HMENU(menu), &info)
	for i := 0; i < w32.GetMenuItemCount(w32.HMENU(menu)); i++ {
		child, _, _ := getSubmenu.Call(menu, uintptr(i))
		if child != 0 {
			enableMenuDrag(child)
		}
	}
	return alreadyStyled
}

func (t *Tray) dragMessage(hwnd uintptr, message uint32, wParam, lParam uintptr) (uintptr, bool) {
	switch message {
	case 0x117: // WM_INITMENUPOPUP
		if !t.editor.context {
			if ready := enableMenuDrag(wParam); !ready && t.editor.root == 0 {
				// Windows snapshots drag styles before this notification. Wails
				// exposes the handle here, so re-track this same menu once styled.
				t.editor.reopen = &styledMenu{handle: wParam, data: t.data}
				endMenu.Call()
			}
		}
	case 0x123: // WM_MENUDRAG
		if t.editor.drag != nil {
			return 0, true
		}
		if t.editor.context || t.editor.root == 0 {
			return 1, true
		}
		path, found := nativeMenuPath(t.editor.root, lParam)
		if !found {
			return 1, true
		}
		path = append(path, int(wParam))
		config, err := ParseConfig(t.editor.data)
		if err != nil {
			return 1, true
		}
		entry, err := entryAt(config, path)
		if err != nil || entry.Separator {
			return 1, true
		}
		t.editor.drag = &menuDrag{from: path, config: config}
		if w32.SetTimer(w32.HWND(hwnd), dragTimer, 40, 0) == 0 {
			t.editor.drag = nil
			return 1, true
		}
		// MND_CONTINUE keeps native hover/submenus active and suppresses launch
		// on button release. A timer completes this internal move, without OLE.
		return 0, true
	case 0x113: // WM_TIMER
		if wParam == dragTimer && t.editor.drag != nil {
			t.pollDrag(hwnd)
			return 0, true
		}
	case 0x111: // WM_COMMAND: dropping must never execute the source or target.
		if t.editor.drag != nil || t.editor.move != nil {
			return 0, true
		}
	case 0x122: // A right click during a drag cancels it.
		if t.editor.drag != nil {
			endMenu.Call()
			return 0, true
		}
	case 0x212: // WM_EXITMENULOOP also covers Escape and outside-menu cancellation.
		if !t.editor.context && t.editor.reopen != nil {
			w32.PostMessage(w32.HWND(hwnd), styledMenuMessage, 0, 0)
		}
		if !t.editor.context && t.editor.drag != nil {
			w32.KillTimer(w32.HWND(hwnd), dragTimer)
			clearDropMark(t.editor.drag.mark)
			t.editor.drag = nil
			if t.editor.move != nil {
				w32.PostMessage(w32.HWND(hwnd), moveMessage, 0, 0)
			}
		}
	case moveMessage:
		request := t.editor.move
		t.editor.move = nil
		if request != nil {
			if err := saveMove(t.path, *request); err != nil {
				t.showError(err)
			} else {
				t.reload()
			}
		}
		return 0, true
	case styledMenuMessage:
		menu := t.editor.reopen
		t.editor.reopen = nil
		if menu != nil {
			info := w32.MENUINFO{FMask: 0x10}
			info.CbSize = uint32(unsafe.Sizeof(info))
			valid, _, _ := getMenuInfo.Call(menu.handle, uintptr(unsafe.Pointer(&info)))
			if valid == 0 || !bytes.Equal(menu.data, t.data) {
				t.icon.ShowMenu()
				return 0, true
			}
			if x, y, ok := w32.GetCursorPos(); ok {
				trackContext.Call(menu.handle, 0, uintptr(x), uintptr(y), hwnd, 0)
				w32.PostMessage(w32.HWND(hwnd), w32.WM_NULL, 0, 0)
			}
		}
		return 0, true
	}
	return 0, false
}

func (t *Tray) pollDrag(hwnd uintptr) {
	if w32.GetAsyncKeyState(0x1B)&0x8000 != 0 {
		endMenu.Call()
		return
	}
	x, y, ok := w32.GetCursorPos()
	var probe dropProbe
	if ok {
		probe = dropProbe{tray: t, x: int32(x), y: int32(y)}
		activeProbe = &probe
		w32.EnumWindows(probeCallback, 0)
		activeProbe = nil
	}
	if t.editor.drag.mark != probe.mark {
		clearDropMark(t.editor.drag.mark)
	}
	t.editor.drag.mark = probe.mark
	drawDropMark(probe.mark)
	if w32.GetAsyncKeyState(0x01)&0x8000 == 0 {
		t.editor.move = probe.request
		endMenu.Call()
	}
}

type dropProbe struct {
	tray    *Tray
	x, y    int32
	request *moveRequest
	mark    dropMark
}

func probeMenu(hwnd, lParam uintptr) uintptr {
	probe := activeProbe
	if probe == nil {
		return 0
	}
	window := w32.HWND(hwnd)
	_, pid := w32.GetWindowThreadProcessId(window)
	if pid != int(windows.GetCurrentProcessId()) || !w32.IsWindowVisible(window) || w32.GetClassName(window) != "#32768" {
		return 1
	}
	box := w32.GetWindowRect(window)
	if probe.x < box.Left || probe.x >= box.Right || probe.y < box.Top || probe.y >= box.Bottom {
		return 1
	}
	menu := w32.SendMessage(window, 0x1E1, 0, 0) // MN_GETHMENU
	parent, found := nativeMenuPath(probe.tray.editor.root, menu)
	if !found {
		return 0
	}
	entries, err := childEntries(probe.tray.editor.drag.config, parent)
	if err != nil {
		return 0
	}
	for i := 0; i < w32.GetMenuItemCount(w32.HMENU(menu)); i++ {
		var rect w32.RECT
		if !w32.GetMenuItemRect(0, w32.HMENU(menu), uint32(i), &rect) || probe.y < rect.Top || probe.y >= rect.Bottom {
			continue
		}
		if i > len(entries) {
			return 0
		} // Application controls are not drop targets.
		request := &moveRequest{From: probe.tray.editor.drag.from, Parent: parent, Index: i, Data: probe.tray.editor.data}
		mark := dropMark{window: hwnd, x: rect.Left + 4, y: rect.Top, width: rect.Right - rect.Left - 8, height: 2}
		if i < len(entries) {
			height := rect.Bottom - rect.Top
			if entries[i].Items != nil && probe.y >= rect.Top+height/4 && probe.y < rect.Bottom-height/4 {
				request.Parent = append(append([]int(nil), parent...), i)
				request.Index = len(entries[i].Items)
				mark.y, mark.height = rect.Top+2, height-4
			} else if probe.y >= rect.Top+height/2 {
				request.Index++
				mark.y = rect.Bottom - 2
			}
		}
		if validateMove(probe.tray.editor.drag.config, *request) == nil {
			probe.request, probe.mark = request, mark
		}
		return 0
	}
	return 0
}

func clearDropMark(mark dropMark) {
	if mark.window == 0 {
		return
	}
	w32.InvalidateRect(w32.HWND(mark.window), nil, true)
	w32.UpdateWindow(w32.HWND(mark.window))
}

func drawDropMark(mark dropMark) {
	if mark.window == 0 {
		return
	}
	window := w32.HWND(mark.window)
	box := w32.GetWindowRect(window)
	x, y := mark.x-box.Left, mark.y-box.Top
	dc := w32.GetDC(window)
	if dc == 0 {
		return
	}
	defer w32.ReleaseDC(window, dc)
	brush := w32.CreateSolidBrush(w32.COLORREF(0xD77800))
	defer w32.DeleteObject(w32.HGDIOBJ(brush))
	top := w32.RECT{Left: x, Top: y, Right: x + mark.width, Bottom: y + 2}
	w32.FillRect(dc, &top, brush)
	if mark.height > 2 {
		bottom := w32.RECT{Left: x, Top: y + mark.height - 2, Right: x + mark.width, Bottom: y + mark.height}
		left := w32.RECT{Left: x, Top: y, Right: x + 2, Bottom: y + mark.height}
		right := w32.RECT{Left: x + mark.width - 2, Top: y, Right: x + mark.width, Bottom: y + mark.height}
		for _, rect := range []w32.RECT{bottom, left, right} {
			w32.FillRect(dc, &rect, brush)
		}
	}
}
