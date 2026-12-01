package main

import (
	"bytes"
	"image"
	"image/png"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

var (
	getFileInfo = windows.NewLazySystemDLL("shell32.dll").NewProc("SHGetFileInfoW")
	drawIcon    = windows.NewLazySystemDLL("user32.dll").NewProc("DrawIconEx")
	flushGDI    = windows.NewLazySystemDLL("gdi32.dll").NewProc("GdiFlush")
)

func nativeFileIcon(path string) []byte {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var info struct {
		Icon        uintptr
		Index       int32
		Attributes  uint32
		DisplayName [260]uint16
		TypeName    [80]uint16
	}
	// The shell resolves executable resources, shortcut icons and file associations.
	result, _, _ := getFileInfo.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0x100|0x1)
	if result == 0 || info.Icon == 0 {
		return nil
	}
	defer w32.DestroyIcon(w32.HICON(info.Icon))
	const size = 16
	dc := w32.CreateCompatibleDC(0)
	if dc == 0 {
		return nil
	}
	defer w32.DeleteDC(dc)
	bmi := w32.BITMAPINFO{BmiHeader: w32.BITMAPINFOHEADER{
		BiSize:  uint32(unsafe.Sizeof(w32.BITMAPINFOHEADER{})),
		BiWidth: size, BiHeight: -size, BiPlanes: 1, BiBitCount: 32,
	}}
	var pixels unsafe.Pointer
	bitmap := w32.CreateDIBSection(dc, &bmi, w32.DIB_RGB_COLORS, &pixels, 0, 0)
	if bitmap == 0 {
		return nil
	}
	defer w32.DeleteObject(w32.HGDIOBJ(bitmap))
	previous := w32.SelectObject(dc, w32.HGDIOBJ(bitmap))
	defer w32.SelectObject(dc, previous)
	bits := unsafe.Slice((*byte)(pixels), size*size*4)
	clear(bits)
	for i := 3; i < len(bits); i += 4 {
		bits[i] = 255
	}
	if ok, _, _ := drawIcon.Call(uintptr(dc), 0, 0, info.Icon, size, size, 0, 0, 3); ok == 0 {
		return nil
	}
	flushGDI.Call()
	black := append([]byte(nil), bits...)
	for i := range bits {
		bits[i] = 255
	}
	if ok, _, _ := drawIcon.Call(uintptr(dc), 0, 0, info.Icon, size, size, 0, 0, 3); ok == 0 {
		return nil
	}
	flushGDI.Call()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	// Two backgrounds recover transparency for legacy AND-mask icons as well
	// as modern alpha icons, without black boxes in the menu.
	for i := 0; i < len(bits); i += 4 {
		difference := 0
		for c := 0; c < 3; c++ {
			difference = max(difference, int(bits[i+c])-int(black[i+c]))
		}
		alpha := byte(255 - difference)
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = min(black[i+2], alpha), min(black[i+1], alpha), min(black[i], alpha), alpha
	}
	var output bytes.Buffer
	if png.Encode(&output, img) != nil {
		return nil
	}
	return output.Bytes()
}
