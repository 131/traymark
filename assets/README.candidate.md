# Application icon

PuTTY's default two-monitor/lightning artwork with a red bookmark in the lower
right corner. `icon.png` is used by the tray and `icon.ico` by the Windows
executable resource, `rsrc_windows_amd64.syso`.

`putty.ico` is an unmodified copy of `windows/putty.ico` from the official PuTTY
repository, revision `7507c54bf7172e5e3381887f8300a344207f60a3`.
`putty.png` is rendered at 256 px by that revision's unmodified
`icons/mkicon.py putty_icon 256` command. The source repository is
`https://git.tartarus.org/simon/putty.git`. The artwork's permission notice is
preserved in [PUTTY-LICENCE.txt](PUTTY-LICENCE.txt).

Regenerate from the project root (Python 3/Pillow and MinGW binutils):

```sh
python3 scripts/make-icon.py
x86_64-w64-mingw32-windres --preprocessor=cpp -i assets/icon.rc -o rsrc_windows_amd64.syso
python3 scripts/make-menu-icons.py
```

`menu/` contains the 16 px catalogue: original geometric folder, terminal,
script, web, file and control icons, plus PuTTY's original 16 px colour icon.
Executable and file icons are read from the Windows shell at runtime.
