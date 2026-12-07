# Application icon

Traymark's icon is a plain folder, drawn at native 16 px for the Windows tray.
The multi-size `icon.ico` is embedded for Windows tray selection and supplies
the executable resource through `rsrc_windows_amd64.syso`. The 64 px `icon.png`
is used by the editor and by the tray on other platforms.

Regenerate from the project root (Python 3/Pillow and MinGW binutils):

```sh
python3 scripts/make-icon.py
x86_64-w64-mingw32-windres --preprocessor=cpp -i assets/icon.rc -o rsrc_windows_amd64.syso
python3 scripts/make-menu-icons.py
```

`menu/` is a separate 16 px catalogue. The optional `putty` menu icon still
uses the original artwork from `putty.ico`, an unmodified copy of
`windows/putty.ico` at revision `7507c54bf7172e5e3381887f8300a344207f60a3`
of the official PuTTY repository (`https://git.tartarus.org/simon/putty.git`).
Its permission notice is in [PUTTY-LICENCE.txt](PUTTY-LICENCE.txt).
Executable and file icons are read from the Windows shell at runtime.
