package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const Version = "1.2.0"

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

// logDir is %LOCALAPPDATA%\AdhamGet\logs on Windows.
func logDir() string {
	if d := os.Getenv("ADHAMGET_LOGS"); d != "" {
		return d
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "AdhamGet", "logs")
	}
	return filepath.Join(dataDir(), "..", "logs")
}

func defaultDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Downloads", "AdhamGet")
}

func main() {
	cli := flag.String("cli", "", "download this URL from the command line and exit (testing / scripting)")
	out := flag.String("o", "", "output folder for -cli")
	conns := flag.Int("n", 8, "connections for -cli")
	noui := flag.Bool("nogui", false, "do not open the window")
	flag.Parse()

	InitLogger(logDir())
	logInfo("AdhamGet %s starting (data=%s logs=%s)", Version, dataDir(), logDir())
	m := NewManager(dataDir(), Settings{Dir: defaultDir(), Connections: 8, MaxConcurrent: 3, Lang: "ar"})
	if *cli != "" {
		if *out != "" {
			m.settings.Dir = *out
		}
		d, err := m.Add(*cli, "", *conns)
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
		return
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", Port))
	if err != nil {
		// already running: just show the window
		if !*noui {
			openUI()
		}
		return
	}
	if !*noui {
		go func() { time.Sleep(300 * time.Millisecond); openUI() }()
	}
	srv := &http.Server{Handler: NewServer(m)}
	if err := srv.Serve(ln); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
