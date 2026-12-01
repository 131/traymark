package main

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/icon.png
var icon []byte

type Tray struct {
	app    *application.App
	icon   *application.SystemTray
	path   string
	ready  bool
	images map[string][]byte
	data   []byte
	editor menuEditor
}

func runTray(path string) error {
	t := &Tray{path: path}
	t.app = application.New(application.Options{
		Name: "ttytray",
		Icon: icon,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: fmt.Sprintf("131.ttys-bookmarks-%x", sha256.Sum256([]byte(path))),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				application.InvokeAsync(t.reload)
			},
		},
		Windows: editorWindowsOptions(t),
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
		Mac:     application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	t.icon = t.app.SystemTray.New().SetIcon(icon)
	t.icon.SetTooltip("ttytray")
	t.icon.OnClick(t.icon.ShowMenu)
	t.reload()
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
	t.entries(menu, config.Menu)
	menu.AddSeparator()
	t.controls(menu)
	t.icon.SetMenu(menu)
	t.data = data
	t.ready = true
}

func (t *Tray) entries(menu *application.Menu, entries []Entry) {
	for _, entry := range entries {
		switch {
		case entry.Separator:
			menu.AddSeparator()
		case entry.Items != nil:
			submenu := t.app.Menu.New()
			item := application.NewSubmenu(menuLabel(entry.Label), submenu)
			item.SetBitmap(t.entryIcon(entry))
			menu.Append(application.NewMenuFromItems(item))
			t.entries(submenu, entry.Items)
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
		if err := openTarget(t.path); err != nil {
			t.showError(err)
		}
	})
	menu.Add("Recharger").SetBitmap(catalogueIcon("reload")).OnClick(func(*application.Context) { t.reload() })
	menu.AddSeparator()
	menu.Add("Quitter").SetBitmap(catalogueIcon("quit")).OnClick(func(*application.Context) { t.app.Quit() })
}

func (t *Tray) showError(err error) {
	// Startup errors are displayed once the native event loop is running.
	application.InvokeAsync(func() {
		t.app.Dialog.Error().SetTitle("ttytray").SetMessage(err.Error()).Show()
	})
}

func menuLabel(label string) string { return strings.ReplaceAll(label, "&", "&&") }
