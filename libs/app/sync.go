package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/mxshdev/minipick/libs/domain"
)

type Report struct{ Games, Existing, Added, Missing, Duplicates, Failed, Unsupported int }

func (r Report) String() string {
	return fmt.Sprintf("Games %d   Cached %d\nAdded %d   Missing %d\nConflicts %d   Errors %d\nUnmapped folders %d", r.Games, r.Existing, r.Added, r.Missing, r.Duplicates, r.Failed, r.Unsupported)
}

type Fetch func(domain.Game) error

var ErrPaused = errors.New("paused")

func Run(card fs.FS, fetch Fetch, log func(string)) (Report, error) {
	var r Report
	systems := domain.Systems()
	folders, err := fs.ReadDir(card, "Roms")
	if err != nil {
		return r, err
	}
	for _, f := range folders {
		folder := f.Name()
		if !f.IsDir() || strings.HasPrefix(folder, ".") {
			continue
		}
		s, ok := systems[folder]
		if !ok {
			r.Unsupported++
			log("Unmapped: " + folder)
			continue
		}
		root := path.Join("Roms", folder)
		seen := map[string]int{}
		var games []domain.Game
		files, err := Files(card, root, s)
		if err != nil {
			return r, err
		}
		for _, p := range files {
			name := path.Base(p)
			title := strings.TrimSuffix(name, path.Ext(name))
			seen[strings.ToLower(title)]++
			games = append(games, domain.Game{Folder: folder, Title: title, Provider: s.Provider})
		}
		r.Games += len(games)
		covers := map[string]fs.DirEntry{}
		entries, e := fs.ReadDir(card, path.Join(root, "Imgs"))
		if e != nil && !errors.Is(e, fs.ErrNotExist) {
			return r, e
		}
		for _, d := range entries {
			covers[strings.ToLower(d.Name())] = d
		}
		for _, g := range games {
			if seen[strings.ToLower(g.Title)] > 1 {
				r.Duplicates++
				log("Shared cover: " + g.Cover())
				continue
			}
			if d, found := covers[strings.ToLower(g.Title+".png")]; found {
				if d.Type().IsRegular() {
					r.Existing++
				} else {
					r.Failed++
					log("Check existing path: " + g.Cover())
				}
				continue
			}
			if fetch == nil {
				r.Missing++
				continue
			}
			e = fetch(g)
			switch {
			case errors.Is(e, ErrPaused):
				return r, e
			case e == nil:
				r.Added++
			case errors.Is(e, fs.ErrNotExist):
				r.Missing++
				log("No match: " + g.Cover())
			default:
				r.Failed++
				log(fmt.Sprintf("%s: %v", g.Cover(), e))
				if r.Failed >= 3 {
					return r, errors.New("stopped after three errors")
				}
			}
		}
	}
	return r, nil
}

func playlist(card fs.FS, root, file string, discs map[string]bool) error {
	f, err := card.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	lines := bufio.NewScanner(io.LimitReader(f, 1<<20))
	for lines.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(lines.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := path.Join(path.Dir(file), strings.ReplaceAll(line, "\\", "/"))
		if strings.HasPrefix(p, root+"/") && !strings.EqualFold(path.Ext(p), ".m3u") {
			discs[strings.ToLower(p)] = true
		}
	}
	return lines.Err()
}

func Files(card fs.FS, root string, s domain.System) ([]string, error) {
	var files []string
	discs := map[string]bool{}
	err := fs.WalkDir(card, root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") || strings.EqualFold(name, "Imgs") || strings.EqualFold(name, "Snaps") || (root == "Roms/SCUMMVM" && p != root && p != root+"/Shortcuts" && !strings.HasPrefix(p, root+"/Shortcuts/")) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !s.Accept(name) {
			return nil
		}
		if strings.EqualFold(path.Ext(name), ".m3u") {
			if err := playlist(card, root, p, discs); err != nil {
				return err
			}
		}
		files = append(files, p)
		return nil
	})
	return slices.DeleteFunc(files, func(p string) bool { return discs[strings.ToLower(p)] }), err
}
