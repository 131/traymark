# Visual editor and persistence

The editor has an ordered, collapsible tree on the left and properties for
its selected entry on the right. Each row corresponds to a native launch
menu entry, but activating rows in the editor never launches the target.
The compact title bar shows the build stamp and provides Open, Apply, Reload,
Save, minimise, maximise/restore, and close. The native tray has no edit actions
on individual entries.

On Windows, double-clicking a folder in the tray reveals it here and expands
its parents without reloading or saving the draft. Matching snapshots use the
native row's exact index path, including when labels repeat. Otherwise the
editor selects only an unambiguous folder breadcrumb; it reports that the
folder could not be found rather than choosing a different row.

## Editing the tree

Right-click an entry to select it and show the action menu. Right-click the
empty tree pane to use the root. `Shift+F10` or the context-menu key opens the
menu from the keyboard; arrows move through the tree or the open menu.
Shortcuts do not override typing, copying, or pasting in property fields.

| Action | Shortcut | Effect |
| --- | --- | --- |
| New folder | `Ctrl+Shift+N` | Append a folder under the selected folder/root, or to the selected leaf's parent. Select the new row and start inline rename. |
| New shortcut | `Ctrl+N` | Same placement, but with no target initially. Inline rename commits with Enter; the target field then receives focus. The row is marked **Sans cible** until configured. |
| Rename | `F2` | Edit the selected label in place. Enter applies it to the draft. Escape or leaving the inline input cancels the rename, not the creation of an existing row. |
| Duplicate | `Ctrl+D` | Insert a copy immediately after its original. Add ` (copie)` to a named entry; duplicating a folder copies all children. |
| Copy | `Ctrl+C` | Store a snapshot of the selected YAML node in the editor's memory, not the OS clipboard. Copy alone does not dirty the draft. |
| Paste | `Ctrl+V` | Clone the snapshot into the selected folder/root at the end, or insert it just after a selected leaf. This preserves the original label and children. |
| Delete | `Delete` | Ask for confirmation, then remove the selected node and any children from the draft. The target file, program or URL is unaffected. |

The root represents `menu` and is not a real entry: it cannot be renamed,
duplicated, copied or deleted. A separator has no editable properties or name.
The clipboard retains the copied snapshot even if the source is renamed or
removed afterwards. The clipboard is available only in the resident session.

Drag an entry above or below a row to insert it beside that row. The middle of
a folder row highlights it as an inside destination and appends the entry there.
Dropping on the root appends at top level. A folder moves with its descendants;
its own subtree is not a valid destination. Separators and root cannot be drag
sources. An invalid or cancelled drop leaves the draft unchanged. This accepts
internal tree moves only, not file or URL drops from other apps.

## Properties

A folder’s properties show its name and the immediate entries in menu order.
Use **Run** beside a shortcut to launch it without leaving the folder. Select a
subfolder in the list to see its contents; shortcuts without a target cannot run.

Shortcuts expose a name and either a file/URL or a command. For a command,
enter the program and its arguments in one field; Tab moves directly to the
optional working directory. Quote paths or arguments that contain spaces. Double
quotes follow Windows backslash rules, and an argument may start with a
single-quoted literal. The editor parses the text into
an argument list on Apply; it does not invoke a shell, expand variables, or
change the YAML schema. Unbalanced quotes block Apply. Switching kind removes
fields incompatible with the new kind.

**Apply** validates and applies the property form to the draft. Editing a
field does not automatically apply it; **Save** persists the draft, not
unapplied text in the property form. Select another row only after applying
form changes you want to keep.

## Saving and reloading

| Control | Reads or changes | Does not do |
| --- | --- | --- |
| **Open** | Open the saved YAML through its system file association. | Does not apply, save, or discard the draft. |
| **Run** | Launch a shortcut from the applied draft, using the same launcher as the tray. Available only for shortcuts with a target. | Does not apply form edits, write the file, or refresh the native tray. |
| **Apply** | Update the draft with the selected entry's properties. | Does not write the file or refresh the native tray. |
| **Reload** in the editor | Read and strictly validate the file on disk. Ask before replacing a dirty draft. | Does not refresh the native tray; use **Recharger** there when needed. |
| **Save** | Strictly validate and persist an altered draft, then schedule a tray reload. | Does not write an incomplete shortcut or override a detected external change. |

The backend keeps base bytes from the last valid Reload/Save and a separate
in-memory draft. `dirty` uses byte equality. Save is disabled in the UI when
there are no draft changes or targets are missing; the backend also checks the
strict configuration contract before writing. A no-op Save creates no backup.
On an altered Save, the writer compares current file bytes against the base,
writes a temporary sibling file, rechecks the base, writes the previous content
to `<config>.bak`, then renames the temporary file onto the config. It attempts
to retain file mode permissions and does not maintain a history of backups.
The comparison is optimistic; it is not a file lock against concurrent external
writers. A failed save keeps the draft. On a conflict, reconcile your changes
before reloading from disk; there is no automatic merge.

## Internal contract

The embedded frontend calls `main.BookmarkEditor` over the Wails window
runtime. The service owns draft bytes and the internal clipboard and serializes
stateful operations with a mutex. It does not accept a config path from the
webview. Only the configured file can be opened or saved by the service.

| Method | Input and effect |
| --- | --- |
| `Open()` | Open the configured file without touching state. |
| `TakeFolderFocus()` | Consume a queued Windows tray request and return its resolved draft path, if any. |
| `Run(path)` | Launch a complete shortcut from the current draft, without changing it. |
| `Reload()` | Reset base and draft to the saved file after strict validation. |
| `Edit(action, path, values)` | Change a node with `properties`, `rename`, `folder`, `item`, `duplicate`, or `delete`. |
| `Move(from, parent, index)` | Move one node to a child sequence. Index is an insertion slot before removing the source. |
| `Copy(path)`, `Paste(parent, index)` | Set the in-memory node snapshot or insert a fresh copy. |
| `Save()` | Compare, validate and write as described above. |

Paths are zero-based index arrays in the current draft, e.g. `[1, 0]` means
its second top-level entry's first child. A parent path of `[]` denotes the
root sequence; labels need not be unique. Mutating calls and Reload return
an editor snapshot: `version`, `entries`, `dirty`, `unfinished` (count), and
`canPaste`. The frontend renders the returned snapshot instead of changing
its tree optimistically. These are private UI bindings, not a network API.
