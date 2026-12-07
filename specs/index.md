# ttytray specifications

`ttys-bookmarks` is the Go module and repository; `ttytray` is the desktop
application. The native tray menu launches shortcuts. A separate Wails window
edits the ordered tree stored in a local YAML file. The file is the source of
truth for the menu; editor changes are drafts until explicitly saved.

| Specification | Covers | Owning code |
| --- | --- | --- |
| [Runtime and launching](runtime.md) | Startup, CLI, tray and window lifecycle, path resolution, Windows launches and icons | [`main.go`](../main.go), [`tray.go`](../tray.go), [`launch.go`](../launch.go), [`launch_windows.go`](../launch_windows.go), [`menuicons.go`](../menuicons.go) |
| [Configuration and import](configuration.md) | YAML schema, validation, example, importer and portability | [`config.go`](../config.go), [`examples/ttysrc.yaml`](../examples/ttysrc.yaml), [`scripts/import-shortcuts.ps1`](../scripts/import-shortcuts.ps1) |
| [Visual editor and persistence](editor.md) | UI, shortcuts, moves, clipboard, draft and save boundaries | [`editorui/`](../editorui/), [`bookmark_editor.go`](../bookmark_editor.go), [`edit.go`](../edit.go), [`move.go`](../move.go) |
| [Build and verification](verification.md) | Platform scope, checks, Windows fixtures and regression scenarios | [Go module](../go.mod), Go tests, [artwork tools](../assets/README.candidate.md) |
| [Releases](releases.md) | `ppackage`, version stamp, signed GoReleaser workflow, release verification and failure handling | [release workflow](../.github/workflows/release.yml), [GoReleaser](../.goreleaser.yaml), [`main.go`](../main.go) |

The application requires no frontend build step or network service to read or
edit its configuration. A shortcut can itself open a remote destination or run
a network-aware program. Configuration and clipboard contents are not encrypted;
YAML and backups are local files and should stay out of the repository.
