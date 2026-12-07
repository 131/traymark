# Traymark — A Windows system tray launcher

Keep your commands, folders, and links one click away in the Windows notification
area. Organize them in a visual editor or edit the portable YAML file directly.

![Traymark shortcut editor with a sample configuration](docs/screenshots/editor.png)

## Quick start

1. Download `traymark-windows-amd64.exe` from [GitHub Releases](https://github.com/131/traymark/releases),
   or [build it locally](specs/verification.md). Run it as your normal desktop user.
2. Click the folder icon near the clock. If you don't see it, open the hidden icons menu.
3. Choose **Modifier la configuration…** to edit the shortcuts, then **Save** to
   update the tray menu.

Traymark uses `%USERPROFILE%\.traymark.yaml`. If that file does not exist, it
uses an existing `.ttysrc.yaml` or creates `.traymark.yaml` from the
[example](examples/traymark.yaml). Use `-config <path>` to choose another file.

## Edit shortcuts

Drag shortcuts to reorder them or move them into folders. Right-click an editor
row to add, duplicate, copy, or remove a shortcut. In the tray menu, double-click
any folder to open it in the editor.

![Context menu for a shortcut in the Traymark editor](docs/screenshots/editor-context-menu.png)

**Apply** changes the draft; only **Save** writes the YAML. **Open** opens the
saved file in its system-associated app.

Pass `-editor` to open the editor at startup, `-check` to validate without
starting the tray, or `-version` to print the build stamp.

## Specifications

Start at the [specification index](specs/index.md), or go directly to:

- [Runtime and launching](specs/runtime.md)
- [Configuration and Windows shortcut import](specs/configuration.md)
- [Visual editor, keyboard shortcuts, and persistence](specs/editor.md)
- [Build and verification](specs/verification.md)
- [Signed releases and versioning](specs/releases.md)

## Credits

Implementation and documentation drafted with OpenAI Codex at fleurent's
request. Wails v3 provides the native tray and menus; yaml.v3 parses
configuration. See [icon artwork and menu icon credits](assets/README.candidate.md).
