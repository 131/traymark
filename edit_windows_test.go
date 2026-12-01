package main

import (
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

func TestEditArgumentsRoundTrip(t *testing.T) {
	args := []string{"with spaces", "", `quote"inside`, `C:\path with spaces\`, "a&b"}
	parsed, err := windows.DecomposeCommandLine("ttytray " + argumentText(args))
	if err != nil || !reflect.DeepEqual(parsed[1:], args) {
		t.Fatal(parsed, err)
	}
}

func TestNativeEditorForm(t *testing.T) {
	const title = "ttytray native editor fixture"
	find := menuUser32.NewProc("FindWindowW")
	setText := menuUser32.NewProc("SetWindowTextW")
	done := make(chan bool, 1)
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			handle, _, _ := find.Call(uintptr(unsafe.Pointer(w32.MustStringToUTF16Ptr("#32770"))), uintptr(unsafe.Pointer(w32.MustStringToUTF16Ptr(title))))
			if handle != 0 {
				control := w32.GetDlgItem(w32.HWND(handle), 100)
				setText.Call(uintptr(control), uintptr(unsafe.Pointer(w32.MustStringToUTF16Ptr("Renamed fixture"))))
				w32.PostMessage(w32.HWND(handle), 0x111, 1, 0)
				done <- true
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		done <- false
	}()
	var saved string
	accepted, err := showNativeForm(title, []dialogField{{Key: "label", Label: "Nom", Value: "Before"}}, func(values map[string]string) error {
		saved = values["label"]
		return nil
	})
	if !<-done || err != nil || !accepted || saved != "Renamed fixture" {
		t.Fatal(accepted, saved, err)
	}
}
