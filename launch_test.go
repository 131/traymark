package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type launched struct {
	Args []string
	Dir  string
}

func TestLaunchHelper(t *testing.T) {
	path := os.Getenv("TRAYMARK_LAUNCH_RESULT")
	if path == "" {
		return
	}
	dir, _ := os.Getwd()
	for i, arg := range os.Args {
		if arg == "--" {
			data, _ := json.Marshal(launched{os.Args[i+1:], dir})
			if err := os.WriteFile(path, data, 0600); err != nil {
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
	os.Exit(2)
}

func TestLaunchPreservesArgumentsAndDirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	t.Setenv("TRAYMARK_LAUNCH_RESULT", path)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"with spaces", `quote"inside`, `trailing\`, "a&b", "", "$literal", "100% valid"}
	run := append([]string{executable, "-test.run=^TestLaunchHelper$", "--"}, args...)
	if err := launch(Entry{Run: run, Dir: "."}, dir); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			var result launched
			if json.Unmarshal(data, &result) == nil {
				if !reflect.DeepEqual(result.Args, args) {
					t.Fatalf("arguments: %#v", result.Args)
				}
				actual, err := os.Stat(result.Dir)
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.Stat(dir)
				if err != nil || !os.SameFile(actual, want) {
					t.Fatal("working directory changed", result.Dir, err)
				}
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("child did not report its arguments")
}

func TestLaunchMissingExecutable(t *testing.T) {
	err := launch(Entry{Run: []string{filepath.Join(t.TempDir(), "missing-program")}}, t.TempDir())
	if err == nil {
		t.Fatal("missing executable accepted")
	}
}

func TestExpandKeepsShellLiterals(t *testing.T) {
	input := "$literal and %literal% and ${TRAYMARK_UNSET_8492}"
	if result := expand(input); !strings.Contains(result, input) {
		t.Fatal(result)
	}
}
