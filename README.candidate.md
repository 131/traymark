# Traymark — A Windows system tray launcher

Launch shortcuts and commands from the Windows system tray. Traymark uses a
native launch menu, a visual editor, and one local YAML file.

## Run

Use a local build or `traymark-windows-amd64.exe` from a published GitHub release.
These specs describe the source tree; older published builds may differ. Run
Traymark as your normal desktop user. The default is `%USERPROFILE%\.traymark.yaml`
(`~/.traymark.yaml` on other systems). If it is missing, Traymark uses any
existing `.ttysrc.yaml` in place; otherwise it seeds the new file from the
[example](examples/traymark.yaml). Use `-config <path>` for a different file.

Left- or right-click the tray icon to launch shortcuts. Choose **Modifier la
configuration…** to open the editor, or pass `-editor` at startup. Right-click
an editor row for its actions, or use the keyboard and drag-and-drop. On Windows,
double-click a tray folder to reveal it in the editor.
**Apply** changes the draft; only **Save** writes the YAML. **Open** opens the
saved file in its system-associated app.

`-check` validates without starting the tray; `-version` prints the build stamp.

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
configuration. The icon combines PuTTY's original artwork with a bookmark;
see [artwork sources and license](assets/README.candidate.md).
