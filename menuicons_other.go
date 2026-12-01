//go:build !windows

package main

func nativeFileIcon(path string) []byte { return nil }
