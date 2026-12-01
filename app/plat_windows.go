//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func hidden(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

// openUI shows the main window.
func openUI() { openWin(uiURL(), 1000, 680) }

// openWin shows a page in its own window using the installed Edge or Chrome in app mode.
func openWin(url string, width, height int) {
	pf := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")}
	rel := []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`}
	for _, r := range rel {
		for _, base := range pf {
			if base == "" {
				continue
			}
			p := filepath.Join(base, r)
			if fileExists(p) {
				if exec.Command(p, "--app="+url, fmt.Sprintf("--window-size=%d,%d", width, height), "--user-data-dir="+filepath.Join(dataDir(), "window")).Start() == nil {
					return
				}
			}
		}
	}
	hidden(exec.Command("cmd", "/c", "start", "", url)).Start()
}

func openFolder(dir, file string) {
	if fileExists(file) {
		exec.Command("explorer", "/select,"+file).Start()
		return
	}
	exec.Command("explorer", dir).Start()
}

func openFile(p string) { hidden(exec.Command("cmd", "/c", "start", "", p)).Start() }
