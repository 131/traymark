package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Expand environment variables at launch time, so the same rc can move PCs.
var environmentVariable = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}|%([A-Za-z_][A-Za-z0-9_]*)%`)

func expand(value string) string {
	return environmentVariable.ReplaceAllStringFunc(value, func(match string) string {
		key := strings.Trim(match, "${}%")
		if result, exists := os.LookupEnv(key); exists {
			return result
		}
		return match
	})
}

func relativeTo(base, path string) string {
	path = expand(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return filepath.Clean(path)
}

func launch(entry Entry, base string) error {
	if entry.Open != "" {
		target := expand(entry.Open)
		if !strings.Contains(target, "://") {
			target = relativeTo(base, target)
		}
		return openTarget(target)
	}
	args := make([]string, len(entry.Run))
	for i, arg := range entry.Run {
		args[i] = expand(arg)
	}
	command := args[0]
	// Bare executable names use PATH; relative paths use the rc directory.
	if strings.ContainsAny(command, `/\`) && !filepath.IsAbs(command) {
		command = relativeTo(base, command)
	}
	cmd := exec.Command(command, args[1:]...)
	cmd.Dir = base
	if entry.Dir != "" {
		cmd.Dir = relativeTo(base, entry.Dir)
	}
	prepareCommand(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap children without holding the tray open for a whole SSH session.
	go func() { _ = cmd.Wait() }()
	return nil
}
