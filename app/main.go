package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const Version = "0.1.0"

func dataDir() string {
	if d := os.Getenv("ADHAMGET_DATA"); d != "" {
		return d
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "AdhamGet", "data")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".adhamget")
}

func defaultDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Downloads", "AdhamGet")
}

// First version: command line only. The window and the local API come later.
func main() {
	url := flag.String("cli", "", "download this URL and exit")
	out := flag.String("o", "", "output folder")
	conns := flag.Int("n", 8, "connections")
	flag.Parse()
	if *url == "" {
		fmt.Println("usage: adhamget -cli <url> [-o folder] [-n connections]")
		os.Exit(2)
	}
	m := NewManager(dataDir(), Settings{Dir: defaultDir(), Connections: 8, MaxConcurrent: 3, Lang: "ar"})
	if *out != "" {
		m.settings.Dir = *out
	}
	d, err := m.Add(*url, "", *conns)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(2)
	}
	start := time.Now()
	go func() {
		for {
			v := d.View()
			fmt.Printf("\r%s  %.1f%%  %.2f MB/s   ", v.Name, v.Progress, v.Speed/1e6)
			time.Sleep(500 * time.Millisecond)
		}
	}()
	m.Wait(d)
	v := d.View()
	if v.State != "done" {
		fmt.Println("\nfailed:", v.Err)
		os.Exit(1)
	}
	fmt.Printf("\ndone: %s (%d bytes, %d connections, %.1fs)\n", d.Path(), v.Size, v.Conns, time.Since(start).Seconds())
}
