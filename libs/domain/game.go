package domain

import (
	_ "embed"
	"encoding/json"
	"path"
	"strings"
)

//go:embed systems.json
var manifest []byte

type System struct{ Provider, Extensions string }

func Systems() map[string]System {
	var systems map[string]System
	if err := json.Unmarshal(manifest, &systems); err != nil {
		panic(err)
	}
	return systems
}

func (s System) Accept(file string) bool {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(file), "."))
	return ext != "" && strings.Contains("|"+s.Extensions+"|", "|"+ext+"|")
}

type Game struct{ Folder, Title, Provider string }

func (g Game) Cover() string { return path.Join("Roms", g.Folder, "Imgs", g.Title+".png") }
func (g Game) Remote() string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("&*/:`<>?\\|", r) {
			return '_'
		}
		return r
	}, g.Title) + ".png"
}
