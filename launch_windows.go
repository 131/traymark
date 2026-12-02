package main

import (
	"os"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

func startCommand(command string, args []string, dir string) error {
	cmd := exec.Command(command, args...)
	if cmd.Err != nil {
		return cmd.Err
	}
	path, err := windows.UTF16PtrFromString(cmd.Path)
	if err != nil {
		return err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(cmd.Args))
	if err != nil {
		return err
	}
	directory, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	// Let Windows initialise the new console's streams. exec.Cmd supplies NUL
	// handles when its streams are nil, which hides output and prevents input.
	startup := windows.StartupInfo{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	if err := windows.CreateProcess(path, line, nil, nil, false, windows.CREATE_NEW_CONSOLE, nil, directory, &startup, &process); err != nil {
		return os.NewSyscallError("CreateProcess", err)
	}
	// Windows owns the running process; no wait is needed once our handles close.
	windows.CloseHandle(process.Thread)
	windows.CloseHandle(process.Process)
	return nil
}

// ShellExecute preserves Windows associations for .lnk, .bat, .rdp, URLs, etc.
func openTarget(target string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	path, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, path, nil, nil, windows.SW_SHOWNORMAL)
}
