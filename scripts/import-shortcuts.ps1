# Reads shortcuts; writes a new rc without changing the source tree.
param(
    [Parameter(Mandatory=$true)][string]$Source,
    [Parameter(Mandatory=$true)][string]$Destination
)
$ErrorActionPreference = 'Stop'
if (Test-Path -LiteralPath $Destination) { throw 'Destination already exists.' }
$Source = (Resolve-Path -LiteralPath $Source).Path
$shell = New-Object -ComObject WScript.Shell

# Use the Windows argument parser rather than splitting on spaces.
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class ShortcutArguments {
    [DllImport("shell32.dll", SetLastError=true)]
    static extern IntPtr CommandLineToArgvW([MarshalAs(UnmanagedType.LPWStr)] string cmd, out int count);
    [DllImport("kernel32.dll")] static extern IntPtr LocalFree(IntPtr memory);
    public static string[] Parse(string value) {
        int count;
        IntPtr memory = CommandLineToArgvW("program " + value, out count);
        if (memory == IntPtr.Zero) throw new System.ComponentModel.Win32Exception();
        try {
            string[] result = new string[count - 1];
            for (int i = 1; i < count; i++)
                result[i - 1] = Marshal.PtrToStringUni(Marshal.ReadIntPtr(memory, i * IntPtr.Size));
            return result;
        } finally { LocalFree(memory); }
    }
}
'@

function Quote-Yaml([string]$value) { return "'" + $value.Replace("'", "''") + "'" }
function Read-Entries([string]$folder, [int]$depth) {
    $indent = ' ' * $depth
    foreach ($item in Get-ChildItem -LiteralPath $folder | Sort-Object Name) {
        if ($item.Name.StartsWith('.') -or $item.Name -in @('desktop.ini', 'Thumbs.db')) { continue }
        if ($item.PSIsContainer) {
            $children = @(Read-Entries $item.FullName ($depth + 4))
            if ($children.Count -gt 0) {
                "$indent- label: $(Quote-Yaml $item.Name)"
                "$indent  items:"
                $children
            }
            continue
        }
        if ($item.Extension -notin @('.lnk', '.bat', '.cmd', '.rdp', '.url', '.ps1')) { continue }
        "$indent- label: $(Quote-Yaml $item.BaseName)"
        if ($item.Extension -eq '.lnk') {
            $shortcut = $shell.CreateShortcut($item.FullName)
            if ($shortcut.TargetPath -and [IO.Path]::GetExtension($shortcut.TargetPath) -eq '.exe') {
                "$indent  run:"
                "$indent    - $(Quote-Yaml $shortcut.TargetPath)"
                foreach ($arg in [ShortcutArguments]::Parse($shortcut.Arguments)) {
                    "$indent    - $(Quote-Yaml $arg)"
                }
                if ($shortcut.WorkingDirectory) {
                    "$indent  dir: $(Quote-Yaml $shortcut.WorkingDirectory)"
                }
            } else {
                # Preserve shell shortcuts and their Windows-specific behaviour.
                "$indent  open: $(Quote-Yaml $item.FullName)"
            }
        } elseif ($item.Extension -eq '.ps1') {
            "$indent  run:"
            "$indent    - 'powershell.exe'"
            "$indent    - '-NoProfile'"
            "$indent    - '-File'"
            "$indent    - $(Quote-Yaml $item.FullName)"
        } else {
            "$indent  open: $(Quote-Yaml $item.FullName)"
        }
    }
}
try {
    $lines = @('# Imported bookmarks. Review local executable paths before moving PCs.', 'menu:')
    $lines += @(Read-Entries $Source 2)
    [IO.File]::WriteAllLines($Destination, $lines, (New-Object Text.UTF8Encoding($false)))
    Write-Host "Configuration written to $Destination"
} finally {
    [void][Runtime.InteropServices.Marshal]::FinalReleaseComObject($shell)
}
