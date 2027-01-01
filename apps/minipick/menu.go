package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const sd = "/mnt/SDCARD"
const dir = sd + "/App/MiniPick"

func (m *model) input(key int) string {
	m.Notice = ""
	count := len(m.Rows)
	if m.Tab == 3 {
		count = len(m.tools())
	}
	switch key {
	case 273, 274, 101, 116:
		if count > 0 {
			m.Pos = (m.Pos + count*10 + map[int]int{273: -1, 274: 1, 101: -6, 116: 6}[key]) % count
		}
	case 275, 276, 13:
		if m.Tab != 3 && count > 0 {
			m.Last = m.Rows[m.Pos].File
		}
		if key == 275 {
			m.Tab = (m.Tab + 1) % 4
		} else {
			m.Tab = (m.Tab + 3) % 4
		}
		if key == 13 {
			m.Tab = 3
		}
		m.refresh()
	case 306:
		if m.Tab == 0 && m.Filter == "" && m.Query == "" {
			return "exit"
		}
		m.Tab = 0
		m.Query = ""
		m.Filter = ""
		m.refresh()
	case 27:
		return "exit"
	case 305:
		if m.Tab != 3 && count > 0 {
			return "netplay"
		}
	case 308:
		return "search"
	case 304:
		if m.Tab != 3 && count > 0 {
			id := m.Rows[m.Pos].File
			if m.Stars[id] {
				delete(m.Stars, id)
			} else {
				m.Stars[id] = true
			}
			m.Last = id
			m.refresh()
			return "save"
		}
	case 32:
		if m.Tab != 3 {
			if count > 0 {
				return "play"
			}
			return ""
		}
		action := m.tools()[m.Pos].action
		switch action {
		case "filter":
			systems := []string{""}
			seen := map[string]bool{}
			for _, g := range m.Games {
				if !seen[g.System] {
					systems = append(systems, g.System)
					seen[g.System] = true
				}
			}
			slices.Sort(systems)
			m.Filter = systems[(slices.Index(systems, m.Filter)+1)%len(systems)]
			m.Tab = 0
			m.Query = ""
			m.refresh()
		case "shuffle":
			m.Tab = 0
			m.refresh()
			if len(m.Rows) > 0 {
				m.Pos = rand.IntN(len(m.Rows))
			}

		case "theme":
			m.Theme = (m.Theme + 1) % len(palettes)
		case "large":
			m.Large = !m.Large
		case "art":
			m.Shots = !m.Shots
		case "home":
			m.Home = !m.Home
			m.Notice = "Full and Lite only. Takes effect next boot."

		default:
			return action
		}
		return "save"
	}
	return ""
}
func session(m *model, updates <-chan update) (string, error) {
	cmd := exec.Command(dir + "/display")
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err = cmd.Start(); err != nil {
		return "", err
	}
	defer func() { _ = in.Close(); _ = cmd.Wait() }()
	keys := bufio.NewScanner(out)
	var frame bytes.Buffer
	for {
		frame.Reset()
		m.draw(&frame)
		if _, err = in.Write(frame.Bytes()); err != nil {
			return "", err
		}
		if !keys.Scan() {
			return "", fmt.Errorf("display disconnected")
		}
		key, _ := strconv.Atoi(keys.Text())
		select {
		case u := <-updates:
			m.Pending = u
			return "auto", nil
		default:
		}
		action := m.input(key)
		if action == "save" {
			if savePrefs(dir, m.prefs) != nil {
				m.Notice = "Could not save preferences"
			}
			continue
		}
		if action != "" {
			return action, nil
		}
	}
}

func menu(home bool) error {
	if err := os.Chdir(sd); err != nil {
		return err
	}
	m := model{prefs: loadPrefs(dir)}
	if home && !m.Home {
		return nil
	}
	games, err := library(os.DirFS("."))
	if err != nil {
		return err
	}
	updates := autoCheck()
	m.Games = games
	m.refresh()
	for {
		action, err := session(&m, updates)
		if err != nil {
			return err
		}
		switch action {
		case "exit":
			return nil
		case "profile":
			if e := m.settings(); e != nil {
				m.Notice = e.Error()
			}
		case "os-update":
			if prompt("RedOnion system update", "May replace MiniPick startup.\nBack up the card before updating.", "Cancel", "Open RedOnion OTA") == 1 {
				if err := exec.Command("sh", sd+"/App/PackageManager/data/App/RedOnion OTA update/App/OtaUpdate/launch.sh").Run(); err != nil {
					m.Notice = "Check RedOnion OTA in Apps"
				}
			}
		case "backup", "packages":
			script := "App/PackageManager/launch.sh"
			if action == "backup" {
				script = "App/PackageManager/data/App/Backup (Saves and settings)/App/Backup/launch.sh"
			}
			cmd := exec.Command("sh", path.Join(sd, script))
			cmd.Dir = path.Join(sd, path.Dir(script))
			if e := cmd.Run(); e != nil {
				m.Notice = "Open this tool from RedOnion"
			}
			if list, e := library(os.DirFS(".")); e == nil {
				m.Games = list
				m.refresh()
				m.Pos = 0
			}
		case "receive":
			if e := receive(); e != nil {
				m.Notice = e.Error()
			} else if list, e := library(os.DirFS(".")); e == nil {
				m.Games = list
				m.Filter = ""
				m.Query = ""
				m.Tab = 0
				m.refresh()
				m.Notice = "Library refreshed"
			}
		case "update":
			m.Notice = showUpdate(latest())
		case "auto":
			m.Notice = showUpdate(m.Pending, nil)
		case "netplay":
			if e := multiplayer(m.Rows[m.Pos]); e != nil {
				m.Notice = e.Error()
			}
		case "sync":
			if exec.Command("sh", dir+"/covers.sh").Run() != nil {
				m.Notice = "Check your network and card"
			}
		case "search":
			output, e := exec.Command(sd+"/.tmp_update/bin/kbinput", "-i", m.Query, "-t", "Find a game").Output()
			if _, q, ok := strings.Cut(string(output), "RESULT:\n"); e == nil && ok {
				m.Query = strings.TrimSpace(q)
				m.Tab = 0
				m.refresh()
			}
		case "play":
			g := m.Rows[m.Pos]
			line, e := command(g)
			if e != nil {
				m.Notice = e.Error()
				continue
			}
			if _, e = os.Stat(g.Emu); e != nil {
				m.Notice = "Enable this system in Package Manager"
				continue
			}
			if names := missing(os.DirFS("."), g.System); names != "" && prompt("BIOS not found", names, "Go back", "Try anyway") != 1 {
				continue
			}
			m.Last = g.File
			m.Recent = append([]string{g.File}, slices.DeleteFunc(m.Recent, func(s string) bool { return s == g.File })...)
			m.Recent = m.Recent[:min(len(m.Recent), 50)]
			if e = savePrefs(dir, m.prefs); e != nil {
				return e
			}
			if home {
				if e = os.WriteFile("/tmp/minipick.cmd", []byte(line), 0755); e != nil {
					return e
				}
				return os.Rename("/tmp/minipick.cmd", "/tmp/cmd_to_run.sh")
			}
			if e = os.Chdir(sd + "/RetroArch"); e != nil {
				return e
			}
			return syscall.Exec("/bin/sh", []string{"sh", path.Join(sd, g.Emu), path.Join(sd, g.File)}, os.Environ())
		}
	}
}
