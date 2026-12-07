# ttys-bookmarks

A small Go application that puts your terminal bookmarks in the notification
area. One icon, nested native launch menus, one plain YAML file. The visual
editor opens in a separate Wails window on demand.

## Run

Download `ttytray-windows-amd64.exe` from the GitHub release and run it.
The application reads
`%USERPROFILE%\.ttysrc.yaml` (`~/.ttysrc.yaml` on other systems).
Use `-config C:\path\bookmarks.yaml` to select another file. A missing file
starts with the bundled example.

Left-click or right-click the tray icon to open the launch menu. Use
**Modifier la configuration…** to open the visual editor, or start with
`-editor -config C:\path\bookmarks.yaml` to open it directly. **Recharger**
reloads the menu from disk, and **Quitter** exits.

## Visual editor

Select entries in the tree to see their properties. Use **F2** to rename,
**Ctrl+D** to duplicate an entry (including a folder and its contents), and
**Delete** to remove one. Right-click a tree entry for these actions, or use
**Ctrl+Shift+N** for a folder, **Ctrl+N** for a shortcut and **Ctrl+C** / **Ctrl+V**
to copy and paste within the editor. Pasting into a folder appends the copy;
pasting with a shortcut selected inserts the copy after it. Creating an entry
inserts it immediately and opens inline rename. A new shortcut needs a target
in Properties before the configuration can be saved.
Drag a shortcut or folder above or below another entry to reorder it; drag
onto the middle of a folder to move it there. The root is also a drop target.
The native tray menu is for launching; use the dedicated editor to make changes.

The title bar has **Open**, **Apply**, **Reload**, and **Save** icons. **Apply**
updates the draft; **Save** writes it. **Open** opens the saved YAML file in the
system’s default editor without saving the draft. Saving validates the YAML,
creates a `.bak` copy, and refreshes the launch menu. An external file change
blocks saving; **Reload** in the editor discards the draft and reads the current file.

```yaml
menu:
  - label: Work
    items:
      - label: shell@example
        run: [putty.exe, -ssh, shell@example.invalid]
      - label: WinSCP
        run: [WinSCP.exe, 'sftp://shell@example.invalid/']
  - separator: true
  - label: Scripts
    open: './scripts'
  - label: Documentation
    open: https://example.invalid
```

Entries appear in file order. Each has exactly one of `items` (a folder),
`run` (executable and arguments), `open` (file, directory or URL), or
`separator: true`. Commands can set `dir` to choose their working directory.
Relative paths resolve beside the YAML; bare commands use PATH. `${NAME}` and
`%NAME%` expand environment variables. Unknown fields and duplicate keys fail.

Each menu entry has an icon. On Windows the application looks up commands on
PATH and reads the executable's native icon; files and shortcuts use their shell
icons. A small embedded catalogue supplies folders and fallbacks. Set `icon`
on an entry to force a catalogue icon: `folder`, `putty`, `terminal`, `script`,
`web`, `file`, `settings`, `reload`, or `quit`. Recharger refreshes the icon cache.

`run` passes arguments directly, preserving spaces and shell characters.
On Windows, console programs receive their own interactive console with working
stdin, stdout and stderr; GUI programs keep their normal window behaviour.
For a batch script or Windows shortcut use `open`, which uses Windows file
associations. For shell expressions, explicitly run your shell with its arguments.
`-check -config path.yaml` validates a file without starting the tray.
`-version` prints the build stamp, also shown beside the window title.

## Import existing shortcuts (Windows)

```powershell
./scripts/import-shortcuts.ps1 -Source 'C:\path\ttys' -Destination 'C:\path\.ttysrc.yaml'
```

The importer reads folders, `.lnk`, `.cmd`, `.bat`, `.rdp`, `.url` and `.ps1`.
Executable shortcuts become command/argument entries; other shortcuts and
scripts retain their original paths. It skips hidden metadata and never
overwrites an existing destination or changes the source. Review executable
paths and scripts when moving to another PC. Keep private configurations
outside this repository.

## Build

Go 1.26 with the platform prerequisites for Wails v3.1:

```sh
go test ./...
go vet ./...
go build .
GOOS=windows CGO_ENABLED=0 go build -ldflags="-H windowsgui" -o build/ttytray.exe .
```

Windows is the first review target. Linux builds use GTK4 and WebKitGTK 6.0;
macOS and Linux desktop interactions remain to be verified. The tray uses the
system’s native menu
appearance. The Windows release is a standalone executable with a SHA-256
checksum, not an installer.

## Publishing a release

From a clean `main`, use `ppackage version patch` (or another version), then
push `main` and the exact tag created by `ppackage`. The release workflow tests,
builds and signs the Windows executable through GoReleaser and the shared
`131/gh-actions` signer. Set `SIGNING_SERVER` in the GitHub `production`
environment before pushing a release tag.

## Credits

Implementation drafted with OpenAI Codex at fleurent's request.
Wails v3 provides the native tray and menus; yaml.v3 parses configuration.
The icon combines PuTTY's original artwork with a bookmark; see
[artwork sources and license](assets/README.candidate.md).
