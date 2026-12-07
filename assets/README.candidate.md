# Application icon

Traymark's icon is a mint bookmark above a tray, on a navy tile.
`icon.png` is embedded in the notification-area icon and editor;
`icon.ico` supplies the Windows executable icon through `rsrc_windows_amd64.syso`.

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
