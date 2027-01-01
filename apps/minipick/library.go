package main

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/mxshdev/minipick/libs/app"
	"github.com/mxshdev/minipick/libs/domain"
)

type entry struct{ File, Name, System, Emu, Art, sortKey string }
type prefs struct {
	Stars              map[string]bool
	Recent             []string
	Last               string
	Theme              int
	Large, Shots, Home bool
}
type model struct {
	Pending update
	prefs
	Games, Rows           []entry
	Tab, Pos              int
	Filter, Query, Notice string
}

func metadata(card fs.FS, folder string) map[string]string {
	names := map[string]string{}
	if folder == "ARCADE" {
		if f, e := card.Open("BIOS/.advance/ARCADE.lst"); e == nil {
			defer f.Close()
			s := bufio.NewScanner(f)
			id := ""
			for s.Scan() {
				line := strings.TrimSpace(s.Text())
				if strings.HasPrefix(line, "name ") {
					id = strings.TrimPrefix(line, "name ")
				}
				if strings.HasPrefix(line, "description ") && id != "" {
					names[id] = strings.Trim(strings.TrimPrefix(line, "description "), "\"")
					id = ""
				}
			}
		}
	}
	f, e := card.Open("Roms/" + folder + "/miyoogamelist.xml")
	if e != nil {
		return names
	}
	defer f.Close()
	dec := xml.NewDecoder(io.LimitReader(f, 16<<20))
	for {
		token, err := dec.Token()
		if err != nil {
			break
		}
		if tag, ok := token.(xml.StartElement); ok && tag.Name.Local == "game" {
			var game struct {
				Path string `xml:"path"`
				Name string `xml:"name"`
			}
			if dec.DecodeElement(&game, &tag) == nil && game.Name != "" {
				names[path.Clean(game.Path)] = game.Name
			}
		}
	}
	return names
}

func library(card fs.FS) ([]entry, error) {
	dirs, err := fs.ReadDir(card, "Emu")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	games := []entry{}
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		base := "Emu/" + d.Name()
		raw, err := fs.ReadFile(card, base+"/config.json")
		var cfg struct{ Rompath, Extlist, Launch string }
		if err != nil || json.Unmarshal(raw, &cfg) != nil || cfg.Launch != "launch.sh" {
			continue
		}
		root := path.Join(base, cfg.Rompath)
		if !strings.HasPrefix(root, "Roms/") {
			continue
		}
		folder := strings.Split(root, "/")[1]
		sys := domain.System{Extensions: strings.ToLower(cfg.Extlist)}
		files, err := app.Files(card, root, sys)
		if errors.Is(err, fs.ErrNotExist) || len(files) == 0 && err == nil {
			continue
		}
		if err != nil {
			return nil, err
		}
		names := metadata(card, folder)
		for _, file := range files {
			stem := strings.TrimSuffix(path.Base(file), path.Ext(file))
			name := names[strings.TrimPrefix(file, "Roms/"+folder+"/")]
			if name == "" {
				name = names[stem]
			}
			if name == "" {
				name = stem
			}
			games = append(games, entry{file, name, folder, base + "/launch.sh", "Roms/" + folder + "/Imgs/" + stem + ".png", strings.ToLower(name)})
		}
	}
	sort.SliceStable(games, func(i, j int) bool { return games[i].sortKey < games[j].sortKey })
	return games, nil
}

func (m *model) refresh() {
	m.Rows = nil
	if m.Tab == 3 {
		m.Pos = 0
		return
	}
	if m.Tab == 0 && m.Query == "" && m.Filter == "" {
		m.Rows = m.Games
	} else {
		recent := map[string]entry{}
		for _, g := range m.Games {
			if m.Filter != "" && m.Filter != g.System || m.Query != "" && !strings.Contains(strings.ToLower(g.Name+" "+g.File), strings.ToLower(m.Query)) {
				continue
			}
			if m.Tab == 1 && !m.Stars[g.File] {
				continue
			}
			if m.Tab == 2 {
				recent[g.File] = g
				continue
			}
			m.Rows = append(m.Rows, g)
		}
		if m.Tab == 2 {
			for _, id := range m.Recent {
				if g, ok := recent[id]; ok {
					m.Rows = append(m.Rows, g)
				}
			}
		}
	}
	m.Pos = 0
	for i, g := range m.Rows {
		if g.File == m.Last {
			m.Pos = i
			break
		}
	}
}
func loadPrefs(dir string) prefs {
	p := prefs{Home: true}
	for _, file := range []string{"library.json", "library.bak"} {
		b, err := os.ReadFile(path.Join(dir, file))
		if err == nil && json.Unmarshal(b, &p) == nil {
			break
		}
		p = prefs{Home: true}
	}
	if p.Stars == nil {
		p.Stars = map[string]bool{}
	}
	if p.Theme < 0 || p.Theme >= len(palettes) {
		p.Theme = 0
	}
	return p
}

func savePrefs(dir string, p prefs) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	dst := path.Join(dir, "library.json")
	f, err := os.Create(dst + ".new")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Sync(), f.Close())
	if err != nil {
		return err
	}
	if b, e := os.ReadFile(dst); e == nil && json.Valid(b) {
		if e = os.Rename(dst, path.Join(dir, "library.bak")); e != nil {
			return e
		}
	}
	return os.Rename(dst+".new", dst)
}

func command(g entry) (string, error) {
	for _, s := range []string{g.File, g.Emu} {
		if !fs.ValidPath(s) || strings.ContainsAny(s, "\r\n\"\\$\x60:") {
			return "", errors.New("rename unsafe path first")
		}
	}
	if !strings.HasPrefix(g.File, "Roms/") || !strings.HasPrefix(g.Emu, "Emu/") || path.Base(g.Emu) != "launch.sh" {
		return "", errors.New("invalid launcher")
	}
	return fmt.Sprintf("LD_PRELOAD=/mnt/SDCARD/miyoo/lib/libpadsp.so \"/mnt/SDCARD/%s\" \"/mnt/SDCARD/%s\"\n", g.Emu, g.File), nil
}
