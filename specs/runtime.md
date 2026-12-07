# Runtime and launching

## Startup and CLI

| Option | Behaviour |
| --- | --- |
| No options | Start the tray with `~/.traymark.yaml` (`%USERPROFILE%\.traymark.yaml` on Windows), or use the existing `.ttysrc.yaml` if the new file is absent. |
| `-config <path>` | Use another YAML file. Relative values are resolved against the process's initial working directory and converted to absolute paths. |
| `-editor` | Open the visual editor at startup in addition to starting the tray. |
| `-check` | Strictly validate the selected file and exit without seeding it, opening a window, or starting the tray. A failure exits nonzero. |
| `-version` | Print the build version and exit before resolving the config file. Untagged Go builds default to `dev`; release builds display their Git tag. |

Normal startup seeds a missing file from the [bundled example](../examples/traymark.yaml),
creating parent directories if necessary. It does not overwrite an existing
file. The single-instance key is derived from the selected absolute config
path string, not a hash of the contents or a resolved symlink identity. A second
launch with that same path requests a tray reload; `-editor` also brings up the
editor in the resident process. A different file can run in a separate instance.

## Tray and window lifecycle

- Left- or right-click the tray icon for the same native launch menu. Entries
  stay in YAML order at every level. Folders are submenus, separators are
  non-actions, and leaves launch only when activated. Ampersands in labels
  are escaped for the native menu.
- **Modifier la configuration…** opens or focuses the visual editor;
  **Recharger** rereads the file for the tray; **Quitter** exits the application.
  There is no editing or drag-and-drop inside the native launch menu.
- On Windows, double-click a folder row in that menu to dismiss the popup and
  open the editor on that folder. A single click or hover still opens the
  native submenu; shortcut rows and menus on other platforms are unchanged.
  No edit row is added to the native menu. A filter handles Windows’
  double-click message on the tray UI thread only while its popup is showing.
- A valid reload replaces the whole launch menu and resets its icon cache. An
  invalid reload reports an error and retains the last valid menu. If no valid
  menu has loaded yet, the tray still offers its controls with an invalid-config
  indicator. Reloading the tray does not reset the editor's draft.
- The editor window is created on demand and reused. Closing it hides it and
  preserves the in-memory draft. Minimising does not exit the tray; reopening
  restores focus. Quitting the application ends the session, including drafts
  and the internal clipboard. There is no automatic recovery of unsaved drafts.
- The Go program embeds the editor HTML/CSS/JS, its Wails bridge and the icon
  used in the title bar. The app does not start a separate external browser for
  its editor. Open in the editor hands the saved file to the system association.

## Resolving and starting a shortcut

1. Expand `${NAME}` and `%NAME%` in command arguments, `open`, and `dir` at use
   time. Unknown variables are kept literally. No shell expression is evaluated
   by expansion.
2. For `run`, resolve a bare executable name through the platform's executable
   lookup. A relative executable containing `/` or `\` is relative to the YAML
   directory. Pass the remaining entries as separate arguments, preserving
   empty values, embedded spaces and shell punctuation. Neither backslashes
   nor relative paths in an argument cause that argument to be rebased. The
   default working directory is the YAML directory; a relative `dir` overrides
   it relative to that same directory. Use an explicit shell in `run` if needed.
3. For `open`, a target containing `://` is handed to the shell as a URL.
   Other targets are treated as paths and, if relative, are resolved beside the
   YAML. URL schemes without `://` are not recognised by this rule.
4. Windows uses `CreateProcess` with a new console for console applications,
   leaving Windows to initialise stdin/stdout/stderr. GUI executables retain
   their normal window behaviour. `open` uses the Windows ShellExecute `open`
   verb and file associations, for example for `.lnk`, `.rdp` and batch files.
   Linux and macOS use `exec.Command` for `run`; `open` invokes `xdg-open` or
   macOS `open`, respectively. Launches are asynchronous; Traymark reports
   startup errors, not a program's eventual exit status.

This is a launcher, not a sandbox: a configuration can start commands with
the tray process's privileges. Run the tray as the interactive desktop user,
not from an elevated shell. On Windows this also avoids opening associated
editors with inherited administrator rights. Opening, validating, or applying a
config in the editor does not execute a shortcut.

## Tray icons

An explicit `icon` selects the [embedded catalogue](../assets/README.candidate.md).
A folder uses the catalogue folder icon unless overridden. For a command or
local target on Windows, Traymark attempts native file-icon extraction; the
cache is keyed by resolved target and renewed on successful reload. Missing
icons, URLs, and platforms without native extraction use a catalogue fallback
based on type, command name or extension. Editor tree glyphs are independent of
these tray icons.
