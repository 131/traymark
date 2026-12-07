package main

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed assets/icon.png
var icon []byte

type Tray struct {
	app         *application.App
	icon        *application.SystemTray
	path        string
	ready       bool
	editor      *BookmarkEditor
	folderClick trayFolderClick
	images      map[string][]byte
	window      *application.WebviewWindow
}

func runTray(path string, showEditor bool) error {
	t := &Tray{path: path}
	t.editor = &BookmarkEditor{path: path, onSave: func() { application.InvokeAsync(t.reload) }}
	assets := http.NewServeMux()
	assets.Handle("/", application.BundledAssetFileServer(editorAssets))
	assets.HandleFunc("GET /ttytray-icon.png", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(icon)
	})
	t.app = application.New(application.Options{
		Name: "ttytray",
		Icon: icon,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: fmt.Sprintf("131.ttys-bookmarks-%x", sha256.Sum256([]byte(path))),
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				application.InvokeAsync(func() {
					t.reload()
					if slices.Contains(data.Args, "-editor") || slices.Contains(data.Args, "--editor") {
						t.showEditor()
					}
				})
			},
		},
		Assets:   application.AssetOptions{Handler: assets},
		Services: []application.Service{application.NewService(t.editor)},
		Windows:  t.windowsOptions(),
		Linux:    application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
		Mac:      application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	t.icon = t.app.SystemTray.New().SetIcon(icon)
	t.icon.SetTooltip("ttytray")
	t.icon.OnClick(t.showTrayMenu).OnRightClick(t.showTrayMenu)
	t.reload()
	if showEditor {
		t.showEditor()
	}
	return t.app.Run()
}

// Replace the menu only after the entire file has passed validation.
func (t *Tray) reload() {
	data, err := os.ReadFile(t.path)
	var config *Config
	if err == nil {
		config, err = ParseConfig(data)
	}
	if err != nil {
		if !t.ready {
			menu := t.app.Menu.New()
			menu.Add("Configuration invalide").SetEnabled(false)
			t.controls(menu)
			t.icon.SetMenu(menu)
		}
		t.showError(fmt.Errorf("%s\n\n%w", t.path, err))
		return
	}
	menu := t.app.Menu.New()
	t.images = make(map[string][]byte)
	t.entries(menu, config.Menu, data, nil)
	menu.AddSeparator()
	t.controls(menu)
	t.icon.SetMenu(menu)
	t.ready = true
}

func (t *Tray) entries(menu *application.Menu, entries []Entry, source []byte, parent []int) {
	for i, entry := range entries {
		switch {
		case entry.Separator:
			menu.AddSeparator()
		case entry.Items != nil:
			submenu := t.app.Menu.New()
			path := append(slices.Clone(parent), i)
			if runtime.GOOS == "windows" {
				submenu.Add("Ouvrir dans l’éditeur…").SetBitmap(catalogueIcon("settings")).OnClick(func(*application.Context) {
					application.InvokeAsync(func() { t.revealFolder(source, path) })
				})
				if len(entry.Items) > 0 {
					submenu.AddSeparator()
				}
			}
			item := application.NewSubmenu(menuLabel(entry.Label), submenu)
			item.SetBitmap(t.entryIcon(entry))
			menu.Append(application.NewMenuFromItems(item))
			t.entries(submenu, entry.Items, source, path)
		default:
			menu.Add(menuLabel(entry.Label)).SetBitmap(t.entryIcon(entry)).OnClick(func(*application.Context) {
				if err := launch(entry, filepath.Dir(t.path)); err != nil {
					t.showError(fmt.Errorf("%s: %w", entry.Label, err))
				}
			})
		}
	}
}

func (t *Tray) controls(menu *application.Menu) {
	menu.Add("Modifier la configuration…").SetBitmap(catalogueIcon("settings")).OnClick(func(*application.Context) {
		t.showEditor()
	})
	menu.Add("Recharger").SetBitmap(catalogueIcon("reload")).OnClick(func(*application.Context) { t.reload() })
	menu.AddSeparator()
	menu.Add("Quitter").SetBitmap(catalogueIcon("quit")).OnClick(func(*application.Context) { t.app.Quit() })
}

func (t *Tray) revealFolder(source []byte, path []int) {
	focus := focusForFolder(source, path)
	if focus == nil {
		return
	}
	t.editor.queueFolderFocus(focus)
	t.showEditor()
	t.window.EmitEvent(revealFolderEvent)
}

func (t *Tray) showEditor() {
	if t.window == nil {
		t.window = t.app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name: "bookmarks", Title: "ttytray — Raccourcis", URL: "/",
			Width: 900, Height: 650, MinWidth: 640, MinHeight: 460, Frameless: true,
		})
		t.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
			// Hiding keeps the unsaved draft available when reopened from the tray.
			event.Cancel()
			t.window.Hide()
		})
	}
	if t.window.IsMinimised() {
		t.window.UnMinimise()
	}
	t.window.Show()
	t.window.Focus()
}

func (t *Tray) showError(err error) {
	// Startup errors are displayed once the native event loop is running.
	application.InvokeAsync(func() {
		t.app.Dialog.Error().SetTitle("ttytray").SetMessage(err.Error()).Show()
	})
}

func menuLabel(label string) string { return strings.ReplaceAll(label, "&", "&&") }
