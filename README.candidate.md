# ttys-bookmarks

A small Go application that puts your terminal bookmarks in the notification
area. One icon, nested native menus, one plain YAML file. First draft, using
Wails v3.1 like ssh-agent-totp. No browser window is created.

## Run

Download `ttytray-windows-amd64.exe` from the GitHub release and run it.
The application reads
`%USERPROFILE%\.ttysrc.yaml` (`~/.ttysrc.yaml` on other systems).
Use `-config C:\path\bookmarks.yaml` to select another file. A missing file
starts with the bundled example.

Left-click or right-click the tray icon to open the menu. Use **Modifier la
configuration…** to open the YAML in its associated editor, then **Recharger**.
Invalid edits show an error and keep the last working menu. **Quitter** exits.
A second launch with the same configuration reloads the resident instance.

On Windows, **right-click an individual menu entry**, including a folder whose
submenu is already open. The context menu starts
with **Nouveau dossier…** and **Nouvel élément…**, then a separator,
**Renommer…** and **Supprimer**, then a separator and **Propriétés…** at the bottom.
Properties edits the name and target together; folder properties edits the name
only. Rename edits just the name. Delete removes the entry immediately and
reopens the refreshed menu. Deleting a folder removes its menu contents; target
files are untouched. An empty root menu is valid. A folder receives new entries
inside it; an item creates siblings in its parent folder. Empty folders are supported.
The compact native form edits a command and its arguments, or a file/URL.
Saving updates the menu immediately and keeps the previous YAML in
`.ttysrc.yaml.bak`. Unrelated entries and comments are preserved. If the file
was edited separately after opening the menu, saving is refused: reload first.
Cancel leaves the file untouched. Direct item editing is Windows-only.

**Drag and drop inside the Windows menu** to reorder items or move them between
folders. The blue line marks an insertion point; dropping in the middle of a
folder moves the entry into it. Hover over a folder to reach its submenu.
Folders move with all their contents. Escape or dropping outside the menu
cancels. Dragging never launches a command. Changes are saved to the same YAML
with the same backup and protection against concurrent edits.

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
macOS and Linux desktop interactions remain to be verified. This draft has
manual reload, no autostart or updater, and uses the system's native menu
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
