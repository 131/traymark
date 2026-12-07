# Configuration and import

The config is one YAML document with a required `menu` sequence. `menu: []`
is valid. Sequence order is the launch order. For example:

```yaml
menu:
  - label: Work
    items:
      - label: Example SSH
        icon: terminal
        run: [putty.exe, -ssh, shell@example.invalid]
      - label: Terminal in project directory
        run: [pwsh.exe, -NoLogo]
        dir: ./project
  - label: Empty folder
    items: []
  - separator: true
  - label: Documentation
    open: https://example.invalid
```

## Entry schema

| Field | Type | Contract |
| --- | --- | --- |
| `label` | String | Required on non-separators and must contain a non-whitespace character. Labels are not identifiers; duplicate labels are allowed. |
| `items` | Sequence of entries | Folder. An empty sequence is a folder with no children. |
| `run` | Sequence of strings | Program followed by zero or more arguments. The sequence and its first value must not be blank. |
| `open` | Nonempty string | System-associated file, directory or URL. |
| `separator` | Boolean | `true` creates a separator. No label, icon, working directory, or other entry kind. |
| `dir` | String | Optional working directory for `run` only. |
| `icon` | String | Optional catalogue override on a non-separator: `file`, `folder`, `putty`, `quit`, `reload`, `script`, `settings`, `terminal`, `web`. |

A saved entry has exactly one kind: `items`, `run`, `open`, or `separator: true`.
Unknown keys, duplicate mapping keys, extra YAML documents, invalid value types,
and invalid combinations fail validation. `-check -config <path>` validates
without testing target existence, executing a command, or writing the file.
See [runtime](runtime.md#resolving-and-starting-a-shortcut) for path, argument,
and environment semantics. A draft-only shortcut may temporarily have no
kind recognised as a runnable target; it cannot be saved or appear in the tray.

YAML node edits preserve unaffected metadata and comments rather than
regenerating the file from the parsed structs. They may normalise formatting.
Visual tree mutations reject alias or anchored nodes on affected paths where
editing would be ambiguous; copying also rejects anchors and aliases inside
the copied subtree. Use an external editor for those cases. See [Save](editor.md#saving-and-reloading)
for conflict and backup behaviour.

## Importing Windows shortcuts

```powershell
.\scripts\import-shortcuts.ps1 -Source 'C:\path\ttys' -Destination 'C:\path\imported.yaml'
```

The importer reads the source recursively in name order. It ignores dot-prefixed
names, `desktop.ini`, `Thumbs.db`, unsupported files and folders with no imported
entries. `Get-ChildItem` runs without `-Force`. The script refuses an existing
destination at its initial check and does not change the source tree.

| Source | Output |
| --- | --- |
| `.lnk` with an `.exe` target | `run` with target and arguments parsed by Windows `CommandLineToArgvW`; `dir` if the shortcut specifies it. |
| Other `.lnk` | `open` the original link, retaining shell behaviour. |
| `.bat`, `.cmd`, `.rdp`, `.url` | `open` the original file. |
| `.ps1` | `run: [powershell.exe, -NoProfile, -File, <original file>]`. |

The destination is written as UTF-8 without a BOM. It is an import, not a copy of
all target files. Inspect the output for machine-specific paths, then run
`-check` before using it. For a source with no supported entries, the importer
currently emits `menu:` without a sequence; change that to `menu: []` before use.
Keep personal configuration and backup files out of Git.
