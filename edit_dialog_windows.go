package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

type dialogField struct {
	Key, Label, Value string
	Choices           []string
}

type nativeForm struct {
	fields []dialogField
	save   func(map[string]string) error
}

var (
	dialogBox    = menuUser32.NewProc("DialogBoxIndirectParamW")
	activeForm   *nativeForm
	formCallback = syscall.NewCallback(nativeFormProc)
)

func formTemplate(title string, fields []dialogField) []byte {
	var output bytes.Buffer
	put := func(value any) { _ = binary.Write(&output, binary.LittleEndian, value) }
	text := func(value string) {
		for _, unit := range utf16.Encode([]rune(value)) {
			put(unit)
		}
		put(uint16(0))
	}
	put(uint32(0x80C808C0)) // popup, caption, system menu, modal frame, font, centre
	put(uint32(0))
	put(uint16(2*len(fields) + 2))
	put(int16(0))
	put(int16(0))
	put(int16(300))
	put(int16(32*len(fields) + 40))
	put(uint16(0))
	put(uint16(0))
	text(title)
	put(uint16(9))
	text("Segoe UI")
	control := func(style uint32, x, y, width, height int16, id, class uint16, value string) {
		for output.Len()%4 != 0 {
			output.WriteByte(0)
		}
		put(style)
		put(uint32(0))
		put(x)
		put(y)
		put(width)
		put(height)
		put(id)
		put(uint16(0xFFFF))
		put(class)
		text(value)
		put(uint16(0))
	}
	for i, field := range fields {
		y := int16(8 + i*32)
		control(0x50000000, 10, y, 280, 10, uint16(1000+i), 0x82, field.Label)
		style, class, height := uint32(0x50810080), uint16(0x81), int16(14)
		if field.Choices != nil {
			style, class, height = 0x50210003, 0x85, 80
		}
		control(style, 10, y+11, 280, height, uint16(100+i), class, field.Value)
	}
	y := int16(32*len(fields) + 10)
	control(0x50010001, 166, y, 60, 16, 1, 0x80, "Enregistrer")
	control(0x50010000, 230, y, 60, 16, 2, 0x80, "Annuler")
	return output.Bytes()
}

func showNativeForm(title string, fields []dialogField, save func(map[string]string) error) (bool, error) {
	template := formTemplate(title, fields)
	previous := activeForm
	activeForm = &nativeForm{fields: fields, save: save}
	defer func() { activeForm = previous }()
	result, _, err := dialogBox.Call(uintptr(w32.GetModuleHandle("")), uintptr(unsafe.Pointer(&template[0])), 0, formCallback, 0)
	runtime.KeepAlive(template)
	if result == ^uintptr(0) {
		return false, fmt.Errorf("Ouverture du formulaire : %w", err)
	}
	return result == 1, nil
}

func nativeFormProc(handle, message, wParam, lParam uintptr) uintptr {
	form := activeForm
	if form == nil {
		return 0
	}
	hwnd := w32.HWND(handle)
	switch message {
	case 0x110: // WM_INITDIALOG
		for i, field := range form.fields {
			if field.Choices == nil {
				continue
			}
			control := w32.GetDlgItem(hwnd, 100+i)
			for index, choice := range field.Choices {
				w32.SendMessage(control, 0x143, 0, uintptr(unsafe.Pointer(w32.MustStringToUTF16Ptr(choice))))
				if choice == field.Value {
					w32.SendMessage(control, 0x14E, uintptr(index), 0)
				}
			}
		}
		form.enableTargetFields(hwnd)
		return 1
	case 0x111: // WM_COMMAND
		id := int(wParam & 0xFFFF)
		if id == 2 {
			w32.EndDialog(hwnd, 0)
			return 1
		}
		if id == 1 {
			values := make(map[string]string)
			for i, field := range form.fields {
				control := w32.GetDlgItem(hwnd, 100+i)
				if field.Choices != nil {
					index := int(w32.SendMessage(control, 0x147, 0, 0))
					if index >= 0 && index < len(field.Choices) {
						values[field.Key] = field.Choices[index]
					}
				} else {
					values[field.Key] = w32.GetWindowText(control)
				}
			}
			if err := form.save(values); err != nil {
				_, _ = windows.MessageBox(windows.HWND(hwnd), w32.MustStringToUTF16Ptr(err.Error()), w32.MustStringToUTF16Ptr("ttytray"), windows.MB_OK|windows.MB_ICONERROR)
				return 1
			}
			w32.EndDialog(hwnd, 1)
			return 1
		}
		if wParam>>16 == 1 {
			form.enableTargetFields(hwnd)
		}
	case 0x10: // WM_CLOSE
		w32.EndDialog(hwnd, 0)
		return 1
	}
	return 0
}

func (form *nativeForm) enableTargetFields(hwnd w32.HWND) {
	enabled := true
	for i, field := range form.fields {
		if field.Key == "type" {
			enabled = w32.SendMessage(w32.GetDlgItem(hwnd, 100+i), 0x147, 0, 0) == 0
		}
	}
	for i, field := range form.fields {
		if field.Key == "args" || field.Key == "dir" {
			w32.EnableWindow(w32.GetDlgItem(hwnd, 100+i), enabled)
		}
	}
}
