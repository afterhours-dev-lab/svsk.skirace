// Command skirennen runs the race tool: a local web server whose pages open in
// the browser.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/server"
	"github.com/afterhours-dev-lab/svsk.skirace/internal/store"
	"github.com/afterhours-dev-lab/svsk.skirace/web"
)

func main() {
	port := flag.Int("port", 8765, "Port der Weboberfläche")
	dir := flag.String("daten", "", "Ordner für die Renndaten")
	noBrowser := flag.Bool("ohne-browser", false, "Browser nicht automatisch öffnen")
	flag.Parse()
	if err := run(*port, *dir, !*noBrowser); err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		fmt.Fprintln(os.Stderr, "Zum Schließen die Eingabetaste drücken.")
		fmt.Scanln() // keeps the window open after a double-click
		os.Exit(1)
	}
}

func run(port int, dir string, browser bool) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := "http://" + addr + "/verwaltung"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if alreadyRunning(addr) {
			fmt.Println("Das Programm läuft bereits:", url)
			if browser {
				openBrowser(url)
			}
			return nil
		}
		return fmt.Errorf("Port %d ist belegt: %w", port, err)
	}
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(base, "SVSK-Skirennen")
	}
	s, err := store.Open(dir)
	if err != nil {
		return err
	}
	fmt.Println("SVSK Skirennen läuft.")
	fmt.Println()
	fmt.Println("  Verwaltung:", url)
	fmt.Println("  Live-Ansicht: http://" + addr + "/live")
	fmt.Println("  Renndaten:", dir)
	fmt.Println()
	fmt.Println("Dieses Fenster während des Rennens offen lassen. Schließen beendet das Programm.")
	if browser {
		openBrowser(url)
	}
	srv := &http.Server{Handler: server.New(s, web.Files), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

func alreadyRunning(addr string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	res, err := c.Head("http://" + addr + "/verwaltung")
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.Header.Get(server.AppHeader) != ""
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Bitte die Adresse selbst im Browser öffnen.")
		return
	}
	go cmd.Wait()
}
