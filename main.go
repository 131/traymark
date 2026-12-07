package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed examples/traymark.yaml
var example []byte

var version = "dev" // Set from the release tag by GoReleaser.

func main() {
	rc := flag.String("config", "", "YAML configuration path")
	editor := flag.Bool("editor", false, "open the bookmark editor at startup")
	check := flag.Bool("check", false, "validate configuration and exit")
	showVersion := flag.Bool("version", false, "print the build version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fail(err)
	}
	path, err := ConfigPath(*rc, home)
	if err != nil {
		fail(err)
	}
	if *check {
		if _, err := LoadConfig(path); err != nil {
			fail(err)
		}
		fmt.Println("Configuration OK:", path)
		return
	}
	if err := seedConfig(path); err != nil {
		fail(err)
	}
	if err := runTray(path, *editor); err != nil {
		fail(err)
	}
}

func seedConfig(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, writeErr := f.Write(example)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
