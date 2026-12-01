package main

import (
	"embed"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed assets/menu/*.png
var catalogue embed.FS

func knownIcon(name string) bool {
	_, err := catalogue.ReadFile("assets/menu/" + name + ".png")
	return err == nil && !strings.ContainsAny(name, `/\.`)
}

func catalogueIcon(name string) []byte {
	data, _ := catalogue.ReadFile("assets/menu/" + name + ".png")
	return data
}

func fallbackIcon(entry Entry) string {
	if entry.Icon != "" {
		return entry.Icon
	}
	if entry.Items != nil {
		return "folder"
	}
	if len(entry.Run) > 0 {
		switch strings.ToLower(filepath.Base(expand(entry.Run[0]))) {
		case "putty", "putty.exe":
			return "putty"
		case "powershell", "powershell.exe", "pwsh", "pwsh.exe", "cmd", "cmd.exe", "bash", "sh":
			return "script"
		}
		return "terminal"
	}
	if strings.Contains(entry.Open, "://") {
		return "web"
	}
	switch strings.ToLower(filepath.Ext(entry.Open)) {
	case ".bat", ".cmd", ".ps1", ".sh":
		return "script"
	case ".rdp":
		return "terminal"
	case ".url", ".html", ".htm":
		return "web"
	}
	return "file"
}

func (t *Tray) entryIcon(entry Entry) []byte {
	if entry.Icon != "" || entry.Items != nil {
		return catalogueIcon(fallbackIcon(entry))
	}
	base := filepath.Dir(t.path)
	target := ""
	if len(entry.Run) > 0 {
		command := expand(entry.Run[0])
		if strings.ContainsAny(command, `/\`) {
			target = relativeTo(base, command)
		} else if path, err := exec.LookPath(command); err == nil {
			target = path
		}
	} else if entry.Open != "" && !strings.Contains(entry.Open, "://") {
		target = relativeTo(base, entry.Open)
	}
	if target != "" {
		data, found := t.images[target]
		if !found {
			data = nativeFileIcon(target)
			t.images[target] = data
		}
		if len(data) > 0 {
			return data
		}
	}
	return catalogueIcon(fallbackIcon(entry))
}
