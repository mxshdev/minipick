package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/mxshdev/minipick/libs/app"
	"github.com/mxshdev/minipick/libs/domain"
	"github.com/mxshdev/minipick/libs/infra"
)

func device(fetch app.Fetch) (app.Fetch, func()) {
	count := 0
	var panel *exec.Cmd
	closePanel := func() {
		if panel != nil && panel.Process != nil {
			dismiss()
			_ = panel.Wait()
			panel = nil
		}
	}
	return func(g domain.Game) error {
		if count%25 == 0 {
			if count > 0 {
				msg := fmt.Sprintf("Checked %d titles. Fetch another batch?", count)
				if exec.Command("prompt", "--dialog", "-t", "MiniPick", "-m", msg, "Continue", "Stop").Run() != nil {
					return app.ErrPaused
				}
			}
			_ = os.Remove("/tmp/dismiss_info_panel")
			panel = exec.Command("infoPanel", "-t", "MiniPick", "-m", fmt.Sprintf("Fetching covers %d to %d...", count+1, count+25), "--persistent")
			if err := panel.Start(); err != nil {
				return err
			}
		}
		count++
		err := fetch(g)
		if count%25 == 0 {
			closePanel()
		}
		return err
	}, closePanel
}

func dismiss() { _ = os.WriteFile("/tmp/dismiss_info_panel", nil, 0600) }

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("v" + version)
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "menu" || os.Args[1] == "home") {
		if err := menu(os.Args[1] == "home"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 3 || (os.Args[1] != "scan" && os.Args[1] != "sync") {
		fmt.Fprintln(os.Stderr, "Usage: minipick scan|sync SD_ROOT")
		os.Exit(2)
	}
	root, err := os.OpenRoot(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer root.Close()
	var fetch app.Fetch
	var closePanel func()
	if os.Args[1] == "sync" {
		covers := infra.Covers{
			Root: root, Base: "https://thumbnails.libretro.com",
			Client: &http.Client{
				Timeout:       15 * time.Second,
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			},
		}
		fetch = covers.Fetch
		if os.Getenv("MINIPICK_DEVICE") == "1" {
			fetch, closePanel = device(fetch)
		}
	}
	report, err := app.Run(root.FS(), fetch, func(line string) { fmt.Fprintln(os.Stderr, line) })
	if closePanel != nil {
		closePanel()
	}
	fmt.Println(report)
	if errors.Is(err, app.ErrPaused) {
		fmt.Println("Paused")
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Println("Scan interrupted")
		os.Exit(1)
	}
	if report.Failed > 0 {
		os.Exit(1)
	}
}
