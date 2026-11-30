//go:build !windows

package main

import "os/exec"

func openUI()                  { exec.Command("xdg-open", uiURL()).Start() }
func openFolder(dir, f string) { exec.Command("xdg-open", dir).Start() }
func openFile(p string)        { exec.Command("xdg-open", p).Start() }
