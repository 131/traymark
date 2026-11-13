package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed examples/ttysrc.yaml
var example []byte

func main() {
	rc := flag.String("config", "", "YAML configuration path")
	check := flag.Bool("check", false, "validate configuration and exit")
	flag.Parse()
	executable, err := os.Executable()
	if err != nil {
		fail(err)
	}
	userConfig, err := os.UserConfigDir()
	if err != nil {
		fail(err)
	}
	path, err := ConfigPath(*rc, executable, userConfig)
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
	if err := runTray(path); err != nil {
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
