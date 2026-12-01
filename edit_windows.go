package main

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

const editMessage = 0x8000 + 73

var (
	menuUser32   = windows.NewLazySystemDLL("user32.dll")
	getSubmenu   = menuUser32.NewProc("GetSubMenu")
	trackContext = menuUser32.NewProc("TrackPopupMenuEx")
	endMenu      = menuUser32.NewProc("EndMenu")
)

func editorWindowsOptions(t *Tray) application.WindowsOptions {
	return application.WindowsOptions{DisableQuitOnLastWindowClosed: true, WndProcInterceptor: t.editMessage}
}

func nativeMenuPath(root, wanted uintptr) ([]int, bool) {
	if root == wanted {
		return []int{}, true
	}
	for i := 0; i < w32.GetMenuItemCount(w32.HMENU(root)); i++ {
		child, _, _ := getSubmenu.Call(root, uintptr(i))
		if child == 0 {
			continue
		}
		if path, found := nativeMenuPath(child, wanted); found {
			return append([]int{i}, path...), true
		}
	}
	return nil, false
}

func (t *Tray) editMessage(hwnd uintptr, message uint32, wParam, lParam uintptr) (uintptr, bool) {
	if result, handled := t.dragMessage(hwnd, message, wParam, lParam); handled {
		return result, true
	}
	switch message {
	case 0x117: // WM_INITMENUPOPUP: remember the YAML snapshot for this menu tree.
		if !t.editor.context && t.editor.root == 0 {
			t.editor.root = wParam
			t.editor.data = append([]byte(nil), t.data...)
		}
	case 0x122: // WM_MENURBUTTONUP identifies the actual row, including submenus.
		if t.editor.context || t.editor.root == 0 {
			break
		}
		path, found := nativeMenuPath(t.editor.root, lParam)
		if !found {
			break
		}
		path = append(path, int(wParam))
		config, err := ParseConfig(t.editor.data)
		if err != nil {
			break
		}
		entry, err := entryAt(config, path)
		if err != nil || entry.Separator {
			break
		}
		t.editor.context = true
		action := itemContextMenu(hwnd)
		t.editor.context = false
		if action != "" {
			t.editor.pending = &editRequest{Path: path, Action: action, Data: t.editor.data}
			endMenu.Call()
		}
		return 0, true
	case 0x212: // WM_EXITMENULOOP: wait until the launch menu is closed before editing.
		if !t.editor.context {
			t.editor.root = 0
			if t.editor.pending != nil {
				w32.PostMessage(w32.HWND(hwnd), editMessage, 0, 0)
			}
		}
	case editMessage:
		request := t.editor.pending
		t.editor.pending = nil
		if request != nil {
			t.editEntry(*request)
		}
		return 0, true
	}
	return 0, false
}

func itemContextMenu(hwnd uintptr) string {
	menu := w32.CreatePopupMenu()
	defer w32.DestroyMenu(w32.HMENU(menu))
	labels := []string{"Propriétés…", "Nouveau dossier…", "Nouvel élément…", "Supprimer…"}
	for i, label := range labels {
		w32.AppendMenu(w32.HMENU(menu), 0, uintptr(i+1), w32.MustStringToUTF16Ptr(label))
	}
	x, y, ok := w32.GetCursorPos()
	if !ok {
		return ""
	}
	// RECURSE permits a context menu while the parent launch menu is tracking.
	choice, _, _ := trackContext.Call(uintptr(menu), 0x100|0x80|0x2|0x1, uintptr(x), uintptr(y), hwnd, 0)
	if choice < 1 || choice > 4 {
		return ""
	}
	return []string{"properties", "folder", "item", "delete"}[choice-1]
}

func argumentText(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return strings.TrimPrefix(windows.ComposeCommandLine(append([]string{"ttytray"}, args...)), "ttytray ")
}

func (t *Tray) editEntry(request editRequest) {
	config, err := ParseConfig(request.Data)
	if err != nil {
		t.showError(err)
		return
	}
	entry, err := entryAt(config, request.Path)
	if err != nil {
		t.showError(err)
		return
	}
	if request.Action == "delete" {
		message := fmt.Sprintf("Supprimer « %s » du menu ?", entry.Label)
		if entry.Items != nil {
			message += "\nLe dossier et toutes ses entrées seront supprimés du menu."
		}
		answer, err := windows.MessageBox(0, w32.MustStringToUTF16Ptr(message), w32.MustStringToUTF16Ptr("Supprimer"), windows.MB_YESNO|windows.MB_ICONQUESTION|windows.MB_DEFBUTTON2)
		if err != nil {
			t.showError(err)
			return
		}
		if answer == 6 { // IDYES
			if err := saveEdit(t.path, request, editValues{}); err != nil {
				t.showError(err)
			} else {
				t.reload()
			}
		}
		return
	}
	title := map[string]string{"properties": "Propriétés", "folder": "Nouveau dossier", "item": "Nouvel élément"}[request.Action]
	label := ""
	if request.Action == "properties" {
		label = entry.Label
	}
	fields := []dialogField{{Key: "label", Label: "Nom", Value: label}}
	hasTarget := request.Action == "item" || (request.Action == "properties" && entry.Items == nil)
	if hasTarget {
		kind, target, args, dir := "Commande", "", "", ""
		if request.Action == "properties" {
			if entry.Run != nil {
				target, args, dir = entry.Run[0], argumentText(entry.Run[1:]), entry.Dir
			} else {
				kind, target = "Fichier / URL", entry.Open
			}
		}
		fields = append(fields,
			dialogField{Key: "type", Label: "Type", Value: kind, Choices: []string{"Commande", "Fichier / URL"}},
			dialogField{Key: "target", Label: "Cible (programme, chemin ou URL)", Value: target},
			dialogField{Key: "args", Label: "Arguments", Value: args},
			dialogField{Key: "dir", Label: "Dossier de travail (facultatif)", Value: dir},
		)
	}
	changed, err := showNativeForm(title, fields, func(values map[string]string) error {
		edit := editValues{Label: values["label"]}
		if hasTarget {
			if values["type"] == "Commande" {
				args, err := windows.DecomposeCommandLine("ttytray " + values["args"])
				if err != nil {
					return err
				}
				edit.Run = append([]string{values["target"]}, args[1:]...)
				edit.Dir = values["dir"]
			} else {
				edit.Open = values["target"]
			}
		}
		return saveEdit(t.path, request, edit)
	})
	if err != nil {
		t.showError(err)
	}
	if changed {
		t.reload()
	}
}
