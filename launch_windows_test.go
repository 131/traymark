package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type consoleReport struct {
	Window  bool
	Streams []bool
	Text    string
}

// Run in a child to inspect the console it actually received from the launcher.
func TestConsoleLaunchHelper(t *testing.T) {
	path := os.Getenv("TRAYMARK_CONSOLE_REPORT")
	if path == "" {
		return
	}
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	window, _, _ := kernel.NewProc("GetConsoleWindow").Call()
	report := consoleReport{Window: window != 0}
	for _, stream := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
		var mode uint32
		report.Streams = append(report.Streams, windows.GetConsoleMode(windows.Handle(stream.Fd()), &mode) == nil)
	}
	if report.Streams[1] && report.Streams[2] {
		_, _ = os.Stdout.WriteString("TRAYMARK_STDOUT_OK\r\n")
		_, _ = os.Stderr.WriteString("TRAYMARK_STDERR_OK\r\n")
		text := make([]uint16, 2048)
		var read uint32
		kernel.NewProc("ReadConsoleOutputCharacterW").Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)), 0, uintptr(unsafe.Pointer(&read)))
		report.Text = windows.UTF16ToString(text[:read])
	}
	data, _ := json.Marshal(report)
	if err := os.WriteFile(path, data, 0600); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func launchedConsoleReport(t *testing.T, executable string) consoleReport {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "console.json")
	t.Setenv("TRAYMARK_CONSOLE_REPORT", path)
	if err := launch(Entry{Run: []string{executable, "-test.run=^TestConsoleLaunchHelper$"}}, dir); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			var report consoleReport
			if json.Unmarshal(data, &report) == nil {
				return report
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("child did not report its console")
	return consoleReport{}
}

func TestLaunchConsoleStreams(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	report := launchedConsoleReport(t, executable)
	if !report.Window || len(report.Streams) != 3 {
		t.Fatal(report)
	}
	for _, console := range report.Streams {
		if !console {
			t.Fatalf("standard stream is not a console: %+v", report)
		}
	}
	for _, marker := range []string{"TRAYMARK_STDOUT_OK", "TRAYMARK_STDERR_OK"} {
		if !strings.Contains(report.Text, marker) {
			t.Fatalf("output not visible in console: %s", marker)
		}
	}
}

func TestLaunchGUIHasNoConsole(t *testing.T) {
	executable := os.Getenv("TRAYMARK_GUI_TEST_EXE")
	if executable == "" {
		t.Skip("build a windowsgui test binary and set TRAYMARK_GUI_TEST_EXE")
	}
	report := launchedConsoleReport(t, executable)
	if report.Window {
		t.Fatal("GUI child received an unwanted console")
	}
}
