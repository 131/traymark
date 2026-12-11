# Build and verification

The [Go module](../go.mod) pins Go 1.26 and Wails v3.1. Windows amd64 is the
release and desktop acceptance target; its editor uses WebView2. Linux builds
use GTK4 and WebKitGTK 6.0 development libraries. There are Linux and macOS
process-launch paths, but they do not imply tested Linux or macOS desktop
packaging or UX. The editor's HTML/CSS/JS is embedded by Go, with no Node build
required. Artwork tooling is documented in [the asset guide](../assets/README.candidate.md).

## Checks and local builds

Run from the module root with the platform dependencies installed:

```sh
go test -count=1 ./...
go vet ./...
go run . -check -config examples/traymark.yaml
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags=production \
  -ldflags='-H windowsgui' -o build/traymark.exe .
```

If Node.js is installed, run `node --test scripts/command-line.test.mjs` to
check the editor’s command-line parsing and argument round trips.

The Linux checks do not run Windows-specific tests. From Linux/WSL, compile
those tests with `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -o build/traymark.test.exe .`,
then run that executable on Windows, or run `go test -count=1 ./...` directly
on a Windows checkout. Windows tests cover native file icon extraction and
console/GUI process startup, including interactive console streams. The generic
suite covers strict configuration, startup seeding, expansion, argv and working
directory, YAML node edits, draft-only incomplete shortcuts, copy/paste, empty
folders, move bounds and cycles, no-op saves, backups and external conflicts.

## Windows acceptance checks

Use a copy of [`examples/traymark.yaml`](../examples/traymark.yaml) in a temporary
folder, not the installed user's YAML. Use test targets or inert command
fixtures; do not execute a genuine SSH bookmark to validate the editor.

1. Run `traymark.exe -check -config <fixture>`. Launch again with
   `-editor -config <fixture>`. Confirm native tray menu and compact editor
   title bar; optionally run `-version` to check the title-bar stamp. In the
   native menu, single-click a folder, then double-click a root, nested and
   empty folder. Verify that the editor reveals the exact row and retains
   any unsaved draft. A leaf still launches its own target.
2. Select a folder. Create an immediate child folder and shortcut from the
   keyboard or context menu. Rename inline, fill a target, and click Apply.
   Verify that Save is blocked while a shortcut has no target. Confirm that
   clicking Apply does not yet change the file or tray. In the folder’s
   properties, check that the list shows only its direct entries, in menu order.
   Run a fixture shortcut from the list and verify the folder stays selected
   and the YAML stays unchanged. Open a subfolder from the list.
3. Move a child to another folder and reorder siblings; cancel a drag and
   try dropping a folder into its own subtree. Duplicate a subtree, copy it
   to a different folder, and cancel then confirm deletion of the duplicate.
   Check that only draft entries change and no targets run or are removed.
4. Save, compare the YAML with the expected order and target, compare `.bak`
   with the original, and check the rebuilt tray menu. Modify the fixture
   externally after further editor changes; Save must refuse the conflict
   instead of overwriting the external version.
5. Check that Open launches the saved fixture via its file association and
   does not save the draft. Check maximise/restore, close/reopen without
   losing the draft, and reload the editor from the fixture. A second process
   with the same `-config` must reuse the tray session.
6. Validate with a normal Windows user token. Check that a console test command
   can read/write its console streams and that a GUI target opens normally.
   Do not infer these behaviours from a Linux cross-build alone.

Publishing adds the release checks in [Releases](releases.md). A local build,
a Git tag and a successful test stage do not prove a signed release exists.
